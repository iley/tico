package main

import (
	"fmt"
	"os"
	"time"

	"tico/internal/dbus"
	"tico/internal/silverlink"
	"tico/internal/tifile"
)

const usage = `Usage:
  tico probe          Check calculator readiness via USB SilverLink
  tico info FILE      Validate a TI-68k program offline
  tico send [--overwrite] FILE  Send and verify one program or function
  tico verify FILE     Compare the stored variable with the file`

func run(args []string) error {
	var p tifile.Program
	overwrite := len(args) == 3 && args[0] == "send" && args[1] == "--overwrite"
	if overwrite {
		args = []string{"send", args[2]}
	}
	switch {
	case len(args) == 0 || len(args) == 1 && (args[0] == "--help" || args[0] == "-h"):
		fmt.Println(usage)
		return nil
	case len(args) == 2 && (args[0] == "info" || args[0] == "send" || args[0] == "verify"):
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
	if os.Getenv("TICO_TRACE") == "1" {
		l.Trace = os.Stderr
	}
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
	if args[0] == "verify" {
		if err := l.Verify(p); err != nil {
			return fmt.Errorf("verifying %s: %w", p.Name, err)
		}
		fmt.Println("Verified", p.Name)
		return nil
	}
	return send(l, p, overwrite)
}

func send(l *dbus.Link, p tifile.Program, overwrite bool) error {
	exists, err := l.Exists(p.Name)
	if err != nil {
		return fmt.Errorf("checking destination: %w", err)
	}
	if exists && !overwrite {
		return fmt.Errorf("%s already exists, use send --overwrite only to replace it", p.Name)
	}
	// Allow AMS to finish the directory exchange before the next request.
	time.Sleep(250 * time.Millisecond)
	if err := l.Send(p); err != nil {
		return err
	}
	time.Sleep(250 * time.Millisecond)
	if err := l.Verify(p); err != nil {
		return fmt.Errorf("sent %s but verification failed: %w (check before retrying)", p.Name, err)
	}
	fmt.Println("Sent and verified", p.Name)
	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "tico:", err)
		os.Exit(1)
	}
}
