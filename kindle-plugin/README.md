# NovelCheck plugin for KOReader

NovelCheck inside [KOReader](https://koreader.rocks), on a Kindle, a Kobo or another device that runs it: the books you are
reading on any of your readers and how far you are, the next one in the series, your **Nightstand** with one-tap downloads,
the library with its spice levels, and your reading, highlights and backups sent to NovelCheck. It looks and works like the
Kindle app and the Xteink app.

## Install

1. In NovelCheck open **Kindle > Setup** and press **Download the plugin**. The zip is already connected to your account. Keep
   it private: it holds your sync code.
2. Unzip it and copy the folder `novelcheck.koplugin` (the one with `main.lua` in it) into KOReader's plugins folder:
   - Kindle: `/mnt/us/koreader/plugins/`
   - Kobo: `/mnt/onboard/.adds/koreader/plugins/`
   - Android: `<koreader folder>/plugins/`
3. Restart KOReader. On a Kindle its own Restart only closes it: open it again from KUAL.
4. KOReader asks **Set up NovelCheck sync?** Tap **Set up**. This points KOReader's Progress sync and Reading statistics at
   NovelCheck, so there is no server or cloud storage to add by hand. It is also under **More > Settings > Set up**.

With the folder from this repository instead of the zip, open **More > Settings > Connect…** and fill in the address of your
NovelCheck (like `https://novelcheck.example.com`), your username and your sync code (in NovelCheck: **Kindle > Setup >
KOReader setup**, under Reading sync). Two more boxes are optional: a **backup address**, tried when the first can't be
reached, and a **home address**, used first when the e-reader is on the home network.

## The window

Tap NovelCheck's icon, a book with a check mark, in KOReader's top bar. It is there in the file browser and in a book. Five
buttons at the bottom are always the same:

- **Reading:** the books you are reading on any reader, with how far you are and where you read last. Tap one to go on reading
  it; hold it for its page. Below are the next book in the series and the first books of your Nightstand.
- **Nightstand:** all of it. **Download** brings a book here, and **Download all … that are not here** at the top the rest.
  A book you download anywhere in the window goes on your Nightstand.
- **New:** the newest books in the library.
- **Search:** words of a title or an author. **Not here? Look it up online** finds a book the library doesn't have, and
  NovelCheck rates it, which can take a minute. A kid needs a parent's OK for this (the AI features switch).
- **More:** everything else, see below.

Swipe sideways or use the page keys for the next page. **‹** goes back, and **✕** or a swipe down closes the window. A list
shows what it had the last time at once, also without Wi-Fi, and then what is new.

**A book's page** has its cover, spice level, why it has that level, what it is about and what it contains, with **Download** or
**Open**, **Add to Nightstand**, and **Request the ebook** or **the audiobook** (the family wishlist) for what the library
doesn't have.

**The series in order** opens from a book's series. It lists all its books with the number to read them by, novellas and
sequel series included, and says which one comes next. Books that the library doesn't have are gray, with **Request** to put
them on the wishlist.

Books are saved in a **NovelCheck** folder in KOReader's home folder. The content rules on your account apply here as
everywhere else.

If the icon can't be added, or you keep your own order of KOReader's top menu that leaves it out, the same things are in a
**NovelCheck** entry in the Tools tab (the wrench).

## More

Three tabs at the top.

**Device:**

- **Finish this book…** (while a book is open) marks it finished in NovelCheck and KOReader, with stars if you like. The same
  window comes by itself at the end of a book, and where the story ends when a sample of another book follows. It asks a parent
  whether the AI's spice level was right (the answer is kept in NovelCheck; the book keeps its level). It then offers the next
  book of the series, or to ask for it when the library doesn't have it.
- **On this Kindle** (**On this device** elsewhere): the books here with your progress. Tap one to open or delete it.
- **Sync now** does what NovelCheck asked this e-reader to do, and sends its books, highlights and reading statistics.
- **Back up now**, see below. **Restore from NovelCheck…** brings back files that are missing here from the backup. It never
  replaces a file.
- **Organize:** move your books into one folder (only books the backup has; **Undo the last move** puts them back), and show
  your library's titles and authors instead of the ones in the files (only what is shown changes).
- **Free up space:** delete finished books, or the error reports that the Kindle's own software leaves in its top folder
  (names with `_crash_` in them). Both ask first.

**Books:** **Discover**, **Collections**, **Want to read** (your Hardcover shelf) and **Free books**.

**Settings:**

- **Set up**, **Connect…** and **Device name…** (what NovelCheck calls this device).
- **Automatic jobs**, see below. **Stop current job** ends the one that is running. When KOReader froze or crashed while they ran,
  all of them are paused for a week, so a job can't freeze the e-reader at every start. The first screen says so, and the log goes
  to NovelCheck. **Automatic jobs > Resume now** starts them at once, and so does a new version of the plugin. Closing KOReader is
  fine.
- **Update** shows the version and looks for a newer one now. **About** has the version too.
- **Install the Kindle app:** NovelCheck without KOReader, for a jailbroken Kindle with KindleForge.
- **Developer tools**, see "If something goes wrong".

## What it does by itself

When the e-reader gets online, at most every 6 hours; each has a switch under **Automatic jobs**:

- **Report books:** names, titles, formats, sizes and fingerprints of the books here, never folder names. They join your
  Nightstand, unless you switch that off under **Kindle > Setup**. **Match books on my e-readers** there lists the ones that
  NovelCheck can't match by itself.
- **Highlights:** what you highlighted and the notes you wrote, for **My highlights** on the book's page in NovelCheck.
- **Daily backup**, only on the charger.
- **Delete crash logs**.
- **Ask for stars at the end** of a book.
- **Install updates** of the plugin, see "Updating".
- **Download Nightstand** and **Reading stats** are off until you switch them on.

Each time it connects, at most every 15 minutes, it also does what was asked for in NovelCheck (**Kindle > Ask this Kindle
to…**): back up, tidy, delete or move books, download books and more. It reports each one back. It only deletes books that
NovelCheck has a copy of.

When a book has left the device, the plugin asks what to do with it in NovelCheck: keep it, remove it from your library, or
remove it and ask for it to be deleted (the main admin decides). Its rating stays either way.

## Back up

**Back up now** copies the storage you see over USB to NovelCheck: KOReader with its plugins, settings, reading progress,
highlights and statistics, other launchers, fonts, dictionaries and your books. Hidden and system folders, caches and update
files are left out. So are the books that the library has in the same format: the backup notes them, and a restore takes them
from the library. A book the library doesn't have is added to it, unless it is locked or may be there under another name (then
an admin decides). Files are copied as they are; nothing is unlocked or changed.

The plugin keeps a note of the last backup and only asks about files that are new or changed; once a week it compares every
file. If the connection drops, it goes on the next time.

For a new or reset Kindle (jailbroken, KOReader not needed first): in NovelCheck open **Admin > E-readers & Delivery >
E-reader backups**, download the ZIP with everything, and unzip it into the top folder of the Kindle over USB. The Kindle's own
system and your Amazon account are not part of the backup.

## Updating

The plugin installs new versions by itself. It fetches one from NovelCheck (or from GitHub, when that has a newer one your
NovelCheck can work with) in the background, compares every file with its checksum, and tries whether it loads. The new version
starts the next time KOReader starts, and says so once. **More > Settings > Update** does the same at once and asks to restart
KOReader. With **Automatic jobs > Install updates** off, the plugin only mentions a new version, once.

A new version is on trial until it has asked NovelCheck for the next one. When KOReader crashes or freezes three times before
that, or 30 starts go by without an answer, the version before it runs again and the log goes to NovelCheck. It isn't fetched
again by itself then, but the next one is.

Each version stands in a folder of its own inside `novelcheck.koplugin`, named after it. The files the plugin was installed with
are never changed: to go back to them by hand, delete those folders. If that doesn't help, copy the folder from **Download the
plugin** over USB again.

A plugin older than 1.84.0 can't do this yet. Tap **More > Settings > Update** there once and restart KOReader.

## If something goes wrong

- The messages say what failed. "Wrong username or sync code" means a typo in those two boxes. "Could not reach NovelCheck"
  with a number or text is the address or the network.
- **More > Settings > Developer tools:** **Run self-test** checks the connection, the sign-in and the plugin's files. **View
  log** shows taps, requests and errors (times in UTC). **Send log to NovelCheck** and **Send log with a note…** send it to
  whoever looks after NovelCheck; your sync code is never in it. After an error the log goes by itself, at most every ten
  minutes; **Send errors automatically** switches that off.
- NovelCheck isn't in KOReader at all: look for `LOAD_ERROR.txt` in the plugin's folder, or send KOReader's `crash.log`.
