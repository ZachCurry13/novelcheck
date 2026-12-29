/* NovelCheck Kindle app: a book's page. The cover, the spice level with its door, the heads-up the person asked for, one big button
   with what can be done next, the Nightstand, and everything else behind Options (bookoptions.js); then what the book is about and
   contains, as on the web page. ES5 only. */
function infoPath(id) { return "/kosync/plugin/info/" + id + "?device=" + encodeURIComponent(NC.device); }

// details opens a book's page; again: it is on the screen, something about the book changed, and what was said of that stays to be read
function details(id, again) {
  var from = nowScreen();
  if (!again) note("Loading…");
  api("GET", infoPath(id), null, function (err, b, status) {
    var kept = err ? cachedInfo(id) : null;
    if (err && status === 0) setOffline(true, kept && kept.at); else if (!err) setOffline(false);
    if (!again) note(err && status !== 0 ? err : "");
    if (nowScreen() !== from) return; // something else was opened meanwhile
    if (err) {
      if (kept) showBook(kept.b); else note(err); // the page as it was saved
      return;
    }
    if (b && b.pending) return note("Still being checked. Try again in a minute.");
    if (b && b.blocked) return showBlocked(b);
    cacheInfo(id, b);
    showBook(b);
  });
}
// showBook opens a book's page, or draws it again when it is the one on the screen
function showBook(b) {
  var s = nowScreen();
  if (!s.book || s.book.id !== b.id) return openScreen({ book: b, draw: drawBook });
  s.book = b;
  drawScreen();
}

function drawBook(m, s) {
  var b = s.book, top = m.appendChild(el("div", "book")), box, inLib = b.in_library !== false && !b.rating_only; // older saved pages don't say: they are library books
  top.appendChild(el("div", "pic")).appendChild(el("span", "", b.title));
  cover(top.firstChild.appendChild(el("img")), b.id, "l");
  box = top.appendChild(el("div", "in"));
  box.appendChild(el("h2", "", b.title));
  box.appendChild(el("div", "a", b.author));
  if (b.series) {
    var sr = box.appendChild(el("div", "l", seriesText(b.series + (b.series_index ? " #" + b.series_index : "")) + (inLib ? " ›" : "")));
    if (inLib) sr.onclick = function () { showSeries(b.id); };
  }
  box.appendChild(el("p", "level")).appendChild(el("span", "lvl" + (b.level == null ? "x" : b.level), b.level == null ? "Not rated yet" : "Spice level " + b.level + ": " + SPICE_NAMES[b.level] + (b.old_rules ? " (older rating)" : "")));
  if (b.there) box.appendChild(el("div", "l", b.there.here ? "You are at " + b.there.percent + "%" : "You are at " + b.there.percent + "% on " + b.there.device));

  if (b.heads_up && b.heads_up.length) m.appendChild(el("p", "headsup", "Heads-up: " + b.heads_up.join(" · ")));
  if (b.rating_only) m.appendChild(el("p", "headsup", b.message));
  else if (!inLib && !b.url) m.appendChild(el("p", "headsup", "Not available in the library yet."));

  var acts = m.appendChild(el("div", "actions"));
  if (b.url) acts.appendChild(downloadButton(b, true));
  else if (!b.rating_only) askButtons(b, acts, inLib);
  if (inLib) {
    acts.appendChild(nightstandButton(b));
    acts.appendChild(el("button", "", "Options")).onclick = function () { openScreen(bookOptions(b)); };
  }

  var facts = [];
  if (b.reason) facts.push("Why this level: " + b.reason);
  if (b.verdict) facts.push(b.verdict);
  if (b.summary) facts.push(b.summary);
  if (b.flags && b.flags.length) facts.push("Has: " + b.flags.join(", "));
  for (var i = 0; b.content && i < b.content.length; i++) facts.push(b.content[i].group + ": " + b.content[i].items.join(", "));
  if (b.genres && b.genres.length) facts.push("Genres: " + b.genres.join(", "));
  if (b.hc_rating > 0) facts.push("★ " + b.hc_rating.toFixed(1) + " from " + b.hc_ratings + " Hardcover readers");
  if (b.my_stars > 0) facts.push("You gave it " + b.my_stars + " ★");
  for (var j = 0; j < facts.length; j++) m.appendChild(el("p", "fact", facts[j]));
}

// nightstandButton adds the book to the Nightstand, or takes it off again
function nightstandButton(b) {
  var btn = el("button", "wider", b.queue ? "Remove from Nightstand" : "Add to Nightstand");
  btn.onclick = function () {
    var off = !!b.queue;
    btn.disabled = true;
    api("POST", "/kosync/plugin/nightstand" + (off ? "/remove" : ""), { book_id: b.id }, function (err, r, status) {
      btn.disabled = false;
      if (err && !(off && status === 404)) return note(err);
      b.queue = off ? "" : "queued";
      cacheInfo(b.id, b);
      btn.textContent = off ? "Add to Nightstand" : "Remove from Nightstand";
      note(off ? "Taken off your Nightstand." : "Added to your Nightstand.");
      if (off) dropFromNightstand(b.id);
      logLine((off ? "removed from" : "added to") + " the Nightstand: " + b.title);
    });
  };
  return btn;
}

// askButtons: there is nothing to download, so the free copy (public domain), or asking for the book, is what can be done next
function askButtons(b, acts, inLib) {
  var names = { ebook: "ebook", audio: "audiobook" }, asks = b.request || [], wished = b.wished || [], i;
  var free = function () {
    var fr = el("button", "main wide", "Add to NovelCheck (free)");
    fr.onclick = function () { fr.disabled = true; addFree(b, fr); };
    acts.insertBefore(fr, acts.firstChild);
  };
  for (i = 0; i < asks.length; i++) (function (f) {
    var rq = acts.appendChild(el("button", i ? "wide" : "main wide", "Request the " + names[f]));
    rq.onclick = function () { rq.disabled = true; askFor(b, f); };
  })(asks[i]);
  for (i = 0; i < wished.length; i++) acts.appendChild(el("button", "wide", "Asked for the " + names[wished[i]])).disabled = true;
  if (inLib) return;
  if (b.free) return free();
  var fs = acts.appendChild(el("p", "", "Looking for a free copy…"));
  api("GET", "/kosync/plugin/free?title=" + encodeURIComponent(b.title || "") + "&author=" + encodeURIComponent(b.author || ""), null, function (err, r) {
    if (err || !r || r.can_add === false) { fs.textContent = ""; return; }
    fs.textContent = r.free ? "A free copy is available (" + (r.from || "free") + ")." : "No free copy found.";
    if (r.free) free();
  });
}
