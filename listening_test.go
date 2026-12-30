package main

import (
	"bytes"
	"testing"
)

func soundFrame() []byte {
	d := make([]byte, 159)
	copy(d[1:], []byte{1, 2, 3, 1, 0})
	copy(d[6:], "04.8804.883947")
	copy(d[39:], []byte{80, 110, 120, 120, 140, 150, 60, 120, 120, 120})
	copy(d[49:], bytes.Repeat([]byte{255}, 10))
	copy(d[126:], []byte{0, 0x52, 1, 1, 0, 1, 3})
	d[139] = 5
	return d
}
func TestListening(t *testing.T) {
	raw := soundFrame()
	s := parseState(raw)
	if s.Left != 2 || s.Right != 3 || s.Case != 5 || s.Charging != [2]bool{true, false} || s.HearID || s.Manual != 5 || s.Adaptive != 2 || s.ANC != "adaptive" || s.EQ != [8]int{-40, -10, 0, 0, 20, 30, -60, 0} {
		t.Fatal(s)
	}
	for _, mode := range []string{"1", "2", "3", "4", "5", "off", "transparency", "adaptive", "anc"} {
		b := noisePacket(raw, mode)
		if b[2] != 1 || !bytes.Equal(b[4:], raw[130:133]) || b[1]&15 != 2 {
			t.Fatal(mode, b)
		}
		if len(mode) == 1 {
			if b[0] != 0 || b[3] != 0 || b[1]>>4 != mode[0]-'0' {
				t.Fatal(mode, b)
			}
		} else if b[0] != map[string]byte{"off": 2, "transparency": 1, "adaptive": 0, "anc": 0}[mode] || b[3] != 1 {
			t.Fatal(mode, b)
		}
	}
	if !bytes.Equal(raw, soundFrame()) {
		t.Fatal("input modified")
	}
	rejects(t, func() { noisePacket(raw, "6") })
}
func TestEqualizer(t *testing.T) {
	d := soundFrame()
	d[106] = 6
	for i := 61; i < 106; i++ {
		d[i] = byte(i)
	}
	g := []int{60, 0, 0, 0, 0, 0, 0, -60}
	b := eqPacket(d, g)
	if len(b) != 93 || b[2] != 6 || !bytes.Equal(b[27:72], d[61:106]) || !bytes.Equal(b[72:82], []byte{128, 116, 121, 119, 121, 119, 124, 111, 120, 0}) || !bytes.Equal(b[14:24], d[49:59]) || b[91] != 0 {
		t.Fatal(b)
	}
	d[49] = 120
	b = eqPacket(d, g)
	if !bytes.Equal(b[4:14], b[14:24]) || !bytes.Equal(b[72:82], b[82:92]) {
		t.Fatal(b)
	}
	rejects(t, func() { eqPacket(d, g[:7]) })
	rejects(t, func() { eqPacket(d, []int{61, 0, 0, 0, 0, 0, 0, 0}) })
	d[60] = 1
	rejects(t, func() { eqPacket(d, g) })
	rejects(t, func() { setSound(new(fake), soundChange{Mode: "anc", Gains: g}) })
}
