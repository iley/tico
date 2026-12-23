package dbus

import (
	"bytes"
	"errors"
	"image"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"tico/internal/tifile"
)

func screenReply(id byte, pixels []byte) []byte {
	reply := le.AppendUint16([]byte{id, ack, 0, 0, id, xdp}, uint16(len(pixels)))
	reply = append(reply, pixels...)
	return le.AppendUint16(reply, tifile.Checksum(pixels))
}

func TestScreenshot(t *testing.T) {
	pixels := make([]byte, 3840)
	pixels[0], pixels[1], pixels[30] = 0x81, 0x80, 0x40
	pixels[99*30+19], pixels[3839] = 1, 1
	for id, bounds := range map[byte]image.Rectangle{
		0x88: image.Rect(0, 0, 240, 128),
		0x98: image.Rect(0, 0, 160, 100),
	} {
		var out bytes.Buffer
		l := New(stream{iotest.OneByteReader(bytes.NewReader(screenReply(id, pixels))), &out})
		img, err := l.Screenshot()
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(out.Bytes(), []byte{8, 0x6d, 0, 0, 8, 0x56, 0, 0}) {
			t.Fatalf("unexpected screen request sequence % x", out.Bytes())
		}
		if img.Bounds() != bounds {
			t.Fatalf("got bounds %v, want %v", img.Bounds(), bounds)
		}
		for point, want := range map[image.Point]uint32{
			{0, 0}: 0, {1, 0}: 0xffff, {7, 0}: 0, {8, 0}: 0,
			{0, 1}: 0xffff, {1, 1}: 0, bounds.Max.Sub(image.Pt(1, 1)): 0,
		} {
			r, g, b, a := img.At(point.X, point.Y).RGBA()
			if r != want || g != want || b != want || a != 0xffff {
				t.Errorf("ID %02x at %v: got %v, want gray %d", id, point, img.At(point.X, point.Y), want)
			}
		}
	}
}

func TestVoyageScreenChecksum(t *testing.T) {
	reply := screenReply(0x88, make([]byte, 3840))
	reply[len(reply)-1] ^= 1
	var out, trace bytes.Buffer
	l := New(stream{bytes.NewReader(reply), &out})
	l.Trace = &trace
	if _, err := l.Screenshot(); err != nil || !bytes.HasSuffix(out.Bytes(), []byte{8, ack, 0, 0}) || !strings.Contains(trace.String(), "checksum mismatch") {
		t.Fatalf("capture: %v, sent % x, trace %s", err, out.Bytes(), trace.String())
	}
	// The same XDP bytes must fail when requested by CTS.
	out.Reset()
	l = New(stream{bytes.NewReader(reply), &out})
	if _, err := l.receiveData(cts); !errors.Is(err, errChecksum) || out.Len() != 4 {
		t.Fatalf("non-screen data: %v, sent % x", err, out.Bytes())
	}
}

func TestScreenshotErrors(t *testing.T) {
	bad := screenReply(0x98, make([]byte, 3840))
	short := screenReply(0x88, make([]byte, 3839))
	short[8] ^= 1
	bad[8] ^= 1
	for _, tc := range []struct {
		reply []byte
		want  string
	}{
		{[]byte{0x88, ack, 0, 1}, "unexpected status"},
		{bad, "checksum mismatch"},
		{short, "checksum mismatch"},
		{bad[:len(bad)-1], "unexpected EOF"},
		{screenReply(0x88, make([]byte, 3839)), "invalid screen size"},
		{screenReply(0x88, make([]byte, 3841)), "invalid screen size"},
	} {
		_, err := New(stream{bytes.NewReader(tc.reply), io.Discard}).Screenshot()
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("got %v, want %s", err, tc.want)
		}
	}
}
