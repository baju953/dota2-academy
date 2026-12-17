package main

import (
 "fmt"
 "os"
 "path/filepath"
 "strings"
)

// Set once at startup, before handlers or goroutines are started.
// A candidate executable name activates isolation even on double-click.
var testProfileRoot string

func candidateMode(executable string,args []string) bool {
 name:=strings.ToLower(filepath.Base(executable))
 if strings.HasSuffix(name,"_test.exe") || strings.HasSuffix(name,"_test") { return true }
 for _,a:=range args { if a=="--test-profile" { return true } }
 return false
}
func testMode() bool { return testProfileRoot!="" }
func initTestProfile() error {
 root,e:=os.MkdirTemp("","Dota2Academy-Test-")
 if e!=nil { return e }
 for _,name:=range []string{"config","cache","browser"} {
  if e=os.Mkdir(filepath.Join(root,name),0700);e!=nil { _=os.RemoveAll(root);return e }
 }
 testProfileRoot=root
 return nil
}
func appConfigDir()(string,error){
 if testMode(){return filepath.Join(testProfileRoot,"config"),nil}
 return os.UserConfigDir()
}
func appCacheDir()(string,error){
 if testMode(){return filepath.Join(testProfileRoot,"cache"),nil}
 return os.UserCacheDir()
}
func noTestBrowser(args []string) bool {
 for _,a:=range args { if a=="--no-browser" {return true} }
 return false
}
func browserArgs(base string) []string {
 if testMode(){return []string{"--user-data-dir="+filepath.Join(testProfileRoot,"browser"),"--no-first-run","--disable-sync","--app="+base}}
 return []string{"--app="+base}
}
func testBanner(html string) string {
 if !testMode(){return html}
 return strings.Replace(html,"<body>",`<body><div style="background:#9e3b14;color:white;font: bold 15px sans-serif;text-align:center;padding:8px;position:relative;z-index:9999">TEST BUILD / TRYB TESTOWY / ТЕСТОВЫЙ РЕЖИМ — isolated profile • updater disabled</div>`,1)
}
func recordTestURL(base string) error {
 if !testMode(){return nil}
 if e:=os.WriteFile(filepath.Join(testProfileRoot,"url.txt"),[]byte(base+"\n"),0600);e!=nil{return e}
 fmt.Println("TEST_PROFILE="+testProfileRoot)
 return nil
}
