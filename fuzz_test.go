package main

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func FuzzParseESLCerts(f *testing.F) {
	// Empty database with 4-byte UEFI variable attribute prefix.
	f.Add([]byte{0x27, 0x00, 0x00, 0x00})
	// Short/truncated inputs.
	f.Add([]byte{})
	f.Add([]byte{0x01, 0x02})
	f.Add(make([]byte, 32))

	// Valid single X.509 ESL entry.
	var buf bytes.Buffer
	_ = binary.Write(&buf, binary.LittleEndian, uint32(0x27))
	cert := []byte{0x30, 0x82, 0x01, 0x00, 0xaa, 0xbb}
	sigSize := uint32(16 + len(cert))
	listSize := uint32(28) + sigSize
	buf.Write(efiCertX509GUID[:])
	_ = binary.Write(&buf, binary.LittleEndian, listSize)
	_ = binary.Write(&buf, binary.LittleEndian, uint32(0))
	_ = binary.Write(&buf, binary.LittleEndian, sigSize)
	buf.Write(make([]byte, 16))
	buf.Write(cert)
	f.Add(buf.Bytes())

	f.Fuzz(func(t *testing.T, data []byte) {
		certs, err := parseESLCerts(data)
		if err != nil {
			return
		}
		for _, c := range certs {
			if len(c) == 0 {
				t.Fatalf("parseESLCerts returned empty certificate")
			}
		}
	})
}
