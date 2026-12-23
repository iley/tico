package tifile

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"regexp"
)

type Program struct {
	Model, Name, Kind string
	Type              byte // Transfer type, including lock or archive attributes.
	BaseType          byte // Original file type for read-back requests.
	Data              []byte
}

var identifier = regexp.MustCompile("^[A-Za-z][A-Za-z0-9_]{0,7}$")
var le = binary.LittleEndian

func ValidName(s string) bool { return identifier.MatchString(s) }

func Checksum(b []byte) (s uint16) {
	for _, v := range b {
		s += uint16(v)
	}
	return
}

// Single-entry TI-68k files have a 60-byte header, one 16-byte
// directory record, a file size and marker, then the data section.
func parse(b []byte) (Program, error) {
	var p Program
	if len(b) < 91 || le.Uint16(b[8:]) != 1 {
		return p, fmt.Errorf("invalid TI-68k file header")
	}
	switch string(b[:8]) {
	case "**V200**":
		p.Model = "Voyage 200"
	case "**TI92P*":
		p.Model = "TI-92 Plus"
	case "**TI89**":
		p.Model = "TI-89"
	default:
		return p, fmt.Errorf("unsupported file signature %q", b[:8])
	}
	if le.Uint16(b[58:]) != 1 {
		return p, fmt.Errorf("expected a single program or function, groups are unsupported")
	}
	if le.Uint32(b[60:]) != 82 || int(le.Uint32(b[76:])) != len(b) || le.Uint16(b[80:]) != 0x5aa5 {
		return p, fmt.Errorf("invalid directory or file size")
	}
	folder := string(bytes.TrimRight(b[10:18], "\x00"))
	if folder == "" {
		folder = "main"
	}
	name := string(bytes.TrimRight(b[64:72], "\x00"))
	if !ValidName(name) || !ValidName(folder) {
		return p, fmt.Errorf("unsupported folder or variable name %q, %q", folder, name)
	}
	p.Name = folder + "\\" + name
	p.Type = b[72]
	p.BaseType = p.Type
	switch p.Type {
	case 0x12:
		p.Kind = "BASIC program"
	case 0x13:
		p.Kind = "function"
	case 0x21:
		p.Kind = "assembly program"
	default:
		return p, fmt.Errorf("unsupported variable type 0x%02x", p.Type)
	}
	switch b[73] {
	case 0:
	case 1:
		p.Type = 0x26
		p.Kind += " (locked)"
	case 2, 3:
		p.Type = 0x27
		p.Kind += " (archived)"
	default:
		return p, fmt.Errorf("unknown attribute %d", b[73])
	}
	p.Data = b[86 : len(b)-2]
	if len(p.Data) > 65531 || int(binary.BigEndian.Uint16(p.Data)) != len(p.Data)-2 {
		return p, fmt.Errorf("invalid or oversized variable length")
	}
	if Checksum(p.Data) != le.Uint16(b[len(b)-2:]) {
		return p, fmt.Errorf("variable checksum mismatch")
	}
	return p, nil
}

func Load(path string) (Program, error) {
	f, err := os.Open(path)
	if err != nil {
		return Program{}, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, 65531+88+1))
	if err != nil {
		return Program{}, err
	}
	return parse(b)
}
