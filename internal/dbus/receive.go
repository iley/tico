package dbus

import (
	"bytes"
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
		return nil, fmt.Errorf("checksum mismatch for packet %02x", cmd)
	}
	return b[:n], nil
}

func (l *Link) receive(name string, kind, mode byte) ([]byte, []byte, error) {
	request := append([]byte{0, 0, 0, mode, kind, byte(len(name))}, name...)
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
	if err := l.write(cts, nil); err != nil {
		return nil, nil, err
	}
	if _, err := l.expect(ack, false); err != nil {
		return nil, nil, err
	}
	data, err := l.payload(xdp)
	if err != nil {
		return nil, nil, err
	}
	if err := l.write(ack, nil); err != nil {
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

func headerName(h []byte) (string, error) {
	if len(h) < 6 || int(h[5]) > 17 || len(h) < 6+int(h[5]) || len(h) > 7+int(h[5]) {
		return "", fmt.Errorf("invalid variable header")
	}
	return string(h[6 : 6+h[5]]), nil
}

func (l *Link) Exists(path string) (bool, error) {
	_, found, err := l.lookup(path)
	return found, err
}

func (l *Link) lookup(path string) (byte, bool, error) {
	folder, name, ok := strings.Cut(path, "\\")
	if !ok || len(folder) > 8 || len(name) > 8 || folder == "" || name == "" {
		return 0, false, fmt.Errorf("invalid path %q", path)
	}
	h, d, err := l.receive(folder, 0x1a, 0x1b)
	if err != nil {
		return 0, false, err
	}
	return directoryAttribute(h, d, folder, name)
}

func directoryAttribute(h, d []byte, folder, name string) (byte, bool, error) {
	got, err := headerName(h)
	if err != nil || !strings.EqualFold(got, folder) || h[4] != 0x1a {
		return 0, false, fmt.Errorf("unexpected directory header for %s", folder)
	}
	// The Voyage 200 reports 22 bytes per entry, including 8 extra bytes.
	width := int(h[3])
	if (width != 22 && width != 14) || len(d) < 4+width || len(d)-4 != int(le.Uint32(h)&0xffffff) || (len(d)-4)%width != 0 {
		return 0, false, fmt.Errorf("invalid directory size")
	}
	d = d[4:]
	entryName := func(b []byte) string { return strings.SplitN(string(b[:8]), "\x00", 2)[0] }
	if d[8] != 0x1f || !strings.EqualFold(entryName(d), folder) {
		return 0, false, fmt.Errorf("invalid folder record")
	}
	for d = d[width:]; len(d) > 0; d = d[width:] {
		if strings.EqualFold(entryName(d), name) {
			return d[9], true, nil
		}
	}
	return 0, false, nil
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
		attr, found, err := l.lookup(p.Name)
		if err != nil {
			return fmt.Errorf("checking storage attribute: %w", err)
		}
		if !found {
			return fmt.Errorf("%s missing from directory", p.Name)
		}
		if p.Type == 0x26 && attr != 1 {
			return fmt.Errorf("%s is not locked", p.Name)
		}
		if p.Type == 0x27 && attr != 3 {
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
