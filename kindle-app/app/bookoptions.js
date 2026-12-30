/* NovelCheck Kindle app: what is behind Options on a book's page: its series, "I finished it" with stars (the plugin asks at the end
   of a book; Amazon's reader can't, so it is here), asking for the audiobook, another cover, and hiding it. ES5 only. */
function bookOptions(b) {
  var hide = "Don't show this book";
  var then = function (fn) { return function () { goBack(); fn(); }; }; // the options close first
  return menuScreen({ title: "Options", rows: function () {
    var out = [];
    if (b.series) out.push({ title: "The series in order", small: ["With the novellas, and what to read next"], tap: then(function () { showSeries(b.id); }) });
    out.push({ title: "I finished it", small: ["Marks it as read, with stars if you like"], tap: then(function () { openScreen(finishScreen(b)); }) });
    if (b.url) for (var i = 0; i < (b.request || []).length; i++) (function (f) {
      out.push({ title: "Request the " + (f === "audio" ? "audiobook" : "ebook"), small: ["A parent sees it on the wishlist"], tap: then(function () { askFor(b, f); }) });
    })(b.request[i]);
    out.push({ title: "Change cover", small: ["Pick another one"], tap: then(function () { pickCover(b); }) });
    out.push({ title: hide, small: ["Only for you. Books I hid, under More and Books, brings it back"], tap: function () { // two taps, so it isn't done by accident
      if (hide.indexOf("Tap") < 0) { hide = "Tap again to hide it"; return drawScreen(); }
      api("POST", "/kosync/plugin/left", { book_id: b.id, choice: "hide" }, function (err) {
        if (err) return note(err);
        dropBook(b.id);
        logLine("hidden from my lists: " + b.title);
        screens.length = Math.max(1, screens.length - 2); // the options and the book's page
        drawScreen();
        note("Hidden. It won't show in your lists.");
      });
    } });
    return out;
  } });
}

// finishScreen asks for stars (or none) and marks the book finished in NovelCheck (and so on Hardcover), then names the next one.
function finishScreen(b) {
  return { title: "I finished it", draw: function (m, s) {
    m.appendChild(el("p", "", "How many stars for “" + b.title + "”? They also go to Hardcover."));
    var box = m.appendChild(el("div", "actions"));
    for (var n = 5; n >= 0; n--) (function (stars) {
      box.appendChild(el("button", "wide", stars ? new Array(stars + 1).join("★ ") : "Finished, no stars")).onclick = function () {
        note("Saving…");
        api("POST", "/kosync/plugin/finish", { device: NC.device, title: b.title, author: b.author, filename: b.title, stars: stars, open: true }, function (err, r) {
          if (err) return note(err);
          logLine("finished: " + b.title + " (" + stars + " stars)");
          dropFromNightstand(b.id);
          b.queue = "";
          b.there = null;
          cacheInfo(b.id, b);
          var next = function () {
            if (nowScreen() !== s) return;
            if (!r || !r.next) return goBack();
            s.title = "Read next";
            s.draw = function (m2) { drawRows(m2, s, [r.next], function (x) { return row(x, s); }); };
            drawScreen();
          };
          if (r && r.ask_level && nowScreen() === s) {
            s.title = "Spice level";
            s.draw = function (m2) { askLevel(m2, r.ask_level, next); };
            drawScreen();
          } else next();
          note("Marked finished" + (stars ? " with " + stars + " ★" : "") + ".");
        });
      };
    })(n);
  } };
}

// askLevel asks a parent whether the spice level that the AI gave a book was right (NovelCheck says whom to ask). The book keeps its
// level: the answers show how far the AI can be trusted.
function askLevel(m, b, then) {
  m.appendChild(el("p", "", "Was the spice level right? The AI said " + b.level + ": " + SPICE_NAMES[b.level] + "."));
  var box = m.appendChild(el("div", "actions")), give = function (text, answer) {
    box.appendChild(el("button", "wide", text)).onclick = function () {
      note("Saving…");
      answer.id = b.id;
      api("POST", "/kosync/plugin/level", answer, function (err) {
        if (err) return note(err);
        then();
        note(answer.skip ? "" : "Thanks, that is noted.");
      });
    };
  };
  give("Yes, " + b.level + " is right", { level: b.level });
  for (var n = 0; n < SPICE_NAMES.length; n++) if (n !== b.level) give("No, " + n + ": " + SPICE_NAMES[n], { level: n });
  give("Skip", { skip: true });
}

// pickCover: the covers NovelCheck found for the book, two across; tapping "Use this" makes it your cover on every
// screen (and, once the book is downloaded, its tile in the Kindle's library). "Back to the usual cover" undoes it.
function pickCover(b) {
  note("Looking for covers…");
  api("GET", "/kosync/plugin/cover-options/" + b.id, null, function (err, data) {
    var list = (data && data.candidates) || [];
    note(err || (list.length ? "" : "No other covers found for this book."));
    if (err) return;
    var choose = function (body, said) {
      api("POST", "/kosync/plugin/cover", body, function (e2) {
        if (e2) return note(e2);
        coverVer[b.id] = new Date().getTime();
        logLine("cover chosen for " + b.title);
        goBack();
        note(said);
      });
    };
    openScreen({ title: "Choose a cover", draw: function (m) {
      var box = m.appendChild(el("div", "cands"));
      for (var i = 0; i < list.length; i++) (function (c) {
        var d = box.appendChild(el("div", "cand"));
        coverFrom(d.appendChild(el("img")), "/kosync/plugin/cover-preview?u=" + encodeURIComponent(c.url));
        d.appendChild(el("button", "", "Use this")).onclick = function () { this.disabled = true; choose({ book_id: b.id, url: c.url }, "Cover changed."); };
      })(list[i]);
      m.appendChild(el("button", "wide", "Back to the usual cover")).onclick = function () { choose({ book_id: b.id, reset: true }, "Back to the usual cover."); };
    } });
  });
}

// dropFromNightstand takes a book out of the Nightstand lists on screen and in the saved copy, so it does not come back until the
// next answer says so; dropBook takes a hidden book out of every list.
function without(books, id) {
  var out = [];
  for (var i = 0; i < books.length; i++) if (books[i].id !== id) {
    if (books[i].list && books[i].list.books) books[i].list.books = without(books[i].list.books, id); // a shelf of Discover
    out.push(books[i]);
  }
  return out;
}
function dropFrom(cache, id) {
  var saved = cachedList(cache);
  if (saved && saved.books) cacheList(cache, without(saved.books, id));
  for (var i = 0; i < screens.length; i++) if (screens[i].cache === cache) screens[i].books = without(screens[i].books, id);
}
function dropFromNightstand(id) { dropFrom("up-next", id); }
function dropBook(id) {
  for (var key in LISTS) dropFrom(key, id);
  for (var i = 0; i < screens.length; i++) if (screens[i].books) screens[i].books = without(screens[i].books, id);
}
