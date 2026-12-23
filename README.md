# tico

Send a program or function from your Mac to a TI Voyage 200 over a TI-GRAPH LINK USB (SilverLink) cable. You can use tico from the terminal without installing TI Connect or TiLP.

**Prototype status** — The connection check works on real hardware. Program transfers have only been tested in simulation.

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

Check the folder and name shown by `info` before sending. **A matching variable on the calculator may be overwritten without a prompt.**

```sh
./tico send hello.v2p
```

Use one TI-BASIC program (`.v2p`), function (`.v2f`) or assembly program (`.v2z`) at a time. Plain text and grouped files are unsupported. TI-89 and TI-92 Plus support over SilverLink is experimental.

If a send fails after data transmission starts, check the destination in VAR-LINK before retrying. The calculator may have stored the variable even if tico missed the final acknowledgment. tico does not automatically retry transfers.
