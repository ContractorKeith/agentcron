package daemon

import "syscall"

func Wake(data string) bool {
	pid := Holder(data)
	return pid > 0 && syscall.Kill(pid, syscall.SIGHUP) == nil
}
