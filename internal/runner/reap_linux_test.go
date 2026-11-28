package runner

import (
	"fmt"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

func init() {
	if err := unix.Prctl(unix.PR_SET_CHILD_SUBREAPER, 1, 0, 0, 0); err != nil {
		panic(fmt.Sprintf("become child subreaper: %v", err))
	}
}

func reapDescendant(pid int) {
	for range 100 {
		got, err := syscall.Wait4(pid, nil, syscall.WNOHANG, nil)
		if got == pid || err != nil {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
}
