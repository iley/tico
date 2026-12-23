package dbus

import (
	"bytes"
	"errors"
	"io"
	"strings"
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
			// After the request ACK and clearance, data has been written.
			if strings.Contains(err.Error(), "check "+p.Name) != (i >= 12) {
				t.Fatalf("unexpected retry guidance after %d bytes: %v", i, err)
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
	if err := l.Send(p); err == nil || !strings.Contains(err.Error(), "calculator rejected transfer") || out.Len() != 19 {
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

func TestInvalidReplies(t *testing.T) {
	requestACK := []byte{0x88, ack, 0, 0}
	for _, tc := range []struct {
		name  string
		reply []byte
		want  string
	}{
		{"changed calculator", []byte{0x98, cts, 0, 0}, "unexpected calculator ID"},
		{"invalid clearance", []byte{0x88, cts, 1, 0}, "unexpected status"},
		{"empty rejection", []byte{0x88, 0x36, 0, 0}, "invalid rejection"},
		{"oversized rejection", []byte{0x88, 0x36, 17, 0}, "invalid rejection"},
		{"corrupt rejection", []byte{0x88, 0x36, 3, 0, 0, 0, 3, 4, 0}, "checksum mismatch"},
		{"partial rejection", []byte{0x88, 0x36, 3, 0, 0, 0, 3, 3}, "unexpected EOF"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			l := New(stream{bytes.NewReader(append(requestACK, tc.reply...)), &out})
			err := l.Send(tifile.Program{Name: `main\a`, Type: 0x12, Data: []byte{0, 1, 0xdc}})
			if err == nil || !strings.Contains(err.Error(), tc.want) || out.Len() != 19 {
				t.Fatalf("got %v, wrote % x", err, out.Bytes())
			}
		})
	}
}

type shortWriter struct {
	failAt   byte
	commands []byte
}

func (w *shortWriter) Write(b []byte) (int, error) {
	w.commands = append(w.commands, b[1])
	if b[1] == w.failAt {
		return len(b) - 1, nil
	}
	return len(b), nil
}

func TestSendShortWrite(t *testing.T) {
	replies := []byte{0x88, ack, 0, 0, 0x88, cts, 0, 0, 0x88, ack, 0, 0, 0x88, ack, 0, 0}
	commands := []byte{rts, ack, xdp, eot}
	for i, cmd := range commands {
		w := &shortWriter{failAt: cmd}
		l := New(stream{bytes.NewReader(replies), w})
		err := l.Send(tifile.Program{Name: `main\a`, Type: 0x12, Data: []byte{0, 1, 0xdc}})
		if !errors.Is(err, io.ErrShortWrite) || !bytes.Equal(w.commands, commands[:i+1]) {
			t.Errorf("short write at %02x: %v, commands % x", cmd, err, w.commands)
		}
	}
}
