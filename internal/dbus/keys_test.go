package dbus

import (
	"bytes"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
)

func TestKey(t *testing.T) {
	for name, code := range map[string]uint16{
		"enter": 13, "eSc": 264, "LEFT": 337, "F8": 275, "a": 97, "-": 45, "neg": 173,
	} {
		keys, err := Key(name)
		if err != nil || !slices.Equal(keys.codes, []uint16{code}) {
			t.Errorf("%q: got %v, %v", name, keys, err)
		}
	}
	for _, name := range []string{"", "\r", "\x7f", "AB", "é", "F9", "0x0d"} {
		if _, err := Key(name); err == nil {
			t.Errorf("accepted key %q", name)
		}
	}
}

func TestRun(t *testing.T) {
	keys, err := Run(`games\test_1`, []string{"-1", ".25"})
	want := []uint16{0x2051, 263, 263, 'g', 'a', 'm', 'e', 's', '\\', 't', 'e', 's', 't', '_', '1', '(', 173, '1', ',', '.', '2', '5', ')', 13}
	if err != nil || !slices.Equal(keys.codes, want) {
		t.Fatalf("got %v, %v", keys, err)
	}
	slash, err := Run("games/test_1", []string{"-1", ".25"})
	if err != nil || !slices.Equal(slash.codes, want) {
		t.Fatalf("slash path: %v, %v", slash, err)
	}
	for _, path := range []string{"", "1a", "abcdefghi", `\foo`, `main\`, `a\b\c`, "a()", "a:b", "a\n"} {
		if _, err := Run(path, nil); err == nil {
			t.Errorf("accepted path %q", path)
		}
	}
	for _, arg := range []string{"", "1,2", ".", "1.2.3", "1)\r", "1):x(", "NaN", "--2", strings.Repeat("9", 248)} {
		if _, err := Run("a", []string{arg}); err == nil {
			t.Errorf("accepted argument %q", arg)
		}
	}
}

func TestSendKeys(t *testing.T) {
	keys, err := Run("a", nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []byte{8, 0x87, 0x51, 0x20, 8, 0x87, 7, 1, 8, 0x87, 7, 1}
	for _, c := range []byte("main\\a()\r") {
		want = append(want, 8, 0x87, c, 0)
	}
	replies := bytes.Repeat([]byte{0x88, ack, 0, 0}, len(want)/4)
	var out, trace bytes.Buffer
	l := New(stream{iotest.OneByteReader(bytes.NewReader(replies)), &out})
	l.Trace = &trace
	if err := l.SendKeys(keys); err != nil || !bytes.Equal(out.Bytes(), want) {
		t.Fatalf("%v: got % x, want % x", err, out.Bytes(), want)
	}
	if trace.String() != strings.Repeat("-> 08 87 ** **\n<- 88 56 00 00\n", len(want)/4) {
		t.Errorf("unexpected trace: %q", trace.String())
	}
}

func TestSendKeysStop(t *testing.T) {
	var out bytes.Buffer
	l := New(stream{bytes.NewReader([]byte{0x98, ack, 0, 0, 0x98, 0x5a, 0, 0}), &out})
	l.id = 0x98
	keys, _ := Run("a", nil)
	// TI-89 uses its dedicated HOME key. Stop before the second CLEAR.
	if err := l.SendKeys(keys); err == nil || !bytes.Equal(out.Bytes(), []byte{8, 0x87, 0x15, 1, 8, 0x87, 7, 1}) {
		t.Fatal(err, out.Bytes())
	}

	key, _ := Key("ENTER")
	l = New(stream{bytes.NewReader(nil), &shortWriter{failAt: 0x87}})
	if err := l.SendKeys(key); !errors.Is(err, io.ErrShortWrite) {
		t.Fatal(err)
	}
}
