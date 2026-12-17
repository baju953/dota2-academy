//go:build !windows

package main
import (
	"errors"
	"syscall"
	"time"
)
func waitForUpdateParent(pid int) error {
	for i:=0;i<180;i++ {
		e:=syscall.Kill(pid,0)
		if e==syscall.ESRCH { return nil }
		if e!=nil { return e }
		time.Sleep(250*time.Millisecond)
	}
	return errors.New("parent process did not exit")
}
