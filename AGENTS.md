# Working on tico

tico is a Go CLI for inspecting and controlling a TI Voyage 200 and sending programs over SilverLink. Readiness, duplicate refusal and verified BASIC, function and assembly sends work on a Voyage 200. Use a disposable program with a fresh variable name for any requested hardware transfer test.

## Code map

- `cmd/tico` handles CLI arguments, output, calculator compatibility and the send sequence. It checks the destination before calling `Link.Send` and calls `Link.Verify` afterward.
- `internal/tifile` reads and validates single-variable TI-68k files.
- `internal/dbus` implements TI’s link protocol over `io.ReadWriter`. `protocol.go` handles packet framing and sends. `receive.go` handles directory lookups and read-back, including the lock bit AMS sets on BASIC programs. `List` serves both `ls` and the duplicate check. `device.go` handles version and clock requests, `screen.go` decodes screen captures and `keys.go` validates and sends remote keystrokes. Keep outgoing key codes out of traces.
- `internal/silverlink` handles USB through cgo and libusb.
- For protocol details, see [TiLP libraries](https://github.com/debrouxl/tilibs/tree/6dba390e7390c4b98ae96287b39a3971c331fbef), especially `calc_9x.cc`, `cmd68k.cc`, `dbus_pkt.cc`, `files9x.cc` and `linux/link_usb1.cc`.

## Workflow

- Keep README.md current for users and AGENTS.md current for contributors.
- Format changed Go files with `gofmt`. Run `go test ./...`, `go vet ./...` and `go build ./cmd/tico` from the repository root.
- Review the diff and commit your changes after every completed task. Leave unrelated edits untouched.

## Testing calculator commands

Device information and clock read, sync and read-back worked on a Voyage 200 running AMS 3.10. Its clock response has an empty name and reports 12 bytes before padding. Screenshot capture worked on the same calculator with a mismatched checksum. Limit this exception to complete screen replies on link ID 0x88. Listing a folder and sending HOME worked on hardware. Program launch has simulated tests only. CLI tests can use `prepare` with a simulated link. Keep hardware checks explicit. `run` clears the Home input line and a key acknowledgment does not confirm program execution.

## Removing variables

`cmd/tico/remove.go` shows the full path, asks for y/N confirmation and rechecks the directory entry before calling `Link.Delete` in `internal/dbus/delete.go`. DEL must include the directory type. AMS 3.10 rejected a zero type for an unlocked BASIC program with code `05 00 21 00 00`. Require both acknowledgments and verify absence with a fresh listing. Never retry automatically. For an explicitly requested hardware deletion test, use only a disposable variable created for that test.

Voyage 200 AMS 3.10 hardware tests used disposable files and the default duplicate check. Both `main\trb9efb4` (117-byte BASIC file, 29 data bytes) and `main\tre361a4` (102-byte function file, 14 data bytes) were sent and verified. Cancelling preserved the function. Typed DEL removed both test variables and `tico ls main` confirmed cleanup.

## Verifying sends

For a requested hardware test, use the default directory check and a fresh name. Record the calculator model, OS version if known, file size, CLI result and cleanup path. After a failed final acknowledgment, run `./tico probe` and then `./tico verify FILE` with the original file before considering a retry. Confirm a successful probe between transfers.

Hardware testing covered a simulated loss of the final acknowledgment on the Mac. Physical disconnection during a write, explicit replacement and extended stress testing remain untested.
