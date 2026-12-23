# Potential tico features

These commands are ideas for the Voyage 200 over SilverLink. None are implemented yet.

## Start with read-only commands

- `tico ls [folder]` could list folders and show each variable’s name, type, size, and lock or archive status. The duplicate check already reads a folder’s directory.
- `tico device` could report the model, OS and boot versions, hardware revision, language, and battery status (good or low).
- `tico screenshot screen.png` could save the 240 × 128 monochrome display as a PNG. Each capture needs just 3,840 bytes of pixel data.

## Run and inspect programs

`tico key ENTER` could send a single keypress. Building on that, `tico run hello` could return to Home, type `hello()`, and press Enter. It could also accept program arguments.

A script could launch a program, send keypresses, and capture the resulting screen for a visual check. The calculator’s current screen affects how it interprets keystrokes. Acknowledgments alone can’t confirm that a program ran successfully.

## Other useful commands

| Proposed command | Purpose |
| --- | --- |
| `tico clock` | Read the calculator clock. Add `--sync` to set it from the Mac. |
| `tico get hello` | Save one variable to a local TI file. |
| `tico backup` | Save user variables while preserving their folder structure. |
| `tico rm hello` | Delete a variable after confirming its full path. |
| `tico mkdir games` | Create a folder. TiLP does this by writing and then deleting a temporary variable. |

See [TiLP’s Voyage 200 implementation](https://github.com/debrouxl/tilibs/blob/6dba390e7390c4b98ae96287b39a3971c331fbef/libticalcs/trunk/src/calc_9x.cc) for protocol details.
