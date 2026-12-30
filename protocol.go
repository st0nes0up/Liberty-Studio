package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"hash/crc32"
	"io"
	"slices"
	"strings"
	"time"
)

const model = "soundcore Liberty 4 NC"
const digest = "6ff4ce556f55c3b4e740e3684fd06316ef35a822b700648fc171d2f8245da942"
const defaults = "11661166113211331144114401f201f32d"
const build = "BEST\x00\x00\x04\x08\x08\x00\x00\x00\x0055f8fd0c-best2500p_ibrt\x00"

func check(e error) {
	if e != nil {
		panic(e)
	}
}
func require(ok bool, msg string) {
	if !ok {
		panic(msg)
	}
}
func decode(s string) []byte { b, e := hex.DecodeString(s); check(e); return b }
func address(s string) []byte {
	b := decode(strings.ReplaceAll(s, ":", ""))
	require(len(b) == 6, "Invalid address")
	return b
}

var le = binary.LittleEndian

type link interface {
	io.ReadWriter
	ready(int) bool
}

func read(s link, n int) []byte {
	b := make([]byte, n)
	for i := 0; i < n; {
		k, e := s.Read(b[i:])
		check(e)
		require(k > 0, "Bluetooth disconnected")
		i += k
	}
	return b
}
func send(s link, b []byte) {
	for len(b) > 0 {
		n, e := s.Write(b)
		check(e)
		require(n > 0, "Bluetooth write stopped")
		b = b[n:]
	}
}
func sum(b []byte) (t byte) {
	for _, x := range b {
		t += x
	}
	return
}
func ask(s link, g, c byte, p []byte) []byte {
	m := append([]byte{8, 238, 0, 0, 0, g, c, byte(10 + len(p)), 0}, p...)
	send(s, append(m, sum(m)))
	for range 16 {
		h := read(s, 9)
		n := int(le.Uint16(h[7:]))
		require(h[0] == 9 && h[1] == 255 && n >= 10 && n <= 1024, "Unexpected status header")
		b := read(s, n-9)
		d := b[:len(b)-1]
		require(sum(h)+sum(d) == b[len(d)], "Status checksum failed")
		if h[5] == g && h[6] == c {
			return d
		}
	}
	panic("No matching status")
}

type State struct {
	Left, Right, Case int
	Profile           string
	Listening
}

func status(s link) State { return parseState(snapshot(s)) }
func snapshot(s link) []byte {
	d := ask(s, 1, 1, nil)
	require(len(d) == 159 && d[1] == 1 && string(d[6:20]) == "04.8804.883947", "Connect both Liberty 4 NC A3947 earbuds running 04.88")
	return d
}
func parseState(d []byte) State {
	return State{int(d[2]), int(d[3]), int(d[139]), hex.EncodeToString(d[109:126]), listening(d)}
}
func power(addr string, minLevel int) {
	s := dial(addr, 15)
	defer s.close()
	d := status(s)
	require(min(d.Left, d.Right) >= minLevel && max(d.Left, d.Right) <= 5, "Charge both earbuds first")
	require(string(ask(s, 7, 2, nil)) == "\x01\x01", "Keep both buds seated in the open case")
}
func validate(p []byte) {
	require(len(p) == 17 && slices.Contains([]byte{45, 27, 54, 63}, p[16]), "Invalid mode cycle")
	base := decode(defaults)
	for i := 1; i < 16; i += 2 {
		require(p[i-1] == base[i-1] && p[i]&15 <= 6 && (i == 5 || i == 7 || p[i]>>4 == base[i]>>4), "Invalid mapping")
	}
	require(p[5]>>4 >= 3 && p[5]>>4 <= 6 && (p[7]>>4 == 3 || (p[7]>>4 == 4 && p[5]&15 == 2 && p[7]&15 == 3)), "Split mode needs both microphone gestures")
}
func apply(s link, before, next string) State {
	p := decode(next)
	validate(p)
	require(status(s).Profile == before, "Settings changed. Read the pair again.")
	old := decode(before)
	if !bytes.Equal(old[:16], p[:16]) {
		ask(s, 4, 132, p[:16])
		time.Sleep(300 * time.Millisecond)
	}
	if old[16] != p[16] {
		ask(s, 6, 130, p[16:])
		time.Sleep(300 * time.Millisecond)
	}
	d := status(s)
	require(d.Profile == next, "Settings did not match. Read again before retrying.")
	return d
}
func crc(b []byte) []byte { return le.AppendUint32(nil, crc32.ChecksumIEEE(b)) }
func image(raw []byte) []byte {
	require(fmt.Sprintf("%x", sha256.Sum256(raw)) == digest, "Wrong or damaged file. Use Liberty-Studio-1.0.0.ota from v1.0.0.")
	return append(bytes.Clone(raw), make([]byte, ((len(raw)-4+255)&^255)-len(raw))...)
}
func frame(op byte, p []byte) []byte {
	return append(le.AppendUint32([]byte{op}, uint32(len(p))), p...)
}
func receive(s link) (byte, []byte) {
	h := read(s, 5)
	n := le.Uint32(h[1:])
	require(n <= 512, "Invalid reply length")
	return h[0], read(s, int(n))
}
func exchange(s link, op byte, p []byte) []byte {
	send(s, frame(op, p))
	for range 160 {
		if (op == 0x9d || op == 0x9b) && !s.ready(2000) {
			return nil
		}
		k, d := receive(s)
		if k == 0x8b {
			continue
		}
		require(k == op+1 || (op == 0x88 && k == 0x84), fmt.Sprintf("Unexpected reply %02x to %02x", k, op))
		return d
	}
	panic("No acknowledgement")
}
func ack(b []byte) { require(len(b) > 0 && b[0] == 1, fmt.Sprintf("Update declined (%x)", b)) }
func identify(s link) {
	send(s, []byte{153, 0, 0, 0, 1})
	k, b := receive(s)
	require(k == 154 && string(b) == "\x00\x00\x00\x01", "Incompatible OTA protocol")
	require(string(exchange(s, 0x97, []byte{1})) == "\x01", "OTA unavailable")
	require(string(exchange(s, 0x8e, []byte("BEST"))) == build, "Different internal build. Installation blocked.")
}
func transfer(s link, raw, data []byte, pause func(time.Duration), powerCheck func(), report func(int, string)) {
	identify(s)
	b := exchange(s, 0x9d, []byte{2})
	require(b == nil || len(b) > 0 && (b[0] == 1 || b[0] == 2), "Upgrade mode rejected")
	exchange(s, 0x9b, nil)
	ack(exchange(s, 0x90, []byte{0}))
	cp := append(make([]byte, 32), 1, 2, 3, 4)
	r := exchange(s, 0x8c, append([]byte("BEST"), append(cp, crc(cp)...)...))
	require((len(r) == 36 || len(r) == 40) && le.Uint32(r) == 0 && (len(r) == 36 || bytes.Equal(crc(r[:36]), r[36:])), "Invalid or unfinished transfer checkpoint")
	start := exchange(s, 0x80, append(le.AppendUint32([]byte("BEST"), uint32(len(data))), crc(data)...))
	require(len(start) >= 10 && string(start[:4]) == "BEST", "Start refused")
	mtu := int(le.Uint16(start[8:]))
	require(mtu >= 64 && mtu <= 4096, "Unsupported packet size")
	cfg := make([]byte, 88)
	cfg[0] = 88
	copy(cfg[4:], raw[len(raw)-4:len(raw)-1])
	ack(exchange(s, 0x86, append(cfg, crc(cfg)...)))
	pause(time.Second)
	count := 0
	for i := 0; i < len(data); i += 32768 {
		block := data[i:min(i+32768, len(data))]
		for retry := 0; ; retry++ {
			for part := range slices.Chunk(block, min(656, mtu-5)) {
				delay := 50
				if count < 30 {
					delay = 65
				}
				pause(time.Duration(delay) * time.Millisecond)
				for j := 0; s.ready(0); j++ {
					k, _ := receive(s)
					require(k == 0x8b && j < 160, "Transfer interrupted. Check case contact and charge.")
				}
				send(s, frame(0x85, part))
				count++
			}
			ok := exchange(s, 0x82, append([]byte("BEST"), crc(block)...))
			if len(ok) > 0 && ok[0] == 1 {
				break
			}
			require(string(ok) == "\x00" && retry < 3, "Segment verification failed")
		}
		report(98*(i+len(block))/len(data), fmt.Sprintf("Verified segment %d of %d", 1+i/32768, (len(data)+32767)/32768))
	}
	powerCheck()
	ack(exchange(s, 0x88, nil))
	report(99, "Requesting installation. Wait for reboot before retrying.")
	ack(exchange(s, 0x92, []byte("BEST")))
	report(100, "Install acknowledged. Wait for reboot, reconnect and test the controls. 1.0.0 cannot be confirmed from the version number.")
}
