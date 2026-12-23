package tifile

import "testing"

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
	if p, err := parse(b); err != nil || p.Type != 0x27 {
		t.Fatal(p, err)
	}
}
