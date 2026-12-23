# tico

Send a program or function from your Mac to a TI Voyage 200 over a TI-GRAPH LINK USB (SilverLink) cable. You can use tico from the terminal without installing TI Connect or TiLP.

**Hardware testing** — Verified on a Voyage 200 with BASIC programs up to 65,500 bytes, a function, a minimal assembly program, and archived and locked BASIC programs. A duplicate send stopped before writing. Explicit replacement and physical disconnects during a write remain untested. These checks cover storage, not execution.

## Build on macOS

With Homebrew and Xcode Command Line Tools installed, run these commands from the project directory.

```sh
brew install go libusb
go build ./cmd/tico
```

## Send a program

Connect the SilverLink to the calculator’s round 2.5 mm port, close other link software and return to the calculator’s Home screen.

```sh
./tico probe            # Check the connection
./tico info hello.v2p   # Check the file and show its destination offline
```

Check the folder and name shown by `info` before sending. The folder must already exist. By default, tico checks the folder and refuses to replace an existing variable of any type.

```sh
./tico send hello.v2p
```

A successful send includes a byte-for-byte comparison with the stored variable. For locked BASIC programs and functions, tico allows the calculator to set the [documented lock bit](https://isa.umh.es/calc/TI/TI89-92SDK/sdk8992pguide.pdf#page=199). It also checks requested lock and archive attributes in the calculator directory. You can repeat the comparison without writing anything. Do this before editing or running the program, since the calculator may change its stored representation.

```sh
./tico verify hello.v2p
```

**Only use `./tico send --overwrite hello.v2p` if you intend to replace the destination.** This skips the duplicate-name refusal without another prompt. If tico cannot check the directory, it stops even with `--overwrite`.

Use one TI-BASIC program (`.v2p`), function (`.v2f`) or assembly program (`.v2z`) at a time. Plain text and grouped files are unsupported. TI-89 and TI-92 Plus support over SilverLink is experimental.

If a send fails after data transmission starts, try `tico verify FILE` or check the destination in VAR-LINK before retrying. The calculator may have stored the variable even if tico missed the final acknowledgment. tico does not automatically retry transfers. After a USB timeout or stall, tico attempts to clear both SilverLink endpoints. Return to Home and run `tico probe` before verifying. If the probe still fails, reconnect the cable.

For troubleshooting, set `TICO_TRACE=1` to print packet headers to standard error. The trace omits variable contents.
