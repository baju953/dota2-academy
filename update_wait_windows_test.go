package main
import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)
func TestUpdaterChild(t *testing.T) {
	if os.Getenv("DOTA_TEST_CHILD")=="yes" {time.Sleep(1500*time.Millisecond);os.Exit(0)}
}
func TestWindowsWaitAndSwapRunningEXE(t *testing.T) {
	dir:=t.TempDir()
	self,e:=os.Executable();if e!=nil {t.Fatal(e)}
	target:=filepath.Join(dir,"app.exe")
	if e=copySelf(self,target);e!=nil {t.Fatal(e)}
	cmd:=exec.Command(target,"-test.run=^TestUpdaterChild$")
	cmd.Env=append(os.Environ(),"DOTA_TEST_CHILD=yes")
	if e=cmd.Start();e!=nil {t.Fatal(e)}
	defer func(){_ = cmd.Process.Kill(); _ = cmd.Wait()}()
	if e=waitForUpdateParent(cmd.Process.Pid);e!=nil {t.Fatal(e)}
	if e=cmd.Wait();e!=nil {t.Fatal(e)}
	stage:=filepath.Join(dir,"next.exe")
	if e=os.WriteFile(stage,[]byte("new"),0700);e!=nil {t.Fatal(e)}
	digest:=fmt.Sprintf("sha256:%x",sha256.Sum256([]byte("new")))
	if e=swap(target,stage,digest);e!=nil {t.Fatal(e)}
	b,e:=os.ReadFile(target);if e!=nil||string(b)!="new" {t.Fatal("swap failed",e)}
}
