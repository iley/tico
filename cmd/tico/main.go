package main

import (
	"fmt"
	"io"
	"os"
	"time"

	"tico/internal/dbus"
	"tico/internal/silverlink"
	"tico/internal/tifile"
)

const usage = `Usage:
  tico probe                   Check calculator readiness via USB SilverLink
  tico info FILE               Validate a TI-68k program offline
  tico send [--overwrite] FILE Send and verify one program or function
  tico verify FILE             Compare the stored variable with the file
  tico ls [FOLDER]             List folders or the contents of one folder
  tico rm NAME                 Confirm and delete one variable (default folder main)
  tico device                  Show calculator versions and battery status
  tico screenshot FILE         Save the display as a new PNG file
  tico key KEY                 Press one key (e.g. ENTER, ESC, LEFT, F1)
  tico run NAME [ARG ...]      Clear Home and enter a call with numeric arguments
  tico clock [--sync]          Read the clock or set it to local time`

type command func(*dbus.Link) error

// Validate all arguments before opening the cable. Offline commands finish here.
func prepare(args []string, in io.Reader, out io.Writer) (command, error) {
	if len(args) == 0 || len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		_, err := fmt.Fprintln(out, usage)
		return nil, err
	}
	name, args := args[0], args[1:]
	switch name {
	case "probe":
		if len(args) == 0 {
			return func(l *dbus.Link) error {
				_, err := fmt.Fprintf(out, "%s ready via SilverLink (ID %02x)\n", family(l), l.ID())
				return err
			}, nil
		}
	case "ls":
		if len(args) <= 1 {
			folder := ""
			if len(args) == 1 {
				folder = args[0]
				if !tifile.ValidName(folder) {
					return nil, fmt.Errorf("invalid folder %q", folder)
				}
			}
			return func(l *dbus.Link) error { return list(l, folder, out) }, nil
		}
	case "rm":
		if len(args) == 1 {
			path, err := dbus.VariablePath(args[0])
			if err != nil {
				return nil, err
			}
			return func(l *dbus.Link) error { return remove(l, path, in, out) }, nil
		}
	case "device":
		if len(args) == 0 {
			return func(l *dbus.Link) error { return device(l, out) }, nil
		}
	case "screenshot":
		if len(args) == 1 && args[0] != "" {
			return func(l *dbus.Link) error { return screenshot(l, args[0]) }, nil
		}
	case "key", "run":
		if len(args) == 0 || name == "key" && len(args) != 1 {
			break
		}
		var keys dbus.Keys
		var err error
		if name == "key" {
			keys, err = dbus.Key(args[0])
		} else {
			keys, err = dbus.Run(args[0], args[1:])
		}
		if err != nil {
			return nil, err
		}
		return func(l *dbus.Link) error { return l.SendKeys(keys) }, nil
	case "clock":
		if len(args) == 0 || len(args) == 1 && args[0] == "--sync" {
			return func(l *dbus.Link) error { return clock(l, len(args) == 1, out) }, nil
		}
	case "info", "send", "verify":
		overwrite := name == "send" && len(args) == 2 && args[0] == "--overwrite"
		if overwrite {
			args = args[1:]
		}
		if len(args) != 1 {
			break
		}
		p, err := tifile.Load(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", args[0], err)
		}
		fmt.Fprintf(out, "%s • %s • %s • %d bytes\n", p.Name, p.Model, p.Kind, len(p.Data))
		if name == "info" {
			return nil, nil
		}
		return func(l *dbus.Link) error {
			if (p.Model == "TI-89") != (l.ID() == 0x98) {
				return fmt.Errorf("file targets %s, connected to %s", p.Model, family(l))
			}
			if name == "send" {
				if err := send(l, p, overwrite); err != nil {
					return err
				}
				fmt.Fprintln(out, "Sent and verified", p.Name)
			} else {
				if err := l.Verify(p); err != nil {
					return fmt.Errorf("verifying %s: %w", p.Name, err)
				}
				fmt.Fprintln(out, "Verified", p.Name)
			}
			return nil
		}, nil
	}
	return nil, fmt.Errorf("%s", usage)
}

func family(l *dbus.Link) string {
	if l.ID() == 0x98 {
		return "TI-89 family"
	}
	return "Voyage 200 / TI-92 Plus"
}

func clock(l *dbus.Link, sync bool, out io.Writer) error {
	if sync {
		now := time.Now()
		if err := l.SetClock(now); err != nil {
			return fmt.Errorf("setting clock: %w", err)
		}
		_, err := fmt.Fprintln(out, "Sent local time", now.Format(time.DateTime))
		return err
	}
	t, err := l.Clock()
	if err != nil {
		return fmt.Errorf("reading clock: %w", err)
	}
	_, err = fmt.Fprintln(out, t.Format(time.DateTime))
	return err
}

func run(args []string) error {
	cmd, err := prepare(args, os.Stdin, os.Stdout)
	if err != nil || cmd == nil {
		return err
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
	return cmd(l)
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
	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "tico:", err)
		os.Exit(1)
	}
}
