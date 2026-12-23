package dbus

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"tico/internal/tifile"
)

const (
	req      = 0xa2
	variable = 0x06
)

var errChecksum = errors.New("checksum mismatch")

func (l *Link) payload(cmd byte) ([]byte, error) {
	n, err := l.header(cmd)
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, fmt.Errorf("empty packet %02x", cmd)
	}
	b := make([]byte, int(n)+2)
	if _, err := io.ReadFull(l.rw, b); err != nil {
		return nil, err
	}
	if tifile.Checksum(b[:n]) != le.Uint16(b[n:]) {
		return b[:n], fmt.Errorf("%w for packet %02x", errChecksum, cmd)
	}
	return b[:n], nil
}

func (l *Link) receive(name string, kind, mode byte) ([]byte, []byte, error) {
	request := append([]byte{0, 0, 0, mode, kind, byte(len(name))}, name...)
	if kind == clockType {
		// Only the clock request includes the trailing zero after the name.
		request = append(request, 0)
	}
	if err := l.write(req, request); err != nil {
		return nil, nil, err
	}
	if _, err := l.expect(ack, false); err != nil {
		return nil, nil, err
	}
	h, err := l.payload(variable)
	if err != nil {
		return nil, nil, err
	}
	if err := l.write(ack, nil); err != nil {
		return nil, nil, err
	}
	data, err := l.receiveData(cts)
	if err != nil {
		return nil, nil, err
	}
	if _, err := l.expect(eot, false); err != nil {
		return nil, nil, err
	}
	if err := l.write(ack, nil); err != nil {
		return nil, nil, err
	}
	return h, data, nil
}

func (l *Link) receiveData(cmd byte) ([]byte, error) {
	if err := l.write(cmd, nil); err != nil {
		return nil, err
	}
	if _, err := l.expect(ack, false); err != nil {
		return nil, err
	}
	data, err := l.payload(xdp)
	// Like TiLP, tolerate a bad screen checksum. Voyage 200 AMS 3.10
	// can send identical, complete frames with a consistently wrong sum.
	if cmd == scr && l.id == 0x88 && len(data) == screenBytes && errors.Is(err, errChecksum) {
		if l.Trace != nil {
			fmt.Fprintln(l.Trace, "accepting complete screen despite checksum mismatch")
		}
	} else if err != nil {
		return nil, err
	}
	return data, l.write(ack, nil)
}

func headerName(h []byte) (string, error) {
	if len(h) < 6 || int(h[5]) > 17 || len(h) < 6+int(h[5]) || len(h) > 7+int(h[5]) {
		return "", fmt.Errorf("invalid variable header")
	}
	return string(h[6 : 6+h[5]]), nil
}

func (l *Link) Exists(path string) (bool, error) {
	_, found, err := l.Lookup(path)
	return found, err
}

func (l *Link) Lookup(path string) (Entry, bool, error) {
	folder, name, ok := strings.Cut(path, "\\")
	if !ok || !tifile.ValidName(folder) || !tifile.ValidName(name) {
		return Entry{}, false, fmt.Errorf("invalid path %q", path)
	}
	entries, err := l.List(folder)
	if err != nil {
		return Entry{}, false, err
	}
	for _, entry := range entries {
		if strings.EqualFold(entry.Name, name) {
			return entry, true, nil
		}
	}
	return Entry{}, false, nil
}

type Entry struct {
	Name            string
	Type, Attribute byte
	Size            uint32 // Byte count for variables only.
}

// List returns folders for an empty request, or the variables in one folder.
func (l *Link) List(folder string) ([]Entry, error) {
	const folderType = 0x1f
	mode := byte(0x1b)
	if folder == "" {
		mode = folderType
	} else if !tifile.ValidName(folder) {
		return nil, fmt.Errorf("invalid folder %q", folder)
	}
	h, d, err := l.receive(folder, 0x1a, mode)
	if err != nil {
		return nil, err
	}
	// A global reply may name the current folder.
	got, err := headerName(h)
	if err != nil || h[4] != 0x1a || (folder != "" && !strings.EqualFold(got, folder)) {
		return nil, fmt.Errorf("unexpected directory header for %q", folder)
	}
	// The Voyage 200 reports 22 bytes per entry, including 8 extra bytes.
	width := int(h[3])
	if (width != 22 && width != 14) || len(d) < 4+width || len(d)-4 != int(le.Uint32(h)&0xffffff) || (len(d)-4)%width != 0 {
		return nil, fmt.Errorf("invalid directory size")
	}
	var entries []Entry
	for offset := 4; offset < len(d); offset += width {
		record := d[offset : offset+width]
		name, _, _ := strings.Cut(string(record[:8]), "\x00")
		if name == "" {
			return nil, fmt.Errorf("empty directory entry")
		}
		if folder == "" && record[8] != folderType {
			continue // Older AMS versions also list Flash applications here.
		}
		if folder != "" && offset == 4 {
			if record[8] != folderType || !strings.EqualFold(name, folder) {
				return nil, fmt.Errorf("invalid folder record")
			}
			continue
		}
		entries = append(entries, Entry{Name: name, Type: record[8], Attribute: record[9], Size: le.Uint32(record[10:]) & 0xffffff})
	}
	if folder == "" && len(entries) == 0 {
		return nil, fmt.Errorf("directory contains no folders")
	}
	return entries, nil
}

// Verify compares the stored variable with the original file before execution.
func (l *Link) Verify(p tifile.Program) error {
	h, d, err := l.receive(p.Name, p.BaseType, 0)
	if err != nil {
		return err
	}
	got, err := headerName(h)
	if err != nil {
		return err
	}
	// AMS may return only the basename for a fully qualified request.
	_, base, _ := strings.Cut(p.Name, "\\")
	if !strings.EqualFold(got, base) && !strings.EqualFold(got, p.Name) {
		return fmt.Errorf("received unexpected variable %q", got)
	}
	if h[4] != p.BaseType && h[4] != p.Type {
		return fmt.Errorf("unexpected variable type %02x", h[4])
	}
	if le.Uint32(h) != uint32(len(p.Data)) || len(d) < 4 || !matchesData(p, d[4:]) {
		return fmt.Errorf("stored data differs from file")
	}
	// The VAR response has the base type even for archived programs.
	// Only the directory tells us whether AMS applied the requested attribute.
	if p.Type == 0x26 || p.Type == 0x27 {
		time.Sleep(250 * time.Millisecond)
		entry, found, err := l.Lookup(p.Name)
		if err != nil {
			return fmt.Errorf("checking storage attribute: %w", err)
		}
		if !found {
			return fmt.Errorf("%s missing from directory", p.Name)
		}
		if p.Type == 0x26 && entry.Attribute != 1 {
			return fmt.Errorf("%s is not locked", p.Name)
		}
		if p.Type == 0x27 && entry.Attribute != 3 {
			return fmt.Errorf("%s is not archived", p.Name)
		}
	}
	return nil
}

// AMS sets bit 0 of the second flag byte before USER_DEF_TAG when locking
// a BASIC program or function (TI-89 / TI-92 Plus Developer Guide, p. 199).
// The caller independently checks the directory lock attribute.
func matchesData(p tifile.Program, got []byte) bool {
	if bytes.Equal(got, p.Data) {
		return true
	}
	n := len(p.Data)
	if p.Type != 0x26 || (p.BaseType != 0x12 && p.BaseType != 0x13) || n < 5 || len(got) != n || p.Data[n-1] != 0xdc {
		return false
	}
	i := n - 3
	return got[i] == p.Data[i]|1 && bytes.Equal(got[:i], p.Data[:i]) && bytes.Equal(got[i+1:], p.Data[i+1:])
}
