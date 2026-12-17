package main

import (
 "bufio"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "os"
 "os/exec"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
 "time"
)

func TestCandidateMode(t *testing.T){
 for _,x:=range []struct{name string;args []string;want bool}{
 {"Dota2_Academy_TEST.exe",nil,true},{"DOTA2_ACADEMY_test.EXE",nil,true},{"Dota2_Academy.exe",nil,false},{"other.exe",[]string{"--test-profile"},true},
 }{if candidateMode(x.name,x.args)!=x.want{t.Fatal(x)}}
}

// Launch the real executable twice. The stable profile is simulated by
// sentinel files in a temporary directory, never the CI user's real profile.
func TestCandidateProcessIsolation(t *testing.T){
 root:=t.TempDir()
 stable:=filepath.Join(root,"stable")
 if e:=os.MkdirAll(filepath.Join(stable,"Dota2Academy"),0700);e!=nil{t.Fatal(e)}
 sentinel:=map[string]string{"language":"ru","stratz-token":"STABLE_SENTINEL","favorites.json":`["Viper"]`}
 for name,data:=range sentinel{if e:=os.WriteFile(filepath.Join(stable,"Dota2Academy",name),[]byte(data),0600);e!=nil{t.Fatal(e)}}
 exe:=filepath.Join(root,"Dota2_Academy_TEST")
 if runtime.GOOS=="windows"{exe+=".exe"}
 cmd:=exec.Command("go","build","-o",exe,".")
 if b,e:=cmd.CombinedOutput();e!=nil{t.Fatalf("build: %v %s",e,b)}
 t.Setenv("APPDATA",stable);t.Setenv("LOCALAPPDATA",stable)
 t.Setenv("XDG_CONFIG_HOME",stable);t.Setenv("XDG_CACHE_HOME",stable)
 t.Setenv("STRATZ_TOKEN","ENV_SENTINEL")
 t.Setenv("DOTA_NO_BROWSER","1")
 type instance struct{url,profile string;cmd *exec.Cmd}
 launch:=func()instance{
  c:=exec.Command(exe,"--no-browser")
  pipe,e:=c.StdoutPipe();if e!=nil{t.Fatal(e)}
  c.Stderr=c.Stdout
  if e=c.Start();e!=nil{t.Fatal(e)}
  t.Cleanup(func(){_=c.Process.Kill();_=c.Wait()})
  result:=make(chan instance,1)
  go func(){
   scan:=bufio.NewScanner(pipe);v:=instance{cmd:c}
   for scan.Scan(){l:=scan.Text();if strings.HasPrefix(l,"TEST_PROFILE="){v.profile=strings.TrimPrefix(l,"TEST_PROFILE=")};if strings.HasPrefix(l,"http://127.0.0.1:"){v.url=l;result<-v;return}}
   result<-v
  }()
  select{case v:=<-result:if v.url==""||v.profile==""{t.Fatal("missing startup output")};t.Cleanup(func(){_=os.RemoveAll(v.profile)});return v
  case <-time.After(25*time.Second):t.Fatal("candidate startup timeout")}
  return instance{}
 }
 a,b:=launch(),launch()
 if a.url==b.url||a.profile==b.profile{t.Fatal("instances not separated")}
 client:=&http.Client{Timeout:5*time.Second}
 req:=func(v instance,method,path,body string,want int)string{
  r,e:=http.NewRequest(method,v.url+path,strings.NewReader(body));if e!=nil{t.Fatal(e)}
  r.Header.Set("Origin",v.url);r.Header.Set("Content-Type","application/json")
  resp,e:=client.Do(r);if e!=nil{t.Fatal(e)}
  defer resp.Body.Close();data,e:=io.ReadAll(resp.Body);if e!=nil{t.Fatal(e)}
  if resp.StatusCode!=want{t.Fatalf("%s %s: %d != %d",method,path,resp.StatusCode,want)}
  return string(data)
 }
 if !strings.Contains(req(a,"GET","/","",200),"TRYB TESTOWY"){t.Fatal("no test banner")}
 if !strings.Contains(req(a,"GET","/api/language","",200),`"pl"`){t.Fatal("read stable language")}
 if strings.TrimSpace(req(a,"GET","/api/favorites","",200))!="[]"{t.Fatal("read stable favorites")}
 if !strings.Contains(req(a,"GET","/api/stratz/token","",200),"false"){t.Fatal("read stable or environment token")}
 req(a,"POST","/api/language",`{"language":"en"}`,200)
 req(a,"POST","/api/favorites",`["Sniper"]`,200)
 req(a,"POST","/api/stratz/token",`{"token":"TEST_SENTINEL"}`,200)
 if !strings.Contains(req(a,"GET","/api/language","",200),`"en"`){t.Fatal("test language not saved")}
 if !strings.Contains(req(b,"GET","/api/language","",200),`"pl"`){t.Fatal("test profiles share settings")}
 if !strings.Contains(req(b,"GET","/api/stratz/token","",200),"false"){t.Fatal("test profiles share token")}
 var update updateInfo
 if e:=json.Unmarshal([]byte(req(a,"GET","/api/update/check","",200)),&update);e!=nil||update.Available{t.Fatal("candidate update available")}
 req(a,"POST","/api/update/install",`{"version":"v99.0.0"}`,403)
 if !strings.Contains(req(a,"GET","/api/update/status","",200),`"test"`){t.Fatal("wrong update mode")}
 for name,data:=range sentinel{v,e:=os.ReadFile(filepath.Join(stable,"Dota2Academy",name));if e!=nil||string(v)!=data{t.Fatalf("stable file changed: %s",name)}}
 for name,want:=range map[string]string{"language":"en","stratz-token":"TEST_SENTINEL"}{v,e:=os.ReadFile(filepath.Join(a.profile,"config","Dota2Academy",name));if e!=nil||string(v)!=want{t.Fatal(fmt.Sprintf("test file missing: %s",name))}}
}
