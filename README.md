# tico

Inspect a TI Voyage 200, send programs and functions, and control the calculator from your Mac over a TI-GRAPH LINK USB (SilverLink) cable. You can use tico from the terminal without installing TI Connect or TiLP.

**Hardware testing** — Verified on a Voyage 200 with BASIC programs up to 65,500 bytes, a function, a minimal assembly program, and archived and locked BASIC programs. A duplicate send stopped before writing. Explicit replacement and physical disconnects during a write remain untested. These checks cover storage, not execution.

## Build on macOS

With Homebrew and Xcode Command Line Tools installed, run these commands from the project directory.

```sh
brew install go libusb
go build ./cmd/tico
```

## Inspect the calculator

Connect the SilverLink to the calculator’s round 2.5 mm port, close other link software and turn the calculator on. Each online command checks readiness first. A busy calculator may refuse a request.

```sh
./tico probe                  # Check the connection
./tico ls                     # List folders
./tico ls main                # Show names, types, byte sizes and storage attributes
./tico device                 # Show model, versions, battery status and language IDs
./tico screenshot screen.png  # Save the current display to a new PNG file
./tico clock                  # Read the calculator's date and time
./tico clock --sync           # Set it to the Mac's local time
```

Screenshots capture the 240 × 128 monochrome display. tico refuses to replace an existing file. Voyage 200 AMS 3.10 can report an incorrect screen checksum. For Voyage 200 and TI-92 Plus captures, tico accepts a complete 3,840-byte frame in that case and logs the mismatch with `TICO_TRACE=1`. Inspect the PNG for visual errors. Directory listings escape non-ASCII names and show unknown types and attributes in hexadecimal.

Clock sync preserves the calculator’s date and time display formats. Run `./tico clock` to check the result.

Screenshots, device information, clock reading and clock sync were tested on a Voyage 200 running AMS 3.10. Listing a folder and sending the Home key also worked. Program launch has only been tested with simulated replies.

## Delete a variable

**Deletion is permanent.** Save a copy first. Use one variable name, optionally qualified with a folder. Both `games/demo` and `'games\demo'` work. Quote backslashes in the shell.

```sh
./tico rm hello          # Targets main\hello
./tico rm games/demo     # Targets games\demo
```

Check the displayed path, type, size and storage attribute. Enter `y` or `yes` to confirm. Press Enter or type `n` to cancel. tico refuses folders, Flash applications and unknown types.

tico rechecks the directory entry before deleting and verifies that the name is gone afterward. Avoid editing the variable during confirmation. A replacement with identical directory metadata is indistinguishable. If the link fails, check `./tico ls FOLDER` before retrying. tico never retries deletion automatically.

Deletion was verified on a Voyage 200 running AMS 3.10 with an unlocked BASIC program and function.

## Remote control

```sh
./tico run hello             # Enter main\hello() on the Home screen
./tico run games/demo -2 0.5
./tico key ENTER             # Send a single keypress
```

**Save any unfinished input first.** `run` goes to Home, presses CLEAR twice, types the call and presses ENTER. The default folder is `main`. Use `folder/name` or quote `'folder\name'` in the shell. Pass decimal arguments separated by spaces. The full call can contain up to 255 characters.

`key` accepts a single printable ASCII character or a case-insensitive key name. Supported names are `ENTER`, `ESC`, `CLEAR`, `HOME`, `DELETE`, `SPACE`, `MODE`, `LEFT`, `RIGHT`, `UP`, `DOWN`, `NEG` (unary minus) and `F1` through `F8`.

The current screen determines what a key does. A successful command confirms receipt of the keys. Check the display to see whether the program ran, especially before retrying an interrupted command.

## Supported files

Use one TI-BASIC program (`.v2p`), function (`.v2f`) or assembly program (`.v2z`) at a time. Plain text and grouped files are unsupported. TI-89 and TI-92 Plus support over SilverLink is experimental.

- The variable data size shown by `info` must be at most 65,531 bytes. This excludes the file container.
- Folder and variable names must each start with an ASCII letter and contain up to eight ASCII letters, digits or underscores. An empty folder field defaults to `main`.

## Send a program

Return to the calculator’s Home screen before sending.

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

## Troubleshooting

If a send fails after data transmission starts, the calculator may already have stored the variable. tico never retries a transfer automatically.

1. Return to Home and run `./tico probe`. After a USB timeout or stall, tico attempts to clear both SilverLink endpoints. If the probe still fails, reconnect the cable and probe again.
2. Run `./tico verify hello.v2p` with the original file. If it succeeds, there’s no need to resend.
3. If verification fails, inspect the destination in VAR-LINK before retrying. Even a changed blank line in a BASIC program can cause a mismatch.

Run `TICO_TRACE=1 ./tico probe` to print packet headers to standard error. Tracing works with every online command. The trace omits variable contents and masks outgoing key codes.
