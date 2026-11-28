package runner

import (
	"syscall"
	"time"
)

func reapDescendant(pid int) {
	for range 100 {
		if syscall.Kill(pid, 0) != nil {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
}
