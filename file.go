package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"regexp"
)

type program struct {
	model, name, kind string
	typ               byte
	data              []byte
}

var identifier = regexp.MustCompile("^[A-Za-z][A-Za-z0-9_]{0,7}$")
var le = binary.LittleEndian

func checksum(b []byte) (s uint16) {
	for _, v := range b {
		s += uint16(v)
	}
	return
}

// Single-entry TI-68k files have a 60-byte header, one 16-byte
// directory record, a file size and marker, then the data section.
func parse(b []byte) (program, error) {
	var p program
	if len(b) < 91 || le.Uint16(b[8:]) != 1 {
		return p, fmt.Errorf("invalid TI-68k file header")
	}
	switch string(b[:8]) {
	case "**V200**":
		p.model = "Voyage 200"
	case "**TI92P*":
		p.model = "TI-92 Plus"
	case "**TI89**":
		p.model = "TI-89"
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
	if !identifier.MatchString(name) || !identifier.MatchString(folder) {
		return p, fmt.Errorf("unsupported folder or variable name %q, %q", folder, name)
	}
	p.name = folder + "\\" + name
	p.typ = b[72]
	switch p.typ {
	case 0x12:
		p.kind = "BASIC program"
	case 0x13:
		p.kind = "function"
	case 0x21:
		p.kind = "assembly program"
	default:
		return p, fmt.Errorf("unsupported variable type 0x%02x", p.typ)
	}
	switch b[73] {
	case 0:
	case 1:
		p.typ = 0x26
		p.kind += " (locked)"
	case 2, 3:
		p.typ = 0x27
		p.kind += " (archived)"
	default:
		return p, fmt.Errorf("unknown attribute %d", b[73])
	}
	p.data = b[86 : len(b)-2]
	if len(p.data) > 65531 || int(binary.BigEndian.Uint16(p.data)) != len(p.data)-2 {
		return p, fmt.Errorf("invalid or oversized variable length")
	}
	if checksum(p.data) != le.Uint16(b[len(b)-2:]) {
		return p, fmt.Errorf("variable checksum mismatch")
	}
	return p, nil
}
