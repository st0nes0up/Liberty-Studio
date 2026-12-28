package main

import (
	"bytes"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

type fake struct {
	rx, tx bytes.Buffer
}

func (f *fake) Read(p []byte) (int, error)  { return f.rx.Read(p[:min(3, len(p))]) }
func (f *fake) Write(p []byte) (int, error) { return f.tx.Write(p) }
func (f *fake) ready(ms int) bool           { return ms > 0 }
func (f *fake) reply(k byte, d []byte)      { f.rx.Write(frame(k, d)) }
func rejects(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatal("Expected rejection")
		}
	}()
	fn()
}
func fixture(tag string) *fake {
	f := new(fake)
	f.reply(154, []byte{0, 0, 0, 1})
	f.reply(152, []byte{1})
	f.reply(143, []byte(tag))
	return f
}
func TestGuards(t *testing.T) {
	validate(decode(defaults))
	rejects(t, func() { image([]byte("other firmware")) })
	rejects(t, func() { identify(fixture(build + "other")) })
	rejects(t, func() { p := decode(defaults); p[7] = 0x46; validate(p) })
	a := server{host: "127.0.0.1:7777", token: "local"}
	r := httptest.NewRequest("POST", "http://"+a.host+"/flash", nil)
	for _, origin := range []string{"", "https://example.org"} {
		if origin != "" {
			r.Header.Set("X-Session", a.token)
			r.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		a.serve(w, r)
		if w.Code != 403 {
			t.Fatal(w.Code)
		}
	}
}
func TestTransfer(t *testing.T) {
	raw := make([]byte, 1314353)
	for i := range raw {
		raw[i] = byte(i)
	}
	data := append(bytes.Clone(raw), make([]byte, 207)...)
	if path := os.Getenv("TEST_OTA"); path != "" {
		var e error
		raw, e = os.ReadFile(path)
		check(e)
		data = image(raw)
	}
	if len(data) != 1314560 {
		t.Fatal(len(data))
	}
	for _, accept := range []byte{0, 1} {
		f := fixture(build)
		yes := []byte{1}
		f.reply(158, yes)
		f.reply(156, nil)
		f.reply(145, yes)
		f.reply(141, make([]byte, 36))
		f.reply(129, []byte("BEST\x00\x00\x00\x00\x9d\x02"))
		f.reply(135, yes)
		for range 41 {
			f.reply(139, nil)
			f.reply(131, yes)
		}
		f.reply(132, []byte{accept})
		f.reply(147, yes)
		power := false
		last := 0
		goTransfer := func() {
			transfer(f, raw, data, func(time.Duration) {}, func() { power = true }, func(n int, _ string) { last = n })
		}
		if accept == 0 {
			rejects(t, goTransfer)
		} else {
			goTransfer()
		}
		if !power || (last == 100) != (accept == 1) {
			t.Fatal("Wrong final state")
		}
		f.tx.Next(5)
		var full, block bytes.Buffer
		applied := false
		for f.tx.Len() > 0 {
			h := f.tx.Next(5)
			p := f.tx.Next(int(le.Uint32(h[1:])))
			switch h[0] {
			case 0x85:
				if len(p) > 656 {
					t.Fatal("Frame too large")
				}
				block.Write(p)
			case 0x82:
				if !bytes.Equal(p, append([]byte("BEST"), crc(block.Bytes())...)) {
					t.Fatal("Bad CRC")
				}
				full.Write(block.Bytes())
				block.Reset()
			case 0x92:
				applied = true
			}
		}
		if !bytes.Equal(full.Bytes(), data) || applied != (accept == 1) {
			t.Fatal("Transfer mismatch")
		}
	}
}
