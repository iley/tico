package main

import (
	"fmt"
	"os"

	"tico/internal/dbus"
	"tico/internal/silverlink"
	"tico/internal/tifile"
)

const usage = `Usage:
  tico probe          Check calculator readiness via USB SilverLink
  tico info FILE      Validate a TI-68k program offline
  tico send FILE      Send one program or function (may overwrite the same name)`

func run(args []string) error {
	var p tifile.Program
	switch {
	case len(args) == 0 || len(args) == 1 && (args[0] == "--help" || args[0] == "-h"):
		fmt.Println(usage)
		return nil
	case len(args) == 2 && (args[0] == "info" || args[0] == "send"):
		var err error
		p, err = tifile.Load(args[1])
		if err != nil {
			return fmt.Errorf("%s: %w", args[1], err)
		}
		fmt.Printf("%s • %s • %s • %d bytes\n", p.Name, p.Model, p.Kind, len(p.Data))
		if args[0] == "info" {
			return nil
		}
	case len(args) == 1 && args[0] == "probe":
	default:
		return fmt.Errorf("%s", usage)
	}
	c, err := silverlink.Open()
	if err != nil {
		return err
	}
	defer c.Close()
	l := dbus.New(c)
	if err := l.Probe(); err != nil {
		return fmt.Errorf("readiness check: %w", err)
	}
	family := "Voyage 200 / TI-92 Plus"
	if l.ID() == 0x98 {
		family = "TI-89 family"
	}
	if args[0] == "probe" {
		fmt.Printf("%s ready via SilverLink (ID %02x)\n", family, l.ID())
		return nil
	}
	if (p.Model == "TI-89") != (l.ID() == 0x98) {
		return fmt.Errorf("file targets %s, connected to %s", p.Model, family)
	}
	if err := l.Send(p); err != nil {
		return err
	}
	fmt.Println("Sent", p.Name)
	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "tico:", err)
		os.Exit(1)
	}
}
