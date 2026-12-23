package dbus

import (
	"bytes"
	"fmt"
	"io"
	"testing"
	"testing/iotest"

	"tico/internal/tifile"
)

// Simulate the calculator's response to a single REQ.
func repliesFor(h, data []byte) []byte {
	var b bytes.Buffer
	packet := func(cmd byte, payload []byte) {
		b.Write(le.AppendUint16([]byte{0x88, cmd}, uint16(len(payload))))
		if len(payload) > 0 {
			b.Write(payload)
			b.Write(le.AppendUint16(nil, tifile.Checksum(payload)))
		}
	}
	packet(ack, nil)
	packet(variable, h)
	packet(ack, nil)
	packet(xdp, append(make([]byte, 4), data...))
	packet(eot, nil)
	return b.Bytes()
}

func TestVerify(t *testing.T) {
	p := tifile.Program{Name: `main\tc5ef7fb`, BaseType: 0x12, Type: 0x12, Data: []byte("\x00\x1b()\rPrgm\r\r\rEndPrgm\x00\x00\x08\x19\xe4\xe5\x00\x00\x08\xdc")}
	// Voyage 200 returns just the basename and a trailing flag.
	h := []byte{29, 0, 0, 0, 0x12, 8, 't', 'c', '5', 'e', 'f', '7', 'f', 'b', 0}
	replies := repliesFor(h, p.Data)
	var out, trace bytes.Buffer
	l := New(stream{iotest.OneByteReader(bytes.NewReader(replies)), &out})
	l.Trace = &trace
	if err := l.Verify(p); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(trace.Bytes(), []byte("tc5ef7fb")) || bytes.Contains(trace.Bytes(), p.Data) {
		t.Fatal("payload leaked into trace")
	}
	if !bytes.HasPrefix(out.Bytes(), append([]byte{8, req, 19, 0, 0, 0, 0, 0, 0x12, 13}, p.Name...)) || !bytes.HasSuffix(out.Bytes(), []byte{8, ack, 0, 0, 8, cts, 0, 0, 8, ack, 0, 0, 8, ack, 0, 0}) {
		t.Fatalf("bad request sequence % x", out.Bytes())
	}
	reject := func(b []byte) {
		t.Helper()
		if New(stream{bytes.NewReader(b), io.Discard}).Verify(p) == nil {
			t.Fatalf("accepted invalid reply % x", b)
		}
	}
	for i := range replies {
		reject(replies[:i])
	}
	for i := range replies {
		bad := bytes.Clone(replies)
		bad[i] ^= 1
		reject(bad)
	}
	for _, i := range []int{0, 4, 5, 6} {
		bad := bytes.Clone(h)
		bad[i] ^= 1
		reject(repliesFor(bad, p.Data))
	}
	bad := bytes.Clone(p.Data)
	bad[5] ^= 1
	reject(repliesFor(h, bad))
}

func TestDirectory(t *testing.T) {
	// Voyage 200 directory with one folder record and four variables.
	h := []byte{110, 0, 0, 22, 0x1a, 4, 'm', 'a', 'i', 'n', 3}
	d := make([]byte, 110)
	copy(d, "main")
	d[8] = 0x1f
	copy(d[22:], "abc")
	copy(d[44:], "test")
	copy(d[66:], "xyz")
	copy(d[88:], "tc5ef7fb")
	for name, want := range map[string]bool{"MAIN\\TC5EF7FB": true, "main\\abc": true, "main\\absent": false} {
		var out bytes.Buffer
		got, err := New(stream{bytes.NewReader(repliesFor(h, d)), &out}).Exists(name)
		if err != nil || got != want {
			t.Errorf("%s: %v %v", name, got, err)
		}
		if !bytes.HasPrefix(out.Bytes(), []byte{8, req, 10, 0, 0, 0, 0, 0x1b, 0x1a, 4}) {
			t.Errorf("bad directory request % x", out.Bytes())
		}
	}
	for _, i := range []int{0, 3, 4, 5, 6} {
		bad := bytes.Clone(h)
		bad[i] ^= 1
		if _, err := New(stream{bytes.NewReader(repliesFor(bad, d)), io.Discard}).Exists("main\\abc"); err == nil {
			t.Errorf("accepted invalid directory header % x", bad)
		}
	}
}

func TestVerifyStorage(t *testing.T) {
	h := []byte{3, 0, 0, 0, 0x12, 1, 'a', 0}
	directory := []byte{44, 0, 0, 22, 0x1a, 4, 'm', 'a', 'i', 'n', 3}
	d := make([]byte, 44)
	copy(d, "main")
	d[8] = 0x1f
	d[22] = 'a'
	d[30] = 0x12
	for _, tc := range []struct {
		kind, attr byte
		ok         bool
	}{
		{0x26, 1, true}, {0x26, 0, false}, {0x27, 3, true}, {0x27, 1, false},
	} {
		t.Run(fmt.Sprintf("%02x-%02x", tc.kind, tc.attr), func(t *testing.T) {
			t.Parallel()
			p := tifile.Program{Name: `main\a`, Type: tc.kind, BaseType: 0x12, Data: []byte{0, 1, 0xdc}}
			entries := bytes.Clone(d)
			entries[31] = tc.attr
			replies := append(repliesFor(h, p.Data), repliesFor(directory, entries)...)
			err := New(stream{bytes.NewReader(replies), io.Discard}).Verify(p)
			if (err == nil) != tc.ok {
				t.Fatalf("verify: %v", err)
			}
		})
	}
}

func TestMaximumTransfer(t *testing.T) {
	p := tifile.Program{Name: `main\a`, BaseType: 0x12, Type: 0x12, Data: bytes.Repeat([]byte{0xff}, 65531)}
	h := []byte{0xfb, 0xff, 0, 0, 0x12, 1, 'a', 0}
	replies := []byte{0x88, ack, 0, 0, 0x88, cts, 0, 0, 0x88, ack, 0, 0, 0x88, ack, 0, 0}
	replies = append(replies, repliesFor(h, p.Data)...)
	var out bytes.Buffer
	l := New(stream{bytes.NewReader(replies), &out})
	if err := l.Send(p); err != nil {
		t.Fatal(err)
	}
	if err := l.Verify(p); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(out.Bytes(), []byte{8, xdp, 0xff, 0xff, 0, 0, 0, 0}) {
		t.Fatal("missing full-size data packet")
	}
}

func TestLockedReadBack(t *testing.T) {
	p := tifile.Program{Type: 0x26, BaseType: 0x12, Data: []byte("\x00\x1b()\rPrgm\r\r\rEndPrgm\x00\x00\x08\x19\xe4\xe5\x00\x00\x08\xdc")}
	got := bytes.Clone(p.Data)
	got[len(got)-3] = 1
	if !matchesData(p, got) {
		t.Fatal("rejected AMS lock bit")
	}
	for i := range got {
		bad := bytes.Clone(got)
		bad[i] ^= 2
		if matchesData(p, bad) {
			t.Errorf("accepted corruption at %d", i)
		}
	}
	p.Type = 0x12
	if matchesData(p, got) {
		t.Fatal("ignored unexpected lock bit")
	}
	p.Type, p.BaseType = 0x26, 0x21
	if matchesData(p, got) {
		t.Fatal("ignored assembly payload change")
	}
}

func TestList(t *testing.T) {
	for _, width := range []int{14, 22} {
		h := []byte{byte(width * 2), 0, 0, byte(width), 0x1a, 4, 'm', 'a', 'i', 'n', 3}
		d := make([]byte, width*2)
		copy(d, "main")
		d[8] = 0x1f
		copy(d[width:], "abcdefgh")
		copy(d[width+8:], []byte{0x24, 3, 0x56, 0x34, 0x12, 0xff})
		var out bytes.Buffer
		folders, err := New(stream{bytes.NewReader(repliesFor(h, d)), &out}).List("")
		if err != nil || len(folders) != 1 || folders[0].Name != "main" || !bytes.HasPrefix(out.Bytes(), []byte{8, req, 6, 0, 0, 0, 0, 0x1f, 0x1a, 0, 0x39, 0}) {
			t.Fatalf("folders %v, %v, sent % x", folders, err, out.Bytes())
		}
		vars, err := New(stream{bytes.NewReader(repliesFor(h, d)), io.Discard}).List("MAIN")
		if err != nil || len(vars) != 1 || vars[0] != (Entry{"abcdefgh", 0x24, 3, 0x123456}) {
			t.Fatalf("variables %v, %v", vars, err)
		}
		h[0] = byte(width)
		if _, err := New(stream{bytes.NewReader(repliesFor(h, d[width:])), io.Discard}).List(""); err == nil {
			t.Fatal("accepted directory without folders")
		}
		vars, err = New(stream{bytes.NewReader(repliesFor(h, d[:width])), io.Discard}).List("main")
		if err != nil || len(vars) != 0 {
			t.Fatalf("empty folder %v, %v", vars, err)
		}
	}
}
