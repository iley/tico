package dbus

import (
	"bytes"
	"io"
	"testing"
	"testing/iotest"

	"tico/internal/tifile"
)

type stream struct {
	io.Reader
	io.Writer
}

func TestSend(t *testing.T) {
	p := tifile.Program{Name: `main\a`, Type: 0x12, Data: []byte{0, 1, 0xdc}}
	// Fragment every response, including the observed SilverLink readiness ACK.
	replies := []byte{0x88, 0x56, 12, 16, 0x88, 0x56, 0, 0, 0x88, 9, 0, 0, 0x88, 0x56, 0, 0, 0x88, 0x56, 0, 0}
	want := []byte{
		8, 0x68, 0, 0,
		8, 0xc9, 13, 0, 3, 0, 0, 0, 0x12, 6, 'm', 'a', 'i', 'n', 92, 'a', 0, 0x7d, 2,
		8, 0x56, 0, 0,
		8, 0x15, 7, 0, 0, 0, 0, 0, 0, 1, 0xdc, 0xdd, 0,
		8, 0x92, 0, 0,
	}
	for i := 0; i <= len(replies); i++ {
		var out bytes.Buffer
		l := New(stream{iotest.OneByteReader(bytes.NewReader(replies[:i])), &out})
		err := l.Probe()
		if err == nil {
			err = l.Send(p)
		}
		if i < len(replies) {
			if err == nil {
				t.Fatalf("reported success after %d bytes", i)
			}
		} else if err != nil || !bytes.Equal(out.Bytes(), want) {
			t.Fatalf("%v: got % x, want % x", err, out.Bytes(), want)
		}
	}
}

func TestRefusal(t *testing.T) {
	var out bytes.Buffer
	l := New(stream{bytes.NewReader([]byte{0x88, 0x56, 0, 0, 0x88, 0x36, 3, 0, 0, 0, 3, 3, 0}), &out})
	p := tifile.Program{Name: `main\a`, Type: 0x12, Data: []byte{0, 1, 0xdc}}
	if err := l.Send(p); err == nil || out.Len() != 19 {
		t.Fatal("did not stop after rejected request", err, out.Bytes())
	}
}

func TestProbeErrors(t *testing.T) {
	for _, reply := range [][]byte{{0x88, 0x56, 0, 1}, {0x83, 0x56, 0, 0}, {0x88, 0x5a, 0, 0}} {
		l := New(stream{bytes.NewReader(reply), io.Discard})
		if l.Probe() == nil {
			t.Errorf("accepted %x", reply)
		}
	}
}
