package dbus

import (
	"bytes"
	"testing"
)

func TestDelete(t *testing.T) {
	want := []byte{8, 0x88, 15, 0, 0, 0, 0, 0, 0x13, 9, 'g', 'a', 'm', 'e', 's', '\\', 'a', 'b', 'c', 0xab, 3}
	for _, tc := range []struct {
		reply []byte
		ok    bool
	}{
		{[]byte{0x88, ack, 0, 0, 0x88, ack, 0, 0}, true},
		{nil, false},
		{[]byte{0x88, ack, 0, 0}, false},
		{[]byte{0x88, ack, 1, 0, 0x88, ack, 0, 0}, false},
		{[]byte{0x88, ack, 0, 0, 0x88, ack, 0, 1}, false},
		{[]byte{0x88, ack, 0, 0, 0x88, eot, 0, 0}, false},
	} {
		var out bytes.Buffer
		err := New(stream{bytes.NewReader(tc.reply), &out}).Delete(`games\abc`, 0x13)
		if (err == nil) != tc.ok || !bytes.Equal(out.Bytes(), want) {
			t.Errorf("reply % x: %v, sent % x", tc.reply, err, out.Bytes())
		}
	}
	for _, path := range []string{"abc", `main\`, `main\*`, `a\b\c`} {
		var out bytes.Buffer
		if err := New(stream{bytes.NewReader(nil), &out}).Delete(path, 0x12); err == nil || out.Len() != 0 {
			t.Errorf("sent invalid path %q", path)
		}
	}
}
