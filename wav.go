package gofxr

import (
	"encoding/binary"
	"io"
)

// WAV encodes the sound as a mono RIFF WAVE file (PCM, 8 or 16-bit).
func (s *Sound) WAV() []byte {
	dataLen := len(s.PCM)
	bytesPerSample := s.BitDepth / 8
	buf := make([]byte, 0, 44+dataLen)

	u32 := func(v uint32) []byte { return binary.LittleEndian.AppendUint32(nil, v) }
	u16 := func(v uint16) []byte { return binary.LittleEndian.AppendUint16(nil, v) }

	buf = append(buf, "RIFF"...)
	buf = append(buf, u32(uint32(36+dataLen))...)
	buf = append(buf, "WAVE"...)
	buf = append(buf, "fmt "...)
	buf = append(buf, u32(16)...)                                  // PCM chunk size
	buf = append(buf, u16(1)...)                                   // PCM format
	buf = append(buf, u16(1)...)                                   // mono
	buf = append(buf, u32(uint32(s.SampleRate))...)                // sample rate
	buf = append(buf, u32(uint32(s.SampleRate*bytesPerSample))...) // byte rate
	buf = append(buf, u16(uint16(bytesPerSample))...)              // block align
	buf = append(buf, u16(uint16(s.BitDepth))...)                  // bits per sample
	buf = append(buf, "data"...)
	buf = append(buf, u32(uint32(dataLen))...)
	buf = append(buf, s.PCM...)
	return buf
}

// WriteWAV writes the sound to w as a mono RIFF WAVE file.
func (s *Sound) WriteWAV(w io.Writer) error {
	_, err := w.Write(s.WAV())
	return err
}
