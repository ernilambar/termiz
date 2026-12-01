//go:build darwin

// Package process reads information about running processes.
package process

/*
#cgo LDFLAGS: -lproc
#include <libproc.h>
#include <sys/proc_info.h>
#include <string.h>

static int termiz_cwd(int pid, char *out, int size) {
	struct proc_vnodepathinfo info;
	int n = proc_pidinfo(pid, PROC_PIDVNODEPATHINFO, 0, &info, sizeof(info));
	if (n <= 0) {
		return -1;
	}
	if (info.pvi_cdir.vip_path[0] == '\0') {
		return -1;
	}
	strlcpy(out, info.pvi_cdir.vip_path, size);
	return 0;
}
*/
import "C"

import (
	"errors"
	"fmt"
	"unsafe"
)

// Cwd returns the working directory of pid. It reads the kernel's vnode path
// information, so it works without the process's cooperation.
func Cwd(pid int) (string, error) {
	if pid <= 0 {
		return "", errors.New("invalid pid")
	}

	buf := make([]byte, 4096)
	if rc := C.termiz_cwd(C.int(pid), (*C.char)(unsafe.Pointer(&buf[0])), C.int(len(buf))); rc != 0 {
		return "", fmt.Errorf("working directory of pid %d unavailable", pid)
	}

	dir := C.GoString((*C.char)(unsafe.Pointer(&buf[0])))
	if dir == "" {
		return "", fmt.Errorf("working directory of pid %d is empty", pid)
	}
	return dir, nil
}
