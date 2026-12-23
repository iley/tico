package main

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"tico/internal/dbus"
)

func TestRemove(t *testing.T) {
	for _, args := range [][]string{{"rm"}, {"rm", "a", "b"}, {"rm", "*"}, {"rm", `main\`}, {"rm", "--force"}, {"rm", `a\b\c`}, {"rm", "a/b/c"}, {"rm", "a//b"}, {"rm", "/abc"}, {"rm", "main/"}} {
		if cmd, err := prepare(args, nil, io.Discard); err == nil || cmd != nil {
			t.Errorf("accepted %q", args)
		}
	}
	ack := packet(0x56, nil)
	dir := func(kind byte) []byte {
		d := make([]byte, 26)
		copy(d[4:], "main")
		d[12] = 0x1f
		if kind != 0 {
			d = append(d, make([]byte, 22)...)
			copy(d[26:], "ABC")
			copy(d[34:], []byte{kind, 3, 128})
		}
		h := packet(6, []byte{byte(len(d) - 4), 0, 0, 22, 0x1a, 4, 'm', 'a', 'i', 'n', 3})
		return bytes.Join([][]byte{ack, h, ack, packet(0x15, d), packet(0x92, nil)}, nil)
	}
	full, empty := dir(0x12), dir(0)
	const yes = "y\n"
	for _, tc := range []struct {
		name, input string
		replies     [][]byte
		deletes     int
		want        string
	}{
		{"missing", yes, [][]byte{empty}, 0, "not found"},
		{"broken directory", yes, nil, 0, "checking"},
		{"application", yes, [][]byte{dir(0x24)}, 0, "refusing"},
		{"folder", yes, [][]byte{dir(0x1f)}, 0, "refusing"},
		{"unknown", yes, [][]byte{dir(0xff)}, 0, "refusing"},
		{"no input", "", [][]byte{full}, 0, "cancelled"},
		{"empty line", "\n", [][]byte{full}, 0, "cancelled"},
		{"no", "n\n", [][]byte{full}, 0, "cancelled"},
		{"partial input", "y", [][]byte{full}, 0, "cancelled"},
		{"unexpected", "yesterday\n", [][]byte{full}, 0, "cancelled"},
		{"changed", "Yes\n", [][]byte{full, dir(0x13)}, 0, "changed"},
		{"missing ack", yes, [][]byte{full, full, ack}, 1, "tico ls main"},
		{"failed verification", yes, [][]byte{full, full, ack, ack}, 1, "tico ls main"},
		{"still present", yes, [][]byte{full, full, ack, ack, full}, 1, "still exists"},
		{"success", "Y\n", [][]byte{full, full, ack, ack, empty}, 1, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var out, wire bytes.Buffer
			cmd, err := prepare([]string{"rm", "main/abc"}, strings.NewReader(tc.input), &out)
			if err != nil {
				t.Fatal(err)
			}
			l := dbus.New(struct {
				io.Reader
				io.Writer
			}{bytes.NewReader(bytes.Join(tc.replies, nil)), &wire})
			err = cmd(l)
			if (err == nil) != (tc.want == "") || err != nil && !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
			if bytes.Count(wire.Bytes(), []byte{8, 0x88}) != tc.deletes || strings.Contains(out.String(), `Deleted main\abc`) != (err == nil) {
				t.Fatalf("output %q, sent % x", out.String(), wire.Bytes())
			}
			if tc.deletes == 1 && !bytes.Contains(wire.Bytes(), append([]byte{8, 0x88, 14, 0, 0, 0, 0, 0, 0x12, 8}, `main\abc`...)) {
				t.Fatalf("wrong delete packet: % x", wire.Bytes())
			}
			if err == nil && !strings.Contains(out.String(), `main\abc (BASIC, 128 bytes, archived)? [y/N]`) {
				t.Fatal(out.String())
			}
		})
	}
}
