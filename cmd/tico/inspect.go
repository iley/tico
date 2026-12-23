package main

import (
	"fmt"
	"image/png"
	"io"
	"os"
	"strconv"
	"text/tabwriter"

	"tico/internal/dbus"
)

func device(l *dbus.Link, out io.Writer) error {
	d, err := l.Device()
	if err != nil {
		return fmt.Errorf("reading device information: %w", err)
	}
	_, err = fmt.Fprintf(out, "Model: %s\nOS: %s\nBoot: %s\nHardware: %d\nBattery: %s\nLanguage ID: %d (sub-language %d)\n",
		d.Model, d.OSVersion, d.BootVersion, d.HardwareVersion, d.Battery, d.LanguageID, d.SubLanguageID)
	return err
}

var types = map[byte]string{
	0: "EXPR", 4: "LIST", 6: "MATRIX", 0x0a: "DATA", 0x0b: "TEXT", 0x0c: "STRING",
	0x0d: "GDB", 0x0e: "FIG", 0x10: "PIC", 0x12: "BASIC", 0x13: "FUNC", 0x14: "MACRO",
	0x1f: "FOLDER", 0x21: "ASM", 0x24: "APP",
}
var attributes = map[byte]string{0: "-", 1: "locked", 3: "archived"}

func label(names map[byte]string, code byte) string {
	if name, ok := names[code]; ok {
		return name
	}
	return fmt.Sprintf("0x%02x", code)
}

func list(l *dbus.Link, folder string, out io.Writer) error {
	entries, err := l.List(folder)
	if err != nil {
		return fmt.Errorf("listing directory: %w", err)
	}
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	if folder != "" {
		fmt.Fprintln(w, "NAME\tTYPE\tBYTES\tATTR")
	}
	for _, e := range entries {
		// Escape control characters and non-ASCII TI character codes.
		quoted := strconv.QuoteToASCII(e.Name)
		name := quoted[1 : len(quoted)-1]
		if folder == "" {
			fmt.Fprintln(w, name)
		} else {
			fmt.Fprintf(w, "%s\t%s\t%d\t%s\n", name, label(types, e.Type), e.Size, label(attributes, e.Attribute))
		}
	}
	return w.Flush()
}

func screenshot(l *dbus.Link, path string) error {
	img, err := l.Screenshot()
	if err != nil {
		return fmt.Errorf("capturing screen: %w", err)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0666)
	if err != nil {
		return err
	}
	err = png.Encode(f, img)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(path)
		return fmt.Errorf("saving %s: %w", path, err)
	}
	return nil
}
