# Potential tico features

These commands are ideas for the Voyage 200 over SilverLink. None are implemented yet.

| Proposed command | Purpose |
| --- | --- |
| `tico get hello` | Save one variable to a local TI file. |
| `tico backup` | Save user variables while preserving their folder structure. |
| `tico rm hello` | Delete a variable after confirming its full path. |
| `tico mkdir games` | Create a folder. TiLP does this by writing and then deleting a temporary variable. |

See [TiLP’s Voyage 200 implementation](https://github.com/debrouxl/tilibs/blob/6dba390e7390c4b98ae96287b39a3971c331fbef/libticalcs/trunk/src/calc_9x.cc) for protocol details.
