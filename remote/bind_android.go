//go:build android && cgo

package main

/*
#cgo LDFLAGS: -landroid
#include <android/multinetwork.h>
#include <errno.h>
static int cain_bind(unsigned long long network, int fd) {
 if (android_setsocknetwork((net_handle_t)network, fd) == 0) return 0;
 return errno;
}
*/
import "C"
import "syscall"

func bindNetwork(handle uint64, fd uintptr) error {
	if n := C.cain_bind(C.ulonglong(handle), C.int(fd)); n != 0 {
		return syscall.Errno(n)
	}
	return nil
}
