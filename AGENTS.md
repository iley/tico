# Working on tico

tico is a Go CLI for sending programs to the TI Voyage 200 over SilverLink. Readiness, duplicate refusal and verified BASIC, function and assembly sends work on a Voyage 200. Use a disposable program with a fresh variable name for any requested hardware transfer test.

## Code map

- `cmd/tico` handles CLI arguments, output, calculator compatibility and the send sequence. It checks the destination before calling `Link.Send` and calls `Link.Verify` afterward.
- `internal/tifile` reads and validates single-variable TI-68k files.
- `internal/dbus` implements TI’s link protocol over `io.ReadWriter`. `protocol.go` handles packet framing and sends. `receive.go` handles directory lookups and read-back, including the lock bit AMS sets on BASIC programs.
- `internal/silverlink` handles USB through cgo and libusb.
- For protocol details, see [TiLP libraries](https://github.com/debrouxl/tilibs/tree/6dba390e7390c4b98ae96287b39a3971c331fbef), especially `calc_9x.cc`, `cmd68k.cc`, `dbus_pkt.cc`, `files9x.cc` and `linux/link_usb1.cc`.

## Workflow

- Keep README.md current for users and AGENTS.md current for contributors.
- Format changed Go files with `gofmt`. Run `go test ./...`, `go vet ./...` and `go build ./cmd/tico` from the repository root.
- Review the diff and commit your changes after every completed task. Leave unrelated edits untouched.

## Verifying sends

For a requested hardware test, use the default directory check and a fresh name. Record the calculator model, OS version if known, file size, CLI result and cleanup path. After a failed final acknowledgment, run `./tico probe` and then `./tico verify FILE` with the original file before considering a retry. Confirm a successful probe between transfers.

Hardware testing covered a simulated loss of the final acknowledgment on the Mac. Physical disconnection during a write, explicit replacement and extended stress testing remain untested.
