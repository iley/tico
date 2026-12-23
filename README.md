# tico

Send a single program or function to a Voyage 200 through a TI-GRAPH LINK USB (SilverLink, 0451:e001) cable. The calculator end connects to the round 2.5 mm link port.

## Build on macOS

With Xcode Command Line Tools installed, run the following in this directory.

```sh
brew install go libusb
go build .
```

Go 1.22 or newer and cgo are required. Keep libusb installed. The binary links to it dynamically. No TiLP or TI Connect installation is needed.

## Transfer

Close other link software, turn on the calculator and return to the Home screen.

```sh
./tico probe
./tico info hello.v2p
./tico send hello.v2p
```

Use `info` offline to check the destination. The folder and name come from the file, with an empty folder mapped to `main`. **Sending may overwrite a variable with the same name without prompting.** Back it up first. If the link fails after sending data, check the calculator before retrying.

## Scope

- Single TI-BASIC programs, functions and assembly programs in calculator file format (.v2p, .v2f, .v2z). Plain text source needs conversion first.
- Experimental TI-92 Plus (.9xp, .9xf, .9xz) and TI-89 family (.89p, .89f, .89z) support over SilverLink. The Voyage 200 and TI-92 Plus share a link ID. Check program compatibility yourself, especially for assembly.
- Folder and variable names must start with an ASCII letter and contain up to eight letters, digits or underscores. Maximum variable size is 65,531 bytes.
- No groups, backups, Flash apps, OS updates, receiving, or direct USB connections.

## Verification

Run `go test ./...` for offline file checks and a simulated D-BUS exchange. The readiness handshake was tested on a physical SilverLink with ID 0x88 from the calculator. Sending still needs a hardware test using a disposable program with a fresh name.

Protocol references from [TiLP libraries at 6dba390](https://github.com/debrouxl/tilibs/tree/6dba390e7390c4b98ae96287b39a3971c331fbef) include libticalcs (calc_9x.cc, cmd68k.cc and dbus_pkt.cc), libtifiles (files9x.cc and types68k.cc) and libticables (linux/link_usb1.cc).
