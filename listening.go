package main

import (
	"bytes"
	"math"
	"slices"
	"time"
)

// Wire format reference: OpenSCQ30 v2.13.0, Soundcore A3947.
// Never expose the serial number or hearing calibration to the web view.
type Listening struct {
	Mode             string
	ANC              string
	Manual, Adaptive int
	Charging         [2]bool
	EQ               [8]int // signed tenths of a decibel
	HearID           bool
}
type soundChange struct {
	Mode  string
	Gains []int
}

func listening(d []byte) Listening {
	x := Listening{Charging: [2]bool{d[4] == 1, d[5] == 1}, Manual: int(d[127] >> 4), Adaptive: int(d[127] & 15), HearID: d[60] != 0}
	if d[126] <= 2 {
		x.Mode = []string{"anc", "transparency", "off"}[d[126]]
	}
	if d[129] <= 2 {
		x.ANC = []string{"manual", "adaptive", "transport"}[d[129]]
	}
	for i := range x.EQ {
		x.EQ[i] = int(d[39+i]) - 120
	}
	return x
}

// Preserve wind suppression, environment detection and transport settings.
func noisePacket(d []byte, mode string) []byte {
	b := bytes.Clone(d[126:133])
	require(b[0] <= 2 && b[3] <= 2, "Unsupported sound mode")
	switch mode {
	case "off":
		b[0] = 2
	case "transparency":
		b[0] = 1
	case "anc":
		b[0] = 0
	case "adaptive":
		b[0], b[3] = 0, 1
	default:
		require(len(mode) == 1 && mode[0] >= '1' && mode[0] <= '5', "Choose ANC level 1–5")
		b[0], b[3] = 0, 0
		b[1] = (mode[0]-'0')<<4 | (b[1] & 15)
	}
	return b
}

// A3947 compensation filter. Upper diagonals in units of 1/100000.
// Each weighted band pair contributes to both endpoints.
func compensation(g []int) [10]byte {
	weights := [][]int{
		{126000, 164350, 164350, 164350, 164350, 164350, 173850, 150000},
		{-60350, -68850, -68850, -69700, -68850, -68850, -60350},
		{17700, 20400, 20800, 20800, 20400, 17700},
		{-4940, -6800, -7000, -6800, -4940},
		{3450, 4500, 4500, 3450}, {-1970, -2350, -1970}, {750, 750}, {-217},
	}
	var sums [8]int
	for gap, diag := range weights {
		for i, w := range diag {
			j := i + gap
			sums[i] += g[j] * w
			if i != j {
				sums[j] += g[i] * w
			}
		}
	}
	var result [10]byte
	for i, v := range sums {
		result[i] = byte(120 + int(math.Round(float64(v)/1e6)))
	}
	result[8] = 120
	return result
}

func eqPacket(d []byte, g []int) []byte {
	require(len(g) == 8, "Expected eight EQ bands")
	require(d[60] == 0, "Disable HearID in the Soundcore app before applying EQ.")
	for _, v := range g {
		require(v >= -60 && v <= 60, "EQ range is −6 to +6 dB")
	}
	out := make([]byte, 93)
	out[0], out[1], out[2] = 254, 254, d[106]
	copy(out[27:72], d[61:106]) // preserve inactive calibration
	drc := compensation(g)
	for ch := 0; ch < 2; ch++ {
		start := ch * 10
		curve := out[4+start : 14+start]
		corr := out[72+start : 82+start]
		if ch == 1 && bytes.Equal(d[49:59], bytes.Repeat([]byte{255}, 10)) {
			for i := range curve {
				curve[i] = 255
				corr[i] = 255
			}
			corr[9] = 0
			continue
		}
		for i, v := range g {
			curve[i] = byte(120 + v)
		}
		curve[8], curve[9] = 120, 120
		copy(corr, drc[:])
	}
	return out
}

func setSound(s link, c soundChange) State {
	require((c.Mode != "") != (c.Gains != nil), "Choose one sound setting")
	before := snapshot(s)
	var want []byte
	if c.Mode != "" {
		want = noisePacket(before, c.Mode)
		ask(s, 6, 129, want)
	} else {
		ask(s, 3, 135, eqPacket(before, c.Gains))
	}
	time.Sleep(300 * time.Millisecond)
	after := snapshot(s)
	result := parseState(after)
	if c.Mode != "" {
		require(after[126] == want[0] && (want[0] != 0 || (after[129] == want[3] && (want[3] != 0 || after[127]>>4 == want[1]>>4))), "Noise mode not verified. Read earbuds again.")
	} else {
		require(!result.HearID && slices.Equal(result.EQ[:], c.Gains), "EQ not verified. Read earbuds again.")
	}
	return result
}
