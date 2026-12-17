package main
import (
	"fmt"
	"syscall"
)
func waitForUpdateParent(pid int) error {
	h, err := syscall.OpenProcess(syscall.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		// ERROR_INVALID_PARAMETER: process no longer exists.
		if err == syscall.Errno(87) { return nil }
		return err
	}
	defer syscall.CloseHandle(h)
	res, err := syscall.WaitForSingleObject(h, 45000)
	if err != nil { return err }
	if res != syscall.WAIT_OBJECT_0 { return fmt.Errorf("process %d: wait result %d",pid,res) }
	return nil
}
