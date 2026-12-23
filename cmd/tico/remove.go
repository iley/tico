package main

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"time"

	"tico/internal/dbus"
)

func remove(l *dbus.Link, path string, in io.Reader, out io.Writer) error {
	entry, found, err := l.Lookup(path)
	if err != nil {
		return fmt.Errorf("checking %s: %w", path, err)
	}
	if !found {
		return fmt.Errorf("%s not found", path)
	}
	kind, known := types[entry.Type]
	if !known || entry.Type == 0x1f || entry.Type == 0x24 {
		return fmt.Errorf("refusing to delete %s (type %s)", path, label(types, entry.Type))
	}
	if _, err := fmt.Fprintf(out, "Permanently delete %s (%s, %d bytes, attribute %s)?\nType %s to confirm: ", path, kind, entry.Size, label(attributes, entry.Attribute), path); err != nil {
		return err
	}
	answer, err := bufio.NewReader(io.LimitReader(in, 64)).ReadString('\n')
	if err != nil || strings.TrimSpace(answer) != path {
		return fmt.Errorf("deletion cancelled")
	}

	// DEL has no type or size guard. Stop if the directory changed at the prompt.
	time.Sleep(250 * time.Millisecond)
	current, found, err := l.Lookup(path)
	if err != nil {
		return fmt.Errorf("rechecking %s: %w", path, err)
	}
	if !found || current != entry {
		return fmt.Errorf("%s changed, deletion cancelled", path)
	}
	time.Sleep(250 * time.Millisecond)
	folder, _, _ := strings.Cut(path, `\`)
	if err := l.Delete(path); err != nil {
		return fmt.Errorf("deleting %s: %w (check with tico ls %s before retrying)", path, err, folder)
	}
	time.Sleep(250 * time.Millisecond)
	found, err = l.Exists(path)
	if err != nil {
		return fmt.Errorf("could not verify deletion of %s: %w (check with tico ls %s before retrying)", path, err, folder)
	}
	if found {
		return fmt.Errorf("%s still exists after deletion request", path)
	}
	_, err = fmt.Fprintln(out, "Deleted", path)
	return err
}
