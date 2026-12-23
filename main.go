package main

import (
	"fmt"
	"io"
	"os"
)

const usage = `Usage:
  tico probe          Check calculator readiness via USB SilverLink
  tico info FILE      Validate a TI-68k program offline
  tico send FILE      Send one program or function (may overwrite the same name)`

func load(path string) (program, error) {
	f, err := os.Open(path)
	if err != nil {
		return program{}, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, 65531+88+1))
	if err != nil {
		return program{}, err
	}
	return parse(b)
}

func run(args []string) error {
	var p program
	switch {
	case len(args) == 0 || len(args) == 1 && (args[0] == "--help" || args[0] == "-h"):
		fmt.Println(usage)
		return nil
	case len(args) == 2 && (args[0] == "info" || args[0] == "send"):
		var err error
		p, err = load(args[1])
		if err != nil {
			return fmt.Errorf("%s: %w", args[1], err)
		}
		fmt.Printf("%s • %s • %s • %d bytes\n", p.name, p.model, p.kind, len(p.data))
		if args[0] == "info" {
			return nil
		}
	case len(args) == 1 && args[0] == "probe":
	default:
		return fmt.Errorf("%s", usage)
	}
	c, err := openCable()
	if err != nil {
		return err
	}
	defer c.Close()
	l := link{ReadWriter: c}
	if err := l.probe(); err != nil {
		return fmt.Errorf("readiness check: %w", err)
	}
	family := "Voyage 200 / TI-92 Plus"
	if l.id == 0x98 {
		family = "TI-89 family"
	}
	if args[0] == "probe" {
		fmt.Printf("%s ready via SilverLink (ID %02x)\n", family, l.id)
		return nil
	}
	if (p.model == "TI-89") != (l.id == 0x98) {
		return fmt.Errorf("file targets %s, connected to %s", p.model, family)
	}
	if err := l.send(p); err != nil {
		return err
	}
	fmt.Println("Sent", p.name)
	return nil
}
func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "tico:", err)
		os.Exit(1)
	}
}
