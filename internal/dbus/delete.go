package dbus

import (
	"fmt"
	"strings"

	"tico/internal/tifile"
)

// VariablePath qualifies a CLI variable name using main as the default folder.
func VariablePath(path string) (string, error) {
	folder, name, qualified := strings.Cut(path, `\`)
	if !qualified {
		folder, name = "main", path
	}
	if !tifile.ValidName(folder) || !tifile.ValidName(name) {
		return "", fmt.Errorf("invalid variable path %q", path)
	}
	return folder + `\` + name, nil
}

// Delete sends one DEL request. The calculator selects by full name alone.
func (l *Link) Delete(path string) error {
	if qualified, err := VariablePath(path); err != nil || qualified != path {
		return fmt.Errorf("expected a full variable path, got %q", path)
	}
	const del = 0x88
	// DEL leaves both size and type zero and omits the trailing NUL.
	header := append([]byte{0, 0, 0, 0, 0, byte(len(path))}, path...)
	if err := l.write(del, header); err != nil {
		return err
	}
	for i := 1; i <= 2; i++ {
		if _, err := l.expect(ack, false); err != nil {
			return fmt.Errorf("delete acknowledgment %d: %w", i, err)
		}
	}
	return nil
}
