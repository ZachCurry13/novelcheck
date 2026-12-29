/* NovelCheck Kindle app: books the library does not have. Looking one up online (as Check a book does on the web): the picked one is
   saved and rated, and its page opens when the rating is ready, with a way to ask for it; the Hardcover Want to read shelf; and free
   books. ES5 only. */
function lookupOnline(q) {
  note("Looking it up…");
  api("GET", "/kosync/plugin/lookup?q=" + encodeURIComponent(q), null, function (err, data) {
    var choices = (data && data.choices) || [];
    if (err || !choices.length) return note(err || "No books found.");
    if (data.sure) return checkPick(choices[0]);
    note("");
    openScreen(menuScreen({ title: "Which one?", rows: function () {
      var out = [];
      for (var i = 0; i < choices.length; i++) (function (c) {
        out.push({ title: c.title, small: [c.author + (c.year > 0 ? " · " + c.year : "")], tap: function () { checkPick(c); } });
      })(choices[i]);
      return out;
    } }));
  });
}

// checkPick saves the picked book and has it rated, asking every few seconds until the rating is there (about three minutes
// at most), then opens its page.
function checkPick(c) {
  note("Checking this book. It can take a minute…");
  api("POST", "/kosync/plugin/check", { title: c.title, author: c.author, isbn: c.isbn }, function (err, data) {
    if (err || !data || !data.id) return note(err || "Could not check it.");
    var tries = 0;
    var poll = function () {
      api("GET", infoPath(data.id), null, function (e2, info) {
        tries++;
        if (!e2 && info && info.status !== "analyzed" && tries < 45) return setTimeout(poll, 4000);
        details(data.id);
      });
    };
    poll();
  });
}

// askFor asks for the book in one format (ebook or audio), from its page or from a list; the screen is drawn again to show it.
var asked = {}; // by a book's id: the ebook was asked for since the app was opened
function askFor(b, format) {
  api("POST", "/kosync/plugin/wish", { book_id: b.id, format: format }, function (err, r, status) {
    if (err && status !== 409) return note(err); // 409: they had asked for it before
    if (format === "ebook") asked[b.id] = true;
    logLine("asked for " + b.title + " as " + format);
    if (nowScreen().book) details(b.id, true); else drawScreen();
    note("Asked for the " + (format === "audio" ? "audiobook" : "ebook") + ". It is on the wishlist now.");
  });
}
// requestButton is askFor on a row
function requestButton(b) {
  var done = b.asked || asked[b.id], btn = el("button", "main", done ? "Requested" : "Request");
  btn.disabled = !!done;
  btn.onclick = function () { askFor(b, "ebook"); };
  return btn;
}

// showBlocked: a book outside this account's rules shows nothing about it, only a way to ask a parent for access.
function showBlocked(b) {
  openScreen({ title: "Check a book", draw: function (m) {
    m.appendChild(el("p", "", b.message));
    var ask = m.appendChild(el("button", "main wide", "Ask a parent for access"));
    ask.onclick = function () {
      ask.disabled = true;
      api("POST", "/kosync/plugin/access-request", { book_id: b.id }, function (err) {
        if (err) { ask.disabled = false; return note(err); }
        ask.textContent = "Asked";
        note("Asked. A parent will look at it.");
      });
    };
  } });
}

// addFree puts the public-domain copy of a book in the library (Project Gutenberg); it shows in the library a minute later.
function addFree(b, btn) {
  api("POST", "/kosync/plugin/free-add", { title: b.title, author: b.author }, function (err, data) {
    if (err) { btn.disabled = false; return note(err); }
    btn.textContent = "Added";
    // the library has it already: its page, with Add to Nightstand, takes the place of this one
    if (data && data.book_id) {
      if (nowScreen().book) screens.pop();
      return details(data.book_id);
    }
    note("Added to the library. Check this book again in a minute to put it on your Nightstand.");
  });
}
// addButton is addFree on a row
function addButton(b) {
  var btn = el("button", "main", "Add");
  btn.onclick = function () { btn.disabled = true; addFree(b, btn); };
  return btn;
}

// showWant lists the books on the person's Hardcover Want to read shelf against the library: tap one to open it, to add its free
// copy, or to check it (and ask for it).
function showWant() {
  note("Looking at your Want to read…");
  api("GET", "/kosync/plugin/want", null, function (err, data) {
    if (err) return note(err);
    if (!data || !data.connected) return note("Connect Hardcover in NovelCheck (Settings, Connections) to see your Want to read list here.");
    var books = data.books || [];
    note("");
    openScreen(menuScreen({ title: "Want to read", empty: "Nothing on your Want to read shelf.", rows: function () {
      var out = [];
      for (var i = 0; i < books.length; i++) (function (b) {
        out.push({ title: b.title, small: [(b.author || "") + (b.in_library ? (b.downloadable ? " · ready to download" : " · in the library") : b.free ? " · free (public domain)" : "")],
          side: !b.in_library && b.free ? addButton(b) : b.in_library ? "" : "Check it",
          tap: function () { if (b.in_library && b.id) details(b.id); else if (!b.free) checkPick(b); } });
      })(books[i]);
      return out;
    } }));
  });
}

// showFree lists free (public domain) books from Project Gutenberg, the popular classics when nothing was typed; tap Add and the book
// goes into the library.
function showFree(q) {
  note("Looking…");
  api("GET", "/kosync/plugin/free-search?q=" + encodeURIComponent(q), null, function (err, data) {
    if (err) return note(err);
    var books = (data && data.books) || [];
    note(data && data.can_add === false ? "An admin has to switch on adding books for you." : "");
    if (nowScreen().ask) screens.pop(); // a second search takes the place of the first
    openScreen(menuScreen({ title: "Free books", ask: "Search the free books", find: showFree, q: q, empty: "No free books found.", rows: function () {
      var out = [];
      for (var i = 0; i < books.length; i++) out.push({ title: books[i].title, small: [books[i].author], side: data.can_add === false ? "Free" : addButton(books[i]) });
      return out;
    } }));
  });
}
