package dbus

import (
	"fmt"
	"strings"

	"tico/internal/tifile"
)

// VariablePath qualifies a CLI variable name using main as the default folder.
func VariablePath(path string) (string, error) {
	folder, name, qualified := strings.Cut(strings.ReplaceAll(path, "/", `\`), `\`)
	if !qualified {
		folder, name = "main", path
	}
	if !tifile.ValidName(folder) || !tifile.ValidName(name) {
		return "", fmt.Errorf("invalid variable path %q", path)
	}
	return folder + `\` + name, nil
}

// Delete sends one DEL request. Use the type from the directory entry.
func (l *Link) Delete(path string, kind byte) error {
	if qualified, err := VariablePath(path); err != nil || qualified != path {
		return fmt.Errorf("expected a full variable path, got %q", path)
	}
	const del = 0x88
	// Voyage 200 AMS 3.10 rejects a zero type for programs. Size stays zero.
	header := append([]byte{0, 0, 0, 0, kind, byte(len(path))}, path...)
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
