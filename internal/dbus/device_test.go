package dbus

import (
	"bytes"
	"io"
	"strings"
	"testing"
	"testing/iotest"
	"time"
)

func TestDevice(t *testing.T) {
	reply := []byte{
		0x88, ack, 0, 0, 0x88, ack, 0, 0,
		0x88, xdp, 14, 0, 3, 10, 1, 7, 1, 3, 9, 1, 0, 0, 0, 0, 0, 8, 0x2b, 0,
	}
	want := DeviceInfo{Model: "Voyage 200", OSVersion: "3.10", BootVersion: "1.07", Battery: "low", HardwareVersion: 3, LanguageID: 9, SubLanguageID: 1}
	for i := 0; i <= len(reply); i++ {
		var out bytes.Buffer
		l := New(stream{iotest.OneByteReader(bytes.NewReader(reply[:i])), &out})
		got, err := l.Device()
		if i < len(reply) {
			if err == nil {
				t.Fatalf("read version after %d bytes", i)
			}
			continue
		}
		if err != nil || got != want || !bytes.Equal(out.Bytes(), []byte{8, 0x2d, 0, 0, 8, cts, 0, 0, 8, ack, 0, 0}) {
			t.Fatalf("device: %+v, %v, sent % x", got, err, out.Bytes())
		}
	}
	short := append(bytes.Clone(reply[:8]), 0x88, xdp, 1, 0, 3, 3, 0)
	if _, err := New(stream{bytes.NewReader(short), io.Discard}).Device(); err == nil {
		t.Fatal("accepted short version block")
	}
}

func TestClock(t *testing.T) {
	// Observed on a Voyage 200 running AMS 3.10, including the read
	// that precedes a clock sync.
	h := []byte{12, 0, 0, 0, 0x18, 0}
	// repliesFor supplies the first four padding bytes.
	data := []byte{0, 0, 7, 232, 2, 29, 13, 14, 15, 3, 24, 0xff}
	reply := repliesFor(h, data)
	want := []byte{
		8, req, 12, 0, 0, 0, 0, 0, 0x18, 5, 'C', 'l', 'o', 'c', 'k', 0, 9, 2,
		8, ack, 0, 0, 8, cts, 0, 0, 8, ack, 0, 0, 8, ack, 0, 0,
	}
	var out bytes.Buffer
	got, err := New(stream{bytes.NewReader(reply), &out}).Clock()
	if err != nil || got.Format(time.DateTime) != "2024-02-29 13:14:15" || !bytes.Equal(out.Bytes(), want) {
		t.Fatalf("clock: %v, %v, sent % x", got, err, out.Bytes())
	}
	named := []byte{16, 0, 0, 0, 0x18, 5, 'C', 'l', 'o', 'c', 'k', 0}
	if t2, err := New(stream{bytes.NewReader(repliesFor(named, data)), io.Discard}).Clock(); err != nil || t2 != got {
		t.Fatalf("named clock: %v, %v", t2, err)
	}
	named[6] = 'B'
	wrongType := bytes.Clone(h)
	wrongType[4] = 0x12
	badDate := bytes.Clone(data)
	badDate[5] = 30
	for _, bad := range [][]byte{repliesFor(h, badDate), repliesFor(h, data[:11]), repliesFor(h[:5], data), repliesFor(named, data), repliesFor(wrongType, data)} {
		if _, err := New(stream{bytes.NewReader(bad), io.Discard}).Clock(); err == nil {
			t.Fatalf("accepted invalid clock reply % x", bad)
		}
	}

	now := time.Date(2026, 12, 23, 22, 10, 9, 0, time.FixedZone("local", 3600))
	replies := append(reply, 0x88, ack, 0, 0, 0x88, cts, 0, 0, 0x88, ack, 0, 0, 0x88, ack, 12, 16)
	want = append(want,
		8, rts, 12, 0, 16, 0, 0, 0, 0x18, 5, 'C', 'l', 'o', 'c', 'k', 0, 0x19, 2,
		8, ack, 0, 0,
		8, xdp, 16, 0, 0, 0, 0, 0, 0, 0, 7, 234, 12, 23, 22, 10, 9, 3, 24, 0xff, 0x57, 2,
		8, eot, 0, 0)
	badAck := bytes.Clone(replies)
	badAck[len(badAck)-6] = 1
	out.Reset()
	err = New(stream{bytes.NewReader(badAck), &out}).SetClock(now)
	if err == nil || !bytes.Equal(out.Bytes(), want[:len(want)-4]) {
		t.Fatal("sent EOT after nonzero clock data status")
	}

	for _, missingACK := range []bool{false, true} {
		out.Reset()
		if missingACK {
			replies = replies[:len(replies)-4]
		}
		err := New(stream{bytes.NewReader(replies), &out}).SetClock(now)
		if (err != nil) != missingACK || missingACK && !strings.Contains(err.Error(), "tico clock") || !bytes.Equal(out.Bytes(), want) {
			t.Fatalf("sync: %v, sent % x", err, out.Bytes())
		}
	}
	out.Reset()
	err = New(stream{bytes.NewReader(repliesFor(h, data[:11])), &out}).SetClock(now)
	if err == nil || bytes.Contains(out.Bytes(), []byte{8, rts}) {
		t.Fatal("attempted clock sync without display formats")
	}
}
