package dbus

import (
	"encoding/binary"
	"fmt"
	"strings"
	"time"
)

const (
	version   = 0x2d
	clockType = 0x18
)

type DeviceInfo struct {
	Model, OSVersion, BootVersion, Battery string
	HardwareVersion                        int
	LanguageID, SubLanguageID              byte
}

// Device reads the version block. VER has no variable header or end packet.
func (l *Link) Device() (DeviceInfo, error) {
	if err := l.write(version, nil); err != nil {
		return DeviceInfo{}, err
	}
	if _, err := l.expect(ack, false); err != nil {
		return DeviceInfo{}, err
	}
	b, err := l.receiveData(cts)
	if err != nil {
		return DeviceInfo{}, err
	}
	if len(b) < 14 {
		return DeviceInfo{}, fmt.Errorf("short version block (%d bytes)", len(b))
	}
	info := DeviceInfo{
		OSVersion:       fmt.Sprintf("%d.%02d", b[0], b[1]),
		BootVersion:     fmt.Sprintf("%d.%02d", b[2], b[3]),
		Battery:         "good",
		HardwareVersion: int(b[5]),
		LanguageID:      b[6],
		SubLanguageID:   b[7],
	}
	if b[4] == 1 {
		info.Battery = "low"
	}
	switch b[13] {
	case 1:
		info.Model = "TI-92 Plus"
	case 3:
		info.Model = "TI-89"
	case 8:
		info.Model = "Voyage 200"
	case 9:
		info.Model = "TI-89 Titanium"
	default:
		return DeviceInfo{}, fmt.Errorf("unknown calculator model %02x", b[13])
	}
	// Only the Voyage 200 reports a one-based hardware revision.
	if b[13] != 8 {
		info.HardwareVersion++
	}
	return info, nil
}

func (l *Link) clockData() ([]byte, error) {
	h, b, err := l.receive("Clock", clockType, 0)
	if err != nil {
		return nil, err
	}
	// Voyage 200 AMS 3.10 returns an unnamed Clock VAR with a size of
	// 12, excluding the four padding bytes in the 16-byte data packet.
	name, err := headerName(h)
	if err != nil || h[4] != clockType || (name != "" && !strings.EqualFold(name, "Clock")) {
		return nil, fmt.Errorf("invalid clock header")
	}
	if len(b) != 16 {
		return nil, fmt.Errorf("invalid clock data length %d, want 16", len(b))
	}
	return b, nil
}

// Clock returns the calculator's wall time. Use UTC as a neutral location
// because AMS has no time zone and the Mac's DST rules may not apply.
func (l *Link) Clock() (time.Time, error) {
	b, err := l.clockData()
	if err != nil {
		return time.Time{}, err
	}
	y, m, d := int(binary.BigEndian.Uint16(b[6:])), time.Month(b[8]), int(b[9])
	hour, min, sec := int(b[10]), int(b[11]), int(b[12])
	t := time.Date(y, m, d, hour, min, sec, 0, time.UTC)
	if y < 1997 || y > 2132 || t.Year() != y || t.Month() != m || t.Day() != d || hour > 23 || min > 59 || sec > 59 {
		return time.Time{}, fmt.Errorf("invalid calculator date or time")
	}
	return t, nil
}

// SetClock sends the wall time in t's location, preserving AMS display formats.
func (l *Link) SetClock(t time.Time) error {
	if t.Year() < 1997 || t.Year() > 2132 {
		return fmt.Errorf("clock year must be between 1997 and 2132")
	}
	current, err := l.clockData()
	if err != nil {
		return fmt.Errorf("reading clock formats: %w", err)
	}
	b := make([]byte, 16)
	binary.BigEndian.PutUint16(b[6:], uint16(t.Year()))
	b[8], b[9] = byte(t.Month()), byte(t.Day())
	b[10], b[11], b[12] = byte(t.Hour()), byte(t.Minute()), byte(t.Second())
	b[13], b[14], b[15] = current[13], current[14], 0xff

	// Give AMS time to finish the read. The clock RTS size includes padding.
	time.Sleep(250 * time.Millisecond)
	if err := l.requestSend("Clock", clockType, len(b)); err != nil {
		return err
	}
	if err := l.sendData(b, eot); err != nil {
		return fmt.Errorf("%w (check with tico clock before retrying)", err)
	}
	return nil
}
