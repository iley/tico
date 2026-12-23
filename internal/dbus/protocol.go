package dbus

import (
	"encoding/binary"
	"fmt"
	"io"

	"tico/internal/tifile"
)

const (
	ready = 0x68
	ack   = 0x56
	rts   = 0xc9
	cts   = 0x09
	xdp   = 0x15
	eot   = 0x92
)

var le = binary.LittleEndian

func New(rw io.ReadWriter) *Link { return &Link{rw: rw} }

func (l *Link) ID() byte { return l.id }

type Link struct {
	rw    io.ReadWriter
	id    byte
	Trace io.Writer // Optional packet headers only, never variable contents.
}

func (l *Link) write(cmd byte, data []byte) error {
	pkt := le.AppendUint16([]byte{8, cmd}, uint16(len(data)))
	if len(data) > 0 {
		pkt = append(pkt, data...)
		pkt = le.AppendUint16(pkt, tifile.Checksum(data))
	}
	if l.Trace != nil {
		fmt.Fprintf(l.Trace, "-> % x\n", pkt[:4])
	}
	return l.writePacket(pkt)
}

func (l *Link) writePacket(pkt []byte) error {
	n, err := l.rw.Write(pkt)
	if err == nil && n != len(pkt) {
		return io.ErrShortWrite
	}
	return err
}

// ACK uses the length field for status and has no payload.
func (l *Link) header(cmd byte) (uint16, error) {
	var h [4]byte
	if _, err := io.ReadFull(l.rw, h[:]); err != nil {
		return 0, err
	}
	if l.Trace != nil {
		fmt.Fprintf(l.Trace, "<- % x\n", h)
	}
	if (h[0] != 0x88 && h[0] != 0x98) || (l.id != 0 && l.id != h[0]) {
		return 0, fmt.Errorf("unexpected calculator ID %02x", h[0])
	}
	l.id = h[0]
	status := le.Uint16(h[2:])
	if h[1] == 0x36 {
		if status == 0 || status > 16 {
			return 0, fmt.Errorf("invalid rejection packet")
		}
		b := make([]byte, int(status)+2)
		if _, err := io.ReadFull(l.rw, b); err != nil {
			return 0, err
		}
		if tifile.Checksum(b[:status]) != le.Uint16(b[status:]) {
			return 0, fmt.Errorf("rejection packet checksum mismatch")
		}
		return 0, fmt.Errorf("calculator rejected transfer (code % x)", b[:status])
	}
	if h[1] != cmd {
		return 0, fmt.Errorf("expected command %02x, received % x", cmd, h)
	}
	return status, nil
}

func (l *Link) expect(cmd byte, allowStatus bool) (uint16, error) {
	status, err := l.header(cmd)
	if err == nil && !allowStatus && status != 0 {
		return 0, fmt.Errorf("unexpected status %04x for command %02x", status, cmd)
	}
	return status, err
}

func (l *Link) Probe() error {
	if err := l.write(ready, nil); err != nil {
		return err
	}
	status, err := l.expect(ack, true)
	if err != nil {
		return err
	}
	if status&0x100 != 0 {
		return fmt.Errorf("calculator busy, return to Home")
	}
	return nil
}

func (l *Link) Send(p tifile.Program) error {
	if err := l.requestSend(p.Name, p.Type, len(p.Data)); err != nil {
		return err
	}
	// Once data transmission starts, a link failure can leave the outcome unknown.
	if err := l.sendData(append(make([]byte, 4), p.Data...), xdp); err != nil {
		return fmt.Errorf("%w (check %s with tico verify FILE before retrying)", err, p.Name)
	}
	return nil
}

func (l *Link) requestSend(name string, kind byte, size int) error {
	header := le.AppendUint32(nil, uint32(size))
	header = append(header, kind, byte(len(name)))
	header = append(header, name...)
	header = append(header, 0)
	if err := l.write(rts, header); err != nil {
		return fmt.Errorf("sending request: %w", err)
	}
	if _, err := l.expect(ack, false); err != nil {
		return fmt.Errorf("request: %w", err)
	}
	if _, err := l.expect(cts, false); err != nil {
		return fmt.Errorf("waiting for clearance: %w", err)
	}
	if err := l.write(ack, nil); err != nil {
		return fmt.Errorf("acknowledging clearance: %w", err)
	}
	return nil
}

// Program sends allow status on the XDP acknowledgment and clock updates on EOT.
func (l *Link) sendData(data []byte, statusCommand byte) error {
	if err := l.write(xdp, data); err != nil {
		return fmt.Errorf("data: %w", err)
	}
	if _, err := l.expect(ack, statusCommand == xdp); err != nil {
		return fmt.Errorf("data acknowledgment: %w", err)
	}
	if err := l.write(eot, nil); err != nil {
		return fmt.Errorf("sending end of transfer: %w", err)
	}
	_, err := l.expect(ack, statusCommand == eot)
	if err != nil {
		return fmt.Errorf("end of transfer: %w", err)
	}
	return nil
}
