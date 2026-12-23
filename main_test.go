package main

import (
	"bytes"
	"io"
	"testing"
	"testing/iotest"
)

func sample() []byte {
	b := make([]byte, 91)
	copy(b, "**V200**")
	b[8] = 1
	copy(b[10:], "main")
	b[58] = 1
	b[60] = 82
	copy(b[64:], "a")
	b[72] = 0x12
	b[76] = 91
	copy(b[80:], []byte{0xa5, 0x5a})
	copy(b[86:], []byte{0, 1, 0xdc, 0xdd, 0})
	return b
}

func TestParse(t *testing.T) {
	for _, i := range []int{0, 8, 58, 60, 64, 72, 73, 76, 80, 87, 88, 89} {
		b := sample()
		b[i] ^= 0xff
		if _, err := parse(b); err == nil {
			t.Errorf("accepted corruption at %d", i)
		}
	}
	b := sample()
	for i := range b {
		if _, err := parse(b[:i]); err == nil {
			t.Fatalf("accepted truncation at %d", i)
		}
	}
	b[73] = 3
	if p, err := parse(b); err != nil || p.typ != 0x27 {
		t.Fatal(p, err)
	}
}

type stream struct {
	io.Reader
	io.Writer
}

func TestSend(t *testing.T) {
	p, err := parse(sample())
	if err != nil {
		t.Fatal(err)
	}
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
		l := link{ReadWriter: stream{iotest.OneByteReader(bytes.NewReader(replies[:i])), &out}}
		err := l.probe()
		if err == nil {
			err = l.send(p)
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
	l := link{ReadWriter: stream{bytes.NewReader([]byte{0x88, 0x56, 0, 0, 0x88, 0x36, 3, 0, 0, 0, 3, 3, 0}), &out}}
	p, _ := parse(sample())
	if err := l.send(p); err == nil || out.Len() != 19 {
		t.Fatal("did not stop after rejected request", err, out.Bytes())
	}
}
func TestProbeErrors(t *testing.T) {
	for _, reply := range [][]byte{{0x88, 0x56, 0, 1}, {0x83, 0x56, 0, 0}, {0x88, 0x5a, 0, 0}} {
		l := link{ReadWriter: stream{bytes.NewReader(reply), io.Discard}}
		if l.probe() == nil {
			t.Errorf("accepted %x", reply)
		}
	}
}
