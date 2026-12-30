# Changelog

All notable changes to NovelCheck. Newest first. Each `## [x.y.z]` section
becomes the release notes for that version and is shown in the app under
**What's new**.

## [2.1.116]

### 📚 Series
- **A book no longer drops out of its series' list.** After 2.1.115, a book of yours that Calibre has no series for could disappear from the list once Calibre was read again. It keeps its place now, and every series is gone over once more after the update.
- **✓ Read, ▶ Reading and Nightstand are in the same spot on every book** of a series: the top right of its card, not after the other labels. Long titles show in full there.

## [2.1.115]

### 📚 Series
- **English titles, in every series this time.** 2.1.114 was meant to replace the foreign titles in a series' list, but asked Hardcover for all languages in one large question, and where that failed the old titles stayed without a word. NovelCheck now asks in small questions, asks again when Hardcover doesn't answer, and says why in the server's report.
- **Every series with books that were looked up is gone over,** not only those on a Nightstand.
- **Your own books stand where they belong.** A novella from your library takes the place of the one that was looked up, also when Calibre has no series for it, or when Hardcover puts the name of the series in front of its title. It is no longer listed a second time as missing.
- There is nothing to do for it, and no need to scan the library again. With a Hardcover connection the lists put themselves right in the first half hour after the update.

### 📥 Adding books
- **A program's code is no title.** A file that calls itself "p19x0yk42s7qq3m81d" gets its title from the file's name when you add it. Books that came in under such a code before are read, and get the title their own pages print. {admin}
- **"[The Lost Logs 04.3] Low Water" is "Low Water".** The series and the number in brackets become its place in the series.
- **A book gets its series and number from the name of its file** when the library has that series and nothing else says it.
- **A novella isn't renamed to the first book of its series any more.** Some files only print the name of the series, and that is often the title of the first book. NovelCheck now leaves a book alone when its new title would be that of another book in the library. {admin}

### 🌶️ Was the spice level right?
- **NovelCheck asks once you have read a book that the AI rated:** when you finish it in NovelCheck's own reader, in the Kindle app, in KOReader or on an Xteink, and on **Home** for a month. Say yes, or tap the level you would give it. **Skip**, and it isn't asked again. {admin}
- **Your answers show how far the AI can be trusted.** They are counted under **How accurate are the ratings?**, for each AI model, and that page also asks about books you read long ago. A book keeps its level until an admin uses yours. {admin}
- **Every parent can open that page.** Home linked to it for all of them, but it only opened for admins. {admin}

### 🗂 Duplicates
- **"Remove" works for a copy with another title.** After two entries with different titles were joined into one book, NovelCheck refused to remove the extra one from Calibre and said that the Content server uses another library. {admin}

### 📱 The apps
- **KOReader plugin 1.85.0, Kindle app 1.37.0 and Xteink app 1.5.0** bring the question at the end of a book. The Kindle app updates itself when you open it. The Xteink app is fetched with a sync, and you install it from All Files. The plugin brings the new version by itself if it is at 1.84.0; an older one needs **More > Settings > Update** once.

## [2.1.114]

### 🔖 Your place in a book
- **An old place no longer takes you back.** KOReader sends the place it saved last before it asks where you are now, and NovelCheck took that for the newest one. So a book you had read further on another reader went back on the Kindle, and then on the other reader too. NovelCheck now remembers what each reader said last, and an old place stays an old place.
- Going back on purpose still works: at once on the reader you read on last, and on another one as soon as you have read about 2% there.
- **Opening a book in NovelCheck's own reader no longer moves your e-readers.** Only a turned page does. A place you read offline counts from the time you read it, not from when the phone was online again.
- This is done on the server. Nothing has to be updated on the readers for it.

### 📚 Series
- **English titles.** Hardcover names a book after its most read edition, in whatever language that is. NovelCheck now asks for the English titles, puts the wrong ones right that are listed already, and leaves out books that only exist in other languages.
- **Each book is listed once.** A novella that Calibre has under another number or series, such as 5.7, now stands at the number that Hardcover's list gives it, and is no longer listed there a second time as missing.
- **A second copy under another title is found** when both stand at one number of a series, such as "Lost Logs 12" beside "Low Water". NovelCheck joins the two by itself when their files hold the same text. Calibre keeps both, and the extra one shows under Duplicates.

### 🔎 Which book is it really?
- **"Confirm book with AI" is new on a book's page, under the title.** NovelCheck reads the first and last pages of the e-book, says which book it is, and puts that beside what Calibre has: title, author, series, ISBN and description. You tick what is right. Nothing changes before you save. Then the description, the cover, Hardcover's rating and the spice rating are looked up again under the right name. It needs the connection to Calibre's Content server to save. {admin}
- Look before you say yes: a file with several books in it can be taken for the first of them, and an AI can misread a page. {admin}
- **Many more books say what they are.** Their title is a picture, or the page with the ISBN is at the very back; NovelCheck missed both. The books it could not place before are read again by themselves.
- **A file that only calls itself "The Lost Logs # 10" gets its title from the name of the file** when you add it.
- **Descriptions fit the book.** One that belongs to another book is no longer taken, and one in another language is replaced by an English one where there is one.

### 🔄 The KOReader plugin updates itself
- **From version 1.84.0 on it brings new versions by itself**, checks every file, and starts with the new one the next time KOReader starts. If a new version doesn't work on your reader, the one before it comes back by itself, and NovelCheck gets the log.
- The switch is **More > Settings > Automatic jobs > Install updates**, and it is on. You can also turn it off from NovelCheck, under **Kindle > Ask this Kindle to…**.
- **It needs one last update by hand:** tap NovelCheck's icon in KOReader, then **More > Settings > Update**, and restart KOReader.

### 💬 Messages
- **Messages show above an open window.** When something went wrong while a window was open, the message was behind it, and on a phone you didn't see it at all.

## [2.1.113]

### 📖 One look on every reader
- **The Kindle app and NovelCheck in KOReader now look and work like the app on an Xteink.** The first screen has the books you are reading: cover, number in the series, how far you are, and on which reader you read last. Below are the next book in the series and the first books of your Nightstand. The same five buttons are always at the bottom: Reading, Nightstand, New, Search and More.
- **In KOReader, NovelCheck's icon opens a window of its own** instead of a card with menus. Tap a book you are reading to go on with it; hold it for its page. Lists show at once, also without Wi-Fi. Books download in the background, so you can go on using KOReader, and **Download all** on the Nightstand brings every book that isn't there yet.
- **A book's page in KOReader** has the cover, why the book has its spice level, what it is about and what it contains. Its series opens in the order to read it.
- **The Kindle app's lists fill the page** and don't need scrolling any more. The order and the filters are behind **Sort**.
- **More has three tabs at the top, on the Xteink too:** **Device** has what is on it, the sync, the backup, Restore and what tidies it up. **Books** has Discover, Collections, Want to read and the free books. **Settings** has the rest.

### 📥 Download and Request
- **"Get" is called "Download" now, and a book you download goes on your Nightstand.** One you have finished doesn't, and neither does a book that a restore brings back.
- **A book the library doesn't have says "Request".** A tap puts it on the wishlist, and then it says "Requested". It is there in the list of a series, on the first screen and at the end of a book.
- **A series no longer skips the books you don't have.** What comes next is the next book of the series, with Request when the library doesn't have it. The same goes for **Next up** on the web. Only novellas are left out for someone who has passed over them so far.
- This is the same in the Kindle app, in KOReader and on the Xteink.

### 🌙 The Xteink's sleep screen
- **It has much less to do before it shows.** The app keeps the cover of the book you are reading in the right size, and the reader's own lists are gone through some minutes later, when it sends your place. On a real reader these two took NovelCheck 1.6 to 2.2 seconds at every lock. The app's log now says how long it takes and what for.
- The first lock after you begin another book can still take that long. Opening NovelCheck once on the reader fetches the new cover.

### 🔄 Your place on another reader
- **The Kindle app and KOReader know how far you are on your other readers**, and say where that was.
- **Books that are on the Kindle stay "On Kindle".** After a sync, the Nightstand in the Kindle app offered them again, and "Download all" fetched them a second time.
- **A place from KOReader has the name you gave the reader**, not the one of its model.
- **The Kindle app syncs by itself every hour** when you open it, not only twice a day, so its first screen is up to date.
- **KOReader sends what is on the reader as soon as you have connected it to NovelCheck**, not with the next Wi-Fi connection.
- A book that is only in your Amazon account no longer counts as on the Kindle in Search, New, Discover and a series: **Download** shows there now.

### 🔧 Automatic jobs, backups and downloads
- **NovelCheck in KOReader no longer pauses its automatic jobs without a reason.** When KOReader was closed within five minutes after they began, or connected twice right after an update, NovelCheck took that for a freeze and paused them until someone turned them on again. That reader then sent no backup and no highlights by itself, and didn't say that there is a new version. Where that has happened, the new version starts them again.
- **After a real freeze they are paused for a week, no longer for good.** The first screen says so, NovelCheck gets the log by itself, and **More > Settings > Automatic jobs > Resume now** starts them at once.
- **The Kindle app shows the day of the last backup again.** The copy it makes while it is closed went under another name, so the app named an older day, and NovelCheck kept the same books twice.
- **A download that an Xteink can't save is tried once more**, instead of being dropped.

### 📲 How it gets on your readers
- The Kindle app (1.36.0) updates itself when you open it with Wi-Fi on. For the KOReader plugin (1.83.0) tap NovelCheck's icon, then **More > Settings > Update**, and restart KOReader.
- The Xteink app fetches its new version (1.4.0) with a sync, and the button on its first screen shows how to install it.

## [2.1.112]

### 📚 Series with novellas
- **The number on the left is the order to read in.** A novel keeps its own number, and the novellas after it count on from there: 4, 4.1, 4.2, 5. A sequel series goes on after the last novel. In a series that nothing else belongs to, every book keeps the number it has, such as 1.5.
- **Novellas stand between the novels.** For some novels Calibre only knows the year, or the day of a later edition, and then the novellas landed in the wrong place. NovelCheck now asks Hardcover when the books of your series came out. This needs somebody's Hardcover token, as the ratings do.
- **Short titles.** A series' list leaves the name of the series out of the titles: "Low Water" instead of "Tidewater: The Lost Logs 2: Low Water".
- **Books you don't have are listed too**, in their place, with "Not in your library" or the day they come out. On the web each has **Request it**, which was meant to be there before but never showed.
- **The lists complete themselves.** Once a week NovelCheck looks up at Hardcover which books there are in the series you are reading or have on your Nightstand. **Find the missing books** still does it at once, for any series.
- **A second copy of a book changes nothing about it.** When a book was in Calibre twice, the later entry could give it another title, or another number in its series. The first one counts now.
- All of this is the same on the web, in the Kindle app (1.35.0), in the KOReader plugin (1.82.0) and in the Xteink app (1.3.0).

### 🔄 Your place in a book
- **A book that Calibre moved is found again.** Calibre renames a book's folder when you correct its title or author. Since then a reader with that book got only its own place, never the newer one from another reader.
- **The server report tries it by itself.** It goes through the books that were read in the last two months and names each copy that would not open at the newest place, with the reason. {admin}

### 💾 Backups of NovelCheck's database
- **They are zipped now**, and take about a quarter of the room. Every copy is read back after it was written. The last seven are kept, as before; older ones that aren't zipped go as new ones come. {admin}
- The server report says which parts of the database take the most room. {admin}

### 📖 Calibre
- **Calibre is read soon after every update of NovelCheck**, not only at the next scheduled time. {admin}

## [2.1.111]

### 📦 Box sets
- **The books of a split box set stay.** They stand in no library of their own, so a clean-up took them for books nobody has and deleted them: the set said "Split into:" with nothing behind it, and its books were gone. After the update such sets are opened again by themselves. The sure ones are split again, the others wait for you under **Box sets**.
- **Hardcover says what is in a set.** NovelCheck looks into the set's file first, then at Hardcover's list of the series, and asks the AI last. A set without a file can be looked up too. NovelCheck only splits one by itself when it finds as many books as the title promises.
- **The first book of a set often has the set's name.** It used to be left out.
- **A book's own file goes first.** When you have a book on its own and in a set too, the one on its own is read, sent to your readers, converted and synced. When both show up as duplicates, NovelCheck suggests keeping the one with its own file.
- **The books of a set are shown where the set is.** Their covers said "Not in library", and a Library that opens on one library, on e-books or on one format didn't show them at all.

### 📥 Adding e-books
- **A file is judged by its text, not by the title inside it.** Calibre refuses a file when any book has the same title inside, whoever wrote it, and the novellas of a series often all have the name of the series there. NovelCheck now compares the text with the books it could be. The same text is not added a second time, even under another title. Another book goes in, even when Calibre says it has that title.
- **When it can't tell, it says why**, with two buttons: **Open that book** and **It's another book: add it**. Only EPUBs can be compared.
- **The file's name helps** when Hardcover isn't sure what a book is, and a book that is missing from one of your series gets its number there.
- This also goes for the folder to process, free books, books from your e-readers' backups and books brought back from Calibre's recycle bin.

### 🔖 Genres
- **Calibre's tags and Hardcover's readers count together.** Until now only one of them counted: a book with a single tag in Calibre never got Hardcover's genres, and Hardcover's short list took the place of the AI's.
- **All of Hardcover's genres are read**, not only the first six, and the first five kinds of book they name count.
- **The AI's guess only stands where neither has a genre.** The pages under Admin said different things about that.
- After the update NovelCheck looks your library up on Hardcover again by itself, books without a genre first. With a few thousand books that takes a day or two.

## [2.1.110]

### ✅ Which books you have read
- **A book you have read counts as read on every page.** Until now each page had its own idea: the Library's filter knew what Hardcover says, the series pages, challenges and suggestions did not. Now they all ask one place. It joins what you say yourself, your Kindle and other readers, the Nightstand, imported lists and Hardcover.
- **The finish day is the last day you read the book**, not the day someone noticed. A book marked as finished on an Xteink got the day of that reader's first sync, even when you had read it on a Kindle months before. These days are put right by themselves after the update.
- **A book is finished where its story ends.** Many novellas end with chapters of the next book, so your place never reached the last pages. NovelCheck now looks into the books you are past half of, and finds where the story stops.
- **A "finished" mark on an Xteink needs some reading.** Marking a book there that you never opened no longer makes it a book you have read. Books that were marked that way go back to your Nightstand.
- **Not read** in a book's window holds against your readers and Hardcover too, until you read the book after that.
- **Hardcover gets the real day.** With sending turned on, NovelCheck used to send the day of its sync. It now sends the day you finished, corrects later days it had sent for books that were finished lately, and takes a book back that you say you haven't read. A day you gave at Hardcover stays. Tested against a stand-in, not against Hardcover itself.

### 🔄 Your place in a book
- **Your place is found in more kinds of books.** Some EPUBs have their text in unusual forms, without real paragraphs for example, and another reader then got no place at all. This was checked with KOReader's own book engine, on made-up books in 22 styles. It was not tried on an Xteink.
- **A reader that only opened a book no longer hides where you are.** Opening a book for the first time counted as the newest place, at 0 percent.
- **The Xteink app says how far you are on another reader**, when that is further: on its first screen, on the book's page, and once when you open the book from the app. It can't turn to that page itself, so it says how to get there.
- **The Xteink app knows a book by its file, or by the title the reader has for it.** It used to go by NovelCheck's title only, and the title inside a file is often another one ("The Quiet Harbor - Mara Ellison", "Harbor Lights 1"). A download like that was counted twice, once at 0 percent and once with its real place, and could not be deleted from NovelCheck's web page. A book that came another way counted as not on the reader, so the lists offered to get it again.
- **The server report says why a place didn't come.** It has the last places each reader sent or asked for, with the answer. {admin}

### 📱 A new first screen for the Xteink app
- **Reading is the first tab.** It has the books you are reading, on this reader or on another one, three to a page: the cover, the number in the series, how far you are, and when you read it last. Tap a book to open it, or the name of its series for the whole list.
- **The next book of the series stands under them**, with its place in the reading order ("8 of 24"), ready to get or to open.
- **Every list says each book's number in its series**, in the Kindle app too. The Nightstand has a tab of its own, says how many books it holds, and shows more of them on a page.
- **The reader's own menu** is behind three small lines in the top corner when NovelCheck is the home screen. The wide button is gone.
- **Not seen on a real reader yet**, only on a stand-in that draws the app's screens.

### 📚 Series with novellas
- **One list, in the order to read it.** Novellas and sequel series that belong to a series ("Tidewater: The Lost Logs", "Tidewater Reborn") now stand between and after its main books, by the days the books came out. Each book says its place, such as "#4" or "The Lost Logs #2". The days come from Calibre, and from Hardcover where NovelCheck looks a series up. Without them a side series comes last. Graphic novels and other editions of the same story stay on their own.
- **The list is on your readers too**: on a book's page in KOReader (plugin 1.81.0), in the Kindle app (1.34.0) and in the Xteink app (1.2.0). It opens at the next book.
- **When you finish a book, you are asked about the next one**, novellas included, unless you have passed over them so far. A book that is already on the reader opens from there; KOReader also offers to open one it just downloaded. On the web, **Finished** on the Nightstand and the end of a book in NovelCheck's own reader name the next one.
- **A novella that ends early asks for its stars where the story ends**, in KOReader and in the Xteink app, instead of waiting for a last page you never reach.
- **Find the missing books** looks up the side series as well.

### 💾 Faster backups of your e-readers
- **A backup leaves out the books the library has.** It only notes that they were on the e-reader. A restore takes them from the library, and so does the ZIP under **E-reader backups**. A book the library has only in another format is still copied, once.
- **The e-reader keeps a note of its last backup** and asks NovelCheck only about files that are new or changed. Once a week, or when NovelCheck has lost its copies, it compares every file. This is in KOReader (plugin 1.81.0) and the Xteink app (1.2.0). The Kindle app (1.34.0) no longer reads every book from end to end just to list it.
- **A book the library doesn't have now goes into Calibre by itself**, as EPUB where Calibre can make one; the file from the e-reader stays with it. To switch this off: **Admin → E-readers & Delivery → Books on e-readers that the library doesn't have**. {admin}
- **Some wait for an admin there instead, with the reason:** a book that may be one the library has under another name, one that was removed from Calibre, one that is protected, and those of people who may not add books. PDFs stay in the backup only. This was tested against a stand-in for Calibre. {admin}

### 🔧 Smaller
- **The Xteink app asks again when a slow connection cuts off a list**, with more time. Until now it gave up and reported that as a problem.
- **The bookshelf on the Nightstand has its wall, its wooden board and its lights again.** NovelCheck's own security rules had been keeping the browser from drawing them, and with **Spines** the books had lost their colors and sizes.
- **Audiobookshelf's "can't edit books" message** now comes when the account really lacks that permission. Before, it said that the sign-in was wrong; and a server that didn't answer could be taken for missing permission. {admin}
- **Tidying titles no longer claims that Calibre's Content server and NovelCheck look at two different libraries** when a title was changed in Calibre a moment ago. NovelCheck now looks into the library folder first, and says it only when the folder really has another title. {admin}

## [2.1.109]

### 🔄 Your place in a book
- **Your place follows you between different files of one book.** Progress sync knows a book only by its file. The same book from two sources was two books to it, and so was one that Calibre had written new details into, so the place stayed on one reader. NovelCheck now knows which files are the same book and gives each reader the newest place, named the way that reader's own file names it.
- **A file that Calibre changed is recognized again.** Its fingerprint was taken only once. After this update NovelCheck looks at every book file once more in the background; it reads only a few kilobytes of each.
- **A file an Xteink got from somewhere else** is recognized once the NovelCheck app or its sleep screen has said how far that book is.
- **What it can't do:** an Xteink's own sync sends and asks for places only while you read with Wi-Fi on, and no app can set the page there. A copy with another text, a different edition for example, keeps its own place.
- **Not tried on real readers yet**, only with made-up books.

### 🔖 Nightstand
- **Books you have no longer count as "not in your library".** A file on an e-reader now finds its library book by the words in its name too: "Glass Harbor, The", "Tidewater Chronicles 2", or title and author the wrong way round. Until now such files could end up on the Nightstand as entries of their own.
- **The entries that are already there can be joined with your books.** They stand on one card at the top of the Nightstand, with ticks and **Join all**; nothing is joined by itself. The same card is under **Library → Find duplicates**. {admin}
- **Joining two entries keeps everything.** Until now the stars, highlights, bookmarks and reading times of the entry that went away were lost. They move to the book that stays.
- **A book your account's limits hide says so.** It just didn't open, and never reached an e-reader.

### 📊 Reading stats
- **Pages from an Xteink.** It counts the time, not the pages. NovelCheck now works them out from how far your place moved, and says "about". Where the place isn't known, there is still only the time.
- **An Xteink's own sync shows the name you gave the reader**, not "GanCao", the name of its firmware.

### 📚 Books and series
- **A book's window shows the right book.** Pages are kept ready and renewed in the background, and while much was going on another book's details could end up in one.
- **Find the missing books** in a series works again, and so does the notice about the next book of a series. Hardcover switched off the kind of search this used, and NovelCheck took the refusal for a bad token; the token was fine. It now uses Hardcover's own search, and takes a series only when its name and author fit. Tested against a stand-in, not against Hardcover itself.

### 🌐 Remote access
- **The Cloudflare connector keeps itself up to date** while NovelCheck runs. Once a day it looks for a newer version, checks the download, tries it beside the one in use, and changes over only when it connects. If the new one keeps stopping, the one that came with NovelCheck is used. The switch and the version are on the **Remote access** card. {admin}

### ⚡ Less waiting
- **Pages no longer wait for the disk.** Every change was written all the way to the disk before the next one could start, so while NovelCheck was busy in the background, a page could take seconds to answer. The price: after a power cut the last few changes may be missing. The database itself stays whole.
- **Suggested Reads, matching e-reader files, and AI apps that read a book** have much less to work out each time.

### 🔧 Smaller
- **The Audiobookshelf cleanup stops when Audiobookshelf is gone**, for example while it restarts, and goes on another time. Before, it tried every book and noted an error for each. {admin}
- **No false errors** for a book that was deleted while the smart library read it, or for an AI app that asks whether the connector can stream. {admin}
- **The server report hides the secret in the wanted list's link.** If you gave a report to someone, make a new link under **Integrations → Share the wanted list**. {admin}
- **Integrations** names the versions of the Kindle app and the Xteink app too. {admin}

## [2.1.108]

### 📱 The Xteink app 1.1.1
- **Downloading a whole Nightstand no longer closes the app.** It saved its list of downloads anew for each book, which took so long that the reader closed it.
- **Large books arrive.** The app asked for more time than the reader's firmware allows, so the request was refused, and the second try had 12 seconds. Books now come in parts with up to a minute for each, and in smaller parts over a slow connection.
- **Take a book off your Nightstand on the reader:** **Edit** above the list, then **Remove**, or **Remove from Nightstand** on the book's page. It stays in your library, and a file that is already on the reader stays there. A book that was still waiting to be downloaded no longer comes.
- **Read it** opens a book that was just downloaded. The reader's own library knows a book only after it was opened once, so the app could not open a new one. Now it opens the file itself. The first time, the file moves into the app's own folder for that, which takes a moment.
- **The reader's own menu** has a button on the first screen while NovelCheck is the home screen.
- **The sleep screen gets out of the way.** After going to sleep with NovelCheck as its sleep screen, a reader could not be unlocked for a while. The cause is not proven. So at that moment the app now does only what sleep screens known to be fine do: it draws the cover once and is done, without asking the server. If the reader still sleeps a few minutes later, it sends your place, your reading time and the passages you picked.
- **If a reader does not wake up:** hold the power button for about ten seconds, let go, then turn it on again. **More → Settings → NovelCheck as sleep screen** switches the sleep screen off.
- **The backup holds more:** what lies deeper inside folders, files up to 1 GB (before: 100 MB), a small file you edited even when its size stayed the same, and the installation files of other apps. Out of reach for any app: the other folders of the memory card, and the reader's own settings.
- **A restore brings your books back.** What was missing before: books that came from NovelCheck are now downloaded again. And a reader that was reset, or has the app installed anew, asks whether to bring back its backup before a new one replaces it.
- **It finds more of your books.** The reader's firmware refused the way the app asked for its library, so NovelCheck only heard of books that were opened lately. The app now asks in a way the firmware has answered.
- **The first screen comes up faster.** The reader's lists are read afterward, a piece at a time.
- **Downloads into Pushed Books** failed, because no app can write there. If that folder was chosen, books now go to one that works.
- **How to get it:** the app finds this version at its next sync, and the button on its first screen shows the steps: **All Files**, the NovelCheck file, **OK**. Where the firmware lets an app open the installer, the button goes there directly.
- **What a real reader has shown so far**, with the version before: the cover as sleep screen, syncing from there, reading times, the backup and the download of small books work. What is new in this version was only tested on a stand-in.

### 🔖 Nightstand
- **▶ is on every book.** A book that isn't in your library had none, so it could not be marked as being read there, a paper book for example. To put it on your wishlist, tap the book: its window has **Add to Wishlist**.

## [2.1.107]

### 📱 The Xteink app 1.1.0
- **It syncs by itself when the reader goes to sleep.** NovelCheck can be the reader's sleep screen: the cover of your book, with your place on a card. Each time the reader goes to sleep it then sends your place, your reading time and the passages you picked, and nobody has to open the app. It asks once whether you want this. In the reader's own settings, **Display → Off wallpaper** has to be on **Default**.
- **Send a passage from a book.** Mark the text and tap **To NovelCheck** in the menu that opens. It shows on the book's page and under your highlights in NovelCheck.
- **Books can go into a NovelCheck folder**, or another one you choose: **More → Settings → Books go to**. The reader lets an app save only in its shared folders, and in folders inside Downloads, Documents and Public. Books that are already there stay where they are.
- **"NovelCheck as home screen" says what it does** before it is switched on: the reader then opens NovelCheck instead of its own start page. **More → The reader's own pages** leads to the bookshelf, the files and the reader's settings, and Back on the first screen opens the reader's own menu.
- **Change a book's cover**, under Options on its page. The reader's own library goes on showing the cover inside the file.
- **"Wrong book?"** For a book that has another name in NovelCheck than on the reader: say which one it is, and its reading time and passages move along. A book NovelCheck doesn't know can be found in the library or looked up online.
- **Delete books from the reader on the web:** **Kindle → Books** lists what is on it. Books that came from NovelCheck can be ticked and go at the next sync; they stay in the library. And a book you delete on the reader no longer comes back because it is still on your Nightstand.
- **Titles and buttons fit the real screen.** The letters there are wider than in the tests, and some were cut off. Times follow the reader's 12- or 24-hour clock.
- **How to get it.** The app finds this version at its next sync, and the button on its first screen installs it or shows the few steps by hand. If the reader doesn't take the new file, update the reader's firmware; the version you have goes on working until then.
- **None of this was tried on a real reader yet**, only on a stand-in that does what is publicly known about the firmware. Least sure are the sleep screen, the button in the book's menu, and whether the reader's own library lists books in a folder of their own.

### 📊 Reading stats
- **They count reading on every device.** The charts, records, trophies, Wrapped, the summaries on your phone and the Family page only knew KOReader. Now books read on an Xteink or in NovelCheck's own reader count too. A book read in several places is one book, and what was read before this update counts as well.
- **Nothing is made up.** An Xteink counts the time, not the pages, and often only by the day. Such days count for time and streaks, not for pages, pace or the hour of the day.

### 🔧 Smaller
- **A book's window shows its highlights again.** Since 2.1.75 it showed the whole Highlights page there instead.
- **Old errors are not announced again.** After an update or a restart, a notice could come a second time, for errors the update had fixed. {admin}
- **The setup page for the Xteink** says what happens by itself, and names the reader's own settings the way the reader does.

### 📚 Smart library
- **Far fewer wrong heads-ups.** "Where the heavy parts are" in a book's window, and the warnings in NovelCheck's reader, came from one line of the notes the local AI takes while it reads. In a test, that line named heavy scenes in more than half of the quiet passages, and missed almost a third of the real ones. Now the AI is asked about heavy scenes separately, and looks at each place it names a second time. On the same 173 passages, 7 of 103 quiet ones were marked wrongly instead of 64, and 74 of 81 scenes were found instead of 57. The passages are from old novels and made-up chapters, so it can do better or worse on your books.
- **Every book is checked again.** Until its turn comes, a book's window says "Not checked for heavy scenes yet". The old marks are hidden, and the reader gives no warning for that book. Books on a Nightstand are checked first, the others when the whole library has been read.
- **A book without heavy scenes says so** now, and that the AI can miss one.
- **Checking a book takes about as long as reading it did.** Only the AI on your own computers does it, and nothing is read again. **Shelves → Find that book** and **Admin → Server → Jobs** show how many books are left. {admin}
- **Smaller fixes.** After you switch the reading off, the page no longer says that a book is being read. A book taken off the Nightstand no longer goes first. {admin}

## [2.1.106]

### 📱 An app for Xteink readers
- **NovelCheck runs on an Xteink's own firmware.** It is one file for the reader's memory card, and nothing on the reader is replaced. It shows your Nightstand, what's new, search, Discover and collections, each book's spice level and details, and downloads books straight to the reader. You can give stars, mark books finished, and add or remove them on your Nightstand. **Kindle → Setup → Xteink app** has the file, already signed in, and the steps. It needs firmware with **Ink App** in the reader's menu.
- **It keeps NovelCheck up to date.** The app reports the reader's books, how far you are and how long you read each day, fetches books you queue for it in NovelCheck, and backs up its books, settings and reading times once a day. It only works while it is open: an app can't run in the background there. Make it the reader's home screen (**More → Settings**) and it opens and syncs after every book.
- **Your exact page, highlights and bookmarks** travel with the reader's own KOReader progress sync, which can talk straight to NovelCheck. The setup page and the app say what to type.
- **When something goes wrong, it tells NovelCheck by itself**: what it was doing, its last steps (they can name books) and the firmware, never the sign-in. After an installation or a firmware update it also sends one test of what the reader can do. You find both under **Admin → Server → Switches**, in Diagnostics and bug reports. {admin}
- **New versions of the app come with a sync**, without a computer. A button on its first screen then installs it: the reader asks first. If the firmware does not let the app open its installer, the button shows the few steps by hand.
- **Expect rough edges.** The file installs on a real X4 Pro. Everything after that was only tested on a stand-in written from what is publicly known about the firmware. EPUB and TXT open on the reader, PDF, MOBI and AZW3 don't. Its reading time counts in the reading log, your daily goal and challenges, not yet in the charts under Reading stats.

### 🔧 Smaller
- **Access keys that may read the server's errors can now also read the reports e-readers send**, and what their sync asked for. That includes keys you made before. Such a report can name books and the people whose e-reader sent it. A key still can't change anything. {admin}
- **Reports in Diagnostics say which app sent them**: the KOReader plugin, the Kindle app or the Xteink app. {admin}

## [2.1.104]

### 📚 Smart library
- **Crowded scenes and source notes are read now.** 2.1.103 left a part out when the local AI had no usable answer for it. Most of these have one of two causes. In a passage with very many people, the AI goes on listing them until its answer is cut off. And a page full of web addresses, such as the source notes of a nonfiction book, is more than a small AI can take: Ollama then reads only the end of it and doesn't say so. The AI now gets a form for its answer, with limits, and NovelCheck notices when only a piece of the text was read. {admin}
- **It no longer waits for an answer that won't change.** The same question gets the same answer again, so a part without a usable answer is now asked about in halves, right away. It is left out only when a hundred words or so don't help either. Three tries with five minutes between them are now only for a broken connection or an error from the AI's server. {admin}
- **Parts that 2.1.103 left out are asked for again** after this update, without reading the rest of the book again. A part the AI had no usable answer for gets another try each time NovelCheck starts. {admin}
- **A sample of the next book isn't read.** What comes after the end of the story, such as a sample of another book or pages about the author, no longer adds to the summary, the people and the heavy scenes. It is the same rule as for Deep Scans. The book's page says so when more than a few pages were skipped. Books that were already read in full stay as they are. {admin}

### 🧬 Deep Scan
- **A page full of web addresses no longer stops a scan by a local AI.** The part is split in two, as when the AI says that a text is too long. Before, the scan ended with an error. {admin}

## [2.1.103]

### 📚 Smart library
- **A book is no longer given up because of one part.** The local AI sometimes answers in the wrong form, such as numbers where the names of people belong, and then the whole answer was lost. Now the summary and everything else usable is kept; only an unclear list of heavy scenes still makes it ask again, so none goes missing. A part that gets no usable answer in three tries is left out and the rest of the book is read. The book's page says which part is missing, also in its list of heavy scenes. If more than a quarter of the parts are missing, the book still counts as one that couldn't be read. {admin}
- **Books that couldn't be read get another try** each time NovelCheck starts, so after this update too. The parts that were read are kept. {admin}
- **It no longer gets stuck on one sentence.** A router with attack protection can mistake a sentence from a novel for an attack, cut the connection to an AI on another computer, and keep the server away from it for some minutes. The same part could then be asked for again and again, without end. Now it is left out after three tries. The guide to setting up the AI says how to recognize this and what to allow in the router (Troubleshooting). {admin}

### 🧬 Deep Scan
- **A scan no longer waits forever over one part.** On a separate Deep Scan machine, such a cut connection looked like the machine being switched off: the scan went back in line and tried the same part again, without end, and the smart library waited behind it. The third time at the same part, the scan now stops with an error that names the part. The book keeps the rating it had. {admin}

### 🔔 Alerts
- **One alert a day for an error that keeps repeating.** Each new one could send its own alert, with a count that went back several days. The count now covers the last 24 hours. {admin}
- **An AI computer that is switched off** is one line in the error list, not one every ten minutes. {admin}

### 🔒 Security
- **A network library is updated** (`golang.org/x/net` 0.64.0, with `golang.org/x/crypto` 0.60.0) for two known holes that can be used to keep a server busy. {admin}

## [2.1.102]

### 🔒 Who can use an AI app, and what it gets
- **Parents only.** Rating a book with an AI app (the Agent connection, or "Rate with my AI app") is now for admins and editors, like rating by hand. A kid's or a friend's account could do it too, and that rating counted for the whole family. An AI-app key made by a kid or a friend can no longer look up or rate books. {admin}
- **Deep Scans by an AI app** need an admin who may start Deep Scans, at every step. Starting one already did, but any account's key could go on with one that was approved or half done, and so decide the rating. {admin}
- **Make a new connector address.** When a call through the connector failed or was slow, the error log kept the whole address with its key, and bug reports include that log. The private addresses of the OPDS catalog, the bug link and the wish feed could get in the same way. They are hidden now, and old entries are cleaned when this version starts. {admin}
- **An AI app gets the rating, not the family.** What it was sent about a rated book also named the parent who approved it. {admin}
- **Scene descriptions stay with parents.** The page never showed them to a kid, but the server sent them along for a book the kid may open. {admin}

### 🧬 Deep Scan
- **An AI app's scan is judged in 8,000-word parts again**, two to a step, each with its own answer: still about seven steps for a novel. The rules count how many parts reach a level, so the 16,000-word parts of 2.1.101 could end lower: a 32,000-word book that is explicit throughout got 4 instead of 5. A scan an AI app finished on 2.1.101 is worth doing again. {admin}
- **Only what isn't the book is left out at its end.** Since 2.1.99 a Deep Scan stops at a preview of the next book, "Also by" and the like. It could also stop at a character's journal, before an epilogue, or after the first story of a collection, so real text went unread. Now it goes on when the story does, leaves out at most 15,000 words, and the result says what was left out, with a button to read it. {admin}
- **A part that is only partly another book** (an ad, a sample) is judged on the rest of it. {admin}
- **An answer an AI app sends twice is saved once.** The second one could count for the next part, which then was never read. {admin}
- **A stopped scan by an AI app is kept for a week**, not six hours. After six hours without an answer you can still start your server's own scan instead. {admin}
- **A restart at the very end of a scan** no longer loses the finished parts. {admin}

### 🌶 Ratings
- **A late answer no longer replaces a newer rating.** If a parent, an AI app or a Deep Scan rated a book while your server's AI was still working on it, the server's answer came last and won, or marked the book as failed. {admin}
- **The AI app you asked wins over automatic rating.** If automatic rating got to the book first, the AI app's answer was refused. Now it replaces the automatic rating, never a parent's. The automatic second opinion for unsure ratings leaves an AI app's rating alone too. {admin}

### 🔌 The connector
- **It tells you when it is out of date.** If its tools have changed since you added it in your AI app, as with this version, the Agent connection card, the list of keys and the AI app say so. It keeps working. To update it: remove NovelCheck in the AI app, make a new address, add it again, and delete the old key. {admin}
- **It asks before a Deep Scan**, once, naming the books, because their text goes to the AI app. The app said it did, but its instructions left that out. {admin}
- The Gemini steps match its screens (a phone's browser works too), and the texts say what a key can do. {admin}
- Not tried in a real AI app yet: two parts to a step, asking first, and the out-of-date note. {admin}

### 🧹 Pages
- **Discover opens when it has nothing to show yet.** It never finished loading for someone whose settings leave no listed book.
- **"New in the library" on Home** leaves out books that were only looked up in Check a book.
- **Friends' accounts:** "Save these as my default" in the Library works, and Settings shows only what the account can use.
- **How accurate are the ratings?** opens before anyone has given a level of their own. It never finished loading either. {admin}
- **Fewer entries in the error list.** Settings, Check a book and the Library on a friend's account, and the Kindle page on a kid's, asked the server for things it always refuses. {admin}
- **"Running now" on Home** leaves out a Deep Scan its AI app has stopped reading. {admin}
- **"agent" is now "AI app"** on books an AI app rated before 2.1.100. {admin}

## [2.1.101]

### 🤖 A Deep Scan by an AI app takes fewer steps
- **Bigger parts.** An AI app now reads a book in parts of about 16,000 words instead of 8,000, so a novel takes about 5 to 7 steps instead of 13. Gemini stops after about ten tool calls in one turn, so more books should finish in one go. How well the bigger parts judge a book is not measured yet. A scan an AI app already started under the old size starts again from the first part. Your server's own AI is not affected. {admin}
- **Finished books are skipped, unless they are worth redoing.** When you ask an AI app to deep scan several books ("my top 5 on my nightstand"), it leaves out the ones already deep scanned and tells you. It scans again one that a small local AI read (14 billion parameters or fewer, judged by the size in the model's name) or that was not a sure result, and replaces the old result. (Corrected in 2.1.102: this said the scan follows the same Deep Scan rules as before, but the bigger parts could lower a book's level.) {admin}

## [2.1.100]

### 🤖 A rating by an AI app says which one
- A book rated or Deep Scanned by an AI app now shows its name in the book's window ("Rated from the description by Gemini (AI app)", "Deep Scanned (whole book) by Gemini (AI app)"), not just "agent". The helper passes its own name when it sends the rating, so it is only as true as the app's word. Older ratings keep "agent". {admin}

## [2.1.99]

### 📖 Deep Scan leaves out the next book's preview, and the AI app says how to continue
- **Back matter is not scored.** Many novellas end with a chapter of the next book, "Also by" and "About the author". Deep Scan now stops reading at those (found by a section's title, or by "an excerpt from" or "sneak peek" at its start, in the last 40% of the book and only when at most 40% of the book would be dropped). The part instructions also say that text that is not this book (a sample of another book, an ad) gets level 0, as a second line of defense. Applies to the server's AI and to an AI app doing the scan. A preview with no such wording is still read. {admin}
- **A stopped deep scan by an AI app says how to continue.** Gemini stops after about ten tool calls per turn. The helper now ends with an exact phrase to send ("@NovelCheck continue the deep scan of <title>"); a bare "do it" made Gemini say it had no context. {admin}

## [2.1.98]

### 🤖 The AI app can say what it can do
- Ask the AI app "what can you do?" after adding the connector and its instructions now include a plain-language answer: it checks a book from a cover photo or title, and can deep scan books in your library (with example phrases such as "deep scan my top 5 on my nightstand"), and it asks before a deep scan. The Gemini setup on the Agent card now says the connector is all that is needed, and the skill message is a fallback for when Gemini ignores NovelCheck on a photo without the @. Not tried in Gemini yet. {admin}

## [2.1.97]

### 🤖 Guided setup for the Agent connection
- **Steps for your AI app.** The Agent connection card now walks through three steps: make a connector address, pick Gemini, Claude, ChatGPT or Another one for that app's steps, then use it. For Gemini there is a short skill message to paste that has no key in it and only tells Gemini to use the NovelCheck connector (the address holds the key). The older paste-in prompt, the ChatGPT custom GPT buttons and the copy-and-paste page moved under "Extra". The steps come from each app's help pages and were not all tried. {admin}

## [2.1.96]

### 🤖 More ways to use an AI app, including copy and paste
- **Rate with my AI app (copy and paste).** In Check a book, a new link opens a page that works in any AI app, even one that can't reach the web: you enter the title, copy the rules NovelCheck gives you, paste them into ChatGPT, Gemini or Claude, then paste the answer back. NovelCheck checks it the same way as any rating and saves it. Your server's AI isn't used. {admin}
- **ChatGPT custom GPT.** The Agent connection card now has "Copy GPT instructions" and "Copy action schema" (and shows the key once), with setup steps. A custom GPT's action sends the key as a Bearer token and can't add NovelCheck's usual extra header, so a call that carries a key no longer needs that header. A call without a key still does. Not tried in ChatGPT; ChatGPT's menus and plans change. {admin}

## [2.1.95]

### 🤖 Set up a Gemini skill in one paste
- **Copy as a skill request.** The Agent connection card has a new button that copies one message you paste into a Gemini chat: it asks Gemini to create a "NovelCheck helper" skill from the prompt, which Gemini saves on its Skills page. Whether a Gemini skill can make the web requests the helper needs, with the key, has not been tried; if it can't, Gemini says so. {admin}

## [2.1.94]

### 🔌 A connector for AI apps that can't make web requests
- **Connector address for the Agent connection.** Some AI apps (Gemini, ChatGPT, Claude's chat) can't make a web request with a key but can add a custom connector. The Agent card now also shows a connector address (it contains the key, so keep it private) with the same two steps as tools: look up a book, then send the rating the app made itself. The result is saved under Looked up exactly as before, and the rules are read from your server each time. The address is kept out of the server's request log. It works only in an app that supports custom connectors; each app's steps are in the card and were not tried. {admin}
- **Deep Scan by your AI app.** Tell the helper "deep scan the books I'm reading", "deep scan the next five on my nightstand" or "deep scan <title>". It finds the book in NovelCheck, then reads it one part at a time with the same Deep Scan instructions and the same second looks your server's AI gets (in bigger parts, as for any cloud AI), and sends its answers back. NovelCheck checks each answer, keeps the progress so a stopped scan goes on where it left off, and saves the result like any Deep Scan (shown as read by the agent). A big raise still waits for a parent's review. Your server's own AI does none of the reading. Only a parent can start one; the book's text goes to the AI app, so it only happens when you ask for it. {admin}

## [2.1.93]

### 🤖 The agent rates the book, not your server
- **The AI app does the rating.** The Agent connection from 2.1.92 sent the photo or title to your server's own AI. Now the helper reads the title and author itself, asks NovelCheck for the rating rules (your pepper scale, content list, custom filters and language), rates the book with its own AI, shows you the answer in the chat and sends it back. NovelCheck checks the answer the way it checks your local AI's, and keeps the book under Looked up like any check. A book that already has a rating is shown as it is and never changed by a helper. The rules are read from your server every time, so a rule change needs no new key. Your server's AI does no work. Make a new prompt from the card if you made one in 2.1.92 (the old key still works, with the new steps). {admin}
- **Keys can expire.** When you make a key you can pick Never expires (the default), 30 days, 90 days or 1 year. Expired keys stop working on their own, and the list shows the date. Existing keys never expire. {admin}
- **How to set it up.** The Agent connection card now has a short "How to set it up in an AI app" guide: paste the prompt into a Project, custom GPT, Gem or skill, and what to do if the app can't reach the web. {admin}

## [2.1.92]

### 🤖 Agent connection
- **Let an AI app check books for you.** Settings → Connections has a new "Agent connection" card. It makes a key and a short prompt you paste into an AI app (Claude, Gemini, ChatGPT). Send that app a photo of a cover or a title, and it checks the book with the same rules as Check a book, saves it under Looked up like any check, and tells you the answer in the chat. The prompt tells the app to read a guide from NovelCheck first, so the steps stay current without changing the prompt. The key acts as you with your limits, can only check books and read, starts at most 30 checks an hour, and is deleted under Read-only keys like any other. It works only in an AI app that can make web requests. {admin}

## [2.1.91]

### 🔧 Fewer errors from the local AI
- **A plain list of names is accepted.** Smaller local models sometimes list the people in a passage as plain names instead of names with a short description, and every such answer was thrown away as an error (the "same error" alerts for the smart library on two different books). Now the names are kept. {admin}

## [2.1.90]

### 🛠 Fixing problems without copy and paste
- **A key that can read the server's errors.** In Settings → Connections, an admin can tick "Can also read the server's errors and health" when making a read-only key. That key can read the recent errors, the health check and the diagnostics text, so a helper or script can find out what is failing without you pasting logs. It still changes and deletes nothing, can't open any other admin page, and existing keys are unchanged. Revoke it by deleting it. {admin}

## [2.1.89]

### 🔧 Local AI reading books
- **Book passages fit the local AI again.** Many converted ebooks hide soft hyphens inside words. They are invisible on the page, but a local AI counts them, so a passage came out much longer than NovelCheck planned. Ollama then cut it down by dropping the start, where the instructions are, and the AI answered without them ("fails often", "token repeat limit reached"). NovelCheck now removes soft hyphens and zero-width characters when it reads a book. This affects the smart library (recaps and themes) and Deep Scan. {admin}
- **The smart library gives up on a book that keeps failing.** When the AI answered badly for the same book three times in a row, NovelCheck tried that one book again every five minutes, forever, and every book behind it waited. Now it notes the book as one it couldn't read and moves on to the next. An AI that is switched off, out of reach or busy never counts: the book waits for it. {admin}

## [2.1.88]

### 🧭 A tidier menu
- **Family** takes the place of Readers and Profile: you at the top (your reading, taste and content rules), then the family members who share their reading.
- **Shelves** is the new name of Collections. It has three tabs: Collections, Series and **Find that book**.
- **Reading stats** has Highlights, Reading log and Challenges as tabs, next to the others. The tab that was called Highlights (your reading report) is now **Summary**, so Highlights means only the passages you marked.
- **Kindle** has two tabs: Books and **Setup**. Setup holds what was in Settings → My Kindle & KOReader, plus your "Start Reading" delivery and Send-to-Kindle address. The Kindle remote stays on the Books tab.
- **Settings** is down to General, Account, Connections and Report a problem. The "My Library" card is gone: pick your libraries in the Library's Filters.
- **Admin → Server** (was System) opens on **Problems** (the Health page), then Integrations, Usage, Jobs and Switches. The admin tabs no longer use emoji. {admin}
- Old links and bookmarks still open the right page.

## [2.1.87]

### 🛒 Before you ask the family to buy a book
- **The wishlist button checks first.** When someone taps Add to Wishlist on a book the family doesn't have, NovelCheck now says if it is at their Libby library (available now, or how many holds) or has a free public-domain copy, and asks whether to add it to the wishlist anyway.
- **Buy it.** A book the family doesn't have shows links to Bookshop.org, Kobo and Libro.fm (audiobooks). Nothing is sent until a link is tapped; then only the title and author go to that shop's search. Kids' restricted accounts don't see them.

## [2.1.86]

### 🧰 Ideas from BookOrbit
- **Background jobs** (Admin → System): one list of what NovelCheck is doing by itself: rating books, the smart library (with a Pause button), Deep Scan requests waiting, and each Kindle's last backup. {admin}
- **My fields** in a book's window: add your own fields (text, date, number, yes or no) like "Gift from" or "Lent to"; they are private to you and show on every book. **Same** opens the Library with the books that have that value.
- **Readwise** (Settings → Connections): paste your Readwise token and new highlights from your e-readers go to Readwise by themselves, once each.
- **Read-only keys** (Settings → Connections): make a key for your own scripts. A key can read what you can read and nothing else: no changes, no admin pages.

## [2.1.85]

### 📚 Kindle books arrive by themselves
- **The Kindle app backs up when the KOReader plugin hasn't.** The plugin only backs up while KOReader is open, online and charging. When NovelCheck has had no backup of a Kindle for 36 hours, the Kindle app now sends the new books itself when it is opened (app 1.33.0).
- **Copying with the app closed.** The app starts a small background job that, every 6 hours while the Kindle is on and online, sends books NovelCheck doesn't have yet. It stops at a Kindle restart (open the app once to start it again); a file named `bg-off` in the app's folder switches it off.
- **Health warns about a stale backup.** A Kindle whose last backup is over 3 days old is flagged, with how long ago. {admin}
- Books bought from Amazon are still not copied (they are protected); they show under My Kindle.

## [2.1.84]

### 🧭 Discover without the New York Times
- The New York Times is closing the service behind its best-seller lists. Popular, new, nonfiction, teen and kids' rows now show the books Hardcover readers finished most, when Hardcover is connected; without it, Open Library as before.
- "New on the best-seller lists" is now "New and popular".
- The New York Times key and its saved lists are removed on update. {admin}

## [2.1.83]

### 🏷️ A theme tag under Library covers
- A book NovelCheck has read shows its strongest theme and how well it matches, such as "Christmas 92%". Books not read yet show nothing.

## [2.1.82]

### 🎄 Collections show how well each book matches
- A themed collection lists the books NovelCheck has read with a match percent and a bar, best first.
- A story that happens at Christmas (or Halloween, or in a season) can now count even when it is about something else, and says "Set at Christmas". The check is cautious and often misses it.

### 🎯 Better theme reading (smart library)
- Themes are read from passages spread over the book, and each is checked a second time.
- After reading, the book is judged as a whole using its subject headings, tags and moods, and a theme counts when two of three checks agree. A book with no subject headings, tags or moods goes by its passages alone (a theme in 40% of them).
- Llama models are tried last for themes: in testing they put far too many themes on every book.
- Themes are still not 90% reliable in testing on public-domain books. Check a few books' themes before relying on "Read books for the smart library". {admin}

## [2.1.81]

### 📖 Reading the right books with the right AI
- With a Deep Scan computer set up, "Read books for the smart library" and the challenge-square check now use only that computer, never a smaller backup AI on the server.
- Fixed: some e-books list their subtitle first, and NovelCheck took it for the title (false "wrong file" warnings, or a wrong name).

### ⭐ Rate at the end
- Reaching the end of a book in NovelCheck's reader offers your star rating, once, if you have not rated it yet.

### 📥 Add books from a folder
- A download that is still going, or stopped half way (.part, .crdownload and the like, or an empty file), is left where it is instead of being moved to the failed folder. {admin}

## [2.1.80]

### 🛏️ Nightstand books open
- A book on your Nightstand could answer "not found" when tapped, if its library was switched off for your pages. It now opens (your content rules still apply).
- A book you removed from your library no longer stays listed on your Nightstand.

### 🎯 Stricter smart library
- Fixed: a quote from a book was rejected when the AI typed the quote marks or dashes differently (‘ for “), which threw away many true themes and challenge-square proofs.
- A collection now takes a read book only when it is really about the theme (25% of the book; "some of it" no longer gets in). When a description names several themes ("Christmas in a small town"), the book needs all of them, unless it says "or".
- The AI's second check of a collection now sees what reading the book found, not only the description. Challenge squares use the same 25% rule.
- While reading, a theme is recorded only with words copied from that passage as proof, and a character only if the name is in it. This throws away more guesses, so a real theme can occasionally be missed.
- Theme tagging with a small local AI is still not reliable (measured on public-domain books): keep "Read books for the smart library" off for now.

## [2.1.79]

### 🧠 A smarter library: books read once, remembered
- **Collections → 🔎 Find that book → "Read books for the smart library"** (admins, off until you turn it on): NovelCheck reads your Calibre EPUBs one at a time in the background, only with the AI on your own computers, Nightstand books first. For each part of a book it keeps a short recap, the characters, which themes are really part of it, and where the heavy scenes are. A book is read once; a long novel can take half an hour or more, so a whole library takes weeks.
- **What a book is "about" is measured:** a theme (Christmas, winter, a school, enemies to lovers…) counts only when it is part of at least 25% of the book (10 to 25% is "some"; tropes need 12%). One Christmas page doesn't make a Christmas book.
- **Collections and challenge squares use it:** for a book that has been read, that decides, not a word in its description.
- **On a book's page:** how long it will take you at your pace, reading level, what it's about, **Catch me up** and **Who's who** only as far as you've read, **Previously** for the book before in the series, where the heavy parts are (with an optional warning in NovelCheck's reader), and **Questions to talk about**.
- **Find that book:** search what happens in read books ("a girl finds a door in a tree"), or browse by holiday, season, setting, theme or trope.
- Time to finish and reading level work right away for any EPUB, without the AI reading.

### 🆓 More free books
- Free books' catalog settings offer one tap **Unglue.it** (books their authors released for free); a catalog with only a list of books (no search) can now be searched in that list, and catalog downloads get up to 90 seconds. Standard Ebooks stays a link to its site (it hands out its files to people in a browser, and its feeds are for members).

## [2.1.78]

### 🆓 Slow free-book downloads
- Adding a free book gave up after 25 seconds even though the public Project Gutenberg mirror is often slower than that. A download now gets up to 90 seconds, and if the book still doesn't arrive the message says the free library is too slow instead of showing a technical error. When the mirror can't be reached at all, trying later is still the only way.

## [2.1.77]

### 🆓 Free books leave out what you have
- **Discover → Free books** no longer shows a free book the library already has as an e-book (tapping it only said it was already there). A book you have only as an audiobook or on paper is still offered.

## [2.1.76]

### 📱 Kindle page: "Wrong book?"
- A book on the **Kindle** page that opens a different library book has a **Wrong book?** button (tap twice). It's unlinked, never linked to that book again, and an Amazon ID or file fingerprint that led to it is forgotten; NovelCheck can still find the right book later.
- The bug link lists e-reader books linked to a library book with another title, and how each was matched (by its fingerprint or Amazon ID, the file name, or the title only), so a wrong match can be traced.

### 🇺🇸 English descriptions first
- When the language setting is English, a book's description is taken in English when one exists; a description in another language (from a foreign edition) is only used when nothing English is found. Descriptions already saved stay until the book's description is looked up again.

### 📄 Pages for books finished elsewhere
- **Stats → the finished-books list** said "0 pages in those books" for a book finished on a plain Kindle and logged on Hardcover or an imported list without a page count. Such a book now takes the printed page count NovelCheck knows for it, and when no count is known the tile shows "–" instead of 0.

### 🐞 Fewer false bug reports
- A book without a cover picture no longer counts as an error in the app's bug recorder (the app already shows a plain stand-in), so it doesn't send bug reports by itself for it.

## [2.1.75]

### 🎁 Gift lists
- **Wishlist → 🎁 Gift lists:** each of you keeps a list of books you'd like as presents. On someone else's list, tap **I'll buy this** so nobody buys it twice; the person it's for never sees who is buying, or whether anyone is.
- Gifts respect the spice level each person chose: a book on someone's list that's above it is marked for the buyer, and **Ideas from their wishlist** lists only wishes within it (unrated ones are left out).

### 🏆 Reading challenges
- **Stats → Challenges:** start a **board** of squares ("a book with a map", "a book with a pink cover") that each of you fills with books, or a **family goal** (a number of books or hours together by a day).
- Type the squares, or **read them from a photo** of a board: your own AI on the NovelCheck computer reads the photo (it isn't sent anywhere or kept).
- Each square matches books its own way, which you can change: series, 500+ pages, one-word title, an author you love or new to you, genre, what Deep Scan found inside the book (a battle, death), the **cover's colors** (worked out from the cover picture), the AI's search of what books are about (a parent starts it; what it finds is saved on the square for everyone), or "I pick".
- Tap a square for the books you finished that fit it and library books that would.

### ✅ Squares say what they mean, and count only books NovelCheck read
- Each square of a new board gets one plain sentence saying what counts ("A toxic character: someone who manipulates or hurts the people close to them"), written by the AI; whoever made the board can change it.
- New boards are set, by default, to take only books NovelCheck has read in full for their story squares: a parent presses **Search the books NovelCheck read**, NovelCheck searches those books' own text, the AI judges what it finds, and a book counts only with a passage from it as proof (shown on the square). Squares like "part of a series" or "500+ pages" use what NovelCheck knows, as before; "a battle" or "death" count only what Deep Scan found reading the book. The search uses only the AI on your own computers. The AI can still misjudge a passage, so read the proof.
- **Collections:** "Find books" has the same choice, **Only books NovelCheck has read in full**.

### 📚 Collections see inside the books
- When the AI fills or checks a collection, it now also sees what Deep Scan found reading each book (and what a parent marked), kept apart from guesses made from the description, so a shelf like "battles" or "grief" matches what is really in the books.

### 📖 Daily reading goal
- **Home:** set minutes a day; see today's progress, your streak and the last 7 days; and get an optional evening reminder on your phones if the goal isn't met yet. Listening to audiobooks can count.

### 🎧 Audiobooks in the reading log
- Listening sessions from Audiobookshelf show in **Stats → Reading log** next to your reading, for people who linked their own Audiobookshelf account.

### 🐞 From the family's bug reports
- **Stats said 0 pages** for someone who reads on a plain Kindle: books finished outside KOReader (Hardcover, an imported list) now add their page count, and when no count is known the tile says so instead of 0.
- **Kindle app 1.32.0:** an update that fails now says why in the app's log (which file didn't download, or no answer), it waits up to 5 minutes instead of 2 on a slow Wi-Fi, and a failed download whose name contains "ok" is no longer taken for success. A Kindle whose app keeps failing to update can get this version by hand once: on that person's account, **Settings → Kindle & KOReader**, download the app again and put it on the Kindle as the first time.

### ✨ More
- **Highlights:** Stats → Highlights lists every passage and note from KOReader across your books, newest first, with a search.
- **Weekly summary:** Monday's notice now names the books you finished and the days you met your goal; parents also get each kid's week.
- **Series news:** when the next book of a series you read isn't in the library, you hear about it once, with a link to the series.
- **Library alerts:** a wish that's ready to borrow right now at your Libby library brings a notice (at most every two weeks per wish). Libby's public search can't see holds, so it can't tell you a hold came in.
- **Read next:** books you finished within a week count more for suggestions, and say so ("Like Red Rising, which you finished in 4 days"); books far spicier than you usually finish move down.

## [2.1.74]

### 📒 Reading log
- **Stats → Reading log** shows one day at a time, like a trip log: each sitting with a book, when it started, how long, the pages, how far the book moved, and on which device, with the day's totals and your time per page.
- **Measured** sittings come from KOReader's page turns (from the statistics it already sends; no plugin update needed) and from NovelCheck's own reader, which now times your reading.
- **Estimated** sittings come from readers that only sync where you are (an Xteink, the Kindle app): the time is worked out from your pace in that book, and left out when there is no pace yet. NovelCheck now keeps each synced place for this (and each place the Kindle app reports, whose time of day is only roughly right, since it knows when a book was opened, not when you stopped), so estimates start from this version on. Estimated time is never sent to Hardcover.

### 🔎 Search the catalog from your e-reader
- Your private book catalog (the address KOReader, and readers such as CrossPoint on the Xteink, browse) can now be searched: type a title or author on the reader and any library book with a file shows up, not only your Nightstand, with its spice level in the description. Kids' accounts still see only the books their limits allow.

### 📖 Reading progress from readers that match books by file name
- Readers such as CrossPoint on the Xteink name a book by its file name when they sync your place (their default setting). NovelCheck now remembers the names it gave each downloaded book, so that progress moves the book along your Nightstand, and on to Hardcover if you send progress there. Before, only KOReader's own way of naming books was recognized.

## [2.1.73]

### 📷 Faster cover photos (a switch, off until you turn it on)
- **Admin → AI & Scans → Your AI → "Read cover photos with the online AI first":** a cover photo is read by your online AI first (about 3 seconds) and by the local model only if that fails. Today the local model goes first, which can take 15 to 30 seconds on a slow computer. With the switch on, **the cover picture is sent to the online service**; off keeps photos local, private and free.

### 🐞 Bug link where you can find it
- **Admin → Integrations** has a **Bug link** card at the top: copy the link, extend it by 7 days, make a new one or turn it off. (It is the same link as the one under Toggles → Diagnostics and bug reports.) Messages that pointed to "Settings → Developer" now name the right place.

### 📚 Paper books and Check a book
- A book read from a barcode (or any lookup that returns an ISBN) is now matched to a book already stored with the same ISBN, even when the title is spelled differently, so two people scanning the same book never make two entries.

## [2.1.72]

### 📷 Scanner: fewer camera start-up failures
- On some phones the scanner opened the camera, closed it and reopened it right away, which could fail with "Unable to complete previous operation due to low memory". It now skips the first open when the camera names are already known, waits a moment when it needs it, and tries once more if the camera is busy.

### 🆓 Free books
- A free-book lookup no longer waits up to 25 seconds for the search service when it is down (it waited that long once every ten minutes, about 20 seconds for one Check a book on 2 December); it now gives up after 5 seconds and uses the other catalogs.

## [2.1.71]

### 📷 The barcode scanner uses the main camera
- **Main camera first:** the scanner used to take whichever back camera the browser gave it, which on some phones is the ultra-wide. It now looks at the phone's cameras, skips the front one, puts any that say "ultra" or "wide" last, and opens the main back camera.
- **Wrong camera? Switch camera:** a button under the picture (in Check a book and on a paper shelf) moves to the next back camera, and the phone remembers the choice. The browser doesn't always say which camera is which, so if the first pick is wrong, this fixes it once.

## [2.1.70]

### 🤖 The AI page shows the whole chain
- **Three machines, in order:** under Admin → AI & Scans → Machines & costs, the page now shows the main AI (often an online service, asked first), the backup AI (often your own computer, used when the first fails or runs out) and the Deep Scan machine (your desktop, for whole books). Each has its own setup and test buttons and its own models listed best first. It uses the settings you already have; nothing needs re-entering. {admin}
- **Test each machine on its own:** the known-answer test runs on the machine you press it on, and the fit labels use that machine's graphics memory. Testing an online service asks about 11 short questions and may use a little credit, so it asks first. {admin}
- **Online AI out of credit:** when a service says your prepaid credit is used up, NovelCheck now leaves it alone for an hour and goes straight to the backup, then tries it again. Daily limits were already handled. The page shows "skipped until" for that machine. {admin}
- **Use this:** puts the chosen model first and keeps the others as fallbacks, then Save. {admin}
- Not in this version: testing on your own rated books, and a refreshed suggestion list (written September 24, 2026).

## [2.1.69]

### 🤖 Setting up the AI is simpler
- **One simple card:** under Admin → AI & Scans → Machines & costs, a checklist says which model does each job, with three buttons: **Set up on my computer**, **Use an online service** (takes you to the provider settings) and **Test the models**. Your card's memory is one line with a change menu. {admin}
- **Tested models, best first:** for each job, your installed models are listed best first, each with its time, a plain verdict ("read it right", "missed parts", "failed" with the reason in words) and **Use this**. Press Save at the bottom to keep a choice. {admin}
- **A test with known answers:** Test the models now asks each installed model to rate six well-known books, read two short passages and read the title off a drawn cover, and checks the answers. It is a small sample: a good hint, not proof for your own books. A progress bar shows while it runs. {admin}
- **Fixed:** the list of newest Ollama models and the "usable answers" counts that 2.1.67 and 2.1.68 were meant to show never reached the page, so they were empty. They show now. {admin}
- The manual model menus, keep-loaded, overnight updates and the newest-models list moved under **More options**.
- Not in this version: testing on your own rated books, and refreshing the built-in suggestion list (written September 24, 2026).

## [2.1.68]

### 🤖 A clearer AI page
- **One row per job:** under Admin → AI & Scans → Machines & costs, rating books, Deep Scan and reading cover photos each show the model they use, whether it fits your graphics card, how fast it was, and how often it gave a usable answer. Pick a different model from the list and press Save. {admin}
- **Plain fit labels:** "Tight: needs about 10.5 GB with working room, your card has 10 GB, so part runs on the processor" instead of a code word. The room counts the model's file size plus about 1.5 GB. Tell NovelCheck your card's memory once (the menu on the page). {admin}
- **Set this up for me:** picks the best model on the suggestion list that fits your card, asks before downloading it, then fills in the settings for you to save. The list was last written September 24, 2026, and the page says so. {admin}
- **Switches from 2.1.67:** how long a model stays loaded, and overnight updates (off), now have controls, plus a list of the newest Ollama models that should fit your card (sizes are rough guesses). {admin}
- Not in this version: comparing two models on your own books.

## [2.1.67]

### 🤖 AI models: behind the scenes
- **The app now remembers how each model did:** every real try is noted as usable or not. When a model fails half its tries over three days, the Health page says so in plain words and points to Admin → AI & Scans. {admin}
- **Keep a model loaded longer:** a setting (`ai_keep_warm`: Ollama's own 5 minutes, 1 hour, or always) so the first request after a quiet spell is not slow. It only stretches the time for a model that was just used; it never loads one by itself. {admin}
- **Overnight model updates, off by default:** a setting (`ai_auto_update`) that pulls newer model versions between 1:00 and 5:00 on the server's clock, keeps the old version aside, asks the new one a simple question, and puts the old one back if it fails. Speed is not compared. {admin}
- **A list of the newest models:** read once a day from Ollama's public library, with a rough memory size for each. It only informs; nothing is downloaded from it. {admin}
- These settings and lists have no buttons yet; the Admin page gets them next.

## [2.1.66]

### 🔧 Updates under the hood
- **Newer building blocks:** the Claude AI library (1.75 to 1.84), the web router (5.3 to 5.5), the database engine (1.59 to 1.63), and security-related libraries (crypto, network, telemetry). The remote-access connector (cloudflared) goes from 2026.10.4 to 2026.11.2. Nothing you see changes. {admin}
- **The security scan is clean:** no known vulnerability is left in what NovelCheck uses.

## [2.1.65]

### 🔔 Choose which phone notices you get
- **A new "Which notices" card in Settings.** One switch for each kind of notice: new books, new audiobooks, my book is ready to read, answers to my requests (and a wished-for book arriving), Kindle app updates. Each person chooses for themselves; everything stays on until switched off.
- **Presets:** *Everything*, *Calm* (only my books and real problems) and *Just my books*. Tap one, then fine-tune the switches.
- **Parents** also get two switches, "Everyday events" and "Problems", in place of the old "What to send" menu on each phone. A phone that was set to "Only problems" now has "Everyday events" switched off. {admin}
- The reading summaries keep their own card.

## [2.1.64]

### 📷 Check a book: reading a cover photo works with "thinking" AI models
- **A local AI model that thinks before it answers (Qwen 3 and similar) now reads a cover photo**. Before, it used up its small answer limit on thinking and returned nothing, so Check a book said it could not read the cover.
- **Local models are told not to think for a photo**, so a cover is read in about a second instead of up to a minute. If a server refuses that setting, it is asked again without it.
- Tried on 48 real covers: 45 titles read right (before: none with this model through the app).

## [2.1.63]

### 📚 Free books: subjects and empty searches work while Gutenberg is down
- **Subjects (Classics, Mystery, Fantasy…) come from Open Library** when the free-book search service does not answer, in about a second, with Project Gutenberg's books for that subject.
- **A search with no match says "Nothing found"** instead of "The free library isn't answering".

## [2.1.62]

### ⚙️ Options for the free-book helpers
- **An off switch and limits.** On the Free books page, admins have a new "Automatic free copies" card: turn the automatic free copy of wished-for books off, set how many books are added per half hour (it was always 5), and set a daily limit for books from Project Gutenberg. {admin}
- **Daily limits survive a restart.** The "books a day" count of each catalog (and Gutenberg's) is kept, so restarting the server no longer gives a catalog a fresh day. {admin}

## [2.1.61]

### 📖 Free books work when Project Gutenberg's search is down
- **Stand-ins take over.** When the free-book search service (Gutendex) does not answer, or gutenberg.org is down for maintenance (as on 30 November), NovelCheck asks Open Library, which knows which books are on Project Gutenberg, and answers in a second or two. Books are then fetched from a public Project Gutenberg mirror. Browsing by subject falls back to Gutenberg's own catalog file from the mirror, which downloads slowly (minutes) in the background the first time; until it arrives, subjects show "isn't answering". The search service gets only four seconds, and adding a book waits up to four minutes for a slow mirror.
- **The Internet Archive and Open Library catalogs can be added.** Their newer OPDS format (JSON) is now read, so `https://archive.org/services/opds` works under Other catalogs. Only books that are free to download as an EPUB are listed (loan-only books and scanned PDFs are left out), and a download that the Archive passes on to one of its own file servers is followed. {admin}
- **LibriVox audiobooks.** The Free books page has "LibriVox audiobooks" in its Look in list. Type the start of a title and open the book on LibriVox to listen or download it there. NovelCheck does not import these into Audiobookshelf.
- **Standard Ebooks** needs a login from its Patrons Circle, so its feed gives "401" without one. The text on the Free books page now says so.

## [2.1.60]

### ➕ Check a book, then Add to NovelCheck, then Add to Nightstand
- **On the Kindle, a book that is not in the library is looked up in the free book sources.** The Kindle app (1.31.0) and the KOReader plugin (1.80.0) say "Looking for a free copy…" and, when there is one (Project Gutenberg or your automatic catalogs), offer **Add to NovelCheck (free)**. Once it is added, its library page opens with **Add to Nightstand**. If the library is slow to show it, the app says to check the book again in a minute.
- **On the web,** the same button reads "Add to NovelCheck (free)", and its Nightstand button stops saying "to get" once the book is added.

## [2.1.59]

### 🏠 The home address reaches every Kindle
- **The home address you save is sent to every Kindle at its next sync,** not only when it checks for updates. Plugin 1.79.0 and Kindle app 1.30.0 take it each time they ask NovelCheck for tasks, and a change (or turning it off) follows the same way. Kindles on the older versions still get it with their update check.

### 🔎 Check a book looks for a free copy by itself
- **The book window searches Project Gutenberg and your automatic catalogs when it opens,** says what it is doing ("Looking for a free copy…", then what it found or where it looked), and offers **Add to NovelCheck (free)** when there is one. Newer books are still under copyright, so most recent books will say none was found.

### 🧰 Fixes from the bug log
- **Free books fails fast.** When the free-book service does not answer, the list now says so at once and stays quiet for ten minutes, instead of hanging for 12 seconds every time. The bug log shows why it last failed. {admin}
- **The bug-log page is quicker.** The count of Kindle backup files is kept for five minutes (it took 8 to 13 seconds to load). {admin}
- **A title Calibre refuses is tried again.** When the name finder's title could not be saved in Calibre (usually because its Content server was behind), it is remembered and tried again at the next daily run.
- **Audiobooks named like a folder get found.** A title such as "A Wrinkle in Time - Madelein L'Engle - 1962" is also looked up as the title and the author, so the audiobook cleanup can suggest its proper name. The suggestion waits for a parent to confirm. {admin}
- **More Kindle files match their book.** Names with the author in brackets ("300 Things I Hope (Iain S. Thomas, Carla Kreuser)"), several site tags, and a series in brackets ("Emma (Barnes & Noble Classics Series)") are read properly. Launchers such as KUAL are no longer listed as books that could not be matched.
- **A book's Hardcover details open faster the second time.** They are kept for a day.
- **Quieter bug log.** "Already running" refusals and ratings cut short by a restart are no longer listed as errors, the cover finder says nothing when it only skipped books it searched this week, and Library cleanup's "Read Calibre again" answers after 15 seconds and carries on in the background. {admin}

### 🗂️ Kindle backups, one Kindle one entry
- **A Kindle's app copy and plugin copy are listed together** under the Kindle's name when they are linked as one Kindle. An app copy that is not linked but is most likely the same Kindle as the person's plugin copy says so, with what to do (link them, then Tidy backups drops the doubled files). {admin}

## [2.1.58]

### 🆓 Free books page
- **Look through free books yourself.** A new **Free books** tab (next to Discover, Wishlist and Events) lists public-domain books from Project Gutenberg with covers. Search by title or author, or tap a subject (Classics, Mystery, Fantasy, Fairy tales and more), then **Add to the library** and it goes into Calibre like any other book. Only people who may add books get the button. A book already in the library says so instead of adding twice.
- **Add other catalogs.** An admin can add an OPDS catalog (for example Standard Ebooks, a library's, or another Calibre-Web) at the bottom of the Free books page, with a sign-in if it needs one. Everyone can then pick it from "Look in" and search it. The password stays on the server, and only books from that catalog's own site are fetched. {admin}
- **Each catalog is a card with its own options:** On or off, priority (the lowest number is asked first), how many books a day may be added from it, search it by itself, a name, sign-in details, and a **Test** button that says whether it answers and has a search. Add legal catalogs by their address as you find them. {admin}
- **Wished-for books with a free copy arrive by themselves.** Every half hour NovelCheck looks at the open e-book wishes. When Project Gutenberg, or a catalog an admin marked "Search it by itself", has the book (the title and author must agree), the copy is added to the library for the person who wished, and the usual "your book is here" notice follows. A wish with no free copy is looked at again the next day, and at most five books are added at a time. Check a book also finds copies in those catalogs.
- **Free books on the Kindle.** The KOReader plugin (1.78.0) has a **Free books** item in its menu (the pen tab, then NovelCheck), and the Kindle app (1.29.0) has a Free books search box on its start page. Type a title or author, or leave it empty for the popular classics, and tap a book to add it to the library.

## [2.1.57]

### 🐢 Book windows and lists are fast again
- **Looking for a free copy never makes a page wait.** The free-copy lookup used to hold up every book window, search result and your Want to read list for up to five seconds. Now the answer is read from memory, and when it is not known yet it is fetched in the background (the free-copy button then appears a moment after the window opens). After the free-book service fails to answer, NovelCheck leaves it alone for ten minutes.
- **Want to read opens quickly.** Your Hardcover shelf is kept for ten minutes (an older copy is shown if Hardcover is down) instead of being fetched on every open.
- **A Kindle that reports an empty list is accepted.** KOReader writes an empty list in a way the server did not understand, so that Kindle's report failed (the "E-a427" error). It now counts as received and the stored list is left alone.
- **Friends no longer get a notifications error.** The bell is hidden for friend accounts, and the free-copy button is only offered to people who can add books.

### 👪 From a reader's feedback
- **The wishlist is private to each person.** Everyone sees only their own wishes. Only an admin sees everyone's and can approve, decline or mark them as got (a parent account used to see and decide them all).
- **The AI & Scans tab is for admins who were given the AI area.** Parent accounts no longer see it in Admin. They keep People & Rules.
- **No home address to set on a person's Kindle page.** The admin sets it once under Admin → Integrations and every Kindle picks it up by itself, so the box is gone from Settings → Kindle. {admin}

## [2.1.56]

### 📡 The wanted-list feed works with LazyLibrarian
- **Each item is plain "Title by Author"** (or just the title when no author is known), with no "(ebook)", "(audiobook)" or "(book)" in it, so a downloader can look the title up. Special characters are escaped properly, each item's guid is marked as not a web address and stays the same, and the channel is called "Books Wanted".
- **One item per book,** however many formats were wished for (an e-book and an audiobook of the same title used to be two identical items, and the second was dropped).
- **A feed for each format:** add `?type=ebook` or `?type=audiobook` to the link. A wish for the book with no format chosen is in both. The Wishlist-sharing card under Admin → Integrations now shows all three links with Copy buttons. {admin}

## [2.1.55]

### 🖼️ A checked book gets its cover right away
- **Check a book now looks for the cover while it checks the book,** so the result (and "Recently checked") shows a real cover instead of a plain card with the title. It waits at most seven seconds for it; the cover finder keeps looking if it finds nothing. Before, a book that was only checked was never in the cover finder's list, so it kept the plain card for good.
- **Books already checked without a cover are looked at too:** the cover finder's next run (and "Find covers now") now includes the last 100 checked books.
- **A Kindle file name left on an author is taken off** ("F. C. Yee .kfx" is now "F. C. Yee"), for new Kindle reports and for books already made that way, when the server starts.

## [2.1.54]

### 🆓 The free copy is offered in a book's window too
- **A book that isn't in the library but is free (public domain) now shows "Add the free copy to the library" in its own window,** next to Nightstand and Wishlist, as well as on the Check a book result. Before it was only on the result card, so opening the book from Recently checked or a list didn't show it. It downloads the copy from Project Gutenberg to the server and adds it to Calibre, not from Hardcover (Hardcover doesn't host books).

## [2.1.53]

### 🔎 Browser errors say more
- **A page error in a bug report now says which file failed to load, the first lines of where it happened, and the page it was on.** Before, a phone's "Script error" came with nothing, so it couldn't be traced (the one from 2.1.42 right after a "More" tap). If the browser itself hides the details (an add-on or a script from another site), the report now says that instead. {admin}

## [2.1.52]

### 🔧 From the log
- **The "main AI isn't working" notice no longer repeats itself.** Gemini had used up its free requests for today, and its second model then failed for another reason, so each rating made a new notice (the time left changed every minute, so none counted as a repeat: 25 in one afternoon). A limit now gives the one calm note ("reached its free limit for today, the local AI is rating books"), counted when it repeats, and the old pile is cleared when the server starts. {admin}
- **A restart no longer shows up as an error.** A rating cut off by shutting the server down was recorded as a failure ("context canceled", five times, which put a warning on Home). It is now left alone, and the book is queued again at the next start. {admin}
- **A book's "more from Hardcover" no longer holds the page.** When Hardcover was resting or busy with background work, opening a book waited up to 88 seconds. It now waits at most six seconds and opens without that part. {admin}

## [2.1.51]

### 🎨 Colour for a Kindle Colorsoft
- **The Kindle app (1.28.0) now has colour.** The spice badges are coloured by level (green for none, then yellow, orange and red), the main buttons are a warm orange and the selected filters blue, and the heads-up and status lines have a soft tint. Book covers were already sent in full colour. A black-and-white Kindle shows the same page in grays, just as readable: the text and borders stay black on a light fill.
- **The KOReader card (plugin 1.77.0)** gives its big Read it / Open button an orange fill on KOReader versions that know colours (a gray one otherwise). KOReader's own menus and dialogs use KOReader's look.

## [2.1.50]

### 🆓 Free books, and your Hardcover Want to read, in NovelCheck
- **A book in the public domain can be added to the library with one tap.** When Check a book (the web, the KOReader plugin 1.76.0 and the Kindle app 1.27.0) finds a book that Project Gutenberg has a free copy of, it offers **Add the free copy to the library**. The title and the author have to agree with the catalog's, the copy goes into Calibre like an upload (checked with Hardcover), and the book shows in the library a minute later, ready to download to a Kindle. Only admins, parents and people an admin allowed to add books can do it (the same limit of 50 a day), and a kid can't.
- **Your Hardcover "Want to read" list, against the library.** Under Check a book, in the plugin (More → Want to read) and in the Kindle app (Menu → Want to read), each book on your Hardcover Want to read shelf says whether it is **in the library** (ready to download), **free** (one tap adds the free copy) or neither (check it, and request it). Nothing is added unless you tap. Needs Hardcover connected under Settings → Connections.

## [2.1.49]

### 🛠️ A wrong file fixes itself instead of stopping the Deep Scan
- **When a Deep Scan finds that a book's file is a different book from its name, NovelCheck now reads the file's first pages and settles it.** If the pages print a different title (and it is certain), the book is renamed in Calibre to what the file really is and the scan goes on with the right book; if the pages say it is the right book and only the file's hidden details were odd, the scan simply goes on. Before, both stopped with a warning. When the first pages don't settle it, it still stops and tells you. This uses the same "Identify books" switch. {admin}

## [2.1.48]

### 🔁 A restart no longer loses what NovelCheck was doing
- **Books that were being rated, or waiting to be, are queued again by themselves** when NovelCheck starts. Before, they went back to "pending" and waited for you to press Rate (with automatic rating off, that was a long wait).
- **A Deep Scan carries on after the last part it finished** instead of reading the whole book again. (If a part was split in two on the way, it carries on from the part before it.)
- **A "Look at all / 10 now" batch on Not sure ratings carries on** after a restart, or when the Deep Scan machine comes back after being off, within five minutes.
- Everything else that runs in the background already started again by itself. A format job (convert, remove) is still lost if it is interrupted; it is quick to run again. {admin}

## [2.1.47]

### 📦 Box sets split themselves when it is sure
- **NovelCheck now reads what a box set holds and splits it into its books by itself** (every half hour, a few at a time, with the same "Identify books" switch as reading the first pages). It reads the set's own table of contents when it has a file, or asks the AI when it doesn't (a Kindle store set has no file). It splits only when it is sure: the title says how many books are inside ("Books 1-3", "Trilogy", "5 Book Set"), that many were found, and, when the AI named them, each one is a real book by that author. Each new book gets rated. A notice says what it split; the split can be undone under Admin → Library → Box sets.
- **When it isn't sure,** it fills in what it found, so a parent only has to confirm with one tap instead of pressing Find. It looks at a set that couldn't be settled again after a week. {admin}

## [2.1.46]

### 📲 People hear when their Kindle needs an update
- **When a new Kindle app or KOReader plugin comes out, each person whose Kindle runs an older one gets one phone notice** ("Open NovelCheck on your Kindle with Wi-Fi on and it updates itself"), once per version, a Kindle that hasn't reported for two months excepted. It is checked every hour, so after you update the server, anyone already behind hears within the hour.
- **The "needs a look" line for a Kindle now says how far behind it is and for how long** ("Kindle app 1.2.0 is out of date (newest 1.26.0): 24 versions behind, on this version for about 31 days"), and has a **Send a reminder** button (on Home and on Health) that sends that person the notice again. It says if they have no phone notifications on. {admin}

## [2.1.45]

### 🔎 The notice says why the main AI failed
- **"The main AI isn't working, so the backup AI rated some books" now ends with what the main AI actually answered** (for example a rate-limit or a wrong model name), so you can tell a quiet limit from a real fault without digging. {admin}

## [2.1.44]

### 🧭 Settings is about me; Admin is about everyone
- **Settings now holds only what is about you:** your password and sharing, your look and notifications, **My Kindle & KOReader**, your connections (Hardcover, Libby, your Audiobookshelf login), a new **My Library** card (how to choose which libraries your Library opens with and which show on your pages), and **Report a problem** (what was called Developer: send a report from this browser).
- **Moved to Admin, where they affect everyone: Diagnostics and bug reports** (the server report, the bug link, plugin logs, the debug recording) are in **Admin → System → "Diagnostics and bug reports"**. {admin}
- **Moved to Admin: "Kindle books NovelCheck doesn't know" and "Kindle backups"** are in **Admin → E-readers & Delivery → "Kindles of the family"**. {admin}
- **Moved to Admin: the wanted-list feed** left the Wishlist page and is in **Admin → System → Integrations**. {admin}

## [2.1.43]

### 🖼️ Book covers are shown whole
- **A cover is no longer cropped in the Library.** Covers a little wider than the card (like "The 10 Laws of Career Reinvention", whose title lost its edge) used to be cut to fit; now the whole cover shows, with a thin margin at the sides when it is narrower or wider than the card.

### 📝 Release notes for the admin side stay with the admin side
- **One note about the AI & Scans page in 2.1.42 wasn't marked for admins, so everyone saw it.** It is now. (Notes marked this way show for admins and parents; an ordinary reader sees none of them.) {admin}

### 🔧 Two odd things on Check a book
- **"Shadow of Kyoshi" showed a long code after the author and never got rated.** Amazon's Kindle puts an identifier after some authors; NovelCheck copied it into the author, so the book never matched its real title and author and sat "In line". It is now taken out (for new Kindle reports, and for books already made that way, when the server starts and when a Kindle app reports), the book is joined with its real entry if there is one, and it goes to be rated.
- **Typing "Merry's Christmas escape by f. Tilly" made the whole thing the title.** When Open Library doesn't know the book, "Title by Author" is now split into the title and the author.

## [2.1.42]

### 🤖 Not sure ratings, and the bigger model, in your hands
- **Admin → AI & Scans now has "Not sure ratings":** every rating the AI wasn't sure of, with how many are still waiting for the bigger model's second opinion, and the whole list to look through. {admin}
- **You decide how they get a second look:** **Look at all now** (one batch), **Look at 10 now**, or **each night: N books** (inside the hours automatic rating is allowed; it says how many were done tonight). A batch shows how far it got and carries on if you leave the page. Each rating gets one second opinion from the bigger model. This needs the Deep Scan machine on your home network (so it costs nothing); if it isn't set up or is off, the buttons say so. Before, this only happened by itself when automatic rating was switched on. {admin}

## [2.1.41]

### 🏷️ See where a book is, right on its cover
- **Every book in the Library now shows small labels on the bottom of its cover for each place it is:** 📘 E-book (the library), 🎧 Audio (audiobook), 📱 Kindle (a Kindle library) and 📚 Shelf (the paper copy). A book in two places shows both; a book that was only looked up says "Not in library". The pepper level stays in the corner.

## [2.1.40]

### 🗂️ Libraries in groups, and one Kindle library per person
- **The Library filter groups the libraries:** **Family libraries** (Calibre, Audiobookshelf, the shelf: shared with everyone), **My libraries** (yours), and, for admins only, **Other people's libraries** folded away. A friend's account still sees only her own. Everyone else already saw the family libraries; nothing about who can see what has changed.
- **Join Kindle libraries (admins, Integrations).** People who have two libraries for their Kindle books (an Amazon import and the Kindle app's store books) get a "Join" button for each, which moves every book into one library called "<name>'s Kindle". Nothing is lost, a book in both is kept once, and nothing happens until you press the button. The Kindle app's store books then go to the joined library. {admin}

## [2.1.39]

### 📖 Digital and physical in one Library
- **A "Show" switch at the top of the Library filters: All, Digital or Physical (the shelf).** Digital is books with an e-book or audiobook copy; Physical is books with a paper copy (your living room bookshelf). A book you have both ways shows in both. A book that is only on the shelf now says "✓ On your shelf" in its window. It is one library with one rating per book, not two. The Kindle app and the KOReader plugin stay digital only.
- **"Save these as my default" now remembers the switch too** (with the ticked libraries), and **"Show everything"** clears both.

## [2.1.38]

### 📚 Choose which libraries your Library shows
- **Library → Filters → Library: tick the libraries you want (for example Calibre, Audiobookshelf, a bookshelf, your Kindle library and Kindle store) and tap "Save the ticked libraries as my default".** From then on your Library opens with only those, so books that were only looked up (Check a book), other people's Kindle libraries and the like stay out unless you tick them. "Use all" clears it. It is saved per person and applies only when you open the Library without a link or a filter already set.

## [2.1.37]

### 🏷️ A book's window says whether it is in your library
- **Right under the title, a line now says "✓ In the library: Calibre, Audiobookshelf…" or "Not in your library. It was only looked up (Check a book) or is on a Discover list or a wishlist, so there is no file to read or download."** Before, a book that was only looked up looked just like one you own, and the answer was far down the window.

## [2.1.36]

### 🔎 The bug log shows what was removed from Calibre
- **A new section lists the last 40 books removed through NovelCheck** (when, who, which tool, Calibre number, title) and, for each, which Kindles still report a file with that title. A book that keeps coming back after it was removed usually means a Kindle file is being copied or matched again, and this shows it. {admin}

## [2.1.35]

### 📥 Add books from a folder
- **Another app can drop books into a folder and NovelCheck adds them (Admin, Integrations, "Add books from a folder").** The folder can hold the e-book, a folder with the e-book and other files, or a zip. Every three minutes NovelCheck unpacks zips, adds the best e-book file for each book to Calibre (epub first, then azw3, mobi, pdf), checks it with Hardcover like an upload, and deletes what it took it from; the extra files (a txt file, a cover) are ignored. A book it can't add is moved to a **failed** folder with a bell notice, and every book added gets a notice too. It waits until nothing in an item has changed for a minute, so a copy in progress is left alone. Off until an admin switches it on; the folder defaults to "to-process" inside NovelCheck's data folder; there is a switch to keep finished items in a **done** folder instead of deleting them. A zip can't write outside its own folder or unpack past 2 GB. {admin}

### 💬 Ask a question about a book
- **Every rated book's window has "Ask a question about this book".** For example, after an LGBTQ+ rating: "Is the character a main character or just mentioned?" The answer is short and neutral (no explicit detail, no spoilers beyond the question) and says where it comes from: **the notes kept when the whole book was read**, or **a best guess from the rating and summary**.
- **Deep Scan now keeps a few neutral notes for each part it reads** (who is on the page and how big their role is, what a flagged item refers to), so these questions can be answered from the book itself, quickly, without reading it again. Books scanned before this need another Deep Scan to get notes; until then the answer is a labeled best guess. The notes are never shown as a rating.
- **Kids can ask only with the parents' "Allow AI features" switch.** A book hidden from someone cannot be asked about. {admin}

## [2.1.34]

### ✨ Smaller things, finished
- **Kids hear back.** When a parent answers a book request (Yes, or not this time), the person who asked gets a phone notice with the answer.
- **Covers and book files use the home address too (app 1.26.0).** When the Kindle is at home and the home address answered, covers, downloads, backups and restores go over the Wi-Fi alone; everything else already did.
- **The app asks again after a moment** when the Kindle has no connection right after the app restarted (for instance after it updated itself), instead of showing "No connection" for what was only Wi-Fi waking up. Reads and the book report only.
- **The Back up button on the KOReader card stays.**

## [2.1.33]

### 🏠 At home the Kindle talks to the server over Wi-Fi, anywhere else over the internet (app 1.25.0, plugin 1.75.0)
- **A home network address, set once.** Admin, Integrations, "Home network address" (like http://192.168.1.20:8080). Kindles with the app or the plugin pick it up the next time they check for updates. Then each request first knocks on the home address for 2.5 seconds; if it answers, everything goes over the Wi-Fi alone, and if not, the main address is used. The answer is remembered for ten minutes, so away from home the wait is at most 2.5 seconds, once every ten minutes. The plugin could already do this with a per-Kindle address; the app could not. Covers and book downloads in the app still use the main address. {admin}
- **"Keep safe" is now "Backups"** in the plugin's More list.

### ⬅️ A back arrow in the plugin's lists
- **The arrow at the bottom left (like the rest of KOReader) now works in NovelCheck's lists:** More goes back to the card, a submenu such as Organize goes back to More, and Check a book results, "Which book did you mean?" and the Nightstand go back to the card.

### 🔧 From the log
- **A Kindle report with a tab or line break inside a file name is no longer refused as "bad request"** (one Kindle had five of these in a row after the plugin was installed). If something else is wrong with a report, the bug log now says what. {admin}

## [2.1.32]

### 💾 Back up from the KOReader card (plugin 1.73.0)
- **The NovelCheck card has a Back up button** next to Sync now, so a backup is one tap away (it still says when the last one was).

### 🎯 The wishlist recognizes the book under another spelling
- **A wish is now met when the library has the same book written a little differently** (for example "Cress" wished for, "The Cress" in Audiobookshelf, or "Meyer, Marissa" as the author), in the format that was asked for. Before, the wish only cleared when the library's record was exactly the one the wish was made on, so some wishes stayed open after the book arrived. Needs the author to be known; the title and the author's last name must fit. Wishes already open are checked on the next round (every ten minutes). {admin}

## [2.1.31]

### 📚 The wanted list: a feed, and a notice when a book arrives
- **A feed of what the family still wants (admins: Wishlist, "Share the wanted list").** An RSS link with a secret in it, so you can share it without a login. It lists each book as "Title by Author (ebook)" or "(audiobook)", never who asked. A book drops off the feed as soon as it is in the library, in the format asked for. You can turn it off or make a new link (the old one stops working). Anyone with the link can read it, so share it only with people you trust. {admin}
- **The person who asked is told when it arrives** (a phone notice, "Your audiobook is here"), and so are the parents (a bell notice, which also goes to their phones). It checks every ten minutes. {admin}
- **A kid who looks up a book above their limit** sees only "This book isn't on your account yet." and a button, **Ask a parent for access**. Nothing about the book (no rating) is shown, and nobody is told until the kid asks. The ask is an ordinary request: a parent says Yes (the book is marked OK and put on their Nightstand) or No. (KOReader plugin 1.72.0, Kindle app 1.24.0.) {admin}

- **A grown-up with a spice limit can still check any book's rating.** If it is above her limit she sees the rating and "Above your spice limit, so it isn't shown in your library", with no Download, Nightstand or request, and the library lists and search keep leaving it out. What is already on her Kindle stays in My Kindle. The same on Check a book on the web: the rating, but not that the library has it. (Kids get "This book isn't on your account yet" and can ask a parent.)

### 🌶️ A spice limit for any account
- **Settings, People now has "Hide books above this spice level" for every account, not only kids.** Pick, for example, Level 3 for a grown-up and she never sees Level 4 or 5 books anywhere (lists, search, Kindle, Nightstand). Before, only kid accounts showed it, and saving a grown-up's account quietly reset a limit she had set herself on her own Profile. Both fixed. Kids keep their own box and age presets. {admin}

## [2.1.30]

### 🔎 Search on the Kindle works like Check a book
- **Look up a book the library doesn't have (KOReader plugin 1.71.0, Kindle app 1.23.0).** Search the library; at the bottom (or when nothing matches) tap **Not here? Look it up online**, pick the book you meant, and it is saved and rated just like in Check a book. Its page shows the rating, the verdict and the summary. If the library has it: Download and Add to Nightstand. If not, it says so and offers **Request the ebook** and **Request the audiobook**, which go on the family wishlist (for a book you have as an ebook, only the audiobook is offered, and the other way round).
- **Kids:** looking up a book from outside the library needs a parent's OK, the same switch as AI features (Settings, People; its label now says so). A book outside a kid's rules gives "No results", as everywhere else. {admin}
- **Harry Potter and other fantasy are no longer marked "Dark Occult" for an invented villain, curse or ritual.** The rating instructions now say Dark Occult is real-world occult practice, and that when unsure about a fantasy novel it is not occult. Books already marked keep their mark until they are checked again. {admin}

## [2.1.29]

### ✨ A calmer home screen, in KOReader and in the Kindle app
- **KOReader card, version 3 (plugin 1.70.0).** A search bar on top, then the book that is next with one big **Read it** button (or **Download** when it is not on the Kindle yet) and the next two titles, then three big buttons: **Nightstand** (with how many), **New** and **My Kindle**. Sync now and More are at the bottom.
- **Kindle app Menu (app 1.22.0).** Only the five lists (Nightstand, New, Discover, Collections, My Kindle), each with its count, so nothing scrolls. Back up, restore, books I hid, install the KOReader plugin, where downloads go, delete crash logs and "Something not working? Send a check" are now under the ⋯ menu.
- **Filters on the book list.** Sort (Recent, A–Z, Author, Spice, Rating), the spice levels, and All / On my Kindle / Not on my Kindle are on the screen itself. The spice names match the website and KOReader.

## [2.1.28]

### ✨ The KOReader launcher card, version 2 (plugin 1.69.0)
- **One big button and what's next.** The card opens on **Open Nightstand** (large, shaded) with the book you are reading or the next one under it, kept on the Kindle so it shows at once. Under it: New in the library, Search, My Kindle, Sync now, then More and Close. The line at the top says who you are and when you last synced.
- **Clearer names, grouped.** "Tidy books" became **Move my books into one folder** (it moves, never deletes, and says so), "Tidy names" became **Show real titles (display only)**, "Undo tidy" became **Undo the last move**, "Download Nightstand" became **Get my Nightstand books**, and "On this e-reader" became **My Kindle**. The list is grouped: **Keep safe**, **Organize**, **Free up space**, **Settings**.
- **Fixed "1 minutes ago"** (and "1 hours", "1 days").

## [2.1.27]

### 📱 NovelCheck in KOReader feels like an app
- **Tapping the NovelCheck icon opens a launcher card** (plugin 1.68.0), like an app's home screen: who you are signed in as, when it last synced and backed up, then big buttons for Nightstand, New in the library, Search, On this e-reader and Sync now, and **More…** for everything else (Back up and tidy, Settings). If the card can't open, the icon shows the list as before.
- **The Kindle app and the plugin share the work on one Kindle (app 1.21.0).** When the KOReader plugin is on the Kindle, the app no longer backs the Kindle up by itself (the plugin backs up the whole Kindle); its Menu says so. Either one works alone.
- **The web Kindle page says what is on each Kindle:** both, only the app, or only the plugin, who does what, and how to add the other from where you are. {admin}

## [2.1.26]

### 📲 The Kindle app installs the KOReader plugin
- **Menu → "Install the KOReader plugin" (app 1.20.0).** The Kindle app puts the KOReader plugin on the Kindle, already signed in as you, the same way the plugin can install the app. It downloads each plugin file beside the old one and swaps them all in only when every one came, so a bad connection never leaves half a plugin. KOReader must be on the Kindle; close and reopen it afterwards. Nothing to type. {admin}
## [2.1.25]

### ⚡ Pages are ready before you open them
- **A change made by someone else (or by a Kindle, or a background job) no longer makes you wait.** Before, any change anywhere threw away every kept page, so the next page you opened was worked out from scratch (Home took 3.6 s on average, the duplicates list 2 s, the integrations check 3.2 s). Now you are shown the kept page at once while it is refreshed behind it. A change you made yourself still shows in your very next page, and a change to who may see what (a library made private, a person's rules, a book approved) still takes effect for everyone at once.
- **Pages people use are kept up to date in the background.** Anything opened in the last half hour is worked out again in the server's memory right after a change or when it gets old, so the next person gets it ready.
- **More pages are kept in memory:** Home, the duplicates list, the integrations check, Health, the Nightstand, a book's page (not while it is being rated), the library list and the Kindle page.
- **The database keeps up to 256 MB in memory and maps the file,** so reads are memory reads.
- Still slow because of what they do: reading Calibre again (it reads the whole library), looking a book up on Hardcover, and a Kindle's report. {admin}
## [2.1.24]

### 📚 KOReader plugin 1.67.0: its own icon, one list
- **NovelCheck has its own icon in KOReader's top bar** (a book with a check mark), in the file manager and in the book's menu. One tap shows one list: Nightstand, New, Search, Download Nightstand, On this e-reader, Finish this book, Sync now, then **Back up and tidy** and **Settings**. Before, everything was inside NovelCheck inside Tools, with a second layer of menus (Kindle care, Automatic) in between. **Automatic** is now inside Settings as **Automatic jobs**.
- If the icon cannot be added (an unusual KOReader version, or a top-menu order of your own that leaves it out), the same list is in a NovelCheck entry in the Tools tab as before, so the plugin is never lost. The plugin updates itself from GitHub; close and reopen KOReader once after it updates to see the icon.

## [2.1.23]

### 📖 Unsure books name themselves
- **NovelCheck reads the pages where a book says what it is, for books it is unsure of.** A book whose title looks like a file name ("_OceanofPDF.com_My_Merry_Mistake", "Unknown") or that Hardcover doesn't know is opened and read in the places a book states its title: the package's own title, author and publisher, the title page and the copyright page (found from the book's own markers, the EPUB 3 landmarks, or the file names "titlepage" and "copyright", or the words "All rights reserved" and ©). When the file's own title and author are on its title page, that is the answer and no AI is asked. Otherwise the AI reads only those pages, and its answer counts only when the title is really printed there. A misnamed book is renamed in Calibre (an unknown author is filled in), and the old name goes in the cleanup log. The ISBN printed on the copyright page (checked for a valid number) is added to a book that has none. {admin}
- **Unsure duplicates settle themselves.** For two entries NovelCheck thinks may be one book but isn't sure, both are read: the same title and author on the pages joins them; clearly different titles mark them as different books. Anything in between (like "Dune" and "Dune Messiah") is left for you. It is on by default and a line on Home turns it off. {admin}

### 🏃 Tasks keep running
- **A task you start from the phone carries on at the server when you close the app or change page.** "Apply all" on audiobook fixes and finding a box set's contents used to stop if the phone left; they now run to the end. Calibre writes, title tidying and duplicate removal already did.
- **Home shows what is running now** (finding covers, comparing with Hardcover, Calibre being read, Deep Scans, rating), with progress, and looks again every few seconds. {admin}

### 🔧 The Kindle app says why it can't read or save
- **When the Kindle's helper doesn't answer (app 1.19.1), the app says so in plain words** instead of "Couldn't read the Kindle library" or "The download failed. Check Wi-Fi": "This Kindle's helper isn't answering. Open KindleForge once (it starts the helper), then open NovelCheck again." This is what your sister's Kindle showed (every read, download and backup got no answer from the helper). The helper is KindleForge's; without KindleForge installed on that Kindle the app cannot save books or read its library.

### 🔕 Quieter Home
- **A Kindle that only runs an older app is a note, not a warning.** It shows as "FYI" on the Health page and stays off Home; it updates itself when opened. A Kindle that hasn't reported for two weeks or has no backup still shows. {admin}

## [2.1.22]

### 🔍 Deep Scan checks it is reading the right book
- **Before reading, Deep Scan compares the file's own title and author with the book.** If both differ (the EPUB for "Quick Start Guide" is really *Wuthering Heights*), the scan stops, nothing is rated, and a warning says what the file is and, when that title is also in your library, which book it is. If only the title differs and the author is the same (another title for the same book, or the wrong book of a series) the scan goes on and a warning says to check the file in Calibre. Files with no title of their own, or "Unknown", always pass. {admin}

## [2.1.21]

### 🔧 One Kindle, one line
- **One Kindle shows once.** Your Kindle appeared twice on Health because the KOReader plugin ("Sam Paperwhite") and the Kindle app ("Kindle (Amazon reader)") report it under different names and nothing tied them together. When a person has exactly one of each that isn't linked yet, they are now joined by themselves at the next sync; with more than one it would be a guess, so nothing is joined (Settings → Kindle: "Same Kindle as…"). Health also groups linked reports into one line. {admin}
- **Home says what is wrong with a Kindle,** not only what to do about it ("Kindle app 1.16.0 is out of date; has no backup in NovelCheck"). {admin}

## [2.1.20]

### 🧹 The Kindle page is tidier
- **It opens on what is on the Kindle.** The list used to start with every book in the Amazon library (541 of 547 on one Kindle). It now starts on **Downloaded**, says "3 on this Kindle · 541 only in the Amazon library", and **All**, **Amazon cloud** and a new **Not in your library** are one tap away.
- **Titles are readable.** File names like "_OceanofPDF.com_My_Merry_Mistake" show as "My Merry Mistake", with no file ending or underscores.
- **Spice labels match the rest of the app** ("Spice level 1: Sweet Romance" instead of "Spice 1 · No Spice"), and the filters say Spice 0–1, 2–3, 4–5.
- **Books with no cover show a clearer placeholder** (a book outline) instead of an empty dark box.

### 🔍 Can I trust the ratings?
- **Home shows how accurate the ratings are,** from people's own levels on books they checked: how often the AI matched exactly and how often it was within one level, with a link to the details. Parents and admins only, once at least five books were checked. {admin}

## [2.1.19]

### 🤖 Autopilot
- **Autopilot (off until you turn it on, from Home).** Every half hour NovelCheck writes the *sure* fixes Hardcover suggested into Calibre by itself, so nobody has to press Apply: titles, authors, series, ISBNs and descriptions matched by ISBN or the exact title and author. Genres, series numbers, covers, guessed titles and removing duplicate copies still wait for you on Home. Home shows whether it is on, how many fixes are waiting, and what it did last; **Turn off** is one tap. It starts off because Calibre has no undo for these writes. {admin}

## [2.1.18]

### 🦈 Easier for people who aren't the admin
- **"What's new" shows each person only what applies to them.** Release notes about the admin side (Health, Hardcover, cleanup, the bug log) are marked and hidden from everyone but admins and editors, and nobody gets a popup when an update has nothing for them.
- **A "Getting started" list on Home for admins** until NovelCheck is set up: add your books, choose an AI, connect Hardcover, add the family, make a backup, set up a Kindle. Each step says what it is for in a sentence and has a **Do it** button; **Hide** puts it away for a week. {admin}

## [2.1.17]

### 📏 Page counts
- **"I Am Number Four" at 868 pages: a 440-page book.** Reading stats (Longest book finished, The doorstop, Fastest finish and the page totals) used the page count the e-reader gave, and an e-reader counts screens, which depends on the font size and can be double the printed length. NovelCheck now keeps the printed page count Hardcover has for each book and uses it when it knows it, falling back to the e-reader's count. Each book is looked at on Hardcover once more to fill it in (a few hundred every few hours), so the numbers correct themselves over a day or two.

## [2.1.16]

### 🧹 Fix titles and covers is easier to use
- **Apply many at once.** A box at the top has **Apply all the sure ones** (titles, series, ISBNs, descriptions and authors matched by ISBN or the exact title and author) and a button per kind (All genres, All series, All ISBNs…). Genres and series numbers are left for you to choose, because Hardcover is wrong about them more often. It asks once before writing into Calibre, and says plainly when the Hardcover job is still running and the buttons will work when it finishes. {admin}
- **It shows what the Hardcover job is doing** (comparing or applying, how many, and why it is waiting) and updates by itself. {admin}
- **Hardcover's promotional tags are no longer suggested as genres** ("Hottest Books of the Season", "Best Books of the Year", "Top 10", "New Releases" and the like). {admin}
- **A book with no cover shows a quiet placeholder** instead of the browser's broken-picture icon, on every screen.

## [2.1.15]

### 🤖 The Hardcover scan carries on by itself
- **Compare with Hardcover resumes after Calibre or Hardcover stops answering.** Before, the scan ended at the first failure (an app restarting, Hardcover's limit) with "0 of 1,320 done" and you had to press it again. Now it says why, waits half an hour and goes on from where it stopped, up to four times. The suggestions found so far are kept, and Stop works while it rests. {admin}

## [2.1.14]

### 🤖 More of it by itself
- **A notice when something stays wrong.** NovelCheck looks at the Health page every ten minutes. An item that has been off for half an hour (Calibre unreachable, the AI stuck, a full disk, Hardcover not connected) sends the admins one notice a day, which goes away when it is fine again. Short blips, Kindles, genres and covers never notify. {admin}
- **The Kindle app reports its own trouble (app 1.19.0).** A bug in the app, a failed update and a failed automatic backup now send their log by themselves, like a failed sync and a failed download already did. A sync that went fine is reported once a day instead of every time. {admin}
- **Clean Kindle logs no longer pile up in the bug log.** A log after a sync with nothing wrong replaces the last one from the same Kindle; logs with trouble in them are kept. {admin}

## [2.1.13]

### 🔍 Five more fixes (all real, from a second look)
1. **The "left out a day later" rule could never trigger.** The quick pass for free books (every three hours) saw only some of the books and wiped what the daily search had noted, so no book was ever seen twice. Only a full, finished search counts now. {admin}
2. **"Show them again" brought the books back, and the next search hid them again at once,** because it kept the old sightings. It forgets them now. {admin}
3. **Kindle app 1.18.2: the sign-in takes the address with a page on it** ("novelcheck.example.com/Kindleapp") as the address. {admin}
4. **Stop works while the Hardcover scan is resting.** It used to wait out the full three minutes. {admin}
5. **The scan's "Waiting a few minutes" note goes away when it carries on.** {admin}

## [2.1.12]

### 🔧 Fixes
- **Check: "Recently checked" shows whole titles.** The spice label took half the row, so titles and authors were cut to "American …" and "S…". The label now sits under the title, and a title can take two lines.
- **Kindle app 1.18.0: when it can't read the Kindle's library, it now says why.** On one Kindle (a Colorsoft) the sync ended with "Couldn't read the Kindle library" and no reason. The app waits longer (150 s instead of 90) and writes what the Kindle's own tools answered into its log, which shows in the bug link. {admin}

### 🔍 Ten fixes from a review of the last few days' changes
1. **A book is left out of the cover lists only after it was still missing a day later.** One search can come up empty because a site was down for a while, and leaving it out on that one miss would have hidden a book that has a cover. (The 23 left out earlier stay out until you press Show them again.) {admin}
2. **The cleanup log folds repeats only for the cover finder.** Other entries (a refused removal, a title fix) are different books each time, so each keeps its own line. {admin}
3. **The Kindle app's sign-in takes the same time for an unknown name as for a wrong password,** so it can't be used to find out which names exist. {admin}
4. **Health no longer waits on Audiobookshelf for its Covers line.** It uses the finished list, and skips the line until the page or the finder has made one. {admin}
5. **The Kindle app's sign-in screen hides the page-up and page-down buttons** (app 1.18.1). {admin}
6. Tests: the KindleForge scripts parse as shell; the two-sightings rule; the Hardcover rest; the cleanup log's folding. {admin}
7. **A README for the KindleForge package folder.** {admin}

## [2.1.11]

### 🎧 Audiobooks
- **The audiobook fixes that were "waiting for you" only because of an old rule now apply by themselves.** NovelCheck used to hold back any audiobook whose ISBN led to a different title, like "Dark Tower II" for *The Drawing of the Three*, even when the author was the same. It already treats those as certain for new matches, but the ones already waiting stayed on the list. At the next round (or **Look now**) the waiting ones by the same author are applied, as long as fixing by itself is on. What stays on the list is only what is really doubtful: a different title by a different author, or a title that looked misspelled. {admin}

## [2.1.10]

### 🏷️ Genres
- **Hardcover's genres now replace the ones the AI made.** 2.1.4 stopped the AI from filling in genres, but books it had already tagged were never looked at again, so they kept the AI's genres. Now every book with AI genres is asked about on Hardcover again (a few hundred every few hours, at Hardcover's pace); where Hardcover has genres they replace the AI's, and where it has none the AI's stay. Calibre's own tags are never replaced. The bug log's Library section now says how many books have genres from Calibre, Hardcover, the AI, or none. {admin}

### 🔧 Ten smaller things
1. **The cleanup log folds repeats.** A cover search that finds the same books missing updates its one line instead of adding "89 of 89" again. {admin}
2. **The cleanup log names the books the cover finder left out** (up to 25). {admin}
3. **Health says when Hardcover asked for a rest** and that everything waits and carries on by itself. {admin}
4. **Health has a Genres line** (from Calibre, Hardcover, the AI's, none) and warns when many books have none. {admin}
5. **Health has a Covers line:** how many books have none, and how many the finder gave up on. {admin}
6. **The Hardcover scan also rests and carries on** when Hardcover says "too many requests" in the middle of a book (before, only between groups). {admin}
7. **Kindle app 1.17.0 shows when its books were last backed up** (in the Menu).
8. **The Admin genres banner shows where genres come from** (Calibre, Hardcover, the AI's). {admin}
9. **docs/AI_GPU.md:** using an Intel Arc or other GPU for the local AI as a separate llama.cpp app, and what fits in 6 GB. {admin}
10. **The bug link counts genre sources** (above). {admin}

## [2.1.9]

### 📴 Offline
- **The Kindle page and the Nightstand's "Put aside" list now open when NovelCheck's server can't be reached,** like the rest of the Nightstand, Home and the Library: they show what was last seen, with the offline banner. Also kept now: Discover, Events, the wish list, Series, reading stats, notices, the e-reader shelf and box sets. (A Kindle's cover pictures on that page show only if the phone already holds them.)

## [2.1.8]

### 🔧 Fixes
- **Cover lists clean themselves.** After a cover search, a book that no site has a cover for (and that has no Audiobookshelf cover) is left out of the cover lists by itself, so nobody has to go through them one by one. Fix titles and covers says how many and has **Show them again**. {admin}
- **Kindle page: no more dead links.** A book in the Amazon cloud list could point to a book NovelCheck no longer has (merged or removed since the Kindle reported), and tapping it said "not found". It now shows as "Not in your library" without a link until the Kindle reports again.

## [2.1.7]

### 🖼️ Covers, for good
- **Hardcover no longer says "too many requests" to everything at once.** The cover finder, the genre scan, ratings and each person's sync all talked to Hardcover separately, so together they went over its limit and the scan did 0 of 1,320 books. They now share one pace per Hardcover account, and when Hardcover asks for a rest, all of them wait. The Hardcover scan waits a few minutes and carries on instead of stopping. {admin}
- **Not a book: leave it out.** In Fix titles and covers, each book with no cover has this button. It drops the book from the cover lists, the finder and the bug log for good (for the junk Calibre entries and free comics). {admin}
- Already there for the rest: **Choose cover** on the same list lets you pick one by hand (a search result, an address or an upload). {admin}

## [2.1.6]

### 📚 Pick where the Kindle app puts downloaded books
- **Kindle app 1.16.0: Menu → "Downloads go to".** Tap it to switch between **Kindle library** (what it did until now: a Kindle book in the Kindle's own library, like any book from Amazon) and **KOReader** (the book as it is, usually an EPUB, in the NovelCheck folder inside KOReader's home folder, the same place the plugin uses). The choice is kept on each Kindle, so you can have KOReader and your wife the Kindle library.

## [2.1.5]

### 🔧 Fixes
- **Duplicates: "Remove" on one book no longer ends with an error.** The page crashed right after removing ("Cannot access 'gone' before initialization"): the copy was removed in Calibre, but the book stayed on screen, the count never updated and the page never read Calibre again. It now updates as it should. {admin}
- **Kindle app 1.15.0 sends new books by itself.** After its automatic sync (at most every 12 hours) the app also sends books NovelCheck doesn't have yet, at most once a day, the same as the Menu's "Back up my books". DRM-free books go into Calibre; books from Amazon's store are left out.

## [2.1.4]

### 📲 Kindle app straight on the Kindle
- **The Kindle app signs in by itself (app 1.14.0).** A copy with no sign-in file now shows a screen for NovelCheck's address, your name and password (and a name for the Kindle). NovelCheck answers with a key, never your password or sync code, and the app keeps it. {admin}
- **A KindleForge package** (`kindle-app/kindleforge`: `install.sh`, `uninstall.sh`, a registry entry) installs the app from the latest release, so a jailbroken Kindle needs no computer or phone. It becomes visible in KindleForge once its entry is accepted into the KindleForge package list. {admin}

### 📲 Kindle app straight from KOReader
- **NovelCheck → Settings → Install the Kindle app** (plugin 1.66.0). On a jailbroken Kindle that already has the plugin, this downloads the Kindle app, signed in as you, and puts the NovelCheck "book" in the library. No computer or phone needed. Close KOReader and open the book called NovelCheck. {admin}

### 🔧 From your list
- **Health: one line per Kindle.** A reader's name showed four times because each Kindle's problems (out of date, no backup, not reporting) were separate lines, and she has an old Kindle entry that never reports. Now each Kindle is one line with everything about it, and a Kindle that hasn't reported for two weeks has **Forget this Kindle** (main admin; its backup files stay). {admin}
- **Duplicates: "These are different books: split them, and remember it."** After ticking "Not a copy", this button makes those entries a book of their own for good. Before, the choice was forgotten and the same two copies were listed again. Nothing is removed from Calibre; Calibre is read again afterwards. {admin}
- **Genres come from Hardcover, not the AI.** The AI no longer fills in genres by itself, and the Admin banner now offers **Look them up on Hardcover now** instead of "Fill in with AI". Books with no genre are looked at on Hardcover again once (a few hundred every few hours, by itself). {admin}
- **Find covers is clearer.** The Fix titles and covers window now says in words what the cover finder is doing (and updates while it works), and what it found last time. {admin}

### 📲 A link to hand out for the Kindle app
- **`/kindleapp`** (any capitals: `/Kindleapp` works): a page that asks the person to sign in, then offers the Kindle app already set up for their account, with a box for the Kindle's name and the install steps. Nothing to type on the Kindle. It says plainly that the Kindle must be jailbroken with KindleForge and that the file goes on over a cable from a computer (a Kindle can't download and install it by itself). Use `https://<your NovelCheck address>/Kindleapp`. {admin}

## [2.1.3]

### 🔎 Audiobooks no longer count as "no cover"
- An audiobook shows the square cover Audiobookshelf holds, so it isn't a book without a picture. Home's "books have no cover" and the Admin count now leave out audiobooks whose Audiobookshelf cover exists (the cover finder still tries to give them a book-shaped one). In the bug link, the "picture the app still shows" column now really checks Audiobookshelf.

## [2.1.2]

### 🔎 The bug link says what each cover-less book is
- Each line in "Books with no cover" now also says **which library holds it and in what format** (Calibre, Audiobookshelf, Libby…), **its Hardcover id**, and **whether the app still shows some picture for it** (an audiobook's square cover). Many of the books on that list are audiobooks or loans, not Calibre books, so sorting real books from junk starts there.

## [2.1.1]

### 📴 A friendlier message when the tunnel can't reach NovelCheck
- When Cloudflare answers 530 or another 52x (it is up but NovelCheck is not: restarting after an update, or the NAS is off), pages now say "NovelCheck's server can't be reached right now. It looks again by itself." and show the offline bar, instead of a bare "Error" on every request. (This is what a phone showed for about 20 seconds while 2.1.0 was starting.)

### 🧹 Tidy backups
- On the Health page, under Backups: **Tidy backups…** shows what it would remove, then (main admin only) removes it: **Amazon's dictionary files** from any Kindle backup, and files in a **Kindle app backup whose identical copy** (same name, same size, same SHA-256) is in the backup of the same Kindle's KOReader plugin. A file with the same name but other content stays, and the plugin's copy always stays. If the app's Kindle isn't linked to the plugin's ("Same Kindle as…" in Settings → Kindle), it says so and leaves its books alone.

## [2.1.0]

Ten smaller improvements.

### 🏠 Home and the phone
- **Home is on the phone's bottom bar** (first tab) instead of hiding under More.
- **Quick actions** on Home for admins: Find covers now, Read Calibre again, Back up now.
- **Kids: "Ask a parent for “…”"** shows when a search finds nothing; it opens Home with the title filled in.

### 🩺 Health and backups
- **Backups** on the Health page: the daily copies with size and time, **Back up now**, and (main admin only) **Download**, so a copy can live somewhere else than the server. `docs/BACKUP.md` says how to restore.
- Health now names **an error that keeps repeating** (like the Deep Scan machine's program crashing: "the same error 30 times"), **Calibre's Content server being behind** (the reason removing copies failed), and **a Kindle with no backup** on the server.

### 📴 Offline mode
- The offline bar now says **when the pages you're seeing were saved**.

### 📖 Kindle app 1.13.0
- **Books I hid** on the Menu lists the books hidden with Don't show this book, each with **Show again**.

### 📚 Docs
- `docs/BACKUP.md`: what is backed up, how to restore, why to keep a copy elsewhere.

## [2.0.1]

### 🔧 Fixes from your phone and Kindle
- **Duplicates:** each book now says in numbers what its button will do: "Stays in Calibre: #609, #1724. Goes to Calibre's recycle bin: #1737." The button names the copies (before it said "Remove the other 2 copies" even when one was ticked "Not a copy", though only the unticked one would go). It updates as you tick.
- **Convert to EPUB in Library cleanup:** every book in the review window now has **Don't convert**; it takes the book off the list for good. (It was only on the Formats window before.)
- **The More sheet on a phone** showed three dots for Home and Kindle; they show their own icons now.
- **Kindle backups** no longer include Amazon's dictionaries (the plugin's whole-Kindle backup skips them too), and the Kindle app leaves out books named by Amazon's code (B0…_EBOK, the odd-looking names): those are bought books, still in your Amazon library. Backups made before stay on the server.
- **Kindle app 1.12.0: Don't show this book.** On a book's page (tap twice): it disappears from your lists in the app and on the web, stays in NovelCheck for everyone else, and Settings on the web can show it again.

## [2.0.0]

NovelCheck 2.0 is about not having to babysit it: it tells you what needs you, checks itself, keeps a safety copy of your data, and lets the family ask for books.

### 🏠 Home is the new start screen
- Everyone lands on **Home** (unless they chose another start page in Profile): their next books on the Nightstand, new books in the library, their asks and the answers, and e-reader books that couldn't be matched.
- **Parents** also see the asks waiting for them, with **Yes** and **Not this time**.
- **Admins** also see **Needs a decision**: books listed twice, Calibre duplicates, titles to tidy, books to convert, books with no cover, ratings to look at and ratings people disagree with, each with the number, what it means and a **Review** button that opens the tool that decides it. **Not now** hides an item for a week.

### 🩺 Health
- **Health** (admins) says whether NovelCheck is working, worst first, each problem with what to do about it: Calibre not read for a day, no AI set up or a big rating backlog, Hardcover not connected, a Kindle that hasn't reported for two weeks or runs an old app or plugin, a nearly full disk, a day of many errors, and the safety copy below. The worst few also show on Home.

### 💾 A safety copy of your data
- NovelCheck makes a copy of its database every day (the first a few minutes after it starts) and keeps the last week, in the **backups** folder of its data folder. Ratings, Nightstands, settings and reading live in that one file, so a bad update or a failing disk can't take them away. To restore: stop NovelCheck, put a backup file in the data folder as `novelcheck.db`, start it.

### 🎯 How accurate are the ratings?
- On a rated book, parents and admins now have **I disagree**: pick the level you would give it. It doesn't change the book.
- The **Accuracy** page (parents and admins) scores each AI model against those levels: how often it was exactly right, within one level, and whether it errs high or low. Admins can press **Use** to give a book the level a person gave.

### 📴 Offline mode when the server is down
- When NovelCheck's server can't be reached, or Cloudflare shows its error page, the app now opens from what it saved on the device instead of showing the error: Home, Library lists, collections, the Nightstand and the books you opened. A bar at the top says "NovelCheck's server can't be reached, so you're in offline mode". It looks again every 15 seconds and reloads by itself when the server is back. Changes (adding a book, a rating) wait until it is.
- Saved copies are this device's and this person's: they are cleared when someone else signs in.

### 🙋 Ask for a book
- Anyone can ask for a book on Home. A parent says yes: the book is marked OK for kids' accounts (the same OK as "Mark as OK" on its page) and goes on that person's Nightstand. A book that isn't in the library yet is approved and stays in the admins' list until someone gets it; **Got it** then puts it on their Nightstand.

### 📖 Kindle app 1.11.0: tools like the plugin's
- **This Kindle** on the app's Menu: **Back up my books to NovelCheck** (sends the books NovelCheck doesn't have, one at a time; Amazon's own protected books are left out, and files over 95 MB are skipped), **Restore books from NovelCheck** (puts back backed-up books that aren't on the Kindle; nothing is replaced) and **Delete crash logs**.
- **Things you ask from NovelCheck's Kindle page now work for the app too**: Back up, Delete crash logs, Download the Nightstand and the self-test. The app does them when it is opened (it can't run on the charger overnight like KOReader). The page only offers the app the ones it can do.
- Not in the app: tidying books into a folder. Moving a book changes where the Amazon reader finds it, and it would lose its place and collections, so it stays a plugin job.

## [1.108.0]

### 📖 Kindle app 1.10.0: sort, the Kindle's ⋯ menu, fuller pages, and an "Offline" fix
- **Sort** every list (Nightstand, New, My Kindle, search): Recent, Name A to Z, Author, Spice low to high, Spice high to low, or Hardcover rating. Tap the **Sort** button above the books to go through them, or pick one from the menu. It remembers your choice. (My Kindle shows Hardcover ratings after the server is updated.)
- **The ⋯ button next to the X** opens the Kindle's own menu, the way KindleForge's does: the sorts, Sync now, the app's own Menu, and Reload.
- **Fuller pages:** a page now counts how much room is really left, so it adds books until the screen is full (before, it could leave a quarter of the screen empty).
- **Fixed: "Offline" that stayed after the Kindle was online again.** The banner now clears as soon as NovelCheck answers anything, it says "Can't reach NovelCheck right now" instead (a slow answer is not always offline), and an empty list says so on the page instead of showing nothing.

## [1.107.0]

### 📖 Kindle app 1.9.1: remove a book from the Nightstand
- On a book's page, the Nightstand button now reads **Remove from Nightstand** when the book is on it (and **Add to Nightstand** when it isn't). Removing hides the book the way Hide does on the web page: it stays in the library and the Kindle doesn't add it back by itself. Adding it again brings it back.

## [1.106.0]

### 🖼️ More covers found
The cover finder now tries more places, in this order, before it gives up: Open Library by ISBN, then **Amazon by the book's ISBN** (its ISBN-10; Amazon has the cover of most print books Open Library lacks), the cover inside the book's file, **Hardcover by the book's ISBN** (exact), Hardcover by title, then the title and author search. It also fixes why books were missed:
- A book written by "Rob Knight with Brendan Buhler" (or "Written By J. K. Rowling, Narrated By Jim Dale", or a list of translators) was only accepted when the found book named the *last* person on the line. Now any person on the line counts, and the main author is the one searched for.
- Titles with brackets or tags are searched without them: "A Longa Marcha [The Long Walk]" is also searched as "The Long Walk", "…(Full-Cast Edition) (Unabridged)" as the bare title, "HP-1 Harry Potter…" as "Harry Potter…".
- When the search finds the right book but Open Library has no picture for it, that book's own ISBN is tried at Open Library and Amazon, and a medium picture is taken when there is no large one.
- Books searched in the last week with nothing found are searched again after this update (they were being skipped).
Still without a cover afterwards: comics and free-comic-day issues, junk files in Calibre ("Quick Start Guide", "server-config"), and obscure books nobody lists. Those need Change cover (web page, or the Kindle app) or Review covers.

## [1.105.0]

### 🔄 The Kindle app and the plugin update from GitHub
- Each release now carries the Kindle app's and the KOReader plugin's files. The app (1.8.0) and the plugin (1.65.0) look at the newest release on GitHub as well as at your server, and take whichever is newer. So a fix to the Kindle app or the plugin reaches the Kindle without you updating the server first.
- A GitHub update is taken only when your server is new enough for it (each release says the oldest server it works with), so an app never ends up talking to a server that can't answer it. Servers older than 1.105.0 don't say their version, so they keep getting updates from themselves only.
- The Kindle needs internet access to GitHub for this. If GitHub can't be reached, nothing changes: the server's own update still works.
- **Spice filter in the app by number:** the Kindle app's All / No Spice / Closed Door / Open Door buttons are now All and the levels 0 to 5, and several can be ticked at once (like 1 and 2 together).
### 📖 Kindle app 1.9.0: a menu button at the top left, Change cover, works without Wi-Fi, fits the screen
- **Navigation where you expect it:** the top bar has **☰ Menu** at the left (it becomes **‹ Back** inside a book, a collection or the menu), the page's name in the middle and **Sync now** at the right. The menu is its own screen with the search box, the five lists, the version, who is signed in and Send a check, so a list gets the room. A book's actions (Download, Add to Nightstand, Change cover, I finished it) stay at the bottom of the book.
- **Change cover before downloading:** on a book's page, **Change cover** shows the covers NovelCheck found (two across); **Use this** makes it your cover on every screen and on the web, and on the Kindle's library tile when the book is downloaded. **Back to the usual cover** undoes it. It changes your own cover; an admin still sets one for everyone from the web page.
- **Saved copies:** the lists (Nightstand, New, Discover, Collections, My Kindle) and the pages of books you opened are kept on the Kindle. They show at once when you open a tab, and the fresh ones replace them. The app also keeps the ratings and pages of the books that are on the Kindle (a few at a time in the background), so without Wi-Fi you can still see spice levels, content and the heads-up.
- **It says when it is offline:** a line at the top says "Offline: showing what was saved Mon Nov 24, 10:05 AM". A download pressed without Wi-Fi says "Waiting for Wi-Fi" and starts by itself when Wi-Fi is back (while NovelCheck is open).
- **It says when it is out of date:** if the last sync was over 12 hours ago, the line under Sync now reads "Not up to date. Last synced Mon Nov 24, 4:10 PM".
- **Signed in as:** the header shows which NovelCheck user and Kindle name the app is using.
- **Less scrolling:** a list page holds as many books as fit the screen, and Prev / Next turn the page. Only a book's own page scrolls (with ▲ ▼).
- The first time, the server still has to be updated to 1.105.0 (and the Kindle app and plugin updated from it). After that they can run ahead of it.

## [1.104.0]

### 📖 Kindle app 1.6.0: no more dead space
- **The layout no longer relies on flexbox.** The Kindle's browser showed every row stacked in one column (cover, then title, then chip, then the Download button on its own line), which left most of each row empty. Covers now sit on the left, the Download button on the right and the title, author and details in between; the header is one line.
- **More about each book** in the lists: its series and number, Hardcover readers' stars and its genres, under the author.
- **The version line says whether the app is current**: "v1.6.0 · up to date", "v1.7.0 is ready", or "couldn't check for updates". (Your Kindle was already on the newest version, 1.5.2, so there was nothing to offer.)
- Not yet seen on a real Kindle: the old browser may still surprise.

## [1.103.0]

### 🧹 Clean-up
- **Wrong merges:** two books with the same ISBN are no longer joined by themselves when they sit at different places in a series or their files are very different in size (an ISBN can be wrong on one of them). They are listed for a person to look at, with the reason. This is how "The Lost Files: The Fugitive" ended up with "Six's Legacy".
- **Kindle page:** a parent can pick a kid's Kindle.
- **Adding books:** people who aren't admins can add up to 50 a day, and the bug link lists the latest additions and who made them.
- Behind the scenes: the routes and the Kindle copy code were split into smaller files. A security scan found nothing the code uses.

## [1.102.0]

### 📚 Add books by drag and drop
- The Library has an **Add books** box: drop e-books on it (or tap to choose them). Each goes straight into Calibre, then NovelCheck asks Hardcover what it really is. A sure match fixes the title, a missing author, the series and the ISBN by itself. When Hardcover isn't sure, a small form shows its best guess (or empty boxes): confirm or correct the title and author and press Save. A book that's already in the library is refused with a clear message.
- Admins can do it. Anyone else needs **Allow adding e-books** on their card in Readers (off for everyone until you switch it on). People can fix only the books they added, for a week.
- Each file gets its own row with a **progress bar** (uploading %, then "Checking with Hardcover…", then the result: green when it's done, amber when it needs your look, red when it failed).
- A book that has no cover gets Hardcover's. A file whose ISBN leads to a different book is never renamed: it is only offered as a guess.
- Tested with a pretend Calibre and Hardcover; not tried against your real ones yet.

### 🔧 Kindle page progress bars
- The bar showing how far along a book is on the Kindle page was being blocked by the app's security rules and did not show. Fixed.

## [1.101.0]

### 📱 A Kindle page in the main menu
- **Kindle** shows one Kindle at a time (pick one if you have several): its KOReader plugin and Kindle app together, how many books and when it last reported, every book with its cover, Spice level and Door, how far along it is, and whether it is downloaded or only in your Amazon library. Filter by Downloaded, Amazon cloud, No Spice, Closed Door, Open Door or Not rated. Below: the books that left it, and the things you can ask it to do (sync, back up, send a book, clean up).

### 🐞 The bug link folds repeated errors
- The same server error that happened dozens of times (like the Deep Scan crashing) is now one line with how many times and since when, so other errors are not buried.

### 🧹 Two cleanup fixes
- **Duplicates:** when NovelCheck lumps a different book in with real copies (for example "The Lost Files #10: The Fugitive" with two copies of "Six's Legacy"), tick **Not a copy: a different book, keep it too** on that entry. Only the remaining copies are removed.
- **Convert to EPUB:** each book on the list now has **Don't convert**. It is never offered again (the "did not convert" list has **Offer again** if you change your mind).

## [1.100.0]

### 🏷️ Genres come from Hardcover first
- A book Calibre has no tags for now gets its genres from Hardcover's genre tags (found while NovelCheck looks up ratings). The AI is asked only when Hardcover has nothing that fits. Calibre's own tags still win, and a later Calibre sync keeps Hardcover's genres. Genres the AI made earlier are replaced when Hardcover knows the book. The genre chip's hover note says where it came from.

## [1.99.4]

### 🖼️ Covers for books copied from a list
- About 60 well-known books (like Neuromancer, Hyperion, Snow Crash) had no cover because they were imported as "Neuromancer - William Gibson - 1984" with the list's name as the author, and the cover finder searched that whole text. It now takes the title and author out of such a title. Books it searched before without success are searched again on the next run.

### 📖 Kindle app 1.5.2
- **The launcher stops a still-running copy of the app before starting the new one**, so reinstalling from the zip really shows the new version instead of the old screen.
- The app tells NovelCheck its version and name each time it asks for an update, and the bug link lists when each Kindle app last did ("Kindle app: last time it asked for an update"), so it's visible whether the app reaches the server at all.

## [1.99.3]

### 📖 Kindle app 1.5.0: Discover and Collections
- **Discover** tab: the web app's Discover rows (popular now, new in your libraries, the family's favorites, the season's books), showing only the books you already have, so each one can be downloaded to the Kindle.
- **Collections** tab: your family's collections and the **AI-made ones** (marked "Made by AI"). Open one to see its books; a kid's limits apply as everywhere else.

## [1.99.2]

### 📖 Kindle app 1.4.2
- **Covers have a second way in.** If the first way fails on the Kindle's old browser, the app has the Kindle download the picture itself and shows that file. The app logs which way worked, and the bug link shows it.

### 🏷️ Calmer content labels
- Some built-in labels now read in a plainer tone: **Strong language** (was Strong profanity / F-word), **Mild language**, **God's name used as a curse**, **Crude humor**, **Graphic death scenes**, **Disturbing changes to bodies**, **Dead bodies**, **Drug use**, and **LGBTQ+ characters or themes**. Ratings, filters and each person's Hide / Heads-up choices keep working, and the old names are still understood.

## [1.99.1]

### 📖 Kindle app 1.4.1
- The app only reports real book files. Items like KUAL's launcher or a scriptlet no longer show up as "books NovelCheck couldn't match".

## [1.99.0]

### 📖 Kindle app 1.4.0
- **It shows its version** under the name at the top, and **Synced 2 h ago** under Sync now. The NovelCheck logo is in the header.
- **Covers**: small covers in every list, and the big one on a book's page. They load one at a time and the app logs how each went (the bug link shows it), so a cover that fails says why.
- **Spice filter** under the tabs: All, No Spice, Closed Door, Open Door. Each book shows its spice level and door as a badge.
- **Download all of my Nightstand** (the plugin's Download Nightstand), one book after another.
- After a sync, "On Kindle" follows what the Kindle really has, so a book deleted on the Kindle goes back to Download.

### 🔗 The plugin and the app are one Kindle
- **Settings → Kindle & KOReader → Your e-readers** now lists each Kindle once, with the KOReader plugin and the Kindle app under it. **Same Kindle as…** links them by hand; NovelCheck offers the link when it sees a plugin and an app that aren't linked, and links them by itself when their names match.
- **Name the Kindle when you download the app** ("Sam Paperwhite", the name its plugin uses): the app reports as "Sam Paperwhite (Amazon reader)", so the two are linked from the start.
- The Kindle list says when a Kindle's **app is out of date** (as it already did for the plugin).

### 🧹 Removing extra Calibre copies, again
- A book that Calibre's Content server doesn't know yet (its files are in the library) used to count as "already gone". Now the page says how many aren't removed because of that and to restart the Calibre app, and a 🔔 notice stays until it catches up.
- A batch Calibre refuses ("Foreign key violation: authors is still referenced") no longer stops everything: the books go one at a time, the ones Calibre won't take are named, and the rest are removed.

## [1.98.4]

### 📖 Kindle app 1.3.2: updates itself
- The app now installs a new version by itself when it opens (and restarts); the **Update** button stays only if that didn't work, to try again. An app older than 1.3.2 still needs one tap on **Update** at the top to get here.

### 📚 Books I've read
- The Library's filters have **Books I've read**: only the books you've finished (on your Nightstand, or marked read in an import or on Hardcover, as Stats counts them), or only the ones you haven't. Everyone sees their own.

## [1.98.3]

### 📚 Open a book from your reading
- **Tap a book on the bookshelf** (covers or spines) to open its page, where **Change cover**, your rating and the rest are. A changed cover shows on the shelf at once.
- In **Stats**, a book's page now has **Open the book** (it used to only jump to the Library).

## [1.98.2]

### 🧹 Removing extra Calibre copies works when Calibre lags
- The copy that stays now counts when its file is in your library, not only when Calibre's Content server lists it. The Content server doesn't see books added with Calibre-Web until it restarts, so removals like "Yesteryear" were refused with "the other one is already gone" although it wasn't. Now the extra copy goes. A copy is only refused when it really is the last one (neither Calibre nor the library folder has another).
- **Library cleanup tells the bug link what it didn't do.** Every action on the Library page that is refused, fails, or skips or leaves out items is noted with what was asked and the answer, as are the Formats, cover finder and Hardcover jobs (with the books they couldn't do). The bug link shows it under "Library cleanup: what wasn't done", to work out what cleanup still needs.

### 📖 Kindle app 1.3.1
- **Page buttons instead of slow scrolling.** E-ink redraws a scrolling page over and over, so a long page now shows **▲ ▼** buttons that move it most of a screen at once. Each list and book page starts at the top.

## [1.98.1]

### 📖 Kindle app 1.3.0
- **A fuller book page**: the cover (it didn't load on the Kindle before), spice level with its door, your heads-up, what the book contains (as on the web page), genres, Hardcover readers' stars and yours, and the summary.
- **Add to Nightstand** and **I finished it** (with stars; it marks the book finished in NovelCheck and Hardcover, like the plugin does at the end of a book) on the book page.
- **Covers for downloaded books.** After a download, the app puts the book's NovelCheck cover where the Kindle looks for it, so it shows its cover instead of a plain tile. Books downloaded before this keep the plain tile until they're downloaded again.
- **Nothing extra in the library.** The check that used to be a **NovelCheck Check** "book" (and its result) is now **Send a check** at the bottom of the app; the app removes the two old items by itself after it updates.
- **It tells NovelCheck what it did.** After each sync and any failed download, the app sends its log to the bug link, so problems show without anyone reporting them.

### 🧹 Fixes
- **Removing extra Calibre copies:** when Calibre's Content server is behind your library (books added with Calibre-Web aren't seen until it restarts), NovelCheck now says so plainly, and a 🔔 notice stays until the Content server catches up (checked every hour). The same cause stopped tidying titles.
- **Covers:** a book-shaped cover now wins over an audiobook's square one, and the cover finder looks for one for audiobooks too.
- **Report a problem or idea** now sends what was on the screen and the app's recent log along with the words.
- **Clean up this Kindle** in the Kindle remote (your idea): moves the Kindle's books into KOReader's library folder and deletes the extra copies of the same book, keeping the one read furthest.
- The bug link lists e-reader books NovelCheck couldn't match.

## [1.98.0]

### 🎚️ What to hide or flag, per person
- **Profile → What to hide or flag**: each grown-up picks, for every content label, **Hide** (the book stays out of their pages), **Heads-up** (it shows, with a note at the top of its page) or **Don't mention**. Spice has two settings: hide books above a spice level, and a heads-up from a spice level. Kids' accounts keep the rules a parent sets.
- A heads-up for spice on a book a Deep Scan has read says where: "Spice level 4: around 42% in (Chapter 12)".

### 🧹 Simpler to find your way
- **One Remove… button** on a book's page with what "remove" can mean for you: from my library, from a list, ask to delete it for good, and (main admin) delete its files.
- **One set of words**: Nightstand, e-reader, and Spice level with No Spice / Closed Door / Open Door as its short description (the web app, the plugin and the Kindle app).
- **Every e-reader tool in Settings → Kindle & KOReader**: the plugin and the Kindle app, your e-readers and matching, books that left, the Kindle remote (a parent can pick a family member's), unknown Kindle books and Kindle backups (admins), reading sync, and the manual KOReader setup folded away at the bottom.
- **Five admin tabs**: AI & Scans (Deep Scan under it) · People & Rules · Library · E-readers & Delivery · System (Toggles, Integrations, Usage). One server check, on the Integrations page.
- **One Fix titles and covers page** in Admin → Library: every book that needs a tidier title, Hardcover's corrections or a cover, each with its own Apply, and buttons to start the finders.
- "Hide" now means only taking a book out of your own library. The Nightstand's 🙈 is **Put aside**, and an e-reader file that isn't a book is **Not a book**.

### 💾 Restore from NovelCheck (plugin 1.64.0)
- **Kindle care → Restore from NovelCheck…** puts back every file from the e-reader's backup that is missing (books, KOReader settings, reading progress, highlights, other plugins). It never replaces a file that is there, and **Stop current job** stops it.

### 🐞 For the bug link
- It lists the family's own filters and each Kindle backup (files, size, newest file, unfinished pieces).

## [1.97.0]

### 🗑️ Leaving the Kindle, and who deletes
- **When a book leaves an e-reader** (deleted on the Kindle, or an Amazon book removed to the cloud), the Kindle app and the KOReader plugin (1.63.0) ask: **Keep** it in NovelCheck, **Remove from my library** (only you stop seeing it), or **Remove, ask to delete** (it goes on the main admin's delete list). Books still waiting are listed in **Settings → Kindle & KOReader**, with the ones you removed and **Show again**.
- **Remove from my library** is also on every book's page, for anyone.
- **Only the main admin deletes a book's files** from the library: Remove from Calibre, Remove duplicates, Remove formats, and Delete on a delete request. Other admins can still review and dismiss requests.
- A deleted book's rating and cover are always kept. If it comes back, it gets them back, and a rating made under older rules now says **Older rating** (on the book's page and in the Kindle app's My Kindle list) so a parent can re-rate it.

### 🖼️ Change cover
- **Change cover** on a book's page: pick one of the covers found online or **upload your own**. Only your view changes. An admin can tick **Use it for everyone**, which wins over Calibre's cover. **Back to the usual cover** undoes it.
- Fixed: Open Library covers never loaded in Review covers (Open Library now sends its pictures from archive.org).
- Fixed: the Library page (and now the new cover and Kindle pages) could fail to open offline, because a page script wasn't kept for offline use. A test now catches it.

### 📖 The Kindle app does more (app 1.2.0)
- **Sync now** (it replaces Report my books) does everything at once, and the app also syncs by itself when opened, at most every 12 hours. Nothing runs once it's closed.
- **Store books are rated.** Books bought on Amazon or borrowed with Kindle Unlimited, downloaded or still in the cloud, join a private "Kindle store" library and NovelCheck rates them like any new book. The new **My Kindle** tab lists every book on the Kindle with its spice level, how far she is and whether it's only in the Amazon library.
- **Amazon's reader counts as reading.** How far she is in each book, and the books she finished, reach her Nightstand (Currently reading, Finished) and Hardcover, as the plugin does for KOReader.
- **Highlights and notes** from Amazon's reader (the Kindle's "My Clippings" file) appear on each book's page, like the plugin's.
- **Words looked up** in the Kindle's dictionary appear on each book's page under **Words I looked up**, with the sentence they were in.
- **Remove store books from a Kindle.** In the Kindle remote, a downloaded Amazon store book can be removed from a Kindle with the app; it stays in the Amazon library. A parent can pick a kid's Kindle in the remote (**Whose Kindle**). Other books still need NovelCheck's backup before they can be deleted.
- **Plugin and app on one Kindle:** the app reports under its own name, "Kindle (Amazon reader)", and leaves the books only KOReader reads to the plugin, so nothing is done twice.

### ⚡ Check a book waits less when Google is busy
- When a person is waiting and Google answers "too busy" twice, the next Google model (Gemma, which often takes its full 30 seconds) is skipped and your local AI rates the book right away. The 🔔 notice says Google was busy instead of warning that the main AI isn't working.

### 📖 Plugin or app?
- **Settings → Kindle & KOReader** now says when to use the KOReader plugin, the Kindle app, or both, with both downloads side by side.
- Parents can download the Kindle app already set up for another family member, as with the plugin: open that person's KOReader setup from Accounts.

## [1.96.0]

### 📖 NovelCheck on a Kindle without KOReader
- **Settings → Kindle & KOReader → No KOReader? The Kindle app** downloads a small app for a jailbroken Kindle with KindleForge, already connected to your account. Unzip it onto the Kindle and a **NovelCheck** book with the NovelCheck cover appears in its library.
- Tap it to see your Nightstand and the newest books, search the library, and open a book for its cover, spice level, verdict and summary.
- **Download** puts the book straight into the Kindle's library as AZW3, which Amazon's reader opens. A book NovelCheck only has as EPUB is converted by Calibre first ("Getting it ready for Kindle…"), which needs the Calibre Content server set up.
- **Report my books** sends NovelCheck the books in the Kindle's library, including the ones in the Amazon cloud, with how far she is in each. They show under Your e-readers and can join her Nightstand like the plugin's reports.
- Nothing runs on the Kindle after the app closes.
- **NovelCheck Check**, a second book the download adds, tests what the app needs on the Kindle (KindleForge's helper, the library, reaching NovelCheck) and sends the result to the bug log. It changes nothing.
- The app grows its text and buttons to the Kindle's screen and offers to turn on Wi-Fi when it's off.
- **The app updates itself.** When NovelCheck has a newer version of the app, an **Update** button appears at the top; one tap fetches it and restarts the app. Your sign-in stays.

### ✂️ A shorter KOReader plugin menu (plugin 1.62.0)
- The menu went from 27 items to 9: **Search**, **Nightstand**, **Download Nightstand**, **New**, **On this device**, **Finish this book…**, **Sync now**, **Kindle care** and **Automatic**, with **Settings** last. Same words as the Kindle app where they overlap.
- **Sync now** does in one tap what used to be four: report the books, send highlights, sync reading statistics and do the tasks from NovelCheck.
- **Kindle care** holds back up, tidy, undo tidy, tidy names, delete finished books and delete crash logs. **Settings** holds set up, connect, device name, update, stop, resume, developer tools and about.
- **Copy my Kindle to NovelCheck now** is gone: **Back up** already copies everything, books included. The automatic copy that ran when the daily backup was off is gone too.
- The switches under **Automatic** have shorter names, here and in NovelCheck's Kindle remote.

## [1.95.0]

### 📴 Read your books offline
- When you open a book in NovelCheck's reader, it stays on your phone or tablet: the last 5 books you opened, with your place in each. Your Nightstand, its covers and those books' pages open without a connection too.
- Your place is saved on the device while you're offline and sent to NovelCheck when you're back online.
- **Sign out** and **Switch profile** clear everything kept on the device, so the next person starts clean.

### 🙈 A book you ask to delete is gone for you at once
- After **Request to delete**, the book leaves your Library, Nightstand suggestions, Discover and search right away. An admin still decides whether it's deleted; if they keep it, it stays hidden for you.

### 📚 Show on my pages
- Each library on the Libraries page has a **Show on my pages** switch. Turn one off and its books stay out of your Library, Discover, Nightstand suggestions and search (nobody else is affected).
- Admins start with other people's private libraries switched off, so a family member's private Kindle library no longer fills the admin's pages. Turn it on any time.

### 🔎 Ratings use what the AI knows about the book
- The AI now rates from everything it knows about a book (its text, reviews and reader discussion), not mainly the blurb, the way the family's Gemini Gem does. It always decides LGBTQ+ content on its own, and the verdict says plainly whether the book is free of nudity, solo acts, explicit content, LGBTQ+ themes and dark occult content. Books already rated keep their rating.
- `docs/GEMINI_GEM_RULES.md` holds the same rules written for a Gemini Gem, so the Gem and NovelCheck rate alike.
- A friend's account no longer asks for the notices bell or Hardcover's extras (it isn't allowed them, so each try was an error in the log).

### 🌙 Google's daily limit is a note, not a warning
- When Google's free Gemini has used up its requests for the day and your local AI takes over, the 🔔 notice now says so calmly ("reached its free limit for today, so the local AI is rating books") instead of warning that the main AI isn't working. Check now shows it as "Free requests for today used up", and the Check a book log says "daily limit reached".

## [1.94.2]

### ⚡ Check a book doesn't wait on a struggling AI
- When Google's AI was busy or out of its limit, Check a book waited (up to 2 minutes per model, plus pauses of 3, 8 and 20 seconds to try again) before moving to the next AI. While someone is waiting on Check a book, each online AI now gets 30 seconds and no second try, then the next one answers. Background ratings keep waiting patiently.
- The bug log has a new **Check a book** section: each check, how long the lookup and the rating took, and every AI asked (how long, and why it failed).

## [1.94.1]

### 🔢 Removing a duplicate keeps the ISBN
- Duplicates are grouped by title and author, so two editions with different ISBNs are one group. When the copy you remove holds the book's only ISBN, the copy that stays now gets it first (its other identifiers are kept), so the book doesn't lose its ISBN.

## [1.94.0]

### 🖼️ Covers for Kindle books, and ISBNs kept
- **Why so many books had no cover:** Google Books' daily limit ran out partway through the cover search, and every book after that was counted as "nothing found" and left alone for a week. Now a refused search (Google's limit, a dropped connection) is not a miss: the book is searched again on the next run, and Google is left alone until its limit starts over. Books marked "nothing found" by older versions get searched again.
- **New places to find a cover:** the cover inside the book's own file (EPUB, MOBI, AZW, AZW3, from Calibre or the Kindle backup; covers stay readable even in DRM books), and Amazon's cover by the book's ASIN (from a free-book list or the Kindle's file name). Most free Kindle books have no ISBN, but every one has a cover in its file and on Amazon.
- **ISBNs are kept:** when the cover search finds the book on Open Library or Google Books with an ISBN, the book gets that ISBN.
- **Fewer Google lookups:** Google is asked for two spellings of a title at most, and not at all by the quick pass for free books, so its daily limit lasts. Book descriptions (looked up before rating) also leave Google alone once its daily limit is used up, and use Open Library meanwhile.

### 🔒 Safety fixes from a code audit
- A Kindle named ".." could reach outside its own backup folder. It now stays in its own.
- The sign-in limits now trust the visitor address that Cloudflare passes along only when the connection comes through the tunnel on this machine, so nobody on the home network can dodge them.

### ⬇ Download the Kindle backup in parts
- **Library cleanup → Kindle backup** now offers **Everything**, **Apps and settings** (KOReader, plugins, settings and reading data: everything that isn't a book), **All books** and **DRM books** (only the locked ones), each as its own ZIP.

### 🤖 Google's Gemma works as a fallback AI
- NovelCheck sent every Google model a "think a little" setting. Gemini models accept it, but Gemma refused every request ("Thinking level is not supported for this model"), so the third model in your list never rated a book. Gemma now gets the request without it.

### 📚 Tidy titles in Calibre no longer stops on one book
- Some Calibre entries carry the author in the title ("An American Sickness - Elisabeth Rosenthal", "Bad Beginning - Snicket, Lemony"), left by an older Kindle copy. NovelCheck's safety check took them for different books, so **Tidy titles in Calibre** and **Remove duplicates** stopped. They're now recognized (the part after the dash and a leading "The" are ignored for the check), and one book that really differs is skipped with a note while the rest go ahead.

### 🔢 More ISBNs from the Hardcover cleanup
- **Fix Calibre details from Hardcover** now also finds books on Hardcover by their title without a subtitle or series note ("Loving the Lonely Viscount: A Chasing Love Novella (Chasing Love Series)" is found as "Loving the Lonely Viscount").
- When Hardcover doesn't know a book with no ISBN, the scan offers a **best guess** ISBN from Open Library (same author, same title). It may be another edition, so it's only offered, marked "best guess"; nothing is saved until you tick it.
- The card says how many library books still have no ISBN. Many free Kindle books have none at all, since Amazon doesn't require one.

### 🏠 The Kindle can use NovelCheck's home address (plugin 1.61.0)
- **Connect to NovelCheck** has a new **Home address** field, like `http://192.168.1.20:8080`. At home the plugin talks to NovelCheck straight over Wi-Fi, without the internet, the tunnel or a name lookup. Away from home it tries the home address for 2 seconds at most, once every 10 minutes, then uses the main address. Progress sync and statistics sync keep using the main address.
- You can also set it from **Settings → Kindle & KOReader → Kindle remote → Home address**; the Kindle picks it up at its next sync.

## [1.93.2]

### 📶 A dropped Wi-Fi no longer fails the backup (plugin 1.60.6)
- **Why the backups failed:** your log shows every failed file failed for one reason: the Kindle lost its connection partway ("temporary failure in name resolution", "cannot assign requested address"). The backup then kept going and marked each remaining file as failed within seconds (272 at once).
- **Now:** when there's no answer at all, the backup waits 20 seconds and sends the same piece again. After three tries in a row it stops, says the Wi-Fi dropped, and leaves the rest for the next run, which carries on where it stopped. Nothing is counted as failed for a dropped connection.

## [1.93.1]

### 🔎 The same book under different file names
- **Kindle remote → "The same book more than once" now finds copies whose names differ**: "Fall of Five, The - Pittacus Lore (4006).epub", "Pittacus Lore - The Fall of Five.epub" and "The-Fall-of-Five.epub" are one book. NovelCheck tries every reading of a name, undoes Calibre's number "(4006)", the library-style "…, The" and hyphens between words, and also matches through your library. A reading whose "title" is really an author's name is ignored, so an author's other books don't get lumped together.
- **The extra copies can be deleted even when they aren't backed up**, because the ★ copy stays on the Kindle (the Kindle checks it is still there before deleting anything; plugin 1.60.4). Other deletes still need a backup.
- **The Kindle now reports each book's real title and author**, read from KOReader's own list (the one behind the cover view, filled from inside each book), instead of guessing from the file name. So **Report books on this device** and **On this device** show the book's name, not the file's, and copies are recognized by it (plugin 1.60.5). A book KOReader hasn't listed yet is opened for its title (EPUB, FB2 and text only, up to 100 per report).
- The same tidying helps the Kindle backup recognize books you already have, so fewer land in "Books NovelCheck doesn't know".

## [1.93.0]

### ✂️ Shorter, plainer wording
- **The first-run guide is about half as long**, one idea per sentence, for everyone, parents, admins and friends.
- **The Kindle remote, Library cleanup cards, Backup AI, plugin and delivery screens say less**: what to do, what happens, and the one warning that matters.
- **The Kindle plugin's messages are shorter** (plugin 1.60.3).
- **Then the rest of the app too:** about 40 more help texts and confirmations in Admin, Library cleanup, Audiobookshelf, Hardcover, Libby, stats, events, notifications, uploads and duplicates say the same in fewer words. The pepper descriptions and the step-by-step import instructions stay as they are, since they need every word.
- A writing guide for the app is in `docs/WRITING.md`.

## [1.92.2]

### 📚 The same book more than once on your Kindle (plugin 1.60.2)
- **Settings → Kindle & KOReader → Kindle remote now lists books that are on the Kindle more than once** (for example "The Fall of Five" three times under three file names), with how far you read each copy. The copy read furthest is marked ★; **Keep the ★ copy, delete the others** removes the rest at the Kindle's next sync (only copies NovelCheck holds a backup of). The plugin now tells NovelCheck how far into each book you are.

### 🩺 The self-test says what it is doing
- **Run self-test** and **Send log** now show a message for each step ("asking NovelCheck (2/3)", "sending the log") and never block the screen while they wait; a failed send is tried again a few seconds later without holding the Kindle. Before, a slow connection made the Kindle sit silent for a minute or more.

## [1.92.1]

### 🧯 Kindle-store books are kept out of KOReader's library (plugin 1.60.1)
- **The likely cause of KOReader stopping:** Tidy moved Kindle-store books (KFX, AZW and protected AZW3/MOBI) into Books/NovelCheck, where KOReader looks for covers and titles. KOReader cannot open those books, and trying to can make it stop. **Tidy now leaves them where they are**, and **at start the plugin moves any it finds in the library folder back to the Kindle's documents folder** (where Amazon's reader shows them), with their reading data, without overwriting anything, and NovelCheck's backup copy moves too.
- **The plugin no longer opens books to read their titles** unless they are EPUB, FB2 or plain text.
- **The plugin's log now names each automatic job as it starts, and every tenth book a long job works on,** so if the Kindle stops again the last line says where.

## [1.92.0]

### 🎮 Kindle remote in Settings (plugin 1.60.0)
- **Settings → Kindle & KOReader → Kindle remote** tells your Kindle what to do, from your phone or computer: back up, tidy its books, delete crash logs, **report its books, send highlights, sync reading statistics, download the Nightstand, tidy book names, run the self-test and send the log, update the plugin, stop what it's doing, resume the automatic jobs**, and turn each of its **automatic switches** on or off. Deleting, moving and sending books are there too. It happens the next time the Kindle is online (it looks every 15 minutes at most), and each request shows done, failed or skipped.
- Everyone can use it for their own Kindles (it was in Library cleanup, for admins only; it is still there too).
- A plugin update downloads by itself but only works after KOReader restarts, which the Kindle asks for. Stars at the end of a book, searching on the Kindle and the first connection stay on the Kindle.

## [1.91.1]

### 🧊 The Kindle no longer freezes after the plugin updates or starts (plugin 1.59.1)
- **Every long job now works a few items at a time and hands the screen back in between:** reporting the books on the device, sending highlights, tidying book names, downloading books (from the Nightstand and from tasks), and the backup's preparation (listing the files and asking NovelCheck which are missing). Before, they read hundreds of books in one go, which froze the Kindle, power button included.
- **The automatic jobs start a little apart** (quick ones first, the backup last, and only on the charger) instead of all at once.
- **A safety brake:** if the Kindle does not stay responsive for five minutes after the automatic jobs begin (it froze or was restarted), the next start does **not** run them again. It says so, and **NovelCheck > Resume the automatic jobs** turns them back on. A frozen job can no longer freeze the Kindle again by itself.
- **NovelCheck > Stop what the plugin is doing** stops any of these jobs (it replaces "Stop the backup").

## [1.91.0]

### 📲 Kindle tasks: ask a Kindle to do something, from the app (plugin 1.59.0)
- **Library cleanup → Kindle tasks.** Pick a Kindle and ask it to **back itself up**, **tidy its books into Books/NovelCheck**, **delete its crash logs**, **delete books** (tick them), **move books** into a folder under Books, or **send library books** (search, then Send). The Kindle does them the next time it is online: the plugin looks for waiting tasks on every connection (at most every 15 minutes), at its other check-ins, and when you press **NovelCheck > Do the tasks from NovelCheck now**. Each task shows done, failed or skipped, with what happened, and a waiting task can be taken back.
- **Safe by design:** only these six kinds exist. A book is only deleted if NovelCheck holds a backup copy of that exact file (the app refuses otherwise and says which books), and the Kindle only deletes a file that is still the same size as the copy. A deleted book's reading data goes with it. Nothing is overwritten.

## [1.90.0]

### 🐢 The Kindle backup no longer freezes the Kindle (plugin 1.58.0)
- **Files are sent in small pieces** (about 384 KB), so the Kindle's screen and power button keep answering between pieces. Before, one file went in one blocking request, which could freeze the Kindle for seconds or minutes.
- **Progress and a stop button:** the screen says "Backing up 120 / 1500" and the file name now and then, and **NovelCheck > Stop the backup** stops after the piece in progress. The Kindle is kept awake while it runs.
- **The automatic daily backup only runs while the Kindle is charging.**
- **When a file fails, the log says why** (the first 30), and a piece that didn't arrive is sent again.

### 📚 No more second copies from the Kindle backup
- **A Kindle book NovelCheck already has** (the file name matches by title, either "Author - Title" or "Title - Author") goes on your Nightstand. **A book NovelCheck doesn't know is not made up by itself:** it appears under Library cleanup → **Books on your Kindle NovelCheck doesn't know**, where you tick the ones to add (or leave out). Before, it created a new entry beside the Calibre one whenever the names differed.

## [1.89.3]

### 🩺 The bug report compares NovelCheck's Calibre with the Content server's
- **A new section in the bug report** asks the Content server about a sample of the Calibre books NovelCheck holds (the newest and every 40th) and says how many it really has, how many of the ones it lacks are leftovers whose files are gone, and how many still have files on disk (a different or older library). It also shows how many Calibre books NovelCheck holds, the newest id, and when `metadata.db` was last written. This is for the cleanup tools that refuse with "the other one is already gone" or tidy 0 titles.

## [1.89.2]

### 🧹 Delete the Kindle's crash logs (plugin 1.57.2)
- **NovelCheck > Delete the Kindle's crash logs...** finds the error reports the Kindle's own software leaves in its top folder (files like `pillowd_2264_001-juno_..._crash_...`, which pile up by the hundred), says how many and how big, asks, and deletes them. Nothing else is touched. The backup now leaves them out too. **Automatic > Delete the Kindle's crash logs when online** (on by default) does it by itself each time the Kindle goes online, without asking: they are only error reports.

## [1.89.1]

### 📥 Copy my Kindle no longer adds books to Calibre by itself
- **"Copy my Kindle" keeps every file in NovelCheck's `kindle-backup` folder but does not add books to Calibre unless you turn that on** (setting `kindle_add_to_calibre` = `true`). Adding made second copies of books Calibre already had under a slightly different name ("Wide Window - Snicket, Lemony"), which then showed up under Duplicates in Calibre and as titles waiting in Tidy titles. When it is on, it now also matches a file named "Title - Author" as well as "Author - Title".

### 📚 Kindle books land on your Nightstand and in one folder
- **Books the Kindle backup finds are added to NovelCheck and to your Nightstand** (a book NovelCheck already has is reused; the rest join the Looked up list under their tidy title and author, not Calibre). A book you removed or hid from the Nightstand is not put back, PDFs and files named by an Amazon code are skipped, and the switch is Settings → "e-reader books go onto my Nightstand" (on by default).
- **Tidy my Kindle's books** (plugin 1.57.1) now moves every book into **Books/NovelCheck**, the same folder NovelCheck downloads its books into, so every book is in one place (it used to make author folders). Same safety: only books NovelCheck has a copy of, nothing overwritten or deleted, asks first, Undo.

### 🖼️ Sharper covers, and fixes for the Library layout
- **Covers are sharper.** Cards used a 240-pixel picture on screens that need about 580, and Open Library's small (180-pixel) pictures were fetched even when a large one exists. Cards now use 360 pixels (720 on sharp screens), the book window 720, JPEG quality is higher, and covers are fetched large first (Open Library's large picture, Google Books at a bigger zoom). Covers already kept stay as they are; Find covers now fetches again the ones searched in the last week.
- **A cover that is not book-shaped** (a square audiobook cover) is shown whole in its space, not cropped.
- **The Library's filter panel:** the Author, Series, Also in and File format boxes were wrapped in a second big pill (a styling slip from the rounded fields); they are single boxes again. The Hide content groups stand one under the other and no longer overlap.
- **Faster:** a book's "From Hardcover" section is kept in the database, so opening a book is instant after the first time, also after a restart (it took about 13 seconds each first time); a Calibre copy removed from the Duplicates page disappears from the lists at once, so the next click can't be refused as "already gone".

## [1.89.0]

### 🤖 Try Google's free models, then make them the main AI
- **Compare the backup AI on 20 books** (Admin → AI & Scans → Backup AI): rates a small sample with the backup AI alone and shows its level next to the current one (same, higher, lower). Nothing is saved.
- **Make Google the main AI (current AI becomes the backup):** one press sets Google's free Gemini as the main AI, keeps the AI that ran before (usually the home machine) as the backup, and sets the pause between books to 4 seconds (Google's free tier allows 15 requests a minute). Books already rated keep their ratings. Not for Deep Scans: they send the whole book.
- **Which free models it picks** (it asks Google which your key can use): the two newest flash-lite models (each has its own 500-a-day allowance), then the biggest Gemma 4 (a much larger daily allowance, 14,400 a day, but 16,000 tokens a minute, so it slows down when busy). The slow regular "flash" models (20 a day) are used only when no flash-lite exists. "Use Google as the backup AI" picks the same list.

## [1.88.1]

### 🤖 Backup AI wording
- **The Google backup button no longer promises "a few hundred free calls a day".** Google doesn't publish fixed free-tier numbers; each account's limits are shown at aistudio.google.com/rate-limit. The button still picks the newest fast "flash-lite" model your key can use (today that is `gemini-3.5-flash-lite`) first.

## [1.88.0]

### 🗂️ Tidy my Kindle's books (KOReader plugin 1.57.0)
- **NovelCheck > Tidy my Kindle's books...** moves books that lie around (the Kindle's own documents folder, loose in Books, anywhere) into **Books/Author Name/** ("Unknown author" when a book doesn't say). It shows what it will do and asks first.
- **Safe:** only a book NovelCheck already has a backup of is moved (back up first); nothing is overwritten or deleted; each book's reading data (its `.sdr` folder) moves with it; NovelCheck's own download folder, KOReader and system folders, and books already in an author folder are left alone. NovelCheck's backup copy moves the same way, so the next backup doesn't send the books again.
- **Undo:** **NovelCheck > Undo the last tidy** puts everything back.
- Kindle-store books moved out of the Kindle's documents folder no longer show in Amazon's own Kindle reader (use KOReader).

## [1.87.0]

### 💾 Back up the whole Kindle (KOReader plugin 1.56.0)
- **NovelCheck > Back up my Kindle now** copies everything on the Kindle's user storage to your server: **KOReader itself, its plugins and settings, your reading progress and highlights, statistics, KUAL and other launchers, fonts, dictionaries, and the books**. Hidden and system folders, KOReader's caches and its update downloads are left out.
- **Automatic:** **Automatic > Back up my whole Kindle when online (once a day)**. A file is sent again when its size or change time differs, so settings changes are kept; it carries on where it stopped if the connection drops.
- **Restoring:** Library cleanup → Books copied from Kindles → **Download everything (ZIP)**, then (on a new or reset Kindle that is jailbroken and has been plugged into a computer) unzip it into the Kindle's top folder. The Kindle's own system and your Amazon sign-in can't be backed up this way; they are set up again on a new Kindle.

## [1.86.3]

### 📚 Bookshelf fixes (from your screenshots)
- **Spines:** a book with a long title no longer grows into a tower. Its spine keeps its height and the title is cut off with "…" (a counting slip gave many books no height at all). The title and the author no longer run into each other.
- **Covers:** a book with a real cover shows only that cover. The title and author are written only on the plain cover made for a book with no picture (or whose picture can't be loaded). They used to be written over the real cover.
- **Copy my Kindle no longer re-sends NovelCheck's own downloads** (the Kindle's NovelCheck folder holds books that came from this server) and **no longer adds a second copy of a book Calibre already has**: a file such as `Some-Title.epub` is matched by its title, whoever the author is. (1.86.0 to 1.86.2 could add copies of books you already had: Library cleanup → Duplicates in Calibre lists them.)
- **Get the copied books out, as they are:** Library cleanup → Books copied from Kindles has **Download everything (ZIP)** per Kindle and **Show the files** with a download link for each one (protected files marked 🔒; nothing is converted or unlocked).
- **Phones:** the sun or moon is smaller and no longer covers the heading.

## [1.86.2]

### 🩺 The Kindle self-test really sends its result
- **Developer tools > Run self-test** sends its result to NovelCheck by itself, as it always meant to, but the send failed when Wi-Fi had no address yet and nothing said why. Now a failed send is tried again after a few seconds, and the log says "result NOT sent" with the reason (plugin 1.55.2).

## [1.86.1]

### 🤖 Google as the backup AI picks models Google really offers
- **"Use Google as the backup AI" now asks Google which models your key can use** and picks the newest fast "flash-lite" one first and the newest "flash" second. Version 1.86.0 guessed `gemini-2.5-flash`, which Google no longer gives to new accounts (it answers "404 Not Found"). A wrong key now says so plainly.

## [1.86.0]

### 🎬 Wrapped is one tap from the Library
- **"▶ Play your year's Wrapped"** sits under the "Read this year" banner on the Library.

### 🔔 New books on your phone
- **New e-books and new audiobooks in the family libraries are announced on everyone's phone** (with notifications on), at most every half hour: "3 new books", "1 new audiobook". Nothing is announced for a big first sync. Turn it off with the setting `new_book_notices` = `false`.

### 👋 A guide for friends
- **A friend's account gets its own, shorter guide:** no admin or delivery steps, with Check a book, importing what they read, Wrapped and the bookshelf.

### 🤖 Backup AI from Google
- **"Use Google as the backup AI"** (Admin → AI & Scans → Backup AI): paste a Google AI Studio key (or reuse a Google key you saved) and the backup becomes the fast Gemini 2.5 Flash-Lite model, with Flash as the second try, at no cost. The free tier allows a few hundred calls a day, and Google may use free-tier prompts to improve its products.

### 🌙 Re-rate overnight only
- **"Re-rate overnight only"** (next to the re-rate buttons): the books wait for your automatic-rating hours (Admin → AI & Scans) and go in batches of 50 then, so re-rating a whole library doesn't run flat out all day. With no hours set they go at once.

### 📶 Kindle plugin 1.55.1
- **"Cannot assign requested address" when the Kindle has just woken up:** the plugin now waits a few seconds and tries once more before it says it could not reach NovelCheck. (That message means Wi-Fi had no address yet.)

### 📥 See what was copied from your Kindles
- **Library cleanup → Books copied from Kindles** shows, per Kindle, how many books were copied, their size and the newest ones, and where the files are.

## [1.85.0]

### 📚 Your bookshelf (Nightstand)
- **A bookshelf of the books you finished this year** now stands at the bottom of the **Nightstand** page, on wooden shelves. Show **covers or spines**; a book with no cover gets a plain one made for it.
- **Five seasons, each its own scene:** winter (pine garland, string lights, snow, gifts and a little tree), Halloween (cobwebs, bats, a spider, a glowing jack-o'-lantern, rising embers), autumn (a garland of leaves, falling leaves, pumpkins, wheat, cocoa), spring (hanging ivy, butterflies, blossom petals, tulips) and summer (bunting, fireflies, lemonade, a cactus, shells).
- **The season follows the date by itself** (Automatic); tap another season any time. Lights, falling things, hanging decorations and the little things on the shelf each switch off on their own. Pick an earlier year to see that year's shelf.

### 📥 Copy my Kindle (KOReader plugin 1.55.0)
- **The plugin now looks through the whole Kindle**, every folder and not only the books KOReader opened, and sends every book file NovelCheck doesn't have yet to your server (**NovelCheck > Copy my Kindle to NovelCheck now**, or automatically when the Kindle goes online; **Automatic > Copy my Kindle's books when online** turns it off).
- **Files are copied exactly as they are**, protected ones too; nothing is unlocked. They are kept in the `kindle-backup` folder in NovelCheck's data folder. Books that are not protected are also added to Calibre unless Calibre already has that title. Logs and other files that only look like books are left out.
- One book at a time, and it carries on where it stopped if the connection drops.

## [1.84.0 speed and safety]

### ⚡ Library cleanup opens fast
- **The cleanup page, the missing-covers list and the Admin figures are kept in memory and refreshed by themselves** (every minute, in the background), so opening the page shows them at once. Routine actions (checking for new Libby audiobooks, marking notifications read) no longer throw the kept answers away.

### 🇺🇸 American English
- Spellings in the app and notes now follow American English (color, favorite, gray, canceled).

### 🧠 Memory you can switch off and purge
- **Settings, Library cleanup, Memory:** shows how many ratings and covers are remembered and how much room they take; a switch turns remembering off; buttons forget old ratings or old covers (older than a number of days) without touching books you have.

### 🤖 Backup AI
- **One button makes your Deep Scan machine the backup AI** (it is faster than the cloud backup, which took about 85 seconds per book against a 90 second check limit, and costs nothing).

### 🌶️ Try before you re-rate
- **"Try the new rules on 20 books first"** in the re-rate notice rates a small sample with the main AI and shows old against new level (same, higher, lower). Nothing is saved.

## [1.84.0]

### 🖼️ Covers for free books too
- **The cover finder now looks for the covers of free books** (Stuff Your Kindle, BookBub, Free right now and pasted lists), not only books in your libraries. They had no covers because the finder only looked at books you own.
- **A free book listed with its Amazon number is found on Hardcover by that exact number**, which is the surest match. A print book's number is also tried as its ISBN.
- **Every three hours** a quick pass gives the newest free books a cover while they are still free (250 at a time, newest first), and the daily run and **Find covers now** include them too. The quick pass only says something when it found a cover. Books on an event that has ended or been archived are left alone.

## [1.84.0 continued]

### 🎁 Wrapped up front, and summaries on your phone
- **Two big Wrapped cards at the top of Stats → Highlights:** last month ("Wrapped · October 2026", with its hours and books) and the year so far, glowing in your theme's colors (Ember, Paperback and Classic blue each have their own). A **New** tag shows until you've played that one. **Another month…** under them plays any earlier month or year you read in. Nothing shows for someone with no timed reading yet.
- **Reading summaries on your phone:** at 9 in the morning your phone says "Your week in reading" (Mondays, with your hours and days; it opens that week), "Your October Wrapped is ready" (on the 1st) and "Your 2026 Wrapped is ready" (1 January); the last two play the story when tapped. Nothing is sent for a period you didn't read, or to a phone without notifications on. A notice missed because the server was off still goes out for two days after. Turn any of the three off under **Settings → Reading summaries**. Your sister's friend gets them too (she has Stats).

### 🧠 Ratings and covers are remembered
- **A rating isn't thrown away with its book.** When a book leaves every library, list and event (an old Stuff Your Kindle day, a book removed from Calibre) its rating, content items, a parent's OK and Hardcover details are kept, and they come back if the same book does, so it isn't rated again. A rating made under older rules is still offered for re-rating, as any other.
- **A found cover comes back too:** a returning free book takes the cover found for it before instead of searching the web again. Covers found for a book are stored on the server, not fetched each time.
- **"Not sure" ratings get a second opinion by themselves** from the bigger model on the Deep Scan machine: three books every five minutes, while that machine is on and inside your automatic-rating hours, and only when it is on your home network (so it costs nothing). One second opinion per book per rules version; one that stays unsure keeps its "Not sure" chip.

## [1.84.0]

### 📚 Your Kindle: highlights, and finishing a book (plugin 1.54.0)
- **Highlights and notes reach NovelCheck.** What you highlight or write a note on in KOReader is sent to your NovelCheck (when the e-reader gets online, or **NovelCheck > Send highlights now**) and shown on the book's page under **My highlights**, folded away because a quote can give the story away. **Copy all** copies them. Each book is sent again only when its highlights change, and none is added twice. Delete a highlight in KOReader, not in NovelCheck. Both of KOReader's ways of keeping highlights (the new one and the older one) are read.
- **Finishing a book.** At the end of a book a small window asks **how many stars** (1 to 5, or finished without stars). The stars go to your NovelCheck (and from there to Hardcover), the book is marked finished in NovelCheck and in KOReader, and if the book is part of a series you're offered the **next book to download** straight away (or told the family doesn't have a file of it yet). **NovelCheck > Finish this book...** does the same by hand, and **Automatic > Ask for stars at the end of a book** turns the automatic window off.
- Update the plugin on your e-reader with **NovelCheck > Update plugin** (it asks for a restart of KOReader).

### 🎧 Audiobookshelf cleanup, less waiting
- **An exact ISBN by the same author is the same book**, whatever the audiobook's edition calls it (a film tie-in title like "Blade Runner", a UK title, "Dark Tower II" for "The Drawing of the Three"). Those are now fixed by themselves. Only an ISBN that leads to a different book by a **different author** still waits for you, since the number may be wrong on the audiobook.
- **Apply all** above the waiting list applies every listed change in one go (it asks first). The ones already waiting are not re-checked by themselves, so use it for those.

### ⬇️ Pull down to refresh, on purpose
- **From the very top of a page, pull straight down and hold, then let go, and the page is drawn again with fresh data** (or the app reloads when a newer NovelCheck is ready). A small pill follows your finger: "Pull to refresh", then "Keep holding…", then, after about a third of a second at about 150 px, "Release to refresh" with a short buzz. Only letting go from that last state refreshes.
- **It is meant to be hard to do by accident:** a flick, an ordinary scroll that reaches the top, a sideways swipe, or a touch that starts in a menu, a dialog, a text box or a row that scrolls sideways does nothing. (The browser's own pull-to-refresh stays off: it reloaded the whole app by accident while scrolling.)

### 📬 BookBub's emails from the email account you already set up
- **A button under Free book events: "Use my SMTP email account for BookBub".** If BookBub's emails arrive in the same account as Send-to-Kindle, one press copies that account's address and app password (they stay on the server) into the BookBub mailbox, picks the matching mail server (Gmail, Outlook, Yahoo and iCloud are known; others are worked out from the SMTP name, or left as they were) and switches the BookBub event on. It asks you to Save the SMTP details first if you haven't. Nothing in the mailbox is marked, moved or deleted.

### 🆕 The release notes come up after an update
- **After NovelCheck updates, a "What's new" window opens once** with the release notes of the versions that phone hasn't seen yet (the newest three; the rest are under More → What's new). **Got it** closes it, **All release notes** opens the full page. It shows once per device and version, and not for kids' accounts or for someone's very first visit (they get the guide). Until now the notes were only on the What's new page, and a phone doesn't even show the version number in the top bar.

### 🐞 Fewer false alarms
- **"Put back all" in Calibre's recycle bin** no longer treats a book Calibre already has as a failure. It says how many were put back and how many were already there (each refusal used to file its own bug report).
- **A stale pair in "Books listed twice"** (tapping Join quickly, so the next pair was already joined) refreshes the list with a plain note instead of an error.
- **"Apply ticked to Calibre"** (Hardcover cleanup) is switched off while a scan is running, instead of being refused with "a Hardcover job is already running".

### 📚 Library
- **The ⋯ menu stays on the screen.** On a phone it opened to the left of its button and its words were cut off at the edge of the screen.

## [1.82.0]

### ✏️ One look for everything you type into
- **Every search box, settings field, dropdown and note box is now rounded and filled**, like the Library's search: Check a book, Series, Libby search, search in the book, Same book as…, the recycle bin, Review covers, a photo of a shelf, the top bar's search, and every form in Settings and Admin. The field lights up in the accent color while you type. In every theme, light and dark.
- **Check a book's "Check" button** is the main (filled) button beside its search box.

### 📚 Hardcover fixes the titles and finds the covers
- **Hardcover is now a source of true titles.** The name finder only asked Open Library, which doesn't have self-published and Kindle Unlimited books, and only fixed typos, so a title like "Descent into the Void (An action packed science fiction adventure)" was never touched. When Hardcover knows the book under a tidier title (without the subtitle, the series in brackets, a series prefix or the author's name in front), that title is used: a Calibre book gets it saved in Calibre by itself (the same switch as before), any other book is renamed. A name a parent typed is never changed, and an ISBN that leads to a different book changes nothing. Hardcover's search now also tries the tidied forms of a messy title.
- **Every book is looked at on Hardcover once more** after updating (about 800 books every 6 hours), so the titles already in the library get fixed too.
- **The cover finder asks Hardcover** when Open Library and Google Books have nothing, and larger covers (up to 8 MB) are no longer cut short.
- **The re-rate count is honest:** "Re-rate with the current rules" counted books that are only on Discover lists and events (about a thousand of them, kept out of your Library and the other counts). It now says how many are in your libraries, how many are only on lists, and has a button for each.

### 🐞 Fixes
- **A book's page could stop opening** after a Deep Scan that found nothing to note (the Nightstand and the Library showed an error and the page stayed shut). The scan now keeps an empty list, and the page reads the older ones too.
- **Authors with a comma in Calibre** (Calibre writes "Cornwell, Patricia" as "Cornwell| Patricia") are read with the comma, so the book is recognized as Patricia Cornwell's: her name comes off the front of the title, and Calibre's recycle bin shows the copy as still in the library instead of offering to put it back (Calibre then refused it as a duplicate).

## [1.81.0]

### 📖 The reader, like an e-reader
- **Tap the middle of the page for the menu.** A bar at the top has a clear **← Exit** (back to the book's page), the title, **search in the book** and a **bookmark** for the page you're on. A bar at the bottom shows where you are on a **slider** (drag to anywhere) with the time left in the book, and **Contents**, **Aa**, a one-tap **Day · Sepia · Night** switch, your **Bookmarks** and a jump to where your **Kindle** is.
- **The menu shows by itself for a moment when a book opens**, so the way out is never hidden.
- **Aa:** text size, page color, font (with OpenDyslexic), line spacing, margins, even or ragged text edges, and turning pages by **tapping or scrolling**.
- **Bookmarks are kept with your account**, so they're there on every device.
- **Taps work on every phone.** The left and right edges turn pages; a tap anywhere else is for the menu. (The reader used to work out where you tapped from inside the book's page, which some phones scale and move, so a tap could land in the wrong place, or do nothing.)
- **Contents opens for every book.** It stopped with an error on books whose chapters have no parts listed.

### ★ Hardcover readers' ratings
- **Every book gets its Hardcover rating**: the average from Hardcover's readers, shown as **★ 4.2** on the book's cover tile, on Discover and on the book's page (with how many rated it). NovelCheck looks them up in the background with a family member's Hardcover connection (the main admin's first), by ISBN and then by title and author, and checks each book again after a month.
- **Sort: Highest rated on Hardcover** in the Library (and **Rating** in the phone's Sort), with the books nobody rated yet at the end.
- Integrations → Hardcover says how many books have a rating so far.

### 🌶️ Better pepper ratings
- **Hardcover's content warnings help the AI rate.** The background Hardcover pass now also keeps each book's content warnings and moods from Hardcover's readers, and the AI reads them along with the description when it rates a book (a "sexual content" warning points to Level 3 or higher).
- **The pepper levels now follow the family's own answers** (31 calibration cases):
  - **0:** no kissing. Crushes, holding hands, hugs, noticing someone is good-looking, suggestive jokes that never get explicit, non-sexual nudity, or something only mentioned (a prostitute, an assault in the past).
  - **1:** sweet or brief kisses, including a couple's kiss on the forehead or head.
  - **2:** passionate kissing, even once, or a lot of kissing and cuddling.
  - **3:** sexual desire and tension, with sex only implied (a door closes, a fade to black, "made love" in one line), or a brief description of a naked body.
  - **4:** anything sexual on the page, even briefly: a sex scene of any length, touching private parts even over clothes, explicit sex talk or jokes, describing a body in a sexual way, an assault shown briefly.
  - **5:** erotica, and any rape or sexual assault scene described in detail (it is open door).
- **The strongest scene sets the level** for the whole book. Married couples are rated like any couple.
- **When the AI can't decide between two levels, it picks the higher one** and marks the book "AI wasn't sure" for a parent to check.
- The pepper guide in the app says the same. Books the AI rated under the old rules are offered for re-rating (Admin → AI); nothing is re-rated until you start it.

### 📚 More from Hardcover on the book's page
- **Content warnings from Hardcover's readers**, folded away under a line that says how many (a warning can give part of the story away), and the book's **mood** ("adventurous, emotional").
- **More like this:** the books Hardcover's readers find similar, as a row of covers. **✓ We have it** marks the family's books, which open in NovelCheck; the others open in **Check a book**. A kid's account shows only the family's books it may open.
- **Audiobook exists:** when the family has only the e-book, its length and narrator from Hardcover's audiobook edition.
- Asked for when a book's page opens (with the same Hardcover connection as the ratings) and kept for a day; the Hardcover id found for each book is kept so it isn't searched for again.

### 🎧 Audiobookshelf cleaned up from Hardcover
- **Every audiobook is matched with Hardcover**, the source of truth: by ISBN, then by Audible ASIN, then by exact title and author.
- **A certain match is fixed in Audiobookshelf by itself:** the title, author and series (with its number) as Hardcover has them, and whatever the audiobook is missing: ISBN, ASIN, narrator, genres, description and cover.
- **Anything less certain waits for you** in Library cleanup → Fix Audiobookshelf details from Hardcover, showing what would change, with **Apply** and **Skip** (a skipped one isn't offered again for months). That covers a title that had to be corrected for a typo, or an ISBN that leads to a different book.
- It runs every 6 hours with the Hardcover ratings, and each audiobook is looked at again after a month. **Look now** runs it straight away, and a switch turns off fixing by itself.
- It needs the Audiobookshelf account NovelCheck uses to be allowed to edit books; if it isn't, the cleanup stops and says so.

### 🔢 An ISBN for every book
- **Books with no ISBN get one**, found the same way: Hardcover's (by title and author, with typos and dots fixed), or Open Library's when Hardcover doesn't know the book and Open Library's is clearly the same book (the same author and title). The cover finder then looks the cover up by it, and Hardcover's cleanup matches it by it.
- **Calibre gets it too**: the ISBN is added to the book's identifiers in Calibre (its other identifiers are kept), under the same switch as fixing titles (Library cleanup → Tidy titles in Calibre). Integrations → Hardcover says how many library books still have no ISBN.

### 🐞 Every error reaches the bug report by itself
- **Background problems are kept too.** Anything that goes wrong while NovelCheck works on its own (a Calibre sync, rating, a Deep Scan, Hardcover, covers, titles, events, Audiobookshelf) used to be written only to the server's log. It now also lands in the bug report's error list (code BG-xxxx), the same failure once every ten minutes.
- **Errors the app shows you are sent as well**, not only crashes and server failures, each different error once every ten minutes (a dozen reports an hour at most). The reader's errors are included.

### 🐞 The bug link lists the books with no cover
- The bug report now ends with **every book that still has no cover**: its title, author, ISBN (or "no ISBN"), whether it's in Calibre, the true title when one was found, and whether the last search found nothing. It shows at a glance why a cover is missing.

## [1.80.0]

### 🔎 Filters as designed, everywhere
- **The Library now matches the design the family picked.** Tick boxes with counts for genres and libraries (pick as many as you like), the six pepper squares in one row with shortcuts (Clean, Up to romantic, Steamy, Spicy, Any), Age group as pills, and More with the rarer filters. Above the books: the search and Sort pills, an orange chip for each filter that is on, and "43 of 88 books".
- **Books show as covers**, like a bookshop: the cover with its pepper level and ＋ for the Nightstand, then the title, author and a few chips. The blurb, formats and libraries are on the book's page.
- **Sort: Most peppers** joins the orders.
- **On a phone**, "Filters · 3" opens the sheet: the genres and libraries as chips, Sort as pills, and "Show 43 books".
- **Discover has the same panel**: pepper squares and genres narrow every list at once, together with what your Libby library lends and "Also show books we already have".
- Events, collections, seasons, series and author pages all use the Library, so they have all of this too.

### 🔄 The "new version" bar works through Cloudflare
- **The Reload bar now shows on phones** when NovelCheck is updated. It compared the app's version with one the server sent in a header that Cloudflare's tunnel removes, so through the tunnel it never saw an update. It now asks the server at its own address.

## [1.79.0]

### 🎉 Where your claimed books go, saved once
- **Settings → General → Free-book events → Books I claim go to.** Pick your library once (say "Kindle (Amazon)") and every event page uses it, on every device. You can still pick another one on an event page for a single claim. Each parent picks their own.
- The library lists no longer offer NovelCheck's own "Looked up" list, which can't hold claimed books.

### 📖 The reader opens where you are on your Kindle
- **It opens at your e-reader's place**, not at the start: when you read on your Kindle (KOReader) more recently than in NovelCheck's reader, or never opened the book here, the book opens there, with a note saying so and a button back to your place in the reader.
- **It knows your place even when your Kindle has another copy of the book** (one sent by email, say): when progress sync can't match the file, it uses KOReader's reading statistics (or Hardcover) instead.

## [1.78.0]

### 🔎 Library filters, like a bookshop website
- **On a computer, the filters sit in a panel beside the books**, always open, instead of a wall of drop-downs. Picked by the family from three mock-ups.
- **Pick any mix of pepper levels** with the colored level squares: 0, 1 and 2; just 3 and 4; or 0 and 5. Shortcuts: Clean (0–1), Up to romantic (0–2), Steamy (3–4), Spicy (4–5).
- **Genre, library and age group are short lists with counts** you tap, the longer ones behind "Show all". The rarer filters (fiction or nonfiction, author, series, format, Libby, rating status, hide content) are under More filters.
- **Clear all** at the top of the panel; every filter that is on still shows as a chip above the books, with × to remove it.
- **On a phone, Filters slides the same panel up from the bottom**, with a button that says how many books you'll see.

### 🎉 An event with its lists inside
- **A Linktree's lists are one event now** ("Stuff Your Kindle · Nov 13", named when you make it). On Events it's one entry: tap it for every book, or tap **▾** to see its categories underneath and open one. Lists made separately on the same day are shown together the same way.
- **Inside the event, a chip for each category** ("All · 403", "Thrillers · 88", "Mystery · 71"…) narrows the books without going back. Each category keeps its own order and its own Claim buttons. Parents can rename the event from there.

## [1.77.0]

### 📚 Wrong titles fixed by themselves
- **Calibre books get their true titles.** A title with a typo, dots or odd capitals ("Unnatural.Exprosure") is matched against the author's own books on Open Library and fixed ("Unnatural Exposure"). The name finder now looks at Calibre books too, and saves the titles it is sure of in Calibre by itself, once a day (switch it off in Library cleanup → Tidy titles in Calibre; the fixes are then only listed there).
- **The cover finder fixes the title first.** For a book with no cover, it finds the true title, saves it, and searches covers under it, so pressing Find covers now does both.
- **Review covers** has a title box at the top, filled with the true title when one was found: Save puts it in Calibre and searches the covers again.
- **Fix Calibre details from Hardcover** finds books whose Calibre title has a typo (it used to need the ISBN or the exact title), and offers the corrected title among its fixes.

### 👀 View as
- **See the app as someone else does.** Users & Rules → a person's card → **View as …** shows their Library, rules and pages exactly as they see them, without their password. Nothing can be changed while viewing, it ends after two hours, and the bar at the top takes you back to your own account. Admins who manage people only, and not for other admins.

### ⚡ Faster pages
- **Library cleanup opens at once.** Its lists (books listed twice, books with no cover, the cleanup summary) are worked out in the background and kept ready. A change you make, or a change to the library, has them worked out again.
- **Pages show their last answer straight away** and update it in the background.

### 🎉 A day's lists together
- **All Nov 13 lists.** When several events come from the same day (a Linktree turned into one event per list), Events shows one more entry above them that searches all of their books at once, with a chip for each list. Claiming a book still files it through its own list.

### 🔧 Smaller things
- **Integrations** says **Edit** for what is already connected, and Set up only for what is not.
- **Usage** shows every Ollama machine you set up (your AI, the backup, Deep Scan), and the AI tokens chart goes back 2 weeks, a month, 3 months or a year (by week for the longer ones).

## [1.76.1]

### 🐛 Fixed
- **Calibre's recycle bin no longer lists books you still have as missing.** A book removed under a file-name title like "Cornwell, Patricia - Point of Origin" is now matched to the copy in your library ("Point of Origin"), so it shows as "Still in your library" and isn't offered for Put back. If Calibre does refuse a book it already has, the bin says so plainly ("Calibre already has this book") instead of an error, and reads itself again. Checking a book by such a title also finds the book you have.
- **No more "Sortable" error when you leave the Nightstand quickly.** Switching pages before the last one finished loading ran that page's cleanup twice; each page now cleans up exactly once.
- **Guided cleanup** no longer stops with an error when the server reports a count of formats to convert or remove without the list.

## [1.76.0]

### ✏️ True titles and authors
- **NovelCheck fixes book names by itself.** Books that didn't come from Calibre (Check a book, lists, events, Discover, Kindle and audiobook imports) get their true title and author from Open Library: "Abby jiminez a married little Christmas" becomes "A Married Little Christmas" by Abby Jimenez. It only renames a book when it's sure: found by the book's own ISBN, or the catalog title's every word is in the name NovelCheck has and the author agrees. It runs a few minutes after NovelCheck starts (before the cover finder, so covers are searched by the true title) and then once a day, looking at each book once. A new Check a book is saved by its true name straight away. Calibre books are left to Library cleanup, as before.
- **Edit title and author** on a book's page (parents and admins), for books from Check a book, a list, an event or Discover. "Abby jiminez a married little Christmas" becomes "A Married Little Christmas" by Abby Jimenez. The old name is remembered, so checking the book again by it finds the same book, and if NovelCheck already has a book by the new name the two become one. A Calibre book's title is still changed in Calibre.

### 🤝 Friends' accounts
- **Check a book.** A friend can scan a barcode, snap a cover or type a title to see a book's peppers and content, like a parent can. Her result never says whether the family has the book, and its page opens for her afterwards. A book nobody has rated yet is rated by the AI, as for anyone's check.
- **Her own Nightstand.** She can put any book from Discover, an event, Check a book or her own library on her Nightstand, reorder it and mark books as reading or finished. Nothing is ever sent from the family's files, and the family isn't told what she starts reading. Her picks don't count toward "Popular in the family" or anyone's suggestions.
- Her Profile page now names StoryGraph, Goodreads and Bookly for bringing in her reading.

## [1.75.1]

### 🐛 Fixed
- **Discover was empty on a Friend's account**: the page stopped at "Loading…" because it expected the family's seasonal shelves, which a friend doesn't get. Discover's books now show, and tapping one opens its page. The seasonal shelf buttons are left off her Discover and Library.

### 🤝 Friends' accounts
- **She sees the whole best-seller list.** Discover and events used to leave out every book the family owns, which left holes in the New York Times lists. Now she sees every listed book and can open its page, rate it and check Libby. Nothing about the family's copy shows: no formats, files, downloads or "Yours" (that now means her own library), and "Wrong cover?" is left off.
- **StoryGraph and Bookly.** Stats → Choose the file now explains the export for StoryGraph, Goodreads and Bookly. A file whose status says Finished, Completed or Done (or that only gives the day finished) counts those books as read. This also applies to Import a list.

## [1.75.0]

### 🤝 Friends' accounts
- **A new kind of account: Friend.** For an adult from outside the family who wants Discover, the free-book events and Libby, but not your library. A parent or admin adds one in Users (pick "Friend" as the type).
- **She never sees a book any family library holds**, anywhere: not in the Library, search, Discover, events, a book's page, its cover or a download. Your Kindle, Calibre and audiobook files are closed to her, and so are KOReader's sync, catalog and file sharing, Collections, the Nightstand, the family wishlist (no requests to buy), Readers, the family's shared devices and the bell.
- **What she has:** Discover (the outside lists only), Events with **Claim on Amazon** and **✓ I claimed it**, which files the book in her own private library, Libby availability and holds, ratings, and Hardcover if she uses it.
- **Her reading stats, Wrapped and trophies** from her Goodreads (or StoryGraph) export: Stats → **Choose the file**. The books on her "read" shelf go to her own library and her numbers.
- Her menu shows Library (her own books), Discover, Stats, Profile and Settings; the welcome guide about the family's library is skipped.

### 📚 Titles with the author stuck on
- **Titles like "Cornwell, Patricia_From Potter's Field" are tidied** to "From Potter's Field": the book's own author is taken off the front or the end of its title ("Patricia Cornwell - Postmortem", "Postmortem by Patricia Cornwell"), and a file name's underscores become spaces. Only the book's own author is taken off, so "Eleanor Oliphant Is Completely Fine" stays as it is. The library is tidied when NovelCheck starts, the cover finder then searches by the real title, and the old titles are offered as fixes for Calibre (Library cleanup → titles to tidy in Calibre).

## [1.74.1]

### 🎁 A Linktree as one event per list
- **Make each list its own event** (on by default) when you read a Linktree of lists: each list (Kids, Mystery, Thrillers…) is read and saved as its own event, named with the list and the day, one after another with a count as it goes. A page of a dozen lists comes in whole, and kids' lists stay apart from the 18+ ones. Untick it to put the lists in one event as before. You can give them an end time.

### 💸 Money spent counts Gemini's thinking
- **Spent to date was too low with Gemini.** Gemini thinks before it answers and bills that thinking as output, but its answers don't count it with the rest of the output; NovelCheck now counts it. Earlier calls can't be recounted, so the total grows from here.
- **Electricity for calls already made.** Enter your machines' watts in Admin → Machines & costs (with the price per kWh) and NovelCheck works out what every call so far cost in electricity, from how long each one took, not just the calls from now on. Spent to date shows how much of it is electricity. Change the watts later and it counts again.

## [1.74.0]

### 🎁 Free books found by themselves
- **Stuff Your Kindle days come in on their own.** NovelCheck checks stuffyourkindle.com every three hours. On the day of an event (for example "Mystery, Thriller & Horror Stuff Your Kindle Day") it makes the event with the day's whole list, ending that night, and the bell says so. Each day is made once; one you delete stays deleted.
- **Free right now.** A pinned event that keeps the books posted to Reddit's r/FreeEBOOKS in the last four days, refreshed every three hours. Books named only by a link, a store ("US", "UK") or a date are left out, and a book linked for several countries counts once. Archive it to stop it coming back.
- **BookBub free today.** Give NovelCheck the mailbox BookBub's emails arrive in (for Gmail, an app password) and it reads the newest BookBub email by itself, read-only: nothing is marked, moved or deleted. BookBub's links don't go straight to Amazon, so the AI picks out the books that are free (not the discounted ones), and they become a pinned event that is replaced with each new email. Only the email's words go to the AI, without its links or email addresses. If the mailbox can't be reached or refuses the password, the bell says so.
- All three are on by default and can be switched off in Admin → Free book events (BookBub only does anything once a mailbox is filled in). New books from them are rated within your hourly AI limit: Stuff Your Kindle books first in line, the others in line with the rest. Saving these settings looks for free books at once.
- **Events hold up to 1,000 books** (was 500), so all twelve lists of a Linktree fit in one event.

## [1.73.2]

### 🎁 Events from an Amazon wish list
- **Pasting a shared Amazon wish list now reads its books.** The list's books were skipped and Amazon's own menu and footer links (Careers, Press Center, Accessibility) were saved as the event's "books" instead. Now every book on the list comes in with its title and Amazon link, including the books Amazon shows only after scrolling (a 71-book list reads all 71), and the event is named after the list.
- **A Linktree of the day's free books works too.** Paste the Linktree (or a tr.ee short link to it) and NovelCheck lists the Amazon lists on it (Kids, Mystery, Thrillers…) with the one the link was shared for already ticked. Tick the ones you want and press Read the chosen lists: their books come into one event, named after the lists (two lists of about 160 books take about ten seconds).
- **Review covers** keeps each cover the right shape again (a style rule was missing from the built stylesheet).

## [1.73.1]

### 🗑️ Calibre's recycle bin, checked against your library
- **Each removed book says whether you still have it.** "Missing from your library" means no copy of that book is in Calibre now: those are the ones that probably should not have gone. "Still in your library" means another copy is there (with its Calibre number), so an extra copy was removed. Empty entries have nothing to put back.
- **Simple to work with.** The bin opens with one line (how many books are missing), one Put back all button, and just the missing books: title, author, the day it went, and Put back. The books you still have are one tap away; the removal log and the rest are folded under Details.
- **Put back all missing.** One button puts every missing book back in Calibre, one entry per book (the EPUB when there is one), with a count as it goes and a list of any that did not work.

### 🎨 Classic blue is back, as a choice
- **Settings → Appearance → Theme** now offers **Classic blue** (the navy and indigo from before 1.73, with today's layout) beside Paperback and Ember: match my device, dark, or light. Each person picks their own.

### 🖼️ Review covers, one book at a time
- **For the books still showing a drawn cover.** Admin → Library cleanup → Books with no cover → **Review one by one** shows each book with the title and author it has, a cleaner title when its title carries series numbers or brackets (**Use this title in Calibre**), and cover choices from Open Library and Google Books to tap. A search box tries other words, and Skip moves on. Saving a title leaves the book's series alone.

### 📊 Reading stats: one count everywhere
- **"Books finished" is the same number on every page.** Highlights, Records, Wrapped, trophies, the Profile summary and the Library banner now count from one list: each finished book once, on the day it was finished (the last day you read it in KOReader, or its finish day from an imported list, Hardcover or "I read this"). Before, a book read across two months counted as finished in both, and Wrapped added Hardcover's books its own way, so one page could say 11 and another 12.
- **The Hardcover goal says why it can differ.** The goal and its count are Hardcover's; when NovelCheck counts a different number, the slide says so (Hardcover only counts books marked read there).
- **Books KOReader finished without reading hours** now count on the day KOReader last opened them, so the all-time and yearly counts agree.
- **Wrapped works for a reader whose books come from a list**, and its longest and shortest books are the ones finished in that period.

### 🧬 Deep Scan: every part shows, and a second look
- **The review lists every part the scan noted**, not only Level 3 and up. A Level 1 or 2 suggestion used to show "What the AI found (0 parts)", which made it look like a mistake; now it shows the parts behind it. New scans also note Level 1 parts.
- **A second look at books kept too low.** The review tab lists the books whose scan found Level 1 or 2 but were kept at a lower level, and puts them back in the review with one button, so each can be decided again with its parts in view.

## [1.73.0]

### 📖 Read in NovelCheck
- **A reader inside the app.** A book's window has a **Read** button when the book has an EPUB, MOBI, AZW3 or FB2 in Calibre. The book opens full screen on your phone or computer.
- **Laid out like KOReader.** Tap the right two thirds of the page to go forward and the left third to go back (or swipe, or use the arrow keys); tap the top of the page for the menu. A slim line at the bottom shows the chapter, how far you are and the minutes left in the chapter.
- **Settings like KOReader's:** the book's own font, serif, sans or OpenDyslexic; text size; line spacing; margins; justified or ragged text; and day, sepia or night pages. They are kept on each device.
- **Contents:** the book's table of contents, one tap to a chapter.
- **Keeps your place.** Close the book and it opens where you left off, on any device. When KOReader's progress sync has you further on, it offers to jump there ("Your Kindle is at 54%"). The match is by percentage, so it lands within about a page.
- **…and sends your place back to your Kindle.** As you read, NovelCheck saves your place the way KOReader names it (the paragraph the page starts on) for the same EPUB file, through the progress sync your Kindle already uses. Open the book on the Kindle and KOReader's sync takes you there (or asks first, depending on KOReader's sync settings). It works when the Kindle has the same EPUB file as Calibre, for example one downloaded through NovelCheck.
- **Safe:** a book's own styles and fonts show, but any script inside a book is blocked.

### 🎨 Warmer: Paperback by day, Ember by night
- **A new look, chosen by the family.** The light theme is Paperback: a cream page, dark-blue ink and red-orange buttons. The dark theme is Ember: a warm near-black with a burnt-orange glow. Headings and book titles are in Literata, a bookish serif; everything else in Instrument Sans. Both fonts are stored with the app.
- **"Read this year" on the Library.** A banner at the top shows how many books you finished this year (KOReader, imported lists, Hardcover and "I read this" all count) and how that compares with last year. Tap it for Reading stats.
- **Themes have their own folder.** Every color and font a theme decides is in `web/static/themes` (`paperback.css`, `ember.css`), with a guide to what each setting changes, so the look can be adjusted without touching the rest of the app.

## [1.72.1]

### 🖼️ Find covers
- **"Find covers now" looks at every book again.** A book searched in the last week with nothing found was skipped without a word, which is why a second run right after the first found 0 of 213. Pressing the button now searches them all again; the daily run still skips them, and its message says how many it skipped and why.

### 🗑️ Calibre's recycle bin
- **It no longer stops with an error** when the bin holds an entry with no book files in it.


## [1.72.0]

### 🎨 Calmer screens, everywhere
- **Gray, not navy.** The dark theme's surfaces are a neutral graphite, and the light theme a neutral white and gray, so book covers and the 0 to 5 level colors are what stand out.
- **One main button per screen.** The main action is an off-white button (dark on the light theme); the next one is a quiet gray button. The indigo accent now only marks the page you are on, links and the odd key figure.
- **No emoji as decoration.** Headings, buttons, tabs, status chips and messages lost about 480 decorative emoji. They stay where they are the content: trophies, awards, Wrapped, content flags and seasonal shelves.
- **Lighter headings and sentence case.** Page titles get their weight from size, labels are no longer in capitals, and messages lost their exclamation marks.
- **The Wrapped card** lost its purple glow.
- **Admin → Rating errors** shows each error in full, in plain text, with its buttons under it (it was squeezed into a narrow column, one word per line).
- **Collections and Series** switch with the same tabs as every other page.
- **Nightstand** labels are in sentence case and its notes lost their emoji.
- **Library cleanup and Reading sync** show a small colored mark for done, to do and needs a look, in place of ✅ ⬜ ⚠️.
- **Suggested Reads** use proper thumbs-up and thumbs-down icons.
- **Users and content rules** are written in sentence case ("Hide open door").
- The design guide (`docs/DESIGN.md`) records the direction, from a review with the [unslop](https://github.com/heydamir/unslop) skill by Damir Sokolovsky.


## [1.71.2]

### ✓ Count a book you read yourself
- **"I read this" on every book.** In a book's window, press **✓ I read this** and pick the day you finished it. The book then counts in Reading stats for that year: a paper book, a library loan, or one an imported list missed. **Change** picks another day and **Not read** takes it out again.
- **Finished books with no day.** Goodreads leaves "Date Read" empty when you never set one, so those books couldn't be counted in any year. Reading stats now lists them under Records (and Highlights, when your reading comes from a list) with a box for the day. Give each one its day, a guess is fine, and it counts.


## [1.71.1]

### 🖼️ Find covers
- **The cover finder finds covers again.** It searched with the title exactly as Calibre has it, so "Percy Jackson 2 - The Sea of Monsters", "01 - Guards! Guards!" or "Stars Above (The Lunar Chronicles)" never matched. It now also tries the title without its series name or number, and without a subtitle.
- **Google Books is asked with your own API key** (Admin → Delivery & Services). Without it Google's shared daily limit was always used up, so every search there was refused.
- **Books it missed before are tried again.** A miss used to be remembered for two weeks, which is why the runs after the first also found nothing. Misses from before this version are forgotten, and a new miss is remembered for a week.

### 🗑️ Calibre's recycle bin
- **It opens without the long wait.** The bin is read in the background, eight books at a time, with a count of how far it got; you can leave the page while it reads. The result is kept for an hour (or until something is removed or put back), so opening it again is instant. **Read the bin again** reads it fresh.
- **Who removed what.** NovelCheck now keeps a log of every book it removes from Calibre: when, who, and from which page (Duplicates, Delete requests, Library cleanup). Each book in the bin says whether NovelCheck removed it and who did, and the full log is at the bottom of the bin view. Books removed before this version, or by Calibre or Calibre-Web, show as not removed through NovelCheck.

### 📦 Box sets
- **"Find what's inside" reads the box set's own table of contents first.** Most box sets list their books there, so sets a small AI doesn't know (like a lesser-known series) now fill in by themselves. The AI is only asked when the contents don't list the books.

### 🩺 Check my servers
- **The Audiobookshelf token line is right.** It asked Audiobookshelf in a way it doesn't answer and reported "404" even when the token works.

## [1.71.0]

### 🎨 A new look, on one standard
- **NovelCheck now follows Material Design 3**, the design guide Android apps use. Buttons, text fields, cards, chips, tabs, lists and pop-up windows are each defined once and look the same everywhere. This release brings the shared pieces, the top bar, navigation and Reading stats; the other pages pick up the new buttons, cards and fields now and get their own pass in a later release.
- **Navigation.** On a computer or tablet the pages are listed down the left side. On a phone the bottom bar shows the open page with a pill behind its icon. Icons are Material's own, stored inside the app.
- **Light theme, OpenDyslexic and Reduce motion** work as before.

### 🔎 Search at the top
- **Find a setting, an admin tool, a page or an action by name.** Press the search bar (or `/`, or Ctrl+K), type a few letters and press Enter: "password", "recycle", "duplicates", "theme", "sign out". It shows only what you may open. Books are still searched on the Library page.

### 📊 Reading stats, one page
- **Highlights, Books, Calendar, Records and Trophies are tabs of one page.** The separate Wrapped page is gone; old links open Records.
- **Records:** a tile each for this week, this month, this year and all time, with how it compares with the one before. The month and year tiles have **Play it as Wrapped**. Your awards for a year and your personal bests are lists.
- **Trophies:** how many levels you have earned out of all of them, **Next up** with a ring for each trophy you are closest to and a likely date at your recent pace, then every trophy with its named levels ticked off.
- **More to earn:** trophies for reading days, books opened, weeks in a row, weekend reading, long sittings, different authors, series started, non-fiction, re-reads, Hardcover goals, and (from an imported list) paper books, audiobooks and e-books. Four more yearly awards: day of the year, sitting of the year, most highlighted, streak of the year.

### 📥 Goodreads and other lists count in Reading stats
- **A list's "read" shelf now brings the day you finished each book, its pages, your stars, the format and how many times you read it.** Those books count in the year you finished them: in the tiles, records, awards, trophies and the Profile summary. Your stars become your rating here when you had not rated the book.
- **No KOReader needed to see your reading.** Someone whose reading comes only from a list gets Highlights (books, pages, authors, ratings, books by month, formats, genres, book length, every book), Records and Trophies. Hours, pages a day, streaks, the calendar and Wrapped still need KOReader, and the page says so.
- **If you imported a list before this version, import the same file once more**: the earlier import did not keep the dates.

### 📷 Check a book
- **A photo or screenshot is no longer taken at the AI's word.** What the AI reads has to be a real book by that author (one you have, or one the book catalog knows). If it is not, the next AI reads the picture too, and the answer is accepted when one is confirmed or two agree. When nothing can be confirmed, you pick from the closest real books.
- **Screenshots are read better:** the AI is told to ignore series names, slogans, review quotes and a shop's buttons, and never to guess from the cover art.

### 🧬 Deep Scan
- **Why a book got its level, at the top.** A Deep Scanned book's window now starts with "Why Level 4": what that level means, how many of the noted parts reached it, and those parts by name with **Read it** beside each. A book gets the highest level found anywhere in it, so those parts are the reason. 
- **No spoilers in the lists.** Each part says what kind of content it is ("Kissing and romantic affection", "Sex on the page, described") with no names and nothing about the story. What actually happens is shown only when you open that part in the book.
- **Each part's level is easy to see while scrolling.** In "What the AI found", every part now starts with a colored square holding its level (gray 0, green 1, teal 2, amber 3, red 4, deep red 5), with the part's name beside it and the level's name under it. A line at the top counts the parts at each level, highest first.

### 📦 Box sets
- **"Ask the AI what's inside" asks once.** The buttons could come back to life while an answer was on its way, so a set was asked two or three times and ended with "not found" after a long wait. Now each set is asked once, only its own card changes when the answer comes (titles you are typing elsewhere stay), and a set you already decided answers at once.

## [1.70.0]

### 🗑️ Calibre's recycle bin, in NovelCheck
- **See what was removed from Calibre, and when.** Admin → Library cleanup → "Calibre's recycle bin" lists every book Calibre still holds in its bin, whoever removed it (NovelCheck, Calibre or Calibre-Web): the title and authors it had, its files and sizes, and the day and time it was removed, with a count per day and a box to find a title.
- **Put back.** One button adds a book to Calibre again from its files in the bin, as a new entry with the title and authors it had. Calibre empties its bin by itself after a while, so this only works until then.

## [1.69.1]

### 🛡️ Duplicates in Calibre
- **The last copy of a book can no longer be removed.** NovelCheck's list can be a few seconds behind Calibre after a removal. Before removing anything, NovelCheck now asks Calibre itself which copies it still has, and refuses when that would take the last one. The list then refreshes by itself.

### 📱 Phones
- **Pulling down at the top of a page no longer reloads the whole app.** On Android that gesture reloaded NovelCheck, which is what "the page completely refreshes" was: it also cut off whatever was being saved, with a "Can't reach NovelCheck" message. The app's own Reload bar still appears when there is a new version.

### ⚙️ Admin
- **"Spent to date" explains itself:** it now shows what was spent in the last 30 days and says that your own AI counts as free (enter its watts under Machines & costs to count electricity). The total only moves when a paid AI service is used.
- **Saving settings is one write instead of sixty**, and is tried again when the database is busy, so it no longer fails with "internal error" during a long job.
- **Server errors in the bug report show their real cause** again; some only said "internal error".
- "Apply ticked to Calibre" can't be pressed twice.

## [1.69.0]

### 🏅 Records & awards (a new tab in Wrapped)
- **Your yearly awards**, for any year you have reading in: Book of the year, Your favorite (from your star ratings), Couldn't put it down, The doorstop, Author, Genre, Series and Month of the year, and a Night owl or Early bird award.
- **About twenty records, for all time or one year:** time read, longest day, most pages in a day, longest sitting, longest streak (and the one you are on), biggest week and month, most books finished in a month, fastest pace, fastest finish and longest haul, longest book, the book you spent the most time on, latest night and earliest start, your reading hour and weekday, most-read author, genre and series, and the day your statistics begin.
- **The year story now plays your awards and records too** (about 18 slides for a year with reading in it).
- Wrapped now has three tabs: 🎁 Wrapped (the story), 🏅 Records & awards, 🏆 Trophies.

### 👯 Duplicates in Calibre: something to compare
- **"Compare what Calibre has for each"** on every book: under each copy, Calibre's own title, authors, series, ISBN, tags and the start of the description, with what differs from the copy you keep marked, and a link to open the copy in Calibre-Web when its address is saved.
- **An empty Calibre entry (no book file in it) no longer carries a warning.** There is nothing in it to lose, so it counts as safe to remove.
- **The guided cleanup sends you to this page for extra copies** instead of a list of names and sizes, which was not enough to decide by.

### 🤖 When an AI service runs out of free requests
- **A service that says its daily limit is used up is left alone until it resets**, instead of being asked again on every book. In place of the service's long error you see one sentence: which model, and when NovelCheck will ask it again. Admin → Integrations shows "Daily limit used" on that AI.

## [1.68.0]

### 🔌 Integrations (replaces System checks)
- **One page for everything NovelCheck is made of and talks to**, under Admin → Integrations. Each row shows a status badge, what it is for, when it was last used, and a button where there is something to do.
- **NovelCheck:** your version and whether a newer one is out, the database (size, and "Check it" runs SQLite's own check of the file), the bundled Cloudflare connector with its version and whether it is connected, and the KOReader plugin version with what each e-reader last reported.
- **Your AI:** each AI and its models, whether the Deep Scan machine is answering, and whether newer versions of your Ollama models are out.
- **Your library and accounts:** the Calibre folder, the Content server, Calibre-Web, Audiobookshelf (with its last read), Hardcover, Libby and email, each with "Read now" where that applies.
- **Book data from outside:** Open Library, Google Books, the Discover lists ("Update now") and the cover finder ("Find now").
- **"Check now"** tests every connection, as "Check everything" did, and shows each result on the row it belongs to. It runs in the background, so you can leave the page. "Diagnose with AI" is still here, folded away at the bottom.

### 📱 Switching apps
- **No more "Can't reach NovelCheck right now" after switching to another app and back.** The phone pauses the app while it is in the background, and what it was loading failed. Those loads are now tried again quietly once the app is in front.

### 🤖 Models, in NovelCheck's terms
- **Every model in the Ollama list now says what it is good for here:** rating a book from its description, Deep Scan (reading the whole book) and reading cover photos. A small model on a Deep Scan machine shows "too small, tends to over-rate", and a "thinking" model is flagged as slow and prone to breaking the answer format.
- **A tip when a better-suited model is further down your list**, with "Put the best suited first". The list knows which job it is for (your AI rates; the Deep Scan machine reads whole books).
- **The models to download are described the same way**, and the GPU labels now say "Recommended on your GPU" and "Largest that fits (most careful, slowest)" instead of "most powerful". These notes are judged from each model's kind and size; they are not measured on your books.

### 🧹 Library cleanup opens at once
- **The summary is kept in memory** while the library is unchanged, instead of being worked out again (a second or two) each time. The page also shows the last numbers straight away and checks them behind the scenes.

### 📊 Reading stats
- **Wrapped and the trophies are back within reach:** a "🎁 Wrapped & trophies" tab on Reading stats. The link had gone missing once the page finished loading.
- **"Young Adult" instead of "Ya"** in the genre chart, the share card and Wrapped (and proper names for the other genres).

### 📚 Hardcover
- **Sync no longer fails with "UNIQUE constraint failed"** when a Want to read book is already on your Nightstand.

## [1.67.0]

### 👯 Duplicates in Calibre, easier
- **Pick the copy to keep.** Each book shows its copies side by side with "Keep this one"; the suggested copy is already chosen and outlined, with a line saying why. The others are what gets removed. No more ticking what to delete.
- **Each copy shows its own cover, its formats with file sizes, and when it last changed in Calibre**, so two copies can be told apart at a glance.
- **Sure ones first.** Books whose copies look the same are grouped at the top with one "Remove their extra copies" bar at the bottom of the screen. Books where something differs (size, a PDF or audiobook of its own) sit under "Check these" and are never removed in one go.
- **A "Remove the other copy" button on every book.** It answers at once and the book leaves the list; Calibre is read again in the background. For a book under "Check these" it asks first and shows the reason.
- "Books listed twice in NovelCheck" (a different job) is folded away on this page and opens by itself when there are pairs to look at.

### 🧹 Library cleanup
- **Removing extra copies no longer stops on a short title with a subtitle.** "Rant" in Calibre against "Rant: An Oral Biography of Buster Casey" in NovelCheck was still taken for the wrong library, because very short titles were not compared that way. A title followed by a subtitle or a note in brackets now counts as the same book, whatever its length.
- **One renamed book no longer holds up the rest.** A copy whose title really differs in Calibre is left alone, with a 🔔 notice saying which, and the other ticked copies are removed. It still stops with nothing removed when more than one in five differ, which means the wrong library.

## [1.66.2]

### 🐞 The link to recent bug reports shows more, and can tidy up after itself
- **Problems and ideas your family sent** (🐞 Report a problem or idea) are now listed in the link, each with its number.
- **"Diagnose with AI" results are kept with the bug reports**, so they show in the link and under Settings → Developer. The "Open GitHub issue" button, which did not work, is gone.
- **Handled things can be deleted through the link, one by one:** single server errors by their code, family reports (marked done), the debug recording, and reports and diagnoses by number. Before, the link could only empty the whole error list.

## [1.66.1]

### 🧹 Library cleanup
- **"Find covers now" (and Stop) no longer redraws the whole tab.** Only the list of tools updates, so the page keeps its place and open sections stay open. The list also updates after Tidy, Fill in now, Check and split and Read now, so the counts and buttons show what just happened.

### 🐞 Bug reports
- **The report now shows when part of a page is drawn again by itself**, which part, and how far down the page was ("redraw" lines), so a page that "refreshes" can be traced to the tap before it.
- **It also lists what was done, not only what failed:** every change sent to the server (join, remove, convert and so on) with its result.

## [1.66.0]

### 🤖 Admin → AI & Scans, tidied up
- **Six plain cards instead of a wall of settings:** **Your AI**, **Backup AI**, **Deep Scans**, **When it runs**, **Extras** and **Machines & costs**. Every setting is still there, in the card it belongs to. A closed card shows what it is set to (for example the model in use).
- **Rarely used settings sit under "Advanced"** in each card (fallback models, JSON mode, time limit, context size, token prices).
- **A Save bar appears as soon as you change something** and goes away once saved, on every Admin settings tab. No more hunting for the button at the bottom.
- **Notices show on the tab they belong to.** AI & Scans only shows AI notices. What waits in Library cleanup (delete requests, wrong covers, titles to tidy, box sets) and in System (problem reports) shows as a count on that tab.
- **Two main buttons**, "Rate waiting books now" and "Check Calibre for new books". Re-rating the whole library and emptying the queue moved under "More actions", each with a line saying what it does. The status reads in plain words ("The AI is idle", "Rating now: …").
- Your own AI filters are now in **Extras**; the photo-reading model is in **Your AI**.

### 📷 Check a book
- **The right book when two share a title.** A photo of *Part of Your World* by Liz Braswell showed the book of the same name by Abby Jimenez, because a lone title match ignored the author. A book by a clearly different author is no longer used.
- **Sideways and upside-down photos.** The photo is turned the way the phone was held before it is sent, and when the AI can see the photo but reads no title, it tries the photo turned each way.
- **"No image available" is not a cover.** Catalogs sometimes pass along a shop's placeholder picture as the cover. It is now recognized and dropped (ones already kept too), so the book gets a real or drawn cover.

### 🛡️ Library cleanup: safer about what it removes
- **Extra Calibre copies are checked before they are offered for removal.** Calibre duplicates are found by title and author, which can't tell a second copy from another edition or an omnibus. Each extra entry's files are now compared with the copy that stays. One that differs a lot in size, has a PDF or audiobook of its own, or can't be compared is marked with the reason and **left unticked**; "Tick all" skips those too. File sizes are shown for both copies.
- **"Remove other formats" only removes other e-book files** (MOBI, AZW3, KFX and the like). PDFs, comics, audiobooks and archives beside an EPUB always stay.
- **The EPUB that stays is checked first.** If it is missing, tiny or not a real EPUB file, that book is skipped and keeps all its files. A book with no EPUB is never touched, as before.
- **Books that would not convert are remembered, with the reason** (Formats… → "did not convert"). **Leave as is** takes a book off the convert list for good; **Offer again** puts it back. They keep all their files either way.
- **Leaving the page no longer stops the work.** Removing copies and tidying titles carry on when you switch tabs or close the app, and coming back to Library cleanup shows a job that is still running and follows it. Reading the Calibre library answers within a minute and carries on by itself, instead of failing after a long wait.

### 🧹 Library cleanup
- **Removing extra copies and formats no longer stops on a subtitle.** The safety check that keeps NovelCheck out of the wrong Calibre library stopped everything when Calibre's title carried a subtitle ("A Kiss of Shadows: A Merry Gentry Novel" against "A Kiss of Shadows"). Titles are now compared with that in mind, in Remove copies, Formats and Tidy.
- **The format job leaves a mismatched book alone and carries on** (it is listed with the reason). It only stops when more than one book in five doesn't match, which really is the wrong library. While it checks the books with Calibre at the start, it says so.
- **Filling in genres with a small local AI works.** Lists of 25 books were too long for small models and their answers were cut off ("invalid JSON"). A local AI now gets 8 books at a time, and a cut-off answer makes NovelCheck ask about fewer books instead of stopping.

## [1.65.0]

### 🤖 AI
- **Gemma 3 4B is in the model list** (Admin → AI → your Ollama): about 3.3 GB, and it can read cover photos. If a model that can see (Gemma 3, LLaVA and similar) is among your local models, Check a book sends photos to it first, even without filling in the photo-reading model.

### 📚 Calibre
- **Covers from Hardcover** in "Fix Calibre details from Hardcover": a Calibre book with no cover gets Hardcover's cover offered as a change to tick. Books that already have a cover are left alone.
- **Tidy's "the Content server has no book" message now says the likely cause:** books added with Calibre-Web aren't noticed by the Calibre Content server until the Calibre app is restarted.

## [1.64.0]

### 📷 Reading a cover photo, faster and more dependable
- **A photo-reading model for your own AI** (Admin → AI → Rate Caps & Batching → "Photo-reading model on your local AI"). Your local models (llama3.2, qwen2.5:3b) can't read pictures at all, so every photo waited on the cloud AI and failed when it was busy. Put a model that can see on the AI machine (for example `ollama pull gemma3:4b`, about 3 GB) and type its name there: photos go to it first, with no waiting on a busy cloud service.
- **Models that can't read photos are asked once, then skipped** (until the server restarts), instead of being tried on every photo.
- **A photo attempt gives up after 75 seconds per model** (it used to be able to take ten minutes), and the photo is sent a little smaller (1024 px), which small models read faster.
- **The error says what to do** when no model can see: set the photo-reading model.

## [1.63.0]

### 🎁 Wrapped
- **Books finished elsewhere count too.** When Hardcover has the day you finished a book (paper, audio, another reader), Wrapped adds it to that month's and year's "Finished" count and covers, without counting a book twice.

### 📖 KOReader plugin 1.53.0
- **A shelf for the Bookshelf plugin.** If you use Bookshelf, add a shelf there and pick **NovelCheck books** under Source / grouping: it shows the books NovelCheck downloaded to the device, newest first. It needs no network, and if Bookshelf isn't installed nothing changes.

## [1.62.1]

### 🔒 Security and upkeep
- **Updated `golang.org/x/net` to 0.62.0** (fixes two known vulnerabilities) and `x/crypto` to 0.58.0.
- **Debug recording never keeps secrets from an address:** the token in an OPDS address and values named token, code, key or password are replaced before a line is stored (the recording is part of the bug-report link).
- **Kids' accounts can't search the libraries or add books through Libby search** (the buttons were already hidden; the server now refuses too).
- **The Libby cover pass-through doesn't follow redirects**, so it can only ever fetch from OverDrive's own picture addresses.
- **Check my servers can't hang** on a server that doesn't answer (10 second limit), and a recorded line with no usable time is stamped now rather than 1970.

## [1.62.0]

### ⚡ Speed
- **A few database connections instead of one.** NovelCheck answered one database request at a time, so one slow request held up every page (the minute-long waits in your bug report). Reads now go on while a write happens, and writes still queue (up to 30 s) rather than fail. If it ever misbehaves, set `NOVELCHECK_DB_CONNS=1` to go back to one.

### 📷 Check a book
- **Photos no longer time out.** A photo that takes the AI longer than the remote address allows (100 s, the "524" error) is now read in the background: the page asks for the answer every couple of seconds and shows it when it is ready.

### 🔌 Check my servers, and uploads
- **Settings → Developer → Check my servers** (admins): harmless read-only questions to Calibre, Audiobookshelf and Calibre-Web: library names, whether NovelCheck's books are in the library Calibre serves, which features each has, what the Audiobookshelf token may do. The answer is part of the server report, so a bug report link carries it.
- **Upload (experimental), Admin → Library cleanup:** e-books (epub, pdf, mobi, azw3…) go into Calibre through its Content server and are read back to check they arrived; an audiobook (its files, a title, author, library and folder) is streamed to Audiobookshelf. Nothing is sent until you confirm the list. Run Check my servers first. The remote address refuses more than 100 MB a time, so send big audiobooks from the home network.

### 🔧 Smaller
- **Importing a list** no longer offers paper-book shelves or Calibre as the place to put it (that was what the "paper-book library" error was about).

## [1.61.0]

### 📚 Fix the Calibre library from Hardcover (Admin → Library cleanup)
- **A background scan compares every Calibre book with Hardcover** (your own Hardcover, by ISBN, else by exact title and author) and lists what differs: a **missing series and its number** (or a wrong number), a **tidy title and author** ("Cinder (The Lunar Chronicles Book 1)" becomes "Cinder", "Meyer, Marissa" becomes "Marissa Meyer"), a **missing ISBN**, an **empty description**, and **genres Calibre doesn't have yet** (added to the ones it has).
- **Nothing changes until you tick it.** Apply writes the ticked changes to Calibre in the background (one book at a time; Calibre renames files, so it is slow) and **reads each book back** to check Calibre kept them; anything it didn't keep is listed. "Not these" remembers your choice, and a new scan doesn't suggest the same thing again.
- It only fills gaps and tidies how something is written; it never replaces one book's details with another's. Covers are not part of this yet.

## [1.60.0]

### 🔗 Hardcover, both ways
- **Want to read and Paused sync with Hardcover** (with "send my reading to Hardcover" on). Books on your Nightstand that you haven't started go to Hardcover as **Want to read**; a book you put aside with **⏸ Back to Nightstand** goes as **Paused**. In the other direction, a book that newly shows as Want to read at Hardcover joins your Nightstand (only books that are in your library, up to 25 a sync, and taking one off the Nightstand sticks), and one you pause at Hardcover goes back to your Nightstand.
- **Books without an ISBN are found by title and author** through Hardcover's search, accepting only an exact title and author match, so a look-alike is never written to. This also covers star ratings.
- **Your Hardcover reading goal in Wrapped:** the yearly "reading goal" slide shows how far you are.
- See `docs/HARDCOVER_API.md` for what Hardcover offers that is still not used (reading journal, reviews, lists, finish dates).

## [1.59.1]

### 🔗 Hardcover, more dependable
- **Calls to Hardcover are spaced out** (it allows 60 a minute and a book sent takes up to five calls), wait and retry once if it says too many, say they come from NovelCheck, and **a write Hardcover refuses is now reported** instead of looking like it worked.
- **Checked against Hardcover's published schema:** ratings support half stars, and the calls we use are the ones the official KOReader plugin still uses. What else the API offers is listed in `docs/HARDCOVER_API.md`.

## [1.59.0]

### ⭐ Ratings and Hardcover
- **Your star ratings sync with Hardcover** (when Hardcover is connected and "send my reading to Hardcover" is on). A rating you give at Hardcover for a book you have read fills in here if you haven't rated it in NovelCheck; a rating you give here is sent to Hardcover for books already on your Hardcover shelves (as the nearest half star, which is what Hardcover uses). Yours in NovelCheck is never replaced by a sync.

## [1.58.0]

### ⭐ Your ratings
- **Rate a book with stars** in its window (tap a star; tap it again to clear; ¼ buttons fine-tune to 4.25 and so on). Wrapped shows your average and a breakdown, and new trophies count books rated and five-star books. Ratings are kept in NovelCheck and are only yours.

### 🎁 Wrapped, more
- **Top authors** (top four), **book extremes** (longest and shortest you finished), **currently reading**, and a big-numbers row on the last slide (books, pages, average rating).

### 🏆 More trophies
- **Habit:** one sitting (finished the day you started), lunch-break reader, streaks of 7, 14, 30, 60 and 100 days. **Book shape:** hot streak (books in a month), doorstops (800+ pages), quick reads (under 100). **Series and year:** series marathon, beat last year, and a yearly readathon (12, 24, 52, 100 books).

### 🔧 Smaller
- **A same-books join that fails** says the pair is out of date (a book was joined or removed meanwhile) and refreshes the list, instead of "That didn't work".
- "A evening reader" is now "An evening reader".

## [1.57.1]

### 🔄 Conversion, Discover and Libby search
- **Conversions that failed with "Could not find reasonable point at which to split"** (Cat's Cradle, Misery, Othello, The Terror…) are tried again without calibre's small-file splitting, which is what that error is about. The failure message says so if the second try fails too.
- **Libby search results match what you typed.** A search for "Cinder" no longer fills the list with other popular books: results must contain the words you typed (title, author or series), best matches first; if nothing does, it says so.
- **Libby search covers show.** The page only shows pictures from NovelCheck itself, so covers now come through it (only OverDrive's own picture addresses are fetched).

### 🐞 Fixes from the bug report
- **Nightstand** no longer throws a "Sortable" error when its list is empty (the page's reorder code needs a list on screen).
- **Stats page** no longer fails with "localeCompare is not a function" when switching periods (a number used as a label).

### 🛏️ Nightstand
- **⏸ Back to Nightstand** on a book you are reading: puts it at the top of your want-to-read list without removing it. Your place in the book is kept, so starting it again carries on. (Remove still takes it off the Nightstand altogether.)

### ⚡ Speed
- **Fixed the slowdown while Debug recording was on, and a source of slowness without it.** NovelCheck answers one database request at a time, and two things stacked up behind each other: recording wrote to the database inside every request (it now keeps lines in memory and writes them together once a second), and pages that check for news every few seconds (the AI activity pill, the Admin and Usage pages, Remote access) asked again before the last answer had come back (they now wait for it).
- **Debug recording also keeps what the app showed you** (messages such as "3 tidied" or an error), so a timeline says how an action ended.

## [1.57.0]

### ⏺ Debug recording (Settings → Developer, admins)
- **Record what happens for a few minutes** (5, 15 or 60; it stops by itself after an hour at most). While it is on, **everyone's NovelCheck shows a red bar** saying an admin is recording to fix a bug, and the server keeps a timeline: pages opened, buttons tapped (by name), what was typed (never passwords, codes or keys), failed requests and errors from each browser, plus **every call the server answers**, including KOReader, OPDS and sync.
- **Timeline in Settings → Developer** to refresh, copy or delete, and the latest 200 lines are **added to bug reports** (the server report). Lines are deleted after a week.

### 📱 Phone layout
- **Library search gets its own full-width row** on a phone, with Sort, Filters and ⋯ under it (the box had shrunk to a small square).
- **Seasons and Collections chips wrap** instead of scrolling sideways.

## [1.56.2]

### 🧹 Tidy in Calibre
- **Tidy finds the right Content-server library by itself.** When the book numbers NovelCheck knows aren't in the library the Content server is serving (the "has no book #1690" message, and "0 tidied"), Tidy now asks every library the server offers, picks the one whose titles match, remembers it, and tidies there. If none match, the message lists each library it checked and how many books matched.

## [1.56.1]

### 🔄 Update bar
- **"A new version of NovelCheck is ready" bar with a Reload button** at the bottom of the screen. The app now checks every couple of minutes while it is open (and soon after opening), instead of reloading by itself after five minutes away. Nothing reloads while you are typing; tap ✕ to wait.

### 🗂 Series
- **Series gaps:** each missing number on a series page has **🔎 Find it**, which searches your Libby libraries for that book and offers **Add to Nightstand**. Books you don't have also get **＋ Nightstand** next to Request. Novellas and half-numbered books (1.5) are labelled "Novella, not a full novel".


## [1.56.0]

### 🔎 Search your libraries
- **Search Libby for any book, even one NovelCheck doesn't have** (Discover → "Search my libraries", and in the Library when a search finds nothing): looks at every library you added, e-books and audiobooks, and shows the best answer for each book (available now, or the holds and wait) with a link to it. **➕ Add to Nightstand** makes the book and puts it on your Nightstand.

### 🎁 Wrapped, full screen
- **Wrapped is now a full-screen story** (tap ▶ Play my Wrapped): a gradient slide at a time with progress bars across the top, huge numbers, your most-read book, top author with the runner-up, your reading personality, a 24-hour "A day in the life" donut, your longest day, an achievements grid, and a last slide to share a picture. Tap the right side to go on, the left to go back; Esc or ✕ leaves.

### 🧰 Filters and fixes
- **The Library filter panel is a compact popover** over the results (a full sheet on a phone) with a **Done** button; the rarely used hide-content options sit in a "More" fold. It closes when you tap outside it, and it no longer pops open by itself.
- **Fixed Settings closing on an iPhone.** A window closing at the same moment as a link going to another page could send the browser back a step and undo the trip. Windows now only step back when nothing else has changed, and a tapped link is no longer mistaken for the Back button.

## [1.55.0]

### 🎁 Wrapped, trophies and records
- **Wrapped, by month and by year** (Stats → 🎁 Wrapped & 🏆 trophies): your reading as a short story you tap through: hours and pages, books finished, your most-read book, your top author and genre, when you read, your longest day, and the awards you earned (Night Owl, Early Bird, Marathon Reader, Series Binger, Genre Explorer, Page Turner, Steady Reader, Weekend Warrior, Finisher). The last slide makes a picture to save or share.
- **Trophies with levels** (bronze to diamond): books finished (1 to 250), pages, hours, streaks, marathon days, night owl and early bird days, genres tried, whole series finished, books by one author, the longest book, highlights, and a trophy per genre (Young Adult, Romance, Science Fiction, Fantasy, Mystery… 10, 25, 50, 100).
- **Records:** your longest reading day, most pages in a day, longest streak, the book you read the most pages of, the longest book you finished.
- Worked out in your browser from your KOReader statistics, in your own time zone; nothing is shared unless you share the picture.

### 📚 Libby: more than one library, and audiobooks for every book
- **Add several libraries** (Settings → Connections). Each book is checked at all of them and the one with a copy available soonest is shown; the book window lists the libraries that have it.
- **Every book you don't have as an audiobook is checked at your libraries in the background** (every few days, slowly) and the answer is kept: the Library shows 🎧 on the card, and the filter **At my Libby library** shows only books whose audiobook is there, or there and available now. **Check my books now** starts it at once.
- **Discover filters:** 📚 Lends it, 🎧 Audiobook, ✓ Available now.

### 🗂 The Series page fills in what's missing
- **🔎 Find the missing books** looks the series up at Hardcover and adds the books you don't have in their place (including ones beyond your highest number): each shows its cover, **⭐ Request it**, and whether your library has it (📚 and 🎧). "Not in your libraries" gaps become real books.

### 🖼️ More covers, and a cleaner Library
- **Cover finder:** books Calibre has no cover for get a real one from Open Library or Google Books (once a day in the background, or **Find covers now** in Admin → Library cleanup), only when the title and author really match.
- **The Library's filters are a clean bar:** one search box and Sort, a **Filters** button that opens a labelled panel, a chip for each filter that is on (tap × to remove it), a styled picker for authors and series in place of the browser's white list, and a **⋯** menu for the rare actions.
- **The Admin tab bar no longer jumps** between pages.
- **Faster pages:** Discover is kept for 15 minutes, Suggested Reads on the Nightstand (about 4 seconds to work out) and the Admin page's AI check (about 3 seconds) for a short while too. A change you make in the app clears them at once.

### 🔄 In step with the new KOReader
- **KOReader 2026.07's "Send document metadata":** NovelCheck uses the title and author it sends with progress to find books it never sent to the reader, and the plugin (1.52.0) turns it on. The self-test now also reports your progress-sync, statistics-sync and Cloud storage set-up.
- **Conversions run in the background.** An admin banner shows progress on every Admin page and you get a notice when they finish; the guided cleanup stops after starting them and you review the next steps when they are done.
- **Currently reading, twice:** "Series: Title" next to "Title" (like the Last Days of Lorien) is now found as a pair.
- **"X% shared wording"** now says what it means, and each pair has the full description to read.

### 🔍 Library cleanup: review first, convert first
- **Every cleanup step shows a review before it changes anything.** A list of exactly what will change (the titles, the books to convert, the extra copies, the formats), each with a tick box to leave it out. Nothing happens until you confirm, and you can stop at any step.
- **Converting comes before removing copies.** The steps now run: tidy titles, convert to EPUB, remove extra Calibre copies (each book keeps its best one), remove other formats, re-read Calibre. A book is never judged on a file that is about to get a better one.
- **"0 tidied" now says why.** When a title can't be saved, the window names it and the reason. One reason it found for you: the Content server already shows the tidy title while the library NovelCheck reads still has the old one, which means they are two different copies of the library.
- **The bug report explains conversions and tidying.** It lists the last format job with the reason each conversion failed, and the titles waiting to be tidied with what the Content server has for each.

### 👯 Joining books: you choose which one stays
- **Join, keeping either one.** Each pair has a "Join, keep this one" button on both books; the joined book shows that one's title and details (for example a newer edition), and everything moves onto it. The rating always stays with the better rated of the two.
- **A suggestion and the facts to decide.** Covers, when each was added to the library (Calibre's date), when its file last changed in Calibre, file size, how many Nightstands it is on, and a suggested one to keep and why (in a library; newer in Calibre; more used). **Click a title to open the book** and look at it.
- **Fewer wrong pairs.** "Both #1" of two different series (a novel and a Lost Files novella), a much shorter file, or one calling itself a novella or short story now count against a pair and put it under "check carefully".

### 📦 Box sets
- **A box set's inside titles join books you already have.** "Sea of Monsters" for "The Sea of Monsters" used to make a second copy; it now joins the book you have. The window shows, for each title, "already in your library as …" or "new book", checks as you type, and asks before splitting. The box set's title opens its book window, with its formats and when it was added.
- Titles with HTML entities ("The Queen &amp; The Assassin") now show correctly.

## [1.54.0]

### ⬅️ The Back button takes you back to where you were
- **Tabs are steps you can go back to.** Switching tabs in Admin, Settings or Deep Scan used to replace the page in the browser's history, so Back skipped the tab you had just left. Each tab you choose is now a step.
- **Back closes an open window.** A book's window (or any other window) no longer makes Back leave the page behind it; Back, or a phone's back swipe, closes the window first. Closing it with its own button leaves no extra step behind.
- **Back returns to the same place.** The page opens where you had scrolled to, and the Library keeps your search and filters when you come back from a book's series, an author's page and so on. Opening a page by a link still starts at the top.

## [1.53.0]

### 🧹 Admin → Library cleanup
- **A tab of its own in Admin** with everything that keeps the library tidy: the guided cleanup (tidy titles, remove extra copies without an EPUB, convert to EPUB, remove other formats, re-read Calibre) and, below it, each tool on its own with how much is waiting: books listed twice (with the evidence), duplicates in Calibre, tidy titles, formats, genres, box sets, covers reported wrong, delete requests, reading the Calibre library, and your Kindle matching.

## [1.52.0]

### 📚 Finished books leave the Nightstand, and genres fill in by themselves
- **A book you finish on the Kindle moves to finished.** The KOReader plugin (1.51.0) now reports KOReader's own "finished" mark, so a book that ends with excerpts and back matter (the last page is often under 97%) no longer stays in "Currently reading". It only moves books already on your Nightstand, and not one you put back to read again.
- **Genres fill in by themselves.** New books Calibre has no tags for get their genres automatically (every ten minutes when needed, same switch and hours as automatic rating, within the token cap). The Fill in with AI button is still there for a push. They were always saved; they just only ran when you pressed the button.

### 🛡️ Joining books: evidence first, fewer wrong joins
- **A book and its spin-off are no longer treated as the same book.** "I Am Number Four" next to "I Am Number Four: The Lost Files: Six's Legacy", or two spin-offs of the same book, used to be offered as pairs.
- **Every pair shows its evidence.** Both books side by side with series and number, ISBN and a piece of the description, a badge (✅ very likely, 🟡 probably, 🔴 check carefully) and the reasons: same author, same ISBN, same place in a series, descriptions that say the same thing, one title with an extra subtitle. Doubtful pairs sit in a folded section at the bottom and ask "Join anyway?" before joining.
- **Clear contradictions take a pair off the list:** a different number in the same series, or descriptions about different things.
- **Automatic joining is stricter.** After a sync it only joins a looked-up or wished-for entry with its library copy when they have the same ISBN or the same title once tidied (by the same or an unknown author), and the notice now names the books it joined.
- The Nightstand banner shows the same evidence.

### 🏷️ Saving a title in Calibre no longer hangs
- **It answers in a couple of seconds.** Saving a title (or tidying many) used to wait for a full re-read of the Calibre library, about 15 seconds each. The re-read now happens in the background, and several saves close together share one.
- **One save at a time, and the button says so.** The button turns into "Saving in Calibre…" and stays off until it's done; pressing it again used to queue more re-reads (five presses took over a minute).

## [1.51.0]

### 🧹 Library cleanup, one flow
- **Admin → Delivery & Services → Calibre Library → 🧹 Library cleanup…** shows what is left to tidy and runs the steps in order: tidy titles in Calibre, remove extra Calibre copies that have no EPUB (only where another entry of the same book has one), convert the rest to EPUB, remove the other formats where an EPUB now exists, then re-read the library. Duplicates in NovelCheck itself (joining books) stay a step you do by hand first. Before anything is deleted you see what and how much; the copies and files go to Calibre's recycle bin, formats can be undone for 7 days under **Formats…**, and a book that can't be converted keeps its original file. It ends with the Kindle steps (Update plugin, Report books, Tidy book names, Download all Nightstand).
- **Nightstand: "👯 look like the same book".** When two books on your Nightstand look like one (a title written two ways), a banner offers **Join them** or **Not the same**. Admins and editors see it.

### ⚡ Faster tabs
- **The heavy lists are kept in memory** for 45 seconds: Library, its filters, Collections, Discover and reading stats. Anything you change in the app clears them at once, so a page never shows old data after your own change.
- **A "Slow requests" section in the bug report** lists the pages that took over 0.8 seconds (how often, average and worst time), so a slow tab can be traced to its cause.

## [1.50.0]

### 🐞 Bug reports you can trust
- **Server errors with a code.** Every failed request is kept with its real cause (Admin → Settings → Developer → ⚠️ Server errors, and in the report). When the app shows an error with a code like `E-3f2a`, that line is in the list. Before, a failure only said "could not save" and the cause was lost.
- **Reports send themselves.** An error in the web app, a server error, or an error in the Kindle plugin sends a report by itself (at most once every few minutes, never what you type; a switch in Settings → Developer and in the plugin's Developer tools turns it off).
- **Say what you were doing.** A note box beside **Send report**, and **Developer tools → Send log with a note…** on the Kindle.
- **Clearer reports.** Everything is in UTC, and the self-test adds the folders the plugin uses, the free space and the time.
- **Delete reports once they're dealt with.** **Delete all** in the Bug reports list, and the secret link can delete reports by number (`…/resolve?ids=3,4&errors=1`). Reports also expire after 30 days.
- **The link switches itself off after 7 days.** It shows when it was last opened and can be extended or replaced.
- **Plugin 1.50.0.**

## [1.49.0]

### ➕ Add books from your e-reader to NovelCheck
- **Match books on my e-readers** now has **➕ Add to NovelCheck**. A book on your Kindle that isn't in any library (a sideloaded series, something KOReader's statistics saw) becomes a book in NovelCheck under its tidy title and author, so it can be rated, counted in your stats and found again. An author of "N/A" or "Unknown" is left blank, and a book NovelCheck already knows is reused instead of doubled. Added books leave the list for good. **Match…** and **Not a book** work as before.
- **KOReader plugin 1.49.0:** books from your Nightstand are saved in a **NovelCheck** folder inside KOReader's home folder (where your other books are), and the message after **Download all Nightstand** names the folder. Scans for "On this device" and Tidy book names cover the whole home folder.
- **Bug reports you can find, and a link to share them.** Settings → Developer now has a **Bug reports** list (admins) holding what the Kindle plugin and the browsers sent, and **📤 Send report to NovelCheck** in the browser card. **Run self-test** in the plugin sends its result to NovelCheck by itself. Admins can make a **secret link** (Settings → Developer → Link to recent bug reports) that shows the server report and the latest reports as plain text with no sign-in; make a new one to replace it, or turn it off. Sync codes are blanked out of every log, and the link's secret never appears in its own report.
- **Fixed: "Report books on this device" could fail with a server error (500).** A Kindle book you had matched or added to a book that was later merged into another (for example by the new automatic duplicate joining) left a stale link, and saving the report broke on it. Merging now carries those choices over, and a stale one is ignored.
- **Fixed (plugin): "New in library" and search could be missing** with "attempt to call method 'newInLibrary' (a nil value)". The plugin now loads its own files by path, so a KOReader module with the same plain name can't take their place, and a file that returns the wrong thing is recorded in `LOAD_ERROR.txt`.

## [1.48.0]

### 🎧 Audiobooks: Audiobookshelf, download, listen, Libby
- **Connect Audiobookshelf** (Admin → Delivery & Services): its address and an API token, once. NovelCheck reads your audiobook libraries (title, author, **narrator**, series, **length**, cover, genres) every few hours, or press **Read the library now**. A title you already have as an e-book becomes **one book with two formats**.
- **Peppers on audiobooks:** they're rated like every other book, so Prologue's missing spice ratings are here. Kids' content rules apply to audiobooks too.
- **Sort and filter by length:** Library has **Longest / Shortest audiobooks**, a **length** filter (under 5 hours … over 20), a **narrator** filter and an **Audiobooks** format. Cards show 🎧 length and 🎙 narrator.
- **Download from the browser:** **Download audiobook** (one file as it is, several as a zip) next to the e-book's Download.
- **Listen in the browser:** a player with speed, sleep timer (even "end of this chapter"), chapters, bookmarks and lock-screen controls. It keeps your place in Audiobookshelf, and **Continue listening** shows on Nightstand. The audio goes through NovelCheck, so your server's address and token never reach a browser.
- **Your own place:** Settings → Connections lets each person link their own Audiobookshelf account (the password isn't kept). Until then everyone shares the family account.
- **Ask for the other format:** on a book you have as an e-book only (or audiobook only, or on paper) press **Request the audiobook / e-book**. It goes on the wishlist with its format, and is marked got when it arrives.
- **Libby audiobooks:** a book's Libby box and the Discover chips also check the audiobook, with a link to borrow or hold it.

### 🛠 Developer tools, and fewer duplicate books
- **KOReader plugin 1.48.0 → NovelCheck → Developer tools:** *Run self-test* (connection, sign-in, the plugin's files and versions), *View log* (every menu tap, request and error), *Send log to NovelCheck*, a detail switch and *Clear log*. Each part of the plugin now loads on its own, so one broken file can no longer make the whole plugin vanish; the reason is kept in `LOAD_ERROR.txt` in the plugin folder.
- **Fixed:** a backslash in the server address or sync code is now escaped correctly in the plugin's pre-connected download (`config.lua`).
- **Admin → Settings → Developer:** the logs a Kindle sent (copy or delete them), a copy-able **server report**, and for everyone a record of **this browser** (pages, button names, failed requests, errors; never what you type) to copy and send when something doesn't work.
- **"Listed twice"** (Library → Find duplicates): books that look like the same book under different spellings or a missing author, with **Join them** or **Not the same**. A book that was only looked up or wished for (for example on a reading list before the e-book arrived) now **joins its library copy by itself** after each sync, bringing the Nightstand and wishlist entries with it.
- **Calibre-Web uploads show up sooner:** with a sync schedule on, NovelCheck notices when Calibre's database changes and syncs about half a minute later instead of waiting for the next scheduled one. The sync also counts entries it couldn't read.

## [1.47.0]

### 📤 Share your reading as a picture
- **A Share button on 📊 Stats** (next to the title) makes an image of the period you're looking at, like a year-in-review: your name and the period, **books, pages and reading time** in big numbers, your top genre and most read author, your streak, and a row of the **covers** you read.
- **Pick the look:** **Story** (1080 × 1920, for phone stories) or **Square** (1080 × 1080), three color themes (Midnight, Sunrise, Forest), and a switch for the covers. The preview redraws as you choose.
- **Save image** downloads the PNG; **Share…** opens your phone's share sheet (on a browser that can't share files it saves the image instead).
- **It's drawn on your own device** from your stats and goes nowhere until you save or share it, so you decide what leaves. It's for your own stats only (not other people's profiles).

## [1.46.0]

### 👥 Share your reading with the family
- **A new Readers page** (👥 in the menu) lists the family members who share their reading profile, each with last 7 days, this month and books finished this year, and (if they choose) what they're reading right now. Tap someone for their full reading report: the same Report, Books and Calendar as your own stats, in the same clean sentences.
- **Private until you switch it on.** Settings → Account → **Sharing** has two switches: *Share my reading profile with the family*, and separately *Also show what I'm reading right now*. Nothing is shared by default, and someone whose profile isn't shared simply isn't there for others.
- **People only see what they're allowed to see.** A kid viewing a parent's profile only gets books their own content rules allow, never pepper levels, and "reading now" is hidden if the book isn't allowed. **Highlights, notes and files that aren't in your library are never shown** to anyone else.
- **Kids: a parent decides.** A kid can't turn sharing on. Parents get a **Kids' profiles** list in the same Sharing card to share each kid's profile (and show what they're reading now). Parents can always see their own kids' reading, shared or not, marked "not shared" on the Readers page.
- A new step in the How-to guide explains it.

## [1.45.2]

### 🔌 Remote access connector updated
- **The bundled Cloudflare connector (`cloudflared`) is updated to 2026.10.4** (from 2026.9.3), the one behind **Admin → Remote access**. Nothing about how remote access is set up changes. If you use it, check **Admin → Remote access** still shows connected after you update; if it doesn't, tell me.

## [1.45.1]

### 🔒 Security update
- **Updated `golang.org/x/net` to v0.60.0**, which fixes five known vulnerabilities in the HTTP/2 code NovelCheck's web server and outgoing requests use (found by `govulncheck`). Nothing else about how NovelCheck works changed.
- The automated tests now use the newest patch of the Go version, like the container build.

## [1.45.0]

### 🔍 Search and add books from the Kindle
- **NovelCheck → Search library** (plugin 1.45.0): type any words of a title or author (in any order) on KOReader's keyboard and get your NovelCheck library's matches. Each row shows the content level (L2) and whether the book is **on device** or already on your **Nightstand**.
- **Tap a book** for its page: title, author, series, **content rating with the reason**, the verdict and a summary, and the format and size, with two buttons: **Download to this device** and **Add to Nightstand**. A downloaded book is reported straight away, so it joins your Nightstand and Profile counts like any other.
- **NovelCheck → New in library** lists the newest books the same way.
- Only books with a file NovelCheck can send are offered, and kids' content rules apply exactly as everywhere else.
- **A backup address** (NovelCheck → Connect, fourth box): when the main address can't be reached (away from home, say), the plugin tries it. Type your home address there if the main one is the remote address, or the other way round.
- Update the plugin with **NovelCheck → Update plugin**.

## [1.44.0]

### 🔎 Finding a book, and matching books on your Kindle
- **Search finds books by any words, in any order.** The library search used to need your whole phrase to appear in one place, so "reptile snicket" or "nines legacy" found nothing. Now every word just has to be somewhere in the title, author, series or tags, apostrophes and punctuation don't matter, and case doesn't matter. This is what the Library search box and **Match…** use.
- **The Match window stays open when you click outside it** (only ✕ closes it), so a stray tap no longer throws away your place.

### 🧭 One look for tabs, and a clearer home for your password
- **Every tabbed page uses the same tab strip:** Admin, Settings, Reading stats, and Discover / Wishlist / Events. It's one underlined row that scrolls sideways on a phone and keeps the open tab in view (Admin's phone sheet and the other styles are gone).
- **Your password moved to Settings → Account**, next to family device and PIN. Settings now has four sections: General, Account, Kindle & KOReader and **Connections** (Hardcover and Libby, previously "Accounts"). Profile is just you.

## [1.43.0]

### 📊 Reading stats, rebuilt to read like a report
- **A report, not a dashboard.** Each card asks a question and answers it in a plain sentence: "You read 8 books", "You turned 2,309 pages", "You mostly read fiction", "Adventure is your top genre", "You read most in the evening, around 9 pm". Pick **Week, Month, Year or All time** and step back and forward through them (‹ ›). There is a **📊 Stats** entry in the menu now.
- **What's in the Report tab:** big numbers (books, pages, reading time, authors, days, finished); a row of the covers you read (tap one for its page); pages over time; reading time by day or month; your pace (and, for this year, how many books you're on track for); fiction vs non-fiction; top genres; what peppers you read; book length; your most read authors with their covers; series progress ("2 of 7 books"); when you read; and your top books by time. Cards for things NovelCheck doesn't know about a book (genre, series) simply leave those books out.
- **Books tab, like KOReader's lists:** your reading **by week** or **by month** with time and pages; tap one to see the books read then, and tap a book for **its own page**: time spent, days reading, average per day, start and last read dates, last page of the total, pages turned, average time per page, **highlights and notes**.
- **Calendar tab:** a month you can move through and the last year at a glance; tap a day for its hours and books.
- Highlights and notes now come across from KOReader's statistics too. The first time you open Reading stats after updating, NovelCheck re-reads your stored statistics file to pick them up.

## [1.42.0]

### ⚙ Profile and Settings, split
- **Profile is now who you are:** your name and role, **📊 My reading** (last 7 days, this month, your streak and books finished this year, with a button into Reading stats), your reading taste, your password, and the content rules on your account.
- **⚙ Settings is new, and holds everything you can change**, in three sections instead of one long page: **General** (appearance, start page, Start Reading delivery, family device and PIN, phone notifications, and adding books), **Kindle & KOReader** (KOReader setup, the plugin and your e-readers, reading sync) and **Accounts** (Hardcover and Libby). Each section has its own address, like `#/settings?s=kindle`, so it can be opened or shared directly.
- **Admin now comes after Settings** in the menu: Profile, Settings, Admin (on phones too, in the More sheet).
- Everything moved, nothing was removed, and the wording follows: "Profile → KOReader setup" is now "Settings → KOReader setup" in the app, the guide, the plugin and the docs. The Get started guide describes Profile and Settings.

## [1.41.1]

### 🛏️ Up Next is now Nightstand
- **Up Next is renamed Nightstand** everywhere: the menu, the page, the buttons ("＋ Nightstand", "Add to your Nightstand", "Hidden from your Nightstand"), the Kindle plugin's menu and the docs. The page's sections are **Currently reading** and **On the pile**. Nothing about how it works changed, and old links keep working.
- **Explained in Get started:** the How-to guide has a new **🛏️ Your Nightstand** step (what it is, how books get there, how to hide one), and the page shows a short note once, with **Got it** to dismiss it, for people who already know it as Up Next.
- **Check a book keeps every scan.** Scanning several covers in a row used to show only the last one (each new photo replaced the one before). Now each photo gets its own card, newest on top; they are read one at a time, and **Choose a photo** accepts several at once. A cover that can't be read says why under **Why?** (which AI failed and how, for example busy or text-only) and has **↻ Try again** and **✕ Dismiss**.
- **Photos try the cloud AI first.** A small local AI is usually text-only and would just fail on a cover, so the AI on the internet (such as Gemini) gets the first try, then the home one.
- Plugin 1.41.1 carries the new name (update from **NovelCheck → Update plugin**).

## [1.41.0]

### 🔎 Books on your Kindle find their match, and you can fix the rest
- **Every file in your library is fingerprinted** (KOReader's own file fingerprint), slowly in the background, so a book copied to the Kindle is recognized by its file whatever it is called. This is the exact way, and should catch most of your books.
- **The plugin sends each book's real title and author** (read from the book itself, a few more each time and remembered), instead of guessing from the file name. NovelCheck also reads file names better: `Author - Title`, `Title - Author`, underscores, ID suffixes and "(z-lib.org)" tags.
- **🔗 Match books on my e-readers** (Profile → KOReader plugin, and the "Match the unmatched" link under On your KOReader in Up Next): for each book NovelCheck couldn't match, search your library and pick it, or mark it **🚫 Not a book** (thumbnails, KOReader's own guide). Your choice is remembered by the file, so every later sync keeps it. A book you match joins Up Next like the others.
- Books still unmatched after all that are looked up in Open Library (a cover and real title), now for the files on your devices as well as the statistics.
- **Set up everything fixed after the first real try:** it no longer stops when it cannot see KOReader's Cloud storage plugin (it was wrong to ask you to turn it on), and no longer ends with a Restart button, which on a Kindle just closes KOReader. Progress sync is now changed in place when a book is open. Restart (reopen KOReader from KUAL) only if progress sync doesn't pick the settings up.
- **The plugin reports itself after an update:** Profile no longer keeps saying "plugin 1.39.0: update to 1.40.0" after you updated. A newly updated plugin tells NovelCheck its version at its next start (and when Wi-Fi connects), instead of waiting for the six-hour timer.
- **NovelCheck → About (plugin)** shows the version, your server, and the project's GitHub link with a button that shows it as a QR code (KOReader has no browser), so you can open it on your phone.
- **Plugin 1.41.0 → Tidy book names:** shows your library's title and author in KOReader for the books NovelCheck matched (it asks first, changes only the displayed name, never the files, and can be reset in KOReader's book info). Update the plugin from **NovelCheck → Update plugin**.

## [1.40.0]

### ⚡ One-tap setup in the KOReader plugin
- **NovelCheck → Set up everything** (plugin 1.40.0): checks the connection, points KOReader's **Progress sync** at NovelCheck (with auto sync on) and **Reading statistics → Cloud sync** at your NovelCheck folder, then asks to restart KOReader. No Cloud storage account, WebDAV address or folder picker by hand. A fresh install from Profile offers it the first time KOReader starts. The OPDS catalog is no longer needed (the plugin has Up Next and downloads).
- **Sync reading statistics now** (same menu) presses KOReader's Synchronize now. **Automatic → Sync reading statistics when online** does it when the Kindle connects (switched on by Set up everything).
- This writes the values KOReader would store itself; it is the part I could only check by reading KOReader's source, so try it first on a book you don't mind. If it can't finish it says what to do (for example turning on the Cloud storage plugin), and the manual steps still work. Update the plugin on the Kindle with **NovelCheck → Update plugin**.

## [1.39.1]

### 📊 Reading stats fills in from your existing sync
- **Reading stats was empty for statistics that synced before 1.37.** NovelCheck kept the book totals but never read the page-by-page reading, and KOReader only uploads again when something changes. NovelCheck now reads the statistics file it already has the first time you open Reading stats (and again at most every 10 minutes while it's empty).
- If your file has books but no page-by-page reading, the empty page now says so, with what to do (read a few pages, then press **Reading statistics → Synchronize now**).

## [1.39.0]

### 📖 Your Kindle's books in Up Next
- **Books on your e-reader join Up Next by themselves.** Each time the plugin reports the device, the ones NovelCheck recognizes in your library are added: ones you've started as **Currently reading**, the rest queued at the end, finished ones skipped. A switch in Profile → 📱 KOReader plugin turns it off. (Books NovelCheck can't match to your library can't be added.)
- **Currently Reading** (top of Up Next) now says **▶ Currently reading** with how far you are, which device and when.
- **🙈 Hide** on any Up Next row or Currently Reading card takes it off the list without touching your library. **Hidden (n)** under the section brings any back. A hidden book is never re-added by the Kindle.

### 🔎 Books on your Kindle find their match
- **Smarter matching to your library:** "Hostile Hospital" now finds "The Hostile Hospital" (a leading The/A/An doesn't matter), "Snicket, Lemony" is the same author as "Lemony Snicket", and "The Lost Files: Six's Legacy" finds "Six's Legacy" (or the other way round). It only matches when exactly one book fits, so two books of the same title are left alone unless the author tells them apart. Books that didn't match before are checked again when you open Up Next, so your existing list improves without another sync.
- **Open Library for the rest:** a KOReader book that is truly not in your library is looked up in Open Library (free, at most 15 an hour), which gives it a cover and its real title and author. It is not added to your library (it stays "not in your library", like Check a book). Files that aren't books (KOReader's own guide, thumbnails, IDs) are skipped.

### 🔄 The plugin works by itself, and updates itself
- **Automatic (NovelCheck menu → Automatic):** when the Kindle gets online, at most every 6 hours, the plugin reports its books (on by default) and can download new Up Next books (off by default). Up Next stays right without opening any menu.
- **Update plugin (NovelCheck menu):** downloads the newest plugin files from NovelCheck, checks that they are valid, swaps them in (keeping the old files as `.bak`) and asks you to restart KOReader. When NovelCheck has a newer plugin, the plugin mentions it once after connecting. It never installs without asking.
- Profile → 📱 KOReader plugin still shows each device's plugin version.
- The plugin is parser-checked only; it has not been run on a real Kindle. The Lua is now split over several files (`updater.lua`, `devicereport.lua`, `devicebooks.lua`), so copy the whole folder when installing by USB.

## [1.38.0]

### 🧩 KOReader plugin: what's on my Kindle
- **NovelCheck → On this device** lists the books on the e-reader with how far you are in each (new, a percent, or finished) and their size. Tap one to **delete** it, after a confirmation. **Delete finished books...** clears them all at once, listing them first. NovelCheck never removes anything without asking on the device.
- **Download all Up Next** gets every Up Next book that isn't on the device yet in one go.
- After a delete or a bulk download, the plugin reports the device again, so Profile stays right.
- **NovelCheck → About** shows the plugin version.

### 📱 Manage the plugin in the app
- **Profile → 📱 KOReader plugin:** **Download the plugin** gives a zip already connected to your account (server, username and sync code inside), so nothing is typed on the Kindle: unzip, copy the `novelcheck.koplugin` folder into `koreader/plugins/`, restart KOReader. The same download is in the KOReader setup window, including for kids' devices (parents).
- The card lists each e-reader, how many books it has, and which plugin version it runs, with a note when the plugin is older than the one NovelCheck has (the plugin file in the download is the version of your NovelCheck).
- The plugin is parser-checked only; it has not been run on a real device.

## [1.37.0]

### 📊 Reading stats
- **A new Reading stats page** (Profile → Reading sync → **📊 Reading stats**) built from KOReader's reading statistics. **Now:** the book you're reading, today, your last 7 days and your streak. **Timeline:** any day by the hour, with the books you read. **Calendar:** a month and the last year as a heatmap; tap a day for its timeline. **Totals:** 7 days, 30 days, a year or all time, with time, pages, books read, finished, and your most-read books. **Habits:** the hours and days you read most, your longest streak and best day.
- **Your own time zone:** days and hours are worked out on your device, so a late-night read lands on the right day. NovelCheck stores only the reading by the hour (UTC).
- It fills in after KOReader's **Reading statistics → Synchronize now** (it needs the Cloud storage setup). Reading time is time with a page open; long pauses are cut short (10 minutes a page at most).
- Next: stats for people without KOReader (from Hardcover and Goodreads imports), then sharing a profile with the family and shareable cards.

## [1.36.4]

### 🔗 A short catalog address
- **KOReader's OPDS catalog now works at your plain address plus `/opds`** (like `https://novelcheck.example.com/opds`), with your NovelCheck username and your three-word sync code in KOReader's Username and Password boxes. No long private address and no URL shortener. It's the first thing shown in Profile → KOReader setup; the long private address still works, with no login, for those who prefer it.
- The OPDS menu hint now says the catalog is under the 🔍 Search or ⚙ Settings icon.

## [1.36.3]

### 🔑 Sync codes you can type
- **New sync codes are three plain words** (like `blueduckcheese`) instead of 12 random letters, so they're easy to read out and type on an e-reader. Existing codes keep working; press **Make a new sync code** in Profile → KOReader setup to get a word code (KOReader then signs in again with it).
- After 20 wrong sync codes from one address in 10 minutes, KOReader, Cloud storage and the plugin refuse that address for a while, which keeps the shorter codes safe from guessing.
- **Cloud storage stays clean:** typing `dav` as KOReader's start folder now means your own folder instead of making a `dav` folder inside it. **Profile → 🔄 Reading sync → 🧹 Remove empty folders** clears leftovers from earlier attempts (empty folders only; files are never touched).
- **Clearer steps** (Profile → KOReader setup): the five Cloud storage boxes are listed in order, split into "add it once" and "tell Reading statistics to use it".
- The setup steps now explain KOReader's folder picker (hold the bold "Long-press here to choose current folder" line), and say Cloud storage is under the **⚙ Settings** icon in KOReader's top menu.

## [1.36.2]

### 🗂️ WebDAV: see requests that come without a login
- The WebDAV list in Profile → Reading sync now also shows KOReader requests that arrive with no username or sync code (the main admin sees these), so a Kindle that doesn't send its login is no longer invisible.

## [1.36.1]

### 🗂️ Why KOReader's Cloud storage fails
- **Profile → 🔄 Reading sync** now lists the latest Cloud storage (WebDAV) requests: whether the sign-in worked, or why not (no user with that exact name, or the sync code doesn't match). With none listed, nothing has reached NovelCheck, so the address is the problem. KOReader itself only says "Cannot fetch list of folder contents".

## [1.36.0]

### 📚 Libby on Discover
- **Each Discover card shows whether your library lends it:** **📚 Available** (a copy is free now) or **📚 3 holds**; tap it to open the book at your library in Libby. Books your library doesn't lend show nothing. It needs your library set under **Profile → 📚 Libby library**, and answers are kept for a few hours.

### 📱 KOReader plugin: books on the device
- **Report books on this device** (NovelCheck menu in KOReader) sends NovelCheck the list of books on the Kindle: file names, formats and sizes, never folder names. **Profile → 🔄 Reading sync → 📱 Your e-readers** then shows each device, how many books it holds and how many are in your library. Give a device a name with **Device name...**
- This is the second step of the plugin, with the first still untried by me on a real device. Copy the updated `kindle-plugin/novelcheck.koplugin` folder to the Kindle again to get it.

## [1.35.0]

### 📚 Hardcover: send your progress too
- **Profile → 📚 Hardcover → Also send my reading progress to Hardcover** (off until you turn it on). Books you're reading or have finished in Up Next are added to your Hardcover shelves with how far you are, hourly or on **Sync now**. Finishing a book marks it read on Hardcover.
- **Careful by design:** books are matched by ISBN only (a book with no ISBN is skipped), it never lowers progress or a status already further along, nothing is sent twice, and at most 15 books go per run. Anything on Hardcover you've paused or marked "did not finish" is left alone.
- With KOReader's Hardcover plugin you can use either way: it sends progress straight from the Kindle, and NovelCheck sends what it knows from KOReader's sync, so the two agree.

## [1.34.0]

### 📚 Libby: is it at your library?
- **Profile → 📚 Libby library:** type your library's key, the first part of its OverDrive address (`lapl` for lapl.overdrive.com; you can paste the whole address). It's checked and saved.
- **On every book** (Discover, the Library, Up Next), a **📚 Libby** line says whether your library lends the e-book: **available now**, or how many holds, copies and the estimated wait, and whether Kindle is supported. **Borrow in Libby** or **Place a hold in Libby** opens the book at your library, where Libby does the borrowing.
- NovelCheck can't place the hold itself: that needs you signed in to Libby, and there's no way for another app to do that. It uses OverDrive's free public search, so it needs no key, and answers are kept for a few hours.

## [1.33.0]

### 📱 KOReader plugin (step 1)
- **See your Up Next on the e-reader and download from it.** A small KOReader plugin (the folder `kindle-plugin/novelcheck.koplugin` in the NovelCheck project, with install steps in its README) adds **NovelCheck → Up Next** to KOReader's tools menu. It signs in with your username and the sync code from **Profile → KOReader setup**; tap a book to download it. Kids' content rules apply.
- This is the first step. It's new and untried on a real device, so tell me what messages you see. Reporting what's on the device, and later removing finished books, come after it works.

## [1.32.1]

### 📱 Libby and Goodreads imports
- **Libby:** in Libby open **Shelf → Timeline → Actions → Export Timeline → Spreadsheet**, then choose that file under **Import books → Choose a list file**. Each book you've borrowed comes in once, however many times it was borrowed, returned or held. The import page has the steps under **📱 Libby**.
- **Goodreads** already imports from its export file (**Import books**), with your **read** shelf counted as finished; nothing changes there.
- Libby lends books, so these titles aren't files NovelCheck can send to a Kindle: they're for knowing what you've read and checking a book's rating.

## [1.32.0]

### 📚 Hardcover (free)
- **Profile → 📚 Hardcover:** paste your Hardcover API token (hardcover.app → Settings → Hardcover API) and press **Connect**. NovelCheck pulls in the books you're reading and have read, hourly or with **Sync now**.
- **Progress bars and Up Next follow.** A book you're reading on Hardcover shows its page progress in NovelCheck (labeled Hardcover; the newest source wins over KOReader). Books already in your Up Next move to **Reading** when you start them on Hardcover and **Finished** when you mark them read. Nothing is added to Up Next by itself.
- Books are matched by ISBN first, then by title and author. Your token stays on the server, and **Disconnect** forgets it and what was synced.
- It works with the Hardcover plugin for KOReader: it sends your progress from the Kindle to Hardcover, and NovelCheck reads it from there.
- This first version only reads from Hardcover. Sending your NovelCheck progress back to Hardcover comes after it has been tried with a real account.

## [1.31.1]

### 🔧 Fixes
- **KOReader's WebDAV "start folder" works.** KOReader asks for a start folder when you add the NovelCheck folder, and any name gave "can't fetch the folder list". NovelCheck now creates whatever folder KOReader asks for, and the steps say to type `/`.
- **Busy Google Gemini is retried.** When Gemini answers "high demand" (503) or "too many requests", NovelCheck waits a few seconds and tries again, up to three more times, before moving to your fallback model.
- **Is reading sync working?** **Profile → 🔄 Reading sync** shows when KOReader last reported your place (and from which device) and when its statistics last arrived, with a hint when it never has.

## [1.31.0]

### 🔑 Main admin and admin areas
- **One main admin.** The first admin (the earliest account) is now the **main admin**: they reach everything, and they alone make someone an admin and decide what each other admin can reach. **🔑 Make main admin** on another admin's card hands the role over (you keep every area as an ordinary admin). The main admin can't be deleted or demoted until it's handed over.
- **Areas for the other admins.** On an admin's card under **Admin → Users & Rules**, the main admin ticks what they can reach:
  - 🤖 **AI settings**: the AI engine, keys, models, prices and limits, AI machines, custom AI filters.
  - 🧬 **Deep Scans**: starting scans, Review, Deep Scan settings.
  - 📚 **Calibre & cleanup**: the library folder, the Content server, removing books, formats, duplicates, delete requests.
  - ✉️ **Email & Discover**: Send-to-Kindle email, the Discover lists and the NYT key.
  - 🖥️ **System**: features, remote access, safe mode, backups, updates, system checks, Usage.
  - 👥 **Users**: the other parents' accounts. Every admin can always manage kids.
- What an admin can't reach is hidden in the app and refused by NovelCheck, even through a link. Their Admin page lists their access at the top.
- **After this update** every existing admin keeps everything they had, so nothing changes until the main admin unticks areas. **New admins** start with Deep Scans only.
- Editors work as before.

## [1.30.1]

### 🔧 Fixes
- **No spoilers in "What the AI found".** A Deep Scanned book's window now lists only where each part is and its level. What happens there shows when you open **📖 Read this part in the book**, at the top of the highlighted part. The notes a review decision adds to a book no longer describe the scenes, and Review keeps the description folded under **What happens (spoilers)**.
- **Faith shelves leave out the occult.** Advent, Lent & Easter, and Saints & feast days never show books flagged Dark Occult / Demonic, whether the shelf is found by words or built with the AI. A parent's ✓ OK still counts.
- **Google Gemini works again.** The Gemini preset now uses `gemini-3.5-flash-lite` (with `gemini-3.1-flash-lite` as the fallback): Google limits the older 2.5 models to accounts that already used them. Gemini's thinking is kept low with room for the answer, and its errors now show Google's own message instead of a cut-off code. Already set up with Gemini? Change **Primary (small) model** to `gemini-3.5-flash-lite` under Admin → AI & Scans.
- **Seasonal chips and card rows aren't cut off.** The outline of an in-season chip, and of the cards in Discover and Suggested Reads, was clipped at the top.

## [1.30.0]

### 👥 Who's reading? (family devices)
- **A shared tablet or computer can open on everyone's profiles.** A parent turns it on in **Profile → Family device & PIN → Use this device for the whole family**. The device then opens on **Who's reading?**: kids tap their name, and anyone with a PIN types it on a big keypad.
- **Parents stay protected.** A parent profile asks for its **4-digit PIN**, or the password if no PIN is set, so a kid can't tap into a parent's account. After 5 wrong tries, that profile is locked on that device for a while.
- **Switch profile** replaces **Sign out** on a family device, in the top bar and in More on phones.
- **PINs:** set or change your own in Profile (your password confirms it). Parents can set a kid's PIN with **🔢 PIN** on their card under Admin → Users, where family devices are also listed and can be removed.
- Signing in on your own devices doesn't change.

### 🔧 Fixes
- **Start page works.** NovelCheck now opens on the page you picked in **Profile → Start page** when you open it from the home screen, sign in, or switch profile. Before, the home-screen app always opened on the Library, and signing in kept the page from before. A reload still stays where you are.

## [1.29.0]

### 📖 Reading progress
- **How far you are, everywhere.** Books you read in KOReader (or an app that uses KOReader's progress sync, like Readest) show a progress bar in **Up Next** with the device and when you last read. A queued book you've started elsewhere shows its %, and a book's window says **Your progress**. With several devices, the newest place wins.
- **📱 On your KOReader.** Point KOReader's **Reading statistics → Cloud sync** at NovelCheck (**KOReader setup** shows the steps) and Up Next lists every book opened on your KOReader devices, with how far you are, how long you've read and when. That includes books that didn't come from NovelCheck, and it combines all your KOReader devices. Books already in Up Next move to Reading when opened and to Finished at the end. Other books aren't added, since the statistics go back years.
- **Parents see a kid's reading** on their card under **Admin → Users**: what they're reading now, how far along, and what they opened lately in KOReader.

### 🔧 Fixes
- **The Deep Scan "small model" warning checks the right machine.** With a Deep Scan machine set up under **AI machines**, it now looks at that machine's model instead of the main AI's. **Keep using it** hides the warning for a smaller model you chose on purpose.

## [1.28.1]

### 🔧 Fixes
- **Up Next no longer tries to email a book there's no file for.** A book with nothing Amazon takes, like a paper book, one from an imported Kindle or Goodreads list, or one only in AZW3/MOBI, says so on its row. **▶** then just marks it as reading instead of failing with an error. For AZW3/MOBI-only books, an admin can make an EPUB with **Formats… → Convert to EPUB**.

## [1.28.0]

### 🗂 Series
- **A Series page** (Collections → **Series**): every series in your libraries, with how many you've read. Open one to see it in order: the numbers you don't have, what you've read or are reading, and **Next up** with **＋ Up Next**.
- A book's series name opens its series page.

### 📦 Box sets
- **Books that hold several books** ("Books 1–3", "Trilogy", "Box Set") are found by their titles, and parents see a 📦 banner in Admin. A parent checks what's inside (**✨ Ask the AI** can list it), then splits it, or marks it **Not a box set**.
- **Split books are real books:** each gets its own card and rating, counts as yours, and opens and downloads the box set's file. **Undo the split** puts it back.
- The box set's file can't be removed or renamed from a split book, only from the box set.

### 🧬 Deep Scan details on every scanned book
- In the window of any Deep Scanned book, parents (admins and editors) get **What the AI found**: each part it noted, what happens in the scene, and **📖 Read this part in the book**, the same reader as in Review. Until now these were only there for scans waiting for review. Kids see the short list of parts as before.

### 🎯 Shelves that stay on theme
- **Stricter AI picks.** When the AI fills a collection or builds a seasonal shelf, it keeps only books that are clearly *about* the theme (their subject, setting or main characters), not ones that just share a mood or a lesson. It no longer tries to fill the list, and it checks each pick a second time with a differently worded question. A theme "for families" or "for ages 8–10" no longer pulls in every children's book.
- **Seasonal shelves match whole words.** "Saint" finds saints but not "saintly" or "Saint Louis", "Lent" no longer catches "lent him a book", and vague phrases like "lives of the" are gone.
- **✕ Not for this shelf.** On a collection or seasonal shelf, **☑ Select** books and take them off it. They stay in your libraries, and neither the shelf's words nor the AI (**Build again**, **Find more**) bring them back.
- **🔍 Check these books** (on a shelf's banner, parents) has the AI read every book on the shelf and list the ones that don't fit, with a reason. Untick any to keep, and the rest come off the shelf.

### 🔗 Same book, other titles
- **TV and movie tie-ins** ("Dune (Movie Tie-In)", "Title: Now a Major Motion Picture") are recognized as the same book as the original.
- **Same book as…** (on a book, for parents) joins two cards for one book, like a reissue under another name. The better-rated one stays, and its libraries, Up Next places, notes and wishes come together. Later imports under the other title find it.

### 📖 Reading sync
- **KOReader progress sync.** Point KOReader's **Progress sync** at NovelCheck (Profile → **KOReader setup** shows how, with your sync code). Opening a book marks it **▶ Reading** in Up Next, and reaching the end marks it **✓ Finished**; KOReader also keeps your place between devices. Parents can set it up for a kid's device from **Users**.
- **Read shelves on import.** Importing a Goodreads or StoryGraph export marks the books on your **read** shelf as finished.
- Stock Kindles can't report what's been read; mark those books finished in Up Next.

### 🗂️ Formats in Calibre (Admin → Delivery & Services → Calibre Library → Formats…)
- **Keep only the formats you want.** Tick the formats to keep (say EPUB): every book that has one loses its other formats, into Calibre's recycle bin. Books without a kept format are left alone, and NovelCheck checks with Calibre first. You see the list and the space saved before anything happens.
- **Undo for 7 days** puts a whole cleanup, or one file, back from Calibre's recycle bin.
- **Convert to EPUB.** Books with no EPUB but a MOBI, AZW3 or similar file can be converted by Calibre, one at a time, with its own conversion settings. The original file stays.
- Uses the Content server connection from **One-click removal**, with a Calibre user allowed to make changes.

### 🔧 Fixes
- On phones, the safe mode banner and a shelf's banner put their buttons under the text instead of squeezing the text into a narrow column.

## [1.27.0]

### 🧬 Deep Scan: fewer false alarms, and you decide
- **A stricter second look.** For a part rated Level 3 or more, the AI now says how far the scene goes (kissing, making out, sexual touching, implied or cut away, briefly described, described in detail). A part counts as Level 4 or more only when the sex act is described in detail, the AI names the sentences that describe it and they really are in the book, and a second, differently worded question agrees. Scenes that fade out or cut to the next morning stay at Level 3.
- **One passage, your call.** A raise to Level 4 or more that rests on a single passage always waits for your review, however small the raise.
- **Read it yourself.** In **Review**, each flagged part has a short description of the scene and **📖 Read this part in the book**: the part the AI read, highlighted, with the text before and after it and **◀ Earlier / Later ▶**.
- **Any level.** Besides Accept and Keep, **Or set Level…** picks the level in between when that's the right one.
- **A note for parents.** Every decision adds a parents-only note to the book: the scenes the scan found, where, and the level chosen.
- Scans made before 1.27 aren't changed: decide them in Review with the reader and **Or set Level…**, or scan the book again.

### 🧭 Discover
- **Opens at once** with the lists you saw last time, then refreshes them. Each row keeps where you'd scrolled to.
- **Much faster to load:** seasonal shelves (like Fall and Halloween) no longer search every book description on each visit.
- **📰 NYT list** tags books from The New York Times Best Sellers lists (with how many weeks they've been on), and each such row credits The New York Times.
- The New York Times lists are fetched **once a week** (they change weekly). **Refresh lists now** still fetches them straight away.

### 🎨 Appearance (Profile → Appearance)
- **A light theme.** NovelCheck follows each device's light or dark setting, or you can pick Dark or Light.
- **OpenDyslexic,** a font some people with dyslexia find easier to read.
- **Reduce motion** turns off animations and smooth scrolling (it also follows the device's setting).
- These are per person and follow you to every device.

### 🔎 Search
- The Library remembers your **last 10 searches**; they appear under the search box (with **Clear**) on every device you use.
- **Sort: Title** ignores "The", "A" and "An"; **Sort: Author** goes by last name; there's also **Sort: Fewest peppers**.

### 🛟 Safe mode and commands
- **Safe mode** starts NovelCheck without its background work (Calibre sync, rating, Deep Scans). It turns on by itself if NovelCheck stops unexpectedly 3 times within a few minutes of starting; admins see a banner with **Leave safe mode**.
- **Commands** for the TrueNAS app's Shell: `novelcheck reset-password <user>` (for a locked-out admin), `novelcheck backup`, `novelcheck check`, `novelcheck users` and `novelcheck safe-mode on|off`. `novelcheck help` lists them.

### 📱 Phones
- **Admin:** one button at the top names the section you're in and opens all sections as a sheet from the bottom, like More.
- **Up Next:** adding a suggestion to Up Next no longer moves the suggestions on iPhone.

## [1.26.1]

### 🖥️ TrueNAS: surer starts
- **NovelCheck no longer has to download itself at every boot.** The install guide now keeps TrueNAS's default pull policy (*only pull the image if it isn't on the NAS yet*), so NovelCheck starts from its own copy even before the internet is up. With *Always*, TrueNAS downloaded it on every start and could fail with "Timed out waiting for response". Installed with *Always*? The end of **Updating NovelCheck** in the TrueNAS guide shows how to switch; updates then come through TrueNAS's **Update** button.

### 🔧 Fixes
- **Admin → Deep Scan → Settings works again.** Until readers were picked for automatic Deep Scans, the section showed no accounts, and **Estimate cost…** and **Save** did nothing.
- **The version under the menu is right after an update.** `:latest` is now published only by a release, so the app no longer shows a label like "1.24.0-1-…" after updating.

## [1.26.0]

### 🎉 Events
- **Whole lists from "Load more books" pages.** Give NovelCheck an event page's address and it presses **Load more books** for you (and follows next pages), so it finds every book, not just the first ten. It also picks up each book's author, and fills in the event's name and day from the page.
- **An event opens in the Library,** with every filter and sort: peppers (including ⚠ Needs review), content, age group, genre, author, hidden content and **Hide books we have**; sort by the event's order, title, author or **Fewest peppers**. **Claim on Amazon ↗**, **✓ I claimed it** and **⭐ Wishlist** are on each card.
- **Events end on their own.** Give an event an end day and time (filled in when the page says its day). When it ends, it moves to the **🗄 Archive** with its books and ratings. Without an end, an event is archived after 30 days unless pinned.
- **Archive instead of delete.** Parents can **🗄 Archive** or **↩ Restore** an event and **✏️ Edit** its name or end. **🗑 Delete** is still there.

### 🤖 AI machines (Admin → AI & Scans → AI machines)
- **Deep Scans on a bigger machine.** Point Deep Scans at a separate, stronger AI machine (the Ollama easy setup works for it too). Ratings stay on the main AI. While that machine is off or asleep, Deep Scans wait (**🧬⏸** in the top bar, and a note on the Deep Scan page) and carry on by themselves when it answers.
- **Model updates.** Once a day NovelCheck checks whether a newer version of the Ollama models you use is out and sends a 🔔 notice; **Update** downloads it with one click.
- **Speed test.** Times each model on a made-up sample book: one rating and one Deep Scan part. Deep Scan estimates then say how long a book takes.
- **Electricity cost.** Enter your price per kWh and each machine's extra watts while it works. **Usage** then counts what your own AI machines cost in electricity, and Deep Scan estimates include it.
- **⚠ Needs review.** The AI now says how sure it is of each rating. Ratings it wasn't sure of (often books with little description) get a **⚠ Not sure** chip and show under **⚠ Needs review** in the Library's pepper filter; the book's window offers **Re-rate with the big model** when a Deep Scan machine is set up.
- **Thinking models.** Reasoning models (such as DeepSeek-R1, QwQ or Qwen3) get room to think before they answer, and their thinking is left out of the rating.

### 🔧 Fixes
- The 1.25 notes under **What's new** show properly again.
- A claimed book's window no longer shows an internal code under its library.

## [1.25.0]

### 🎉 Stuff Your Kindle events
- **Free-book days, sorted for your family.** Under **Discover → 🎉 Events**, a parent presses **＋ New event**, then pastes the event's list (copy it from the event's page or email: the Amazon links come along) or types the page's address.
- **Every book is rated.** Books NovelCheck doesn't know yet are rated first in line, within your hourly AI limit, and the page fills in as the ratings arrive.
- **See what fits:** each book shows its peppers and content icons, and whether it's already yours, on a wishlist or in Up Next. Tick **Hide Level 3+**, **Hide books we have** or **Rated only**, or sort **Mildest first**.
- **Claim on Amazon ↗** opens the book's Amazon page. Then **✓ I claimed it** puts it in the library you pick (for example "Kindle (Amazon)"), so it counts as yours everywhere.
- **The whole family can look.** Kids see the rated books their rules allow, without the Amazon buttons. Events clean themselves up after 30 days unless a parent pins them; **🗑** discards one sooner.

## [1.24.0]

### 🧭 A shorter menu
- **Check a book · Library · Discover · Up Next · Collections · Admin · Profile.** That's all that's left at the top (on phones: Check, Library, Discover, Up Next and More).
- **Deep Scan, Usage and System checks are tabs in Admin**, next to AI & Scans, Users & Rules and the rest.
- **⭐ Wishlist is inside Discover:** a Discover | Wishlist switch at the top of both.
- **Import books and 📕 Paper books are under Profile → ➕ Add books.**
- **Pick your start page** under **Profile → Start page**. By default parents open on Check a book and kids on the Library.

### 📕 Asks instead of guessing
- **Typing a title in Paper books or Check a book no longer adds the wrong book.** If Open Library's best match doesn't contain every word you typed (or several books do), NovelCheck shows the likely books with author and year to pick from, or **None of these: use it as typed**. Barcodes are still added straight away.

### 🧬 Deep Scan
- **The Running list is in the order the scans run:** the one reading now, then Next, #2 in line and so on, then requests. **Drag ⠿** to change the order.
- **Scans stop failing on local AIs.** Parts now fit your AI's context window (4,096 tokens unless you raised it: **Admin → AI & Scans → Rate Caps → Context size of your local AI**). A part the AI still calls too long is split in two, and a fumbled answer is tried again up to 3 times before the scan fails. This fixes "exceeds the available context size", "level must be 0-5" and "token repeat limit reached".
- **A server that's down or stuck no longer costs one wait per model:** NovelCheck moves straight to your backup AI (for ratings too).

### 👧 Kids and AI
- **Parents decide whether each kid gets AI features:** Suggested Reads picked by the AI, and asking for a Deep Scan. Tick **🤖 Allow AI features** on a kid's card under **Users & Rules**. It's off until you do; kids still get suggestions from free matching.

### 🔧 Fixes
- **Suggested Reads keeps its place:** 👍, 👎 or ＋ on a book no longer jumps the row back to the start.

## [1.23.0]

### 📚 Collections
- **Shelves across your libraries.** The new **📚 Collections** page (under **More** on a phone) lists them with covers; tap one to browse it in the Library, where search and filters still work.
- **Make one yourself:** **＋ New collection**, then add books from each book's window (**＋ Add to a collection**). Parents can take a book out with ✕ there too.
- **Let the AI fill one:** press **✨ Describe one for the AI** and write what you want ("dragon adventures for ages 8-10, not too scary"). The AI looks through your libraries and suggests books with a reason each; untick any you don't want and save. **✨ Find more** later adds new books that fit, again for you to check first.
- **Ideas from the AI:** about once a week the AI proposes up to three themed collections from your library, already filled. **Keep** or **Drop** them on the Collections page. On by default with a local AI, off with a paid one (**Admin → AI & Scans → Automatic rating**); it keeps to the automatic-rating hours.

### 👧 Kids limited to collections
- Under **Users & Rules**, a kid's account can be set to **Only books in chosen collections**. They then see no other books anywhere (Library, search, Discover, suggestions), not even ones you marked OK, and their content rules still apply on top.

### 🗓️ Seasonal shelves
- 🎃 Halloween, 🍂 Fall & Thanksgiving, 🕯️ Advent, 🎄 Christmas, ❄️ Winter, 💝 Valentine's & friendship (Level 2 at most), ✝️ Lent & Easter, 🌷 Spring, ☀️ Summer, 🎒 Back to school and 👼 Saints & feast days. The church seasons follow Easter and Advent each year.
- **The ones in season come first** in a row of chips at the top of the Library and Discover, and Discover opens with your libraries' books for the season. **🗓️ More seasons** shows the rest.
- Books are found by words in titles, Calibre tags and descriptions. For a better pick, parents can press **✨ Build with AI** on a season: the AI builds that season's collection, and the shelf uses it from then on.

### 🔧 Fixes
- **Phones:** with the activity pill showing, the header wrapped onto two lines. **Sign out** is now at the bottom of **More** on phones (the More tab is always there).

## [1.22.0]

### ⚡ Books rate themselves
- **No more "Analyze next batch" to get new books rated.** When the AI has nothing to do, NovelCheck rates the books waiting for a rating by itself: books in someone's Up Next or wishlist first, then the newest. It starts right after a Calibre sync or an import and keeps to the hourly token limit.
- **On by default with a local AI** (Ollama and the like, which cost nothing). With a paid AI it stays off until you turn it on, so there's no surprise bill. **Admin → AI & Scans → Automatic rating** has the switch and says how many books are waiting.
- **Quiet hours:** rate automatically only between set hours (say 11 pm to 7 am) so the GPU is free the rest of the day. Check a book, paper books and "Analyze next batch" still work any time.
- After a Calibre sync or an import, the notice says the new books will be rated automatically, with a **Watch progress** link.

### 👀 See what's happening
- **Clear status on every unrated book:** ⏳ Waiting, ⏳ In line, ⚡ Rating now… and ⚠ Rating failed, instead of a gray "Pending Analysis".
- **The Library updates as you watch:** the book being rated shows ⚡, a Deep Scan shows 🧬 Part 4 of 12, and each rating appears on its card as soon as it's saved, without reloading the page.
- **Activity in the header** for parents: ⚡ 38 while books are being rated (38 waiting), ⏸ while paused for the hourly limit, 🌙 while waiting for the rating hours, and 🧬 4/12 during a Deep Scan. Tap it for the waiting books or the Deep Scan page.
- **＋ turns into ✓** on Library cards once a book is in your Up Next (and books already there show ✓), with a **View Up Next** link.

## [1.21.0]

### 📕 Paper books
- **Your printed books, rated like the rest.** Open **📚 Paper books** (under **More** on a phone), pick or create a library such as "Living room shelf" or "Kids' room", and press **▦ Scan barcodes**. Hold up one book after another: each is looked up, added and rated.
- **No barcode?** Type the title or ISBN, or take a photo of the cover.
- **Ratings come in as you scan.** New books are rated one after another, first in line and within your AI's hourly limit, and the list shows each rating as it arrives. Tap a book for its details, or ✕ to take it back off.
- **Paper books are everywhere your e-books are:** the Library (with a 📕 Paper chip, and **📕 Paper books** under Format), Discover, Up Next and Suggested Reads, and kids see them under their usual rules. **▶ Start Reading** on a paper book just marks it as reading.
- Parents add paper books; the libraries belong to the family, so every parent can add to them. Import books links here too.

## [1.20.1]

### 📱 Phones
- **Up Next is readable.** Titles get two full lines, and ▶ (start reading) and ✕ are small buttons beside them. Tap a title or cover to open the book.
- **No more sideways scrolling, and the tabs stay put.** A drop-down with a long library name (such as "From" under Suggested Reads) could make a page wider than the screen. The bottom tabs then slid with it and **More** ended up off the edge. Nothing can widen a page any more.
- **More opens from the bottom**, just above the tabs, with big buttons for every other page. Swipe it down or tap outside to close it. Admins now find **🧬 Deep Scan** there (and in the top menu on computers).
- **Pop-up windows open as sheets from the bottom.** In the book window, ✕ stays at the top, and the main buttons (＋ Up Next, ⭐ Wishlist, Edit rating) stay at the bottom while you scroll.
- **Updates show up right away.** Phones could keep parts of the old version for an hour or two after an update, and a mix of old and new files could break pages. Each version's files now have their own addresses, so a phone always runs one version. An app left open picks up a new version when you come back to it.

### 🧬 Deep Scan page
- **Four sections:** Review, Running, Results and Settings. The page opens on whatever needs you.
- **Accept or Keep a raise without losing your place.** The card goes away, the count drops, and the page stays where it was. **Accept all** joins **Keep all old ratings**.
- **Tap a title or cover** to open the book. What the AI found is folded under each card, so a long list is quick to scan.
- **Running scans** show a progress bar.

### 🔔 Notifications
- **Deep Scans waiting for review are one card**: "14 Deep Scans wait for your review", with a **Review** button and the list of books.
- **Each notice has a clear button** (Review, Open System…) and a ✕ to dismiss it. Copy and Diagnose appear only on errors.
- A notice is marked read when you follow its button, and a Deep Scan's notice clears when you decide it.

### 🧭 Discover
- **Discover shows books you don't have.** Books already in your libraries are left out of the lists (Open Library's lists often repeat them), and the rows are refilled from longer lists. Tick **Also show books we already have** to see them again.
- **Books you don't own open properly.** The book window treated a best-seller from Discover as one of your books. It now offers ⭐ **Add to Wishlist** and **Up Next (to get)**, and says it's not in your libraries yet.

## [1.20.0]

### 🧭 Discover
- **A new tab of books to swipe through:** 🔥 popular now, 🆕 new on the best-seller lists, 📰 popular nonfiction, 🧑‍🎓 top teen books, 🧒 top kids' books, 🏛️ all-time classics, 📚 new in your libraries and ❤️ popular in the family.
- **Your rules apply.** Every book shows its peppers and content icons, everyone's content rules apply, and kids never see a book the AI hasn't rated yet. Younger kids see the kids' rows first; teens see the teen row first.
- **Real best-seller lists** with a free New York Times key (**Admin → Delivery & Services → Discover**; the steps are in the guide linked there). Without a key, those rows come from Open Library.
- **Rated in the background.** NovelCheck rates about 30 list books a day (you can change the number), best-ranked first, within your AI's hourly limit.
- **Get it:** ⭐ **Wishlist** for books you don't have, ＋ **Up Next** for ones you do, and links to Amazon and Open Library. Kids don't get the Amazon link.
- Discover books you don't own stay out of your Library. On phones, Discover is a tab at the bottom and Wishlist moved into **More**.

### 📖 Real blurbs on book cards
- **Cards now say what the book is about**: one or two spoiler-free sentences the AI writes when it rates a book (who, where, and what's at stake). There's no praise, "#1 bestseller" or rating talk.
- Until the AI has written one, cards show the start of the book's own description, with review quotes and best-seller lines taken out.
- The AI's rating note moved to the book window, under the blurb, labelled **Rating note**.
- **Your books get their blurbs with the next re-rate** (the Admin banner offers it). Books you rated yourself and Deep Scanned books keep their rating: the AI only adds the blurb and content details. If you haven't run the 1.19 re-rate yet, one re-rate now does both.

### 🔧 Fixes
- **Phones: no more sideways scrolling.** A long title or series name could stretch the Library's cards, and with them the whole page, wider than the screen.
- **Deep Scan review works.** Scans waiting for you could drop off the Deep Scan page once enough newer scans had finished, so **Review** showed nothing to review. They're now always listed first, at the top of the page, and **Keep all old ratings** turns them all down at once.
- **Tidier titles:** `**` marks and a trailing ": A Novel" are removed from titles, including ones already in NovelCheck (Calibre keeps its own title; the book window offers to tidy it there).

## [1.19.0]

### 🧩 Content details: language, violence, gore, substances and more
- **45 things the AI now looks for**, in five groups: 🗣️ Language, ⚔️ Violence, 🩸 Gore, 🍺 Substance Use and 🧩 Other Content (such as self-harm, bullying, grief or religious themes). Peppers still rate romance on their own.
- **See it at a glance.** Book cards show an icon for each group a book contains. The book window lists the items and says where they came from: the description, a Deep Scan (the whole book) or a parent.
- **How much, from a Deep Scan.** Books read in full also show how much of each group there is: A little, Some or A lot.
- **Hide exactly what you want.** In the Library, **Hide content** hides a whole group, or open a group and tick single items (just Torture and Gun violence, say).
- **Kids' rules.** Each account under **Users & Rules** has the same **Hide content** choices, and kids' rules can now use your custom filters too. **Strict Family** ticks a starter set: the F-word, sexual language, slurs, torture, sexual violence, violence against children, dismemberment, mutilation, graphic deaths, drug dealing, overdose and self-harm. **Young Reader** adds more, such as swearing, murder and drugs. New kid accounts start with the set for their age group. Existing kids' accounts don't change until you tick items or press a preset. You can change any of it.
- **Fix what the AI got wrong.** **Edit rating** has the items too. Books a parent marked **OK** still show for everyone.
- **LGBTQ+ moved** into 🧩 Other Content. Books and kids' rules keep what they had.

### ⏳ Checking the books you already have
- The **re-rate** banner offers to check your books for the new details. It runs in the background; on a local AI a big library takes a few hours. Books the AI rated are re-rated as usual. Books you rated yourself and Deep Scanned books keep their rating: the AI only adds their content details.
- Until a book is checked, kids who have content rules and **Hide books not yet analyzed** won't see it, unless a parent set its age group or marked it OK. Other kids see it under their existing rules.
- Deep Scans read a little more per part, so their cost estimate is a bit higher.

## [1.18.2]

### 📱 Easier on phones
- **Tabs at the bottom.** On a phone, the menu that used to wrap across the top is now a tab bar within reach of your thumb: the first four of Check, Library, Up Next, Wishlist and Profile, with **More** for everything else.
- **No more zooming in.** Tapping a search box or form field on an iPhone no longer zooms the page.
- **Admin pages fit.** On a phone, the Admin tabs sit in a 2×2 grid and the number tiles two to a row.

### 🌶️ Pepper levels in the family's own words
- **Level 2 is now "Romantic"**: developed romance and passionate kissing, with no sexual desire and no hint of sex. It used to allow intimacy off the page.
- **Level 3 is now "Steamy Closed-Door"**: strong sexual attraction and desire, heavy making out, and any sex happens off the page or fades to black.
- **Level 5 is now "Very Explicit / Erotica-Level".**
- **Everyday moments don't count.** Sharing a glass of wine or waiting for a taxi is not romance.
- **Vampires and werewolves are ordinary fantasy.** They don't make a book steamier or "dark occult" on their own. For reference, the AI is told *Twilight* is about Level 2 and *Dead Until Dark* is Level 4.
- **Deep Scan uses the new Level 3.** Desire, heavy making out or sex off the page count as Level 3; only sex on the page counts as 4 or more.
- **Re-rating.** Because the levels changed, books the AI rated before this update are offered for re-rating in the Admin banner. Books you rated yourself and Deep Scan results are never changed. Once re-rated, books where sex happens off the page move from Level 2 to 3, so kids limited to Level 2 (Strict Family) no longer see them.

### 🔧 Fixes
- **AI models that "think" first** (such as DeepSeek-R1) no longer break ratings. If one runs out of room while thinking, the error now says so.
- **Lists copied from AI chats**: bold marks (`**`) are removed from titles and authors when you import a list.
- **The guide** now tells editor accounts that their admin tab is called **Manage**.

## [1.18.1]

### 🧬 Deep Scan: stricter and fairer
- **Peppers are only about romance.** A small AI model was rating exciting chapters as "explicit": a battle in *Harry Potter and the Chamber of Secrets*, an emergency on the spaceship in *2001*. One such chapter could make the whole book Level 4. Now fights, deaths, monsters, danger, tension and magic never count.
- **It has to name what it saw.** For each part of the book, the AI first says what romance or sexual content is on the page, or "none", which means Level 0. A part rated 3 or higher gets a second, stricter check before it counts. Repeating the pepper scale's own wording doesn't count as evidence.
- **One part can't decide a book.** In longer books a content tag such as Heavy Innuendo must show up in two parts. Innuendo and nudity only count where sexual content was confirmed, and Level 5 needs several explicit parts.
- **Big jumps wait for you.** A Deep Scan that would raise a book by 2 or more levels waits on the Deep Scan page, showing what it found, until you **Accept** it or **Keep** the old rating.
- **Old results were put back.** Books Deep Scanned before this update go back to their rating from the description (you'll see a notice). You can Deep Scan them again any time.
- **Model size advice.** Deep Scan warns when it uses a small model (under 7B). If a bigger one is already on your Ollama, **Use it for Deep Scan** switches in one tap; other ratings keep their model.

## [1.18.0]

### 💡 Suggested Reads
- **Suggestions under Up Next**: a row of books from your library picked for each person, each with a short reason, such as "Next in Discworld after Mort", "More by Terry Pratchett" or "Like The Hobbit". They're based on what that person has in Up Next, is reading and has finished. Kids only ever see books their rules allow.
- **👍 / 👎**: 👍 means "more like this" and shows **＋ Up Next** (or **⭐ Wishlist**). 👎 hides the book at once and asks an optional **Why not?**: *Not my kind of story*, *Not this author*, *Not this series*, *Too spicy* or *Already read it*. Each answer teaches the suggestions something different: a 👎 for "Too spicy" stops books at that pepper level or higher, "Not this series" skips the rest of the series, and "Already read it" moves the series on to the next book. **Start over** clears your 👍/👎.
- **The admin decides how they're picked** (Admin → AI & Scans → Suggested Reads): **Free matching only** (no AI, no cost), **AI picks from your library** (your AI picks the best 10 and writes the reasons, at most once a day per person and within the hourly token cap), or **AI picks + books you don't own** (a few books to add to the wishlist, where NovelCheck rates them). Kids' accounts never get books you don't own. **Admin → System & Toggles → Features** can switch Suggested Reads off.

### 🎯 Your reading taste
- **Tell NovelCheck what you like (optional)**: open **🎯 Your taste** from Suggested Reads or your Profile to see 20 books from the library. Mark the ones you know: **📖 Want to read**, **❤️ Read & liked**, **👎 Read, didn't like** or **🙅 Not for me**, and skip the rest. **Show 20 more** brings a new batch any time, and **Your answers** lets you change or remove any answer (your 👍/👎 on suggestions are listed there too).
- Answers go straight into your suggestions: books you've read and liked count as reading history, so a series moves on to the next book. The list mixes different authors and pepper levels, starting with the first books of a series. Marking books uses no AI. Admins can switch it off under **Features**.

### 🖼️ Book covers
- **Covers everywhere**: the Library, Up Next, Suggested Reads, the taste list, the wishlist, Check a book and each book's window now show the book's cover. It comes straight from your Calibre library, where Calibre keeps one next to each book's files. NovelCheck makes a small copy once and never changes the library. Books you only looked up get their cover from Open Library by ISBN, and books with no cover get a tidy stand-in with the title.
- **🖼️ Wrong cover?**: anyone can report a wrong cover from a book's window, with an optional note. Admins see **🖼️ … covers were reported as wrong** on the Admin page, with the cover, the note and an **Open in Calibre-Web** link. Change the cover in Calibre and press **Fixed**; NovelCheck shows the new cover by itself.

### 🔎 Browse the library
- **New filters**: **genre** (Fantasy, Romance, Mystery & Thriller, Science Fiction, Horror, Historical Fiction, Young Adult, Children's, Biography & Memoir, History, Self-help & more, each with its number of books), **Fiction / Nonfiction**, **author** and **series** (both suggest names as you type). Search now also looks at series names and Calibre tags.
- Genres come from the **tags in Calibre**, matched on whole words (so "Science Fiction" isn't "Science"), and a "Fiction" or "Nonfiction" tag decides which it is. Books with no tags can get theirs from the AI: the Admin page shows how many are missing and a **Fill in with AI** button with the estimated cost. It sorts about 25 books per AI call, stays within the hourly token cap and can be stopped. Tags you add in Calibre always win.
- In a book's window, the **author**, **series** and **genre** are links that open the library filtered to them.
- **Suggested Reads: From** lets each person get suggestions from every library or just one, for example a Kindle they imported. It's remembered on their device.

### 🐞 Report a problem or idea
- **No GitHub account needed**: anyone can press **🐞 Report a problem or idea** at the bottom of any page. It goes to the admins (in the 🔔 and on the Admin page), with the page they were on and their device type. From there an admin can **🩺 Diagnose** it, which checks the setup and can pass a real NovelCheck bug on to the developer, or copy it or mark it done.

### 📚 Your own libraries
- **Libraries have owners**: a library you import (a Kindle, a folder or a list) is yours. Tick **🔒 Private** when importing, or later under **📚 Your libraries** on the Import page, and only you and the admins see its books. **Shared** libraries are seen by everyone, and kids still only see what their rules allow.
- **Remove books from your own library straight away**: in a book's window, **Remove from this library** takes it off that library's list at once, with no delete request (nothing is deleted from your device or from Calibre). You can also rename or delete your own libraries. Admins can change who owns a library; libraries imported before this update belong to the whole family.

### ☑ Select several books
- **☑ Select** in the Library lets you pick many books at once: tap them (on a computer you can also drag across them, or Shift-click to pick everything in between), or **Select all shown**. Then:
  - **＋ Up Next** adds them all.
  - **🧬 Deep Scan** starts scans for an admin, or asks an admin for everyone else. Books without an EPUB file are skipped.
  - **🗑 Delete** takes books in your own libraries out straight away, and sends a delete request to the admins for the rest.

### Changed
- The **How-to guide** covers the new features, and every "Admin → …" instruction in the app and the guides now names the Admin tab it's on (for example **Admin → Delivery & Services → Calibre Library**).
- The app says **library** everywhere it used to say "catalog" (the KOReader catalog keeps its name).

### Fixed
- Tidying titles in Calibre without the Content server set up pointed to the wrong Admin page.

## [1.17.0]

### 🧬 Deep Scan
- **The AI can now read the whole book**: open a book and choose **🧬 Deep Scan this book** (admins), or **Request a Deep Scan** (everyone else; an admin approves it). NovelCheck reads the book's EPUB from Calibre part by part, and the rating comes from the text itself instead of the description. The book window lists what was found where (for example "Chapter 12 · Level 4: an explicit scene"), and the book gets a **🧬 Deep Scan** tag.
- **Cost first**: every Deep Scan shows its size and estimated cost before it starts (a typical novel is around 150,000 tokens; with gpt-4o-mini that's about 2–5 cents).
- **Admin → 🧬 Deep Scan**: scan the next 10, 20 or 30 books waiting in Up Next lists (with the estimate shown first), pick up to 3 readers whose Up Next is always scanned automatically, approve requests, follow progress, and see every rating the full text changed.
- **When the text is spicier than the blurb**: the rating is updated, the 🔔 bell (and phones) get a warning, and the book shows **⚠️ Rating changed via Deep Scan: Level 2 → Level 4** in Up Next and in its window.
- **Library → 🧬 Deep Scanned only** shows just the fully read books. Deep Scan ratings are never overwritten by re-rates of the description.
- Optional **Deep Scan model** under Admin → LLM Analysis Engine (for example a cheaper model with a big context window); otherwise your usual AI does the reading.

### 📷 Barcode scanning & ⭐ Wishlist
- **Scan the barcode live**: Check a book has a new **▦ Scan the barcode** button. Point the phone at the barcode on the back of a book and it's recognized in a moment, on iPhone and Android alike (it needs NovelCheck's https:// address). If the camera can't be used, you're told why and can take a photo instead.
- **Already have it?** Books in your library show **✓ In your library** with **＋ Add to Up Next**. Books you don't have show **⭐ Add to Wishlist** or **＋ Up Next (to get)**, and never offer deleting or removing.
- **⭐ Wishlist** (new tab): everyone can wish for books, with a note. Parents see the whole family's wishes, **Approve & Track** the ones they'll buy, decline others, or mark them as got; a wish is marked as got by itself once the book shows up in your library.
- **Up Next** shows **📦 Pending acquisition** for books you don't have yet (instead of Start Reading).

### 📬 Delivery
- **KOReader catalog**: every reader now has a private catalog address for KOReader (**Profile → KOReader setup**, with a QR code and step-by-step instructions). Add it in KOReader under 🔍 → **OPDS catalog** and the Up Next books appear there, ready to download. Parents can open it for a kid's device from the kid's account card, and a kid's catalog follows the kid's content rules. **New address** retires the old one.
- **Send-to-Kindle check**: pressing **▶ Start Reading** with Send-to-Kindle first shows where the book goes and which address it comes from, with the steps to add that address to Amazon's approved list. **Profile** shows the same steps.
- The first-run guide for admins has a new optional **Start Reading delivery** step.

### 👪 Kids' accounts
- **One-click presets** on each kid's card: **👪 Strict Family (Max Level 2)** and the new **🧒 Young Reader (Level 1, ages 9–12)**, which also sets the age group and hides dark occult. Rules a preset doesn't cover stay as you set them.
- The pepper limit for kids now offers **No limit** or **Level 0–3**.

### ⚡ Changed books
- **Only changed books are rated again**: NovelCheck now remembers when each book last changed in Calibre (its details or its file). Unchanged books are never rated twice; if you edit a book in Calibre after it was rated, it joins the **Re-rate** banner on the Admin page ("changed in Calibre since they were rated"), so nothing is spent without your say-so. **Re-rate whole library** is still there to redo everything.

### 🧹 Tidier Admin page
- **Four tabs** instead of one long page: **🤖 AI & Scans** (progress, batches, re-rates, custom filters, AI settings), **👪 Users & Rules**, **📬 Delivery & Services** (Send-to-Kindle, Calibre, KOReader, remote access) and **⚙️ System & Toggles** (features, sign-in, backups). Editors see the first two. The page remembers which tab you were on.
- Settings are in **collapsible cards**, each tab has its own **Save**, and the backup AI's details stay hidden until you switch the backup on.
- User cards show a **role badge**, and for kids their **pepper limit** and **age group** at a glance.

### 📈 Usage & Ollama
- **Tap a chart to read it**: on the Usage page, tap (or hover over) any day's bar or any point on a line to see the exact date and value. On a phone it stays shown until you tap somewhere else.
- **🧹 Installed models**: the Ollama easy setup has a new button listing every model on your Ollama server with the disk space it uses, biggest first, and a **Delete** button to free space. Models NovelCheck is set to use are marked **In use** and can't be deleted by accident.

### 🏷️ Tidy titles
- **Clean titles everywhere**: titles with track or series numbers, such as "01 - The Hobbit", "Book 2: Catching Fire" or "Guards! Guards! (Discworld, #8)", now show as the plain title, with the series and number underneath (**📚 Discworld #8**). Calibre's own series always wins. Titles like "1984" or "13 Reasons Why" are left alone. Library search finds series names too.
- **Fix them in Calibre in one click**: the Admin page lists every numbered title (**🏷️ Tidy in Calibre**). Tick the ones to change and NovelCheck saves the tidy titles in Calibre through its Content server. It first checks that each book matches, so the wrong library is never touched. An admin can also edit any book's title, series and number from its window (**✏️ Edit title in Calibre**). There's an **Open in Calibre-Web** link if the Content server isn't set up.

### Fixed
- **Renaming a book in Calibre keeps its rating**: a book renamed in Calibre (or moved to a new folder) used to come back as a new, unrated book next to the old one. It now stays the same book, with its rating, notes and Up Next places, and its file links follow the move. Tidying a title doesn't put the book in the re-rate list.
- **No more error when you reopen the app**: when a phone wakes NovelCheck before its connection is back, the app now waits for the network and quietly tries again (up to 3 times) instead of showing an error.
- **Steadier server**: if something goes wrong while rating a book, syncing Calibre or sending a notification, NovelCheck now records the error and carries on instead of stopping (which made the app restart).
- **Books per batch**: **0** now means "all waiting books" (up to 500), a cleared box goes back to 20, and anything else invalid is refused with a clear message.
- **Looked-up books can't be deleted**: a book you only looked up with Check a book isn't in your library, so its window no longer offers **Request to delete**.
- **Photos on Check a book**: a new **Choose a photo you already took** button, and a clear message when a photo can't be opened.

### Changed
- **Plain pepper labels**: ratings now read **Level 0–5** with their name (for example "Level 2: Mild / Closed Door"), without nicknames. Level 3 is called **Steamy Closed Door / Heavy Tension**. Books at Level 3 or higher show the AI's reason as a tag, with a "why" tooltip.
- Neutral wording in the import guides and examples.

## [1.16.0]

### 📷 Check a book
- **Snap a cover, see the rating**: the new first tab for parents, **📷 Check a book**, is where NovelCheck now opens. In a shop, tap **Take a photo of the cover** (or type the title, author or ISBN) and you get a plain answer: "✓ Level 0–2", "⚠ Level 3" or "✕ Level 4–5", plus the peppers, why, the tags and a short summary.
- Books already in your library answer at once. New ones are looked up and rated on the spot (usually 10–30 seconds) and kept under **Looked up**, so checking them again is instant and free. **Recently checked** lists the last few.
- Your AI reads the title from the photo; most cloud AIs can (OpenAI, Claude, Gemini). With a small local Ollama model that can't read images, type the title instead. On Android, the barcode on the back is read by the phone itself.

### Changed
- **Clearer pepper levels 2 and 3**: **Level 2: Mild / Closed Door** now means romantic tension and kissing, with anything more happening off the page. **Level 3: Steamy Closed Door / Heavy Tension** means heavy foreplay or suggestive scenes on the page that stop short of explicit. Levels 4 and 5 are now called **Explicit / Open Door** and **Very Explicit / Erotica**.
- **Re-rate with the new wording**: books the AI rated before this change show up in Admin as "rated with older pepper rules", with a **Re-rate with the current rules** button and a cost estimate. They stay in the library with their old rating until the new one arrives, and hand-rated books are left alone.
- **Phones: search first**: on a phone the Library shows just the search box and a **Filters** button, so books appear right away. The button shows how many filters are on, like **Filters (2)**.

### New
- **Why this many peppers**: every new rating includes a few words on what set the level, like "Kissing only" or "Heavy innuendo, on-page foreplay". It's shown in each book's window, and you can edit it under **Edit rating**.
- **Why tag**: books at Level 3 show a tag on their card saying why, so parents can tell at a glance.
- **👪 Strict family preset**: one click on a kid's account allows at most 2 peppers and hides Open Door, nudity, solo acts, heavy innuendo and books that haven't been rated yet.
- **Re-rate whole library**: a button on the Admin page rates every AI-rated book again (for example after switching to a better AI), with a cost estimate first.
- **Open in Calibre-Web**: if you use Calibre-Web, enter its address under **Admin → Calibre Library**. Each book's window then has an **Open in Calibre-Web ↗** link next to its Calibre ID, for admins and editors.
- **Turn off what you don't use**: **Admin → Features** has switches for the Up Next reading queue, Send-to-Kindle email, KOReader sync, Import books, and parent tools (kids' accounts, age groups, parents' notes). A feature that's off disappears for everyone. Kids' content rules always keep working, even with parent tools hidden.
- **More in the 🔔 bell**: it now also tells you when a Calibre sync adds new books, when a batch of ratings finishes (how many books, tokens and cost), and when someone starts reading a book (and how it was sent). You can turn these everyday notices off under **Admin → Features**.
- **Hourly AI limit notice**: when rating pauses because the hourly token limit is reached, the 🔔 bell says so, and the notice clears itself when rating continues.
- **Your own AI filters**: under **Admin → Custom AI filters**, add topics your family cares about, like *Heavy swearing*, *Gore / violence* or *Substance abuse*, with a sentence on what the AI should look for (up to 12). The AI checks every book for them, matching books get a tag, the Library gets a **Hide** box for each, and **Edit rating** lets you tick them by hand. After adding a filter, the Admin banner offers to re-rate existing books so they're checked too.
- **📱 Phone notifications**: under **Profile → Phone notifications**, tap **Turn on for this device** to get notices on your phone or computer even when NovelCheck is closed. Parents get the 🔔 notices (or **Only problems**); everyone gets "📚 Ready to read" when a book they started is sent to their Kindle or KOReader. **Send a test** checks it works. Notifications need NovelCheck's secure **https://** address (set up under **Admin → Remote access**). On iPhone and iPad, first add NovelCheck to the Home Screen (Share → Add to Home Screen) and open it from there.
- A thank-you to Calibre and Calibre-Web in the footer.

## [1.15.0]

### New
- **🗑 Request to delete**: anyone can open a book and ask for it to be deleted, with an optional reason (and cancel it later). Books with a request show a **🗑 Delete requested** tag.
- **Delete requests page** (admins): **Library → Delete requests** (or the banner on Admin, or the 🔔 bell) lists each requested book with who asked and why. Tick books and **Delete from Calibre** (to Calibre's recycle bin, with the same safety checks as duplicates), **Keep**, or **Mark done** for books that aren't in Calibre. A **Recently handled** list keeps the history.
- **Language for summaries**: **Admin → LLM Analysis Engine → Language for book summaries** (default **English (US)**). The AI now writes every summary in that language, even for books whose description is in another language. If some existing summaries aren't in English, Admin offers **Re-rate them in English**; they stay in the library while that happens.
- **Import from Amazon, Goodreads, StoryGraph, Hardcover or a spreadsheet**: the Import page (now called **Import books**) takes a list file with no Kindle cable. NovelCheck finds the title, author and ISBN columns by itself, lets you pick Goodreads shelves or StoryGraph statuses, and removes Goodreads' series tags so books match your Calibre library. Step-by-step guides explain how to get the file from each service.
- **Amazon library in one paste**: copy Amazon's **Content Library** page and use **Paste a list**. NovelCheck picks out each title and author and skips the buttons and dates. Remove anything that isn't a book with ✕ before importing.

### Changed
- The 🔔 bell refreshes when you move between pages, so new notices appear sooner.

## [1.14.2]

### Fixed
- **No way to confirm duplicates were removed**: after **Remove selected copies**, NovelCheck now re-reads your Calibre library before answering, reloads the list, and says what happened (for example "✓ Removed 12 copies. Calibre now has no duplicates"). A new **🔄 Check again** button re-reads Calibre and refreshes the list any time, with the time it last read Calibre.
- **Duplicates missed for entries without files**: two Calibre entries of the same book that had no book files weren't recognized as duplicates. They are now (after the next Calibre read, or **Check again**).

## [1.14.1]

### Fixed
- **Errors you couldn't see or retry**: the Errors count on Usage didn't say what went wrong, and failed books were never tried again. A new **Rating errors** list (on Usage, and on Admin for editors too) groups failed books by reason, shows example titles and a plain explanation of each common error, and has **Retry** buttons for one group or **Retry all**. You can also **📋 Copy** or **🩺 Diagnose** a group.
- **Library → Rating failed**: the pepper filter can now show just the books that failed; **Show in Library** in the errors list opens it.

## [1.14.0]

### New
- **Model recommendations for your GPU**: the Ollama easy setup now works out how much GPU memory your Ollama server has and labels every model: **⭐ Best for your GPU**, **💪 Most powerful that fits**, **✓ Fits**, or **⚠️ Too big (slow)**. Without a GPU it recommends the small models and tells you if Ollama is running on the CPU only.
  - **🎮 Check my GPU** loads your biggest downloaded model for a moment to measure (Ollama can't report the GPU directly), then unloads it. Or just pick your GPU's memory size from the menu.
  - Downloaded models that are too big for the GPU get a **⚠️ slow** tag in the model order list.
  - New larger choices in the download menu: Qwen 2.5 3B, Gemma 3 12B, Qwen 2.5 14B, Gemma 3 27B and Qwen 2.5 32B.

## [1.13.0]

### New
- **Backup AI**: a new **Admin → Backup AI (optional)** section sets up a second AI that takes over when the main one fails: another Ollama on your network (the **Find Ollama** helper works here too) or a cloud AI like OpenAI or Claude. If the main server is switched off, NovelCheck goes straight to the backup instead of waiting on each model. The 🔔 bell tells you when the backup was used, and each AI's cost is counted at its own prices.
- **Public address check**: **Check everything** now loads your remote-access address from the internet and confirms NovelCheck answers, not just that the tunnel is connected. It explains what to fix (missing Public Hostname, wrong service address), or tells you the problem is your device's network when the site works from outside.

### Changed
- **Clearer "AI server is off" message**: Check everything says "Can't reach the AI server" with what to check, instead of a technical "dial tcp" error. AI diagnosis also uses the backup AI when the main one is down.

## [1.12.0]

### New
- **🩺 Diagnose with AI** (System page, admins): your connected AI reads NovelCheck's diagnostics (settings, recent problems, the worker and the remote-access log, never passwords or keys) and explains in plain words what's wrong and how to fix it. It also tells you whether it looks like a bug or something you can fix yourself.
- **Bug reports for GitHub**: every diagnosis comes with a ready-made bug report. **Open GitHub issue** opens the NovelCheck bug form with it filled in (and copies it, in case it's too long). Your web address is swapped for a placeholder. If the AI itself is what's broken, you still get the report with the diagnostics.
- **🩺 Diagnose shortcuts**: error pop-ups, 🔔 notifications and failed books have a **🩺 Diagnose** button that opens the diagnosis with the problem filled in.
- **Easy copying**: **📋 Copy** and **⬇ Download** on the Cloudflare connector log (now bigger, and it no longer loses your selection when it refreshes), the **Check everything** results, each notification (**📋 Copy all** too), error pop-ups and failed books. **Copy diagnostics** / **Download diagnostics** give the raw report.

## [1.11.1]

### Fixed
- **"context deadline exceeded" with Ollama**: NovelCheck gave every book only 2 minutes, which is too short on your own hardware while Ollama loads a model or when it runs on the CPU. The limit is now automatic: **10 minutes** for AI on your own network (Ollama, LM Studio…) and 2 minutes for cloud services. You can set your own under **Admin → LLM Analysis Engine → AI time limit per book**.
- **Clearer message when the AI is too slow**: it now names the model and suggests what to check (Usage → Ollama should say *100% GPU*; otherwise try a smaller model).
- **Check everything** waits up to 90 seconds for a local model to load instead of 10.

## [1.11.0]

### New
- **🌶️ The pepper scale**: books are now rated **0 to 5 peppers**: 0 No Romance, 1 Sweet Romance, 2 Romantic, 3 Steamy Closed-Door, 4 Explicit, 5 Very Explicit / Erotica-Level. The AI uses these exact descriptions and examples. **What do the peppers mean?** in the Library (and **About peppers** in each book) shows them all.
- **Pepper filter**: the Library can show books with a given number of peppers, older ratings, or books not rated yet.
- **Most peppers allowed** for kid accounts: new kids start at 0 (Young kids), 1 (Middle grade), 2 (Teens), 3 (Young adult) or no limit (Adults), and you can change it under **Admin → Users**. Existing kid accounts start with no limit, so nothing changes for them until you set one.
- **Edit rating** now asks for peppers.
- **Re-rate older books**: books rated before the pepper scale keep their old label (No Spice, Closed Door, Open Door) and show a **Re-rate them on the pepper scale** button in Admin. They stay in the library while they're re-rated, and hand-rated books are left alone. Until then a kid's pepper limit plays it safe: an old "No Spice" counts as up to 2 peppers, "Closed Door" as 3 and "Open Door" as 4.

## [1.10.0]

### New
- **Put your Ollama models in order**: the Ollama easy setup lists every downloaded model. Tick the ones to use and move them with **↑ / ↓**. **#1** rates every book; if it fails on a book, **#2** tries, then **#3**, and so on. One click saves them all, with no copy-paste.
- **Several fallback models for any provider**: the **Fallback model(s)** box takes a comma-separated list, tried in order. **Check everything** tests each one.

## [1.9.1]

### Fixed
- **"Send test email" tested the old password**: it used the last *saved* settings, so a new password typed without clicking **Save settings** was never tried. It now tests exactly what's on screen.
- **Browser filling in the wrong password**: Chrome and password managers could fill your NovelCheck login into the email username/password fields. Those fields are now marked so browsers leave them alone.
- **Gmail App Passwords with spaces**: the spaces Google shows ("abcd efgh ijkl mnop") are removed automatically.
- **Clearer Gmail error**: when Gmail rejects the login, NovelCheck now explains that Gmail needs an App Password (not your normal password) and your full Gmail address as the username. The SMTP box links straight to Google's App Password page.

## [1.9.0]

### New
- **Find duplicates**: **Library → Find duplicates** lists books that are in Calibre more than once (same title and author, even if the author is spelled slightly differently). For each copy it shows the Calibre number, formats and file size, and suggests which copy to keep: the best formats (EPUB first), then the most files, then the largest.
- **Remove duplicates in one click** (admins, with **One-click removal** turned on): tick the extra copies and click **Remove selected copies**. They go to Calibre's recycle bin, and NovelCheck never lets you remove every copy of a book. Without one-click removal, **Copy Calibre search** gives you a search to paste into Calibre. Editors can view the list.
- **File formats everywhere**: book cards show their formats (EPUB, AZW3, MOBI…) and a **⚠ 2× in Calibre** tag for duplicates. The book window lists each Calibre copy with all of its formats.
- **Format filter**: the Library can show only EPUB, AZW3, MOBI, KFX or PDF books, books with **2+ formats**, **Duplicates**, or books with **No file**.

## [1.8.1]

### Fixed
- **Ollama address without `http://`**: typing an address like `192.168.1.50:30068` broke book rating ("first path segment in URL cannot contain colon"). NovelCheck now fills in `http://` and Ollama's `/v1` for you, including for an address you already saved.
- **Find Ollama button missing**: with the TrueNAS Ollama app's port (30068), the AI provider showed as "Other" and hid the Ollama easy setup. Port 30068 is now recognized, and your saved address is filled in for **Find Ollama**.

### New
- **Kindles that show up as a "device"**: newer Kindles connect like a phone, which browsers can't open. The Import page now explains how to copy the Kindle's **documents** folder to the Desktop and import that instead.
- **Paste a list**: on the Import page you can type or paste books, one per line ("Title by Author", "Title - Author", or just the title), with no cable needed.

## [1.8.0]

### New
- **Age groups**: open any book and set its **Age group**: Young kids (up to 8), Middle grade (9–12), Teens (13–15), Young adult (16–17) or Adults (18+). Choosing one also counts as rating the book, even before the AI gets to it. The Library has a **Suitable for…** filter, and book cards show the age group.
- **Kid accounts by age group**: when you add a kid, pick their age group ("Kid · Teens (13–15)", for example). Each group starts with sensible content rules, and kids only see books rated for their group or younger. Existing kid accounts can be switched under **Admin → Users**.
- **Parents' notes**: after reading a book, leave a note on it. Notes can be for **everyone** (kids see them as "Notes from your parents") or **parents only** 🔒. You can edit or delete your own notes.
- **Usage tab** (admins): CPU, memory, **network speed** (download and upload) and disk, with 15-minute charts, plus books rated, AI calls and cost, AI tokens per day for the last two weeks, and what Ollama has loaded. The **System** tab now holds just the connection checks.

## [1.7.0]

### New
- **System page** (admins): a new **System** tab shows NovelCheck's CPU, memory, disk space and database size, and, when you use Ollama, which models are loaded and how much sits in GPU memory versus system RAM.
- **Check everything**: one button tests every connection NovelCheck uses (your AI provider and fallback model, Open Library, Google Books, the Calibre library and Content server, email, remote access, Ollama, and the update check) and says how to fix anything that fails.
- **Notifications 🔔**: admins and editors get a bell with a count. It lists problems NovelCheck notices on its own (books failing to rate, Calibre sync errors, remote access dropping, Send-to-Kindle failures, Ollama downloads failing, failed checks) with **Fix it** links, **Mark read** and **Clear all**. Some clear themselves once the problem is fixed.
- **Google Books API key guide**: without a key, Google's shared free quota often runs out. The AI setup guide now explains how to get a free key.

### Fixed
- **Error pop-ups vanished too fast**: error messages now stay until you close them (✕), and every message is also listed under the bell in "Messages on this device".

## [1.6.0]

### New
- **One-click removal from Calibre** (admins): connect NovelCheck to Calibre's Content server under **Admin → Calibre Library → One-click removal** (**Show setup steps** explains the Calibre side). Then **Remove hidden books from Calibre…** has a **Remove these books** button. Books go to Calibre's recycle bin, and books marked OK are never included.
- **Safety checks**: before removing anything, NovelCheck re-checks the list and confirms every title with Calibre. If Calibre is serving a different library, it stops and removes nothing.

## [1.5.0]

### Changed
- **Filter boxes now hide books**: the Library's checkboxes are labeled **Hide:**. Ticking **Nudity**, for example, hides books with nudity instead of showing only those. There's also a new **Open Door** box.

### New
- **✓ Mark as OK**: if a filter catches a book that's fine for your family (Harry Potter's magic, say), an admin or editor can open it and click **Mark as OK**. It then shows for everyone, kids included, whatever the filters or content rules say. Click **Remove OK mark** to undo.
- **Remove hidden books from Calibre** (admins): in the Library, tick the Hide boxes, then click **Remove hidden books from Calibre…**. NovelCheck lists the matching Calibre books (never ones marked OK) and gives you a search to paste into Calibre, which then removes exactly those books using its own recycle bin.
- **Suggest a filter / feedback**: links at the bottom of every page and next to the Hide boxes open a short form on GitHub (a free GitHub account is needed).

## [1.4.0]

### New
- **Remote access built in**: use NovelCheck away from home through a free Cloudflare Tunnel, with no router changes. Paste the tunnel token from Cloudflare into **Admin → Remote access**, tick **Turn on remote access**, and you get an `https://` address that works anywhere. **Show setup steps** walks through the Cloudflare side.
- **Ollama easy setup**: pick **Ollama** as the AI provider, click **Find Ollama**, **Download** a model (with a progress bar), and **Use this model**. No terminal commands needed. Works great with GPU passthrough.

## [1.3.2]

### Fixed
- **Calibre sync failed with "no such column: b.isbn"** on libraries made by current Calibre versions, which no longer have that column. ISBNs are now read only from Calibre's identifiers, which every version has. After updating, click **Sync Calibre now**.

## [1.3.1]

### New
- **Setup guides for every AI provider**: in **Admin → LLM Analysis Engine**, click **Show setup steps** for click-by-click instructions for the selected provider (creating an account, getting an API key, what to paste where, typical costs), or **Which one should I pick?** for a quick comparison. The same guide is in `docs/AI_PROVIDERS.md` on GitHub.

## [1.3.0]

### New
- **Choose your AI provider**: **Admin → LLM Analysis Engine** has an **AI provider** menu with OpenAI, **Anthropic Claude**, Google Gemini, Perplexity, and Ollama (free, on your own server). Picking one fills in the address, a low-cost model, and prices, and says where to get an API key.
- **Claude support**: NovelCheck talks to Claude directly through Anthropic's official API. By default Claude Haiku 4.5 rates books, and Claude Sonnet 5 is only used when Haiku can't.
- **Perplexity**: its Sonar model can search the web, which helps with lesser-known and self-published books.

## [1.2.1]

### Fixed
- **Updates not arriving on TrueNAS**: the install guide and `docker-compose.yml` now set the image pull policy to **Always**. Without it, TrueNAS keeps reusing its old download of `latest`. If you installed earlier, edit the app once and set it (see "Updating NovelCheck" in the TrueNAS guide).

### New
- **TrueNAS "Install Custom App" steps**: the install guide now covers the TrueNAS form as well as YAML.

## [1.2.0]

### New
- **Stay signed in**: the sign-in screen has **Keep me signed in on this device** (on by default). You stay signed in as long as you use NovelCheck at least once every 30 days. Admins can change the number of days under **Admin → Sign-in & Updates**. Untick it on shared computers: you're signed out when the browser closes.
- **Version in the header**: the running version now shows at the top right next to **Sign out**. Click it to see what's new.

## [1.1.0]

### New
- **Create the admin account in the browser**: new installs open a "Welcome to NovelCheck" page to set the admin username and password. There's no password in the TrueNAS YAML any more (`NOVELCHECK_ADMIN_PASSWORD` still works for automated installs).
- **How-to guide**: a short step-by-step guide opens the first time each person logs in, tailored to their account type. Reopen it any time from **❔ Help** at the top or **How to use NovelCheck** at the bottom.
- **Editor role**: a middle account type between Admin and Kid. Editors can review the dashboard and costs, run scans and Calibre syncs, import drives, correct book ratings by hand, and manage kids' accounts. They can't change AI or email settings, API keys, the library folder, or backups, and can't touch admin accounts.
- **Edit rating**: admins and editors can correct a book's spice level, content flags and summary from the book window. Hand-made ratings are labeled with who changed them.
- **Choose the Calibre library folder in the app**: mount a parent folder (for example your whole media share), then in **Admin → Calibre Library** browse to the exact library or let NovelCheck find it automatically.
- **Update notices and What's new**: admins and editors see a banner when a new version is out, and everyone can read the release notes in the app. Admins can turn update checks off.

### Changed
- Existing databases upgrade automatically on first start. No action needed.
- The TrueNAS guide now mounts a parent folder (for example your whole `plex` share) and picks the library inside NovelCheck.
- Existing users will see the How-to guide once on their next login.

## [1.0.0]

First release: Calibre sync (read-only), browser drive/Kindle scanner, spice and content analysis with any OpenAI-compatible AI, parental content rules, Up Next reading queue with Send-to-Kindle, admin panel with cost controls, installable phone app, and a TrueNAS install guide.
