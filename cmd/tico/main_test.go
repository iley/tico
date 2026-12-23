package main

import (
	"bytes"
	"encoding/binary"
	"io"
	"strings"
	"testing"

	"tico/internal/dbus"
	"tico/internal/tifile"
)

func TestSendStopsBeforeWrite(t *testing.T) {
	// Existing destination with a different case and type.
	var replies bytes.Buffer
	packet := func(cmd byte, b []byte) {
		replies.Write(binary.LittleEndian.AppendUint16([]byte{0x88, cmd}, uint16(len(b))))
		if len(b) > 0 {
			replies.Write(b)
			replies.Write(binary.LittleEndian.AppendUint16(nil, tifile.Checksum(b)))
		}
	}
	packet(0x56, nil)
	packet(6, []byte{44, 0, 0, 22, 0x1a, 4, 'm', 'a', 'i', 'n', 3})
	packet(0x56, nil)
	d := make([]byte, 48)
	copy(d[4:], "main")
	d[12] = 0x1f
	copy(d[26:], "ABC")
	d[34] = 0x13
	packet(0x15, d)
	packet(0x92, nil)
	p := tifile.Program{Name: `main\abc`, Type: 0x12, BaseType: 0x12}
	for _, tc := range []struct {
		overwrite, broken bool
		want              string
	}{
		{false, false, "already exists"},
		{true, true, "checking destination"},
		{false, true, "checking destination"},
	} {
		b := replies.Bytes()
		if tc.broken {
			b = b[:2]
		}
		var out bytes.Buffer
		l := dbus.New(struct {
			io.Reader
			io.Writer
		}{bytes.NewReader(b), &out})
		err := send(l, p, tc.overwrite)
		if err == nil || !strings.Contains(err.Error(), tc.want) || bytes.Contains(out.Bytes(), []byte{8, 0xc9}) {
			t.Errorf("%v: %v, sent % x", tc, err, out.Bytes())
		}
	}
}
