package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tico/internal/dbus"
	"tico/internal/tifile"
)

func TestPrepare(t *testing.T) {
	for _, args := range [][]string{
		{"ls", "bad!"}, {"ls", ""}, {"ls", "a", "b"}, {"device", "extra"}, {"screenshot"}, {"screenshot", ""},
		{"key"}, {"key", "enter", "enter"}, {"key", "bogus"}, {"run"}, {"run", "a()"}, {"run", "a", "1)"},
		{"clock", "sync"}, {"clock", "--sync", "extra"}, {"verify", "--overwrite", "file"},
	} {
		if cmd, err := prepare(args, nil, io.Discard); err == nil || cmd != nil {
			t.Errorf("accepted %q", args)
		}
	}
	for _, args := range [][]string{{"ls"}, {"ls", "main"}, {"device"}, {"key", "ENTER"}, {"run", "hello", "-1", "2.5"}, {"clock"}, {"clock", "--sync"}} {
		if cmd, err := prepare(args, nil, io.Discard); err != nil || cmd == nil {
			t.Errorf("%q: %v", args, err)
		}
	}
}

func packet(cmd byte, data []byte) []byte {
	le := binary.LittleEndian
	b := le.AppendUint16([]byte{0x88, cmd}, uint16(len(data)))
	if len(data) > 0 {
		b = le.AppendUint16(append(b, data...), tifile.Checksum(data))
	}
	return b
}

func simulated(replies ...[]byte) *dbus.Link {
	return dbus.New(struct {
		io.Reader
		io.Writer
	}{bytes.NewReader(bytes.Join(replies, nil)), io.Discard})
}

func TestInspect(t *testing.T) {
	ack := packet(0x56, nil)
	h := packet(6, []byte{44, 0, 0, 22, 0x1a, 4, 'm', 'a', 'i', 'n', 3})
	d := make([]byte, 48)
	copy(d[4:], "main")
	d[12] = 0x1f
	copy(d[26:], "abc")
	copy(d[34:], []byte{0x12, 3, 128})
	directory := func() *dbus.Link { return simulated(ack, h, ack, packet(0x15, d), packet(0x92, nil)) }
	version := packet(0x15, []byte{3, 10, 1, 7, 0, 3, 9, 1, 0, 0, 0, 0, 0, 8})
	for _, tc := range []struct {
		args []string
		link *dbus.Link
		want string
	}{
		{[]string{"ls"}, directory(), "main"},
		{[]string{"ls", "main"}, directory(), "NAME TYPE BYTES ATTR abc BASIC 128 archived"},
		{[]string{"device"}, simulated(ack, ack, version), "Model: Voyage 200 OS: 3.10 Boot: 1.07 Hardware: 3 Battery: good Language ID: 9 (sub-language 1)"},
	} {
		var out bytes.Buffer
		cmd, err := prepare(tc.args, nil, &out)
		if err != nil {
			t.Fatal(err)
		}
		if err := cmd(tc.link); err != nil || strings.Join(strings.Fields(out.String()), " ") != tc.want {
			t.Errorf("%v: %q, %v", tc.args, out.String(), err)
		}
	}
}

func TestScreenshotFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "display.png")
	cmd, err := prepare([]string{"screenshot", path}, nil, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	link := func() *dbus.Link { return simulated(packet(0x56, nil), packet(0x15, make([]byte, 3840))) }
	if err := cmd(simulated()); err == nil {
		t.Fatal("accepted missing screen data")
	}
	if err := cmd(link()); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil || img.Bounds() != image.Rect(0, 0, 240, 128) {
		t.Fatalf("invalid PNG: %v", err)
	}
	if err := cmd(link()); !errors.Is(err, os.ErrExist) {
		t.Fatalf("existing file: %v", err)
	}
}
