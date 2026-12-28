package main

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

func devices() []string {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	b, e := exec.CommandContext(ctx, "bluetoothctl", "devices", "Paired").Output()
	check(e)
	a := []string{}
	for _, line := range strings.Split(string(b), "\n") {
		f := strings.Fields(line)
		if len(f) >= 3 && f[0] == "Device" && strings.EqualFold(strings.Join(f[2:], " "), model) {
			a = append(a, f[1])
		}
	}
	return a
}

type socket int

func dial(addr string, ch byte) socket {
	fd, e := syscall.Socket(31, syscall.SOCK_STREAM|syscall.SOCK_CLOEXEC, 3)
	check(e)
	s := socket(fd)
	ok := false
	defer func() {
		if !ok {
			s.close()
		}
	}()
	require(fd < 1024, "Too many open files")
	for _, o := range []int{syscall.SO_RCVTIMEO, syscall.SO_SNDTIMEO} {
		check(syscall.SetsockoptTimeval(fd, syscall.SOL_SOCKET, o, &syscall.Timeval{Sec: 12}))
	}
	a := [10]byte{31}
	for i, b := range address(addr) {
		a[7-i] = b
	}
	a[8] = ch
	_, _, err := syscall.Syscall(syscall.SYS_CONNECT, uintptr(fd), uintptr(unsafe.Pointer(&a)), 10)
	if err != 0 {
		panic(fmt.Errorf("Bluetooth channel %d: %w", ch, err))
	}
	ok = true
	return s
}
func (s socket) close() { syscall.Close(int(s)) }

// A signal can interrupt RFCOMM syscalls with socket timeouts. Never replay
// bytes already accepted by the kernel, or retry a device rejection.
func retryInterrupted(op func() (int, error)) (int, error) {
	for {
		n, e := op()
		if e != syscall.EINTR || n > 0 {
			return n, e
		}
	}
}
func (s socket) Read(b []byte) (int, error) {
	return retryInterrupted(func() (int, error) { return syscall.Read(int(s), b) })
}
func (s socket) Write(b []byte) (int, error) {
	return retryInterrupted(func() (int, error) { return syscall.Write(int(s), b) })
}
func (s socket) ready(ms int) bool {
	deadline := time.Now().Add(time.Duration(ms) * time.Millisecond)
	n, e := retryInterrupted(func() (int, error) {
		var f syscall.FdSet
		f.Bits[s/64] |= 1 << (s % 64)
		t := syscall.NsecToTimeval(max(int64(0), time.Until(deadline).Nanoseconds()))
		return syscall.Select(int(s)+1, &f, nil, nil, &t)
	})
	check(e)
	return n > 0
}
func browse(url string) { check(exec.Command("xdg-open", url).Start()) }
