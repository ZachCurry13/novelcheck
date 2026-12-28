# The NovelCheck app for Xteink readers

An "Ink App" for the reader's own firmware. NovelCheck builds it as one `.xtapp` file per person, with the sign-in inside (`Package` in `embed.go`), so keep such a file private. `go run ./cmd/xteinkpack <folder>` writes a general copy that asks for the address, name and password once.

- `app/` is the app, in Lua. `embed.go` joins the files into two: the app (`main.lua` and everything else), and its sleep screen (`lock.lua` with the few modules it needs). The reader runs the sleep screen without the app around it.
- `pack.go` writes the package. The format, and what an app may call, come from open-source projects: the maker's own documents are by invitation only. Nothing here is copied from the maker.
- **Raise `Version` in `embed.go` whenever a file here changes** after a release, and set `appHash` in `embed_test.go`. A reader is only offered a higher version.

## What to know about the firmware

- An app runs only while it is open, or as the sleep screen. It gets about 1 MB of memory, 32-bit whole numbers, one request at a time, and is closed when one step keeps the reader waiting too long. How long that is isn't known: on a real X4 Pro steps of 1.6 seconds, and one of 4, went well; saving a growing list some fifty times in one step did not. So a long piece of work rests in between (`J.pause` and `J.rest` in `job.lua`).
- **Requests:** `timeout_ms` has to be a whole number from 1000 to 60000, else the request is refused at once. An answer kept in memory may have 131072 bytes, one saved to a file 8 MB, so `card.lua` fetches a book in parts. A request that runs out of time in the middle ends with its status and the error `timeout`. A real X4 Pro got about 0.3 MB a second, and needed some 3 seconds for each book on top.
- **Opening a book:** `system:open('book')` takes the reader's own number, and its library lists a book only after it was opened there once. `system:open('file')` is only known to take a file from the app's own folder, so `open.lua` moves a new download there first. What the reader does with that folder when the app is deleted isn't known; NovelCheck has all of these books.
- **The sleep screen** runs in sessions of some 15 seconds: one when the reader goes to sleep, later ones by a timer. At the lock, `lock.lua` draws once and is done, without asking the server. An earlier version sent something there and then drew again, and a real reader could not be unlocked for a while after it. Why is not known; sleep screens of other projects that only draw don't do that. If there is news, `lock.lua` asks for a session some minutes later and sends it there.
  - The timer goes by the clock, not by the lock: the next session comes when the time of day is a multiple of the interval (30 to 3600 seconds with `set_interval`; every lock starts with the manifest's again). `wake` picks an interval that fits.
  - Wi-Fi is there in the first session, then again when `net_interval_sec` has passed since the last session that had it, but not with a low battery or after three failed connections. By another project's tests on a real X4, 180 seconds for both intervals works, and 600 with 180 ran no session at all.
  - A session may end at any moment, so `lock.lua` writes down what matters before it asks the server.
  - The reader shows the sleep screen only if the person agreed, and if its own setting Display → Off wallpaper is on Default, which an app can't see.
- **The reader's own lists** can take seconds, so `reader.lua` rests between them. Seen on a real X4 Pro: `library` refuses a `sort` or a `limit` it doesn't like with `invalid_argument`, and answers `{ books, total }` to `status = 'unread', limit = 20`. `reader.lua` asks for more first and comes down to that. That `offset` turns the pages is not confirmed.
- **Folders:** an app gets the reader's shared folders by name. On a real X4 Pro, Downloads, Documents, Public, Pictures and Music take a file. Pushed Books, Pushed Images, Pushed Fonts and Fonts can only be read. By other projects' notes, only Downloads, Documents and Public can have folders inside them. `folders.lua` offers what takes a file.
- **Pictures:** JPEG only, to be safe. A few may be held at once, so lists show no covers and `covers.lua` lets go of its pictures when it closes.
- **The home screen** opens when the reader starts, wakes or leaves a book. There, Back is the reader's own menu if the app doesn't use it, and a button on the first screen opens it too. The key under an X4 Pro's screen is Back; what a tap on it does is set in the reader's own settings under Buttons.
- Only GET and POST are used: one firmware never answered a PUT.
- `api` in `manifest.json` is the oldest app interface that will do. The sleep screen (`lockscreen`) and the button in a book's menu (`reader_actions`) need the one written there. A reader with an older firmware refuses the file, and the version it has goes on working.
- An app can't install a package. A sync fetches a new version (`update.lua`), and a button hands it to the reader if `can_open` says that the firmware opens an app file for an app. If not, as on a real X4 Pro, or if that didn't lead to the installer, it shows the steps by hand: All Files, the folder, the file, OK.
- The firmware tells an app how far a book is in whole percent, how long it was read on which day, and which day it was last read. The exact page, bookmarks and what is marked in the book itself only travel with the reader's own sync (`internal/api/readersync.go`), which an app can't start.

## Backup and restore

`backup.lua` copies what is in the shared folders to NovelCheck, once a day, in pieces that go on where they stopped. It leaves out books that came from NovelCheck, which has them, and NovelCheck's own installation files, which hold the sign-in. The firmware gives no change times, so files up to 64 KB are compared by their text and larger ones by their size. `sums.json` is the note of the last backup: NovelCheck is only asked about files that differ from it, and about all of them once a week or when it has lost its copies. Books the library has in the same format are noted there and not copied. With them go the app's settings, a year of reading times and the list of downloaded books. `restore.lua` brings back what is missing and downloads those books again. A reader that never made a backup, but has one under its name in NovelCheck, is asked first: a new backup replaces the settings and the list.

## Problems

`trouble.lua` keeps what went wrong and sends it with the next sync: the error, what the app was doing, its last steps, the app and firmware version. `check.lua` tests the reader once for every app and firmware version, and when someone asks for it. Both arrive as e-reader reports in NovelCheck (`/plugin/debug`), with the last lines of the sleep screen, and what the reader's own sync asks for is noted by `internal/api/synctrace.go`. An access key that may read the server's errors gets all of it with `GET /api/admin/diagnostics?logs=1`.

## Tests

`go test ./xteink-app` checks the package. `go test ./internal/api -run Xteink` uses the app like a person would, against a real NovelCheck test server: `testdata/reader.lua` stands in for the reader (`canvas.lua` for its screen, `lockscreen.lua` for a sleep session), and the other scripts there tap through the screens. It needs Linux with Lua 5.5 (it also takes 5.4, not tried) and is skipped without it, so also on GitHub. Set `XTEINK_PICS` to a folder to get a picture (SVG) of each screen.

The stand-in only does what is publicly known about the firmware, so a pass doesn't prove that a real reader takes it. Its letters are as wide as they were measured on a photo of a real one; a text that fits there should fit on the reader.
