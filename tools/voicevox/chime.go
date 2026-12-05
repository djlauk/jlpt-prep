package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// noteFreq returns the frequency in Hz of a note name such as D5, B4, or
// C#5 (A4 = 440 Hz, equal temperament).
func noteFreq(name string) (float64, error) {
	s := strings.TrimSpace(name)
	semis := map[byte]int{'C': 0, 'D': 2, 'E': 4, 'F': 5, 'G': 7, 'A': 9, 'B': 11}
	if s == "" {
		return 0, fmt.Errorf("empty note")
	}
	semi, ok := semis[s[0]]
	if !ok {
		return 0, fmt.Errorf("note %q: want a letter C to B, e.g. D5", name)
	}
	s = s[1:]
	switch {
	case strings.HasPrefix(s, "#"):
		semi, s = semi+1, s[1:]
	case strings.HasPrefix(s, "b"):
		semi, s = semi-1, s[1:]
	}
	octave, err := strconv.Atoi(s)
	if err != nil || octave < 1 || octave > 8 {
		return 0, fmt.Errorf("note %q: want an octave 1 to 8, e.g. D5", name)
	}
	midi := 12*(octave+1) + semi
	return 440 * math.Pow(2, float64(midi-69)/12), nil
}

// Chime shape: each note is a soft bell tone; the next note starts before
// the previous one has faded.
const (
	chimeStep    = 0.45 // seconds between note starts
	chimeRing    = 1.2  // seconds each note sounds
	chimeDecay   = 0.35 // decay time constant in seconds
	chimeAttack  = 0.005
	chimeRelease = 0.05 // fade-out at the end of each note, avoids a click
	chimeLevel   = 0.25 // peak amplitude, relative to full scale
)

// chime renders notes as 16-bit samples (one channel) at rate.
func chime(freqs []float64, rate int) []int16 {
	if len(freqs) == 0 {
		return nil
	}
	total := int(float64(rate) * (chimeStep*float64(len(freqs)-1) + chimeRing))
	mix := make([]float64, total)
	for n, f := range freqs {
		start := int(float64(rate) * chimeStep * float64(n))
		for i := 0; start+i < total && i < int(float64(rate)*chimeRing); i++ {
			t := float64(i) / float64(rate)
			env := math.Exp(-t/chimeDecay) * math.Min(1, t/chimeAttack) * math.Min(1, (chimeRing-t)/chimeRelease)
			// Fundamental plus a quiet octave: a soft, bell-like tone.
			v := math.Sin(2*math.Pi*f*t) + 0.25*math.Sin(2*math.Pi*2*f*t)
			mix[start+i] += env * v / 1.25
		}
	}
	out := make([]int16, total)
	for i, v := range mix {
		v = math.Max(-1, math.Min(1, v*chimeLevel))
		out[i] = int16(v * math.MaxInt16)
	}
	return out
}
