package main

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

var bt = syscall.NewLazyDLL("bthprops.cpl")
var ws = syscall.NewLazyDLL("ws2_32.dll")

type info struct {
	Size                                        uint32
	Addr                                        uint64
	Class, Connected, Remembered, Authenticated uint32
	Times                                       [32]byte
	Name                                        [248]uint16
}

func devices() []string {
	p := struct {
		Size, Auth, Remember, Unknown, Connected, Inquiry uint32
		Timeout                                           byte
		Radio                                             uintptr
	}{Auth: 1, Remember: 1, Connected: 1}
	p.Size = uint32(unsafe.Sizeof(p))
	var d info
	d.Size = uint32(unsafe.Sizeof(d))
	h, _, err := bt.NewProc("BluetoothFindFirstDevice").Call(uintptr(unsafe.Pointer(&p)), uintptr(unsafe.Pointer(&d)))
	a := []string{}
	if h == 0 {
		if err != syscall.Errno(259) {
			check(err)
		}
		return a
	}
	defer bt.NewProc("BluetoothFindDeviceClose").Call(h)
	for {
		if d.Authenticated != 0 && d.Remembered != 0 && strings.EqualFold(syscall.UTF16ToString(d.Name[:]), model) {
			b, e := hex.DecodeString(fmt.Sprintf("%012X", d.Addr))
			check(e)
			a = append(a, fmt.Sprintf("%02X:%02X:%02X:%02X:%02X:%02X", b[0], b[1], b[2], b[3], b[4], b[5]))
		}
		n, _, _ := bt.NewProc("BluetoothFindNextDevice").Call(h, uintptr(unsafe.Pointer(&d)))
		if n == 0 {
			break
		}
	}
	return a
}

type socket uintptr

func valid(n uintptr, e error) int {
	if int32(n) < 0 {
		panic(fmt.Errorf("Bluetooth: %v", e))
	}
	return int(n)
}
func dial(addr string, ch byte) socket {
	var data syscall.WSAData
	check(syscall.WSAStartup(0x202, &data))
	h, _, e := ws.NewProc("socket").Call(32, 1, 3)
	if h == ^uintptr(0) {
		syscall.WSACleanup()
		panic(e)
	}
	s := socket(h)
	ok := false
	defer func() {
		if !ok {
			s.close()
		}
	}()
	for _, o := range []int{0x1005, 0x1006} {
		check(syscall.SetsockoptInt(syscall.Handle(h), 0xffff, o, 12000))
	}
	var a [30]byte
	a[0] = 32
	for i, b := range address(addr) {
		a[7-i] = b
	}
	binary.LittleEndian.PutUint32(a[26:], uint32(ch))
	n, _, e := ws.NewProc("connect").Call(h, uintptr(unsafe.Pointer(&a)), 30)
	valid(n, e)
	ok = true
	return s
}
func (s socket) close() { syscall.Closesocket(syscall.Handle(s)); syscall.WSACleanup() }
func (s socket) io(name string, b []byte) (int, error) {
	n, _, e := ws.NewProc(name).Call(uintptr(s), uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)), 0)
	runtime.KeepAlive(b)
	return valid(n, e), nil
}
func (s socket) Read(b []byte) (int, error)  { return s.io("recv", b) }
func (s socket) Write(b []byte) (int, error) { return s.io("send", b) }
func (s socket) ready(ms int) bool {
	f := struct {
		Count uint32
		FD    uintptr
	}{1, uintptr(s)}
	t := [2]int32{int32(ms / 1000), int32(ms % 1000 * 1000)}
	n, _, e := ws.NewProc("select").Call(0, uintptr(unsafe.Pointer(&f)), 0, 0, uintptr(unsafe.Pointer(&t)))
	return valid(n, e) > 0
}
func browse(url string) {
	check(exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", url).Start())
}
