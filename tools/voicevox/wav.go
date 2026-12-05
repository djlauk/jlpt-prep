package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
)

// wavJoiner concatenates PCM WAV files of the same format and inserts
// silence between them.
type wavJoiner struct {
	fmtChunk   []byte // body of the "fmt " chunk of the first file
	sampleRate int
	blockAlign int
	data       bytes.Buffer
}

// add appends the samples of one WAV file.
func (j *wavJoiner) add(wav []byte) error {
	fmtChunk, data, err := parseWAV(wav)
	if err != nil {
		return err
	}
	if j.fmtChunk == nil {
		j.fmtChunk = fmtChunk
		j.sampleRate = int(binary.LittleEndian.Uint32(fmtChunk[4:8]))
		j.blockAlign = int(binary.LittleEndian.Uint16(fmtChunk[12:14]))
	} else if !bytes.Equal(j.fmtChunk, fmtChunk) {
		return errors.New("wav: files have different formats")
	}
	j.data.Write(data)
	return nil
}

// samples appends mono 16-bit samples, copied to every channel. Needs the
// format, so call it after the first add or after useFormatOf.
func (j *wavJoiner) samples(s []int16) {
	if j.fmtChunk == nil {
		return
	}
	channels := int(binary.LittleEndian.Uint16(j.fmtChunk[2:4]))
	frame := make([]byte, 2*channels)
	for _, v := range s {
		for c := range channels {
			binary.LittleEndian.PutUint16(frame[2*c:], uint16(v))
		}
		j.data.Write(frame)
	}
}

// useFormatOf takes the format of wav without adding its samples.
func (j *wavJoiner) useFormatOf(wav []byte) error {
	data := j.data.Len()
	if err := j.add(wav); err != nil {
		return err
	}
	j.data.Truncate(data)
	return nil
}

// silence appends seconds of silence (zero samples, 16-bit PCM).
func (j *wavJoiner) silence(seconds float64) {
	if j.fmtChunk == nil || seconds <= 0 {
		return
	}
	frames := int(math.Round(seconds * float64(j.sampleRate)))
	j.data.Write(make([]byte, frames*j.blockAlign))
}

// bytes returns the joined file.
func (j *wavJoiner) bytes() []byte {
	var b bytes.Buffer
	le := binary.LittleEndian
	b.WriteString("RIFF")
	_ = binary.Write(&b, le, uint32(4+8+len(j.fmtChunk)+8+j.data.Len()))
	b.WriteString("WAVEfmt ")
	_ = binary.Write(&b, le, uint32(len(j.fmtChunk)))
	b.Write(j.fmtChunk)
	b.WriteString("data")
	_ = binary.Write(&b, le, uint32(j.data.Len()))
	b.Write(j.data.Bytes())
	return b.Bytes()
}

// parseWAV returns the "fmt " chunk body and the sample data of a 16-bit PCM
// WAV file, as the VOICEVOX engine writes it.
func parseWAV(b []byte) (fmtChunk, data []byte, err error) {
	if len(b) < 12 || string(b[0:4]) != "RIFF" || string(b[8:12]) != "WAVE" {
		return nil, nil, errors.New("wav: not a RIFF/WAVE file")
	}
	for p := 12; p+8 <= len(b); {
		id := string(b[p : p+4])
		size := int(binary.LittleEndian.Uint32(b[p+4 : p+8]))
		body := p + 8
		if size < 0 || body+size > len(b) {
			return nil, nil, fmt.Errorf("wav: chunk %q is truncated", id)
		}
		switch id {
		case "fmt ":
			fmtChunk = b[body : body+size]
		case "data":
			data = b[body : body+size]
		}
		p = body + size + size%2 // chunks are padded to even length
	}
	if len(fmtChunk) < 16 || data == nil {
		return nil, nil, errors.New("wav: missing fmt or data chunk")
	}
	if tag := binary.LittleEndian.Uint16(fmtChunk[0:2]); tag != 1 {
		return nil, nil, fmt.Errorf("wav: format %d is not PCM", tag)
	}
	if bits := binary.LittleEndian.Uint16(fmtChunk[14:16]); bits != 16 {
		return nil, nil, fmt.Errorf("wav: %d bits per sample, want 16", bits)
	}
	return fmtChunk, data, nil
}
