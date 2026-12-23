# Working on tico

tico is a Go CLI for sending programs to the TI Voyage 200 over SilverLink. The readiness handshake works on hardware. Sending has only been tested in simulation. Use a disposable program with a fresh variable name for any requested hardware transfer test.

## Code map

- `cmd/tico` handles CLI arguments, output and calculator compatibility checks.
- `internal/tifile` reads and validates single-variable TI-68k files.
- `internal/dbus` implements TI’s link protocol over `io.ReadWriter`. Tests simulate calculator replies.
- `internal/silverlink` handles USB through cgo and libusb.
- For protocol details, see [TiLP libraries](https://github.com/debrouxl/tilibs/tree/6dba390e7390c4b98ae96287b39a3971c331fbef), especially `calc_9x.cc`, `cmd68k.cc`, `dbus_pkt.cc`, `files9x.cc` and `link_usb1.cc`.

## Workflow

- Keep README.md current for users and AGENTS.md current for contributors.
- Format changed Go files with `gofmt`. Run `go test ./...`, `go vet ./...` and `go build ./cmd/tico` from the repository root.
- Review the diff and commit your changes after every completed task. Leave unrelated edits untouched.

## Verifying sends

For a requested hardware test, confirm the destination is unused in VAR-LINK and matches `tico info`. Record the calculator model, OS version, file size and CLI result. Verify the destination and contents on the calculator even if the final acknowledgment fails. Check that a subsequent `tico probe` succeeds before another transfer.
