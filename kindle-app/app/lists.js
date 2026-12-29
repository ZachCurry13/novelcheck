/* NovelCheck Kindle app: lists of books. What was saved the last time shows at once, then the newest from NovelCheck. The order, and
   which books show, are the same for every list. ES5 only. */
var SORTS = [["recent", "NovelCheck's order"], ["title", "Title, A to Z"], ["author", "Author, by last name"], ["spice_up", "Spice level, low to high"], ["spice_down", "Spice level, high to low"], ["stars", "Hardcover rating"]];
var SHOWS = [["", "Show every book"], ["off", "Only books not on this Kindle"], ["on", "Only books on this Kindle"]];
// the same names as on the web and in KOReader
var SPICE_NAMES = ["No Romance", "Sweet Romance", "Romantic", "Steamy Closed-Door", "Explicit / Open Door", "Very Explicit / Erotica-Level"];

// listScreen is a screen with a list: {title, tab, path, cache (the list's name in cache.js), heading and right (words over the list;
// heading true: how many books), pick(data, s): the books in NovelCheck's answer, plain: NovelCheck's order and every book, edit: they
// can be taken off the Nightstand, empty: what to say without books, foot: a row {fn, title} after the last book, side(b), start}
function listScreen(o) {
  var saved = o.cache ? cachedList(o.cache) : null;
  o.books = o.books || (saved && saved.books) || [];
  o.savedAt = saved && saved.at;
  o.draw = o.draw || drawList;
  return o;
}

// load asks NovelCheck for the list; the screen is drawn again only when something is new
function load(s) {
  if (!s.path) return;
  s.busy = true;
  api("GET", s.path + (s.path.indexOf("?") > 0 ? "&" : "?") + "device=" + encodeURIComponent(NC.device), null, function (err, data, status) {
    var before = JSON.stringify(s.books);
    s.busy = false;
    s.err = err = err || (data ? "" : "NovelCheck's answer could not be read. Try again.");
    if (err) {
      if (status === 0) setOffline(true, s.savedAt); else if (s.books.length) note(err);
    } else {
      setOffline(false);
      s.books = (s.pick ? s.pick(data, s) : data.books) || [];
      if (s.cache) { cacheList(s.cache, s.books); s.savedAt = new Date().getTime(); }
    }
    if (nowScreen() === s && (!s.books.length || before !== JSON.stringify(s.books))) drawScreen();
  });
}
function openList(o) {
  var s = listScreen(o);
  openScreen(s);
  load(s);
}
// refresh draws the screen again when it shows books: something about them changed
function refresh() { if (nowScreen().books) drawScreen(); }

function anyLevel() { for (var k in state.levels) if (state.levels[k]) return true; return false; }
var sortKey = stored("nc-sort") || "recent";
function plainTitle(b) { return String(b.short || b.title || "").toLowerCase().replace(/^(the|a|an) /, "").replace(/[^a-z0-9]+/g, " ").replace(/^ +/, ""); }
function lastNameKey(b) { var f = String(b.author || "").toLowerCase().replace(/[;&].*$/, "").replace(/[^a-z ,]+/g, " ").replace(/ +/g, " ").replace(/^ | $/g, "").split(" "); return (f[f.length - 1] || "") + " " + plainTitle(b); }

// shown are the list's books as the choices under Sort ask for them
function shown(s) {
  var out = [];
  for (var i = 0; i < s.books.length; i++) {
    var b = s.books[i], key = 0;
    if (s.plain) { out.push(b); continue; }
    if (anyLevel() && !(b.level != null && state.levels[b.level]) || state.show && (state.show === "on") !== !!onKindle(b)) continue;
    if (sortKey === "title") key = plainTitle(b);
    else if (sortKey === "author") key = lastNameKey(b);
    else if (sortKey === "spice_up") key = b.level == null ? 9 : b.level;
    else if (sortKey === "spice_down") key = b.level == null ? 1 : -b.level;
    else if (sortKey === "stars") key = -(b.stars || 0);
    out.push({ b: b, i: i, key: key });
  }
  if (s.plain) return out;
  out.sort(function (x, y) { return x.key < y.key ? -1 : x.key > y.key ? 1 : x.i - y.i; }); // ties keep the list's own order
  for (var j = 0; j < out.length; j++) out[j] = out[j].b;
  return out;
}

// ----- rows
function count(n, one) { return n + " " + one + (n === 1 ? "" : "s"); }
// heading is a line over rows: words on the left; on the right words, or small buttons ([label, fn], the last one outermost)
function heading(left, right) {
  var h = el("div", "h");
  for (var i = (right || "").length - 1; right && typeof right !== "string" && i >= 0; i--) {
    var b = h.appendChild(el("button", "small", right[i][0]));
    b.onclick = right[i][1];
  }
  if (typeof right === "string") h.appendChild(el("span", "right", right));
  h.appendChild(el("div", "left", left));
  return h;
}
// line is one row: {num, title, small: up to two lines under it, side: words or a button, tap, gray, cls}
function line(o) {
  var small = [], r = el("div"), what = el("div", "what");
  for (var i = 0; i < (o.small || []).length; i++) if (o.small[i]) small.push(o.small[i]);
  r.className = "row small" + small.length + (o.gray ? " gray" : "") + (o.cls ? " " + o.cls : "");
  if (o.side) {
    var side = r.appendChild(typeof o.side === "string" ? el("span", "side", o.side) : o.side);
    if (side.tagName !== "BUTTON") side.onclick = o.tap;
  }
  if (o.num) r.appendChild(el("div", "num", o.num));
  what.appendChild(el("div", "rt", o.title));
  for (var j = 0; j < small.length; j++) what.appendChild(typeof small[j] === "string" ? el("div", "rs", small[j]) : small[j]);
  what.onclick = o.tap;
  r.appendChild(what);
  return r;
}
// spice is a level in words; its color shows on a color Kindle and is next to white on the others
function spice(b) {
  if (b.status === "pending" || b.status === "processing") return el("span", "", "Being rated…");
  return el("span", "lvl" + (b.level == null ? "x" : b.level), (b.level == null ? "Not rated yet" : "Spice level " + b.level) + (b.old_rules ? " (older)" : ""));
}
// seriesText is "The Lost Logs #1"; a long name is cut, but never the number
function seriesText(t) {
  var p = String(t || "").match(/^(.*?)( #[0-9.]+)?$/) || ["", "", ""];
  return (p[1].length > 40 ? p[1].slice(0, 38) + "…" : p[1]) + (p[2] || "");
}

// row draws a book. What can be done with it is on the right; in the list of a series its number is on the left, and one without an
// id is a number nobody knows a book for.
function row(b, s) {
  if (b.fn) return line(b);
  if (b.shelf) return line({ title: b.shelf, small: [b.about], side: "›", tap: function () { openList(b.list); } });
  var under = el("div", "rs"), words = [], side = "";
  if (b.next) words.push("Read next");
  if (b.mine === "reading") words.push("Reading" + (b.there ? " · " + b.there.percent + "%" : ""));
  if (!b.order && b.author) words.push(b.author); // a series mostly has one
  if (b.missing) words.push(b.missing);
  if (words.length) under.appendChild(document.createTextNode(words.join(" · ") + (b.missing || b.mine === "reading" ? "" : " · ")));
  if (!b.missing && b.mine !== "reading") under.appendChild(spice(b));
  if (s.editing) {
    side = el("button", "", "Remove");
    side.onclick = function () { side.disabled = true; takeOff(b, side); };
  } else if (s.side) side = s.side(b);
  else if (b.mine === "finished") side = "Finished";
  else if (b.missing) side = b.id ? requestButton(b) : "";
  else if (b.no_file || b.have === false) side = "No file"; // its page says why, and offers to ask for it
  else if (b.id) side = downloadButton(b);
  return line({ num: b.order, title: b.short || b.title, small: [under, seriesText(b.order ? b.also : b.place || b.series)], side: side, gray: !!b.missing,
    tap: b.id ? function () { details(b.id); } : null });
}

function drawList(m, s) {
  var list = shown(s), all = s.books.length, some = list.length !== all, right = [];
  if (!all) s.editing = false;
  if (s.edit && all) right.push([s.editing ? "Done" : "Edit", function () { s.editing = !s.editing; drawScreen(); }]);
  if (!s.plain && all) right.push(["Sort", function () { openScreen(sortScreen(s)); }]);
  if (s.heading && (all || s.heading !== true)) {
    m.appendChild(heading((s.heading === true ? "" : s.heading + (some ? ": " : "")) + (some ? list.length + " of " : "") + (some || s.heading === true ? count(all, "book") : ""), s.right || right));
  }
  if (!list.length) {
    m.appendChild(el("p", "", all ? "No book fits what you ticked under Sort." : s.busy ? "One moment…" : s.err || s.empty || "Nothing here yet."));
    if (s.err && !all) m.appendChild(el("button", "main wide", "Try again")).onclick = function () { s.err = ""; load(s); drawScreen(); };
  }
  if (s.foot && !s.busy) list = list.concat(s.foot);
  drawRows(m, s, list, function (b) { return row(b, s); });
}

// takeOff takes a book off the Nightstand. What is on the Kindle stays there.
function takeOff(b, btn) {
  api("POST", "/kosync/plugin/nightstand/remove", { book_id: b.id }, function (err, r, status) {
    if (err && status !== 404) { btn.disabled = false; return note(err); } // 404: it wasn't on it any more
    dropFromNightstand(b.id);
    logLine("removed from the Nightstand: " + b.title);
    refresh();
    note("“" + (b.short || b.title) + "” is off your Nightstand. It stays in your library.");
  });
}

// ----- the lists
function nightstand() {
  return listScreen({ title: "Nightstand", tab: "up-next", path: "/kosync/plugin/up-next?after=1", cache: "up-next", heading: true, edit: true,
    empty: "Nothing here yet. Find a book under New or Search and add it to your Nightstand." });
}
function newBooks() { return listScreen({ title: "New in the library", tab: "new", path: "/kosync/plugin/new", cache: "new", heading: "Latest arrivals" }); }
function search(q) {
  return listScreen({ title: "Search", tab: "search", q: q, path: q ? "/kosync/plugin/search?q=" + encodeURIComponent(q) : "", heading: q ? "In the library" : "",
    find: function (t) { if (t.length > 1) { screens = []; openList(search(t)); } },
    empty: q ? "The library does not have it." : "Type a title or an author to search your library. A book it does not have can be looked up, checked and asked for.",
    foot: q ? [{ fn: true, title: "Not here? Look it up online", small: ["Checks it, and you can ask for it"], side: "›", tap: function () { lookupOnline(q); } }] : null });
}
function onThisKindle() {
  return listScreen({ title: "On this Kindle", path: "/kosync/plugin/kindle-mine", cache: "kindle-mine", heading: true, empty: "Nothing yet: tap Sync now.",
    side: function (b) { return b.format === "cloud" ? "Amazon library" : b.percent >= 0.97 ? "Finished" : b.percent > 0 ? Math.round(b.percent * 100) + "%" : ""; } });
}
function discover() {
  return listScreen({ title: "Discover", path: "/kosync/plugin/discover", cache: "discover", plain: true, empty: "Nothing on Discover is in your library yet.", pick: function (d) {
    var out = [], rows = d.rows || [];
    for (var i = 0; i < rows.length; i++) out.push({ shelf: rows[i].title, about: count(rows[i].books.length, "book"), list: { title: "Discover", heading: rows[i].title, books: rows[i].books } });
    return out;
  } });
}
function collections() {
  return listScreen({ title: "Collections", path: "/kosync/plugin/collections", cache: "collections", plain: true, empty: "No collections yet.", pick: function (d) {
    var out = [], all = d.collections || [];
    for (var i = 0; i < all.length; i++) out.push({ shelf: all[i].name, about: count(all[i].books, "book") + (all[i].about ? " · " + all[i].about : all[i].ai ? " · made by AI" : ""),
      list: { title: "Collections", heading: all[i].name, path: "/kosync/plugin/collection/" + all[i].id } });
    return out;
  } });
}

// showSeries lists the series of a book in the order to read it, with the novellas and sequels that belong to it and the ones that
// are missing, open at the next one.
function showSeries(id) {
  openList({ title: "The series in order", plain: true, path: "/kosync/plugin/series/" + id, pick: function (d, s) {
    var list = d.books, gaps = d.gaps || [], read = 0;
    for (var g = 0; g < gaps.length; g++) list.splice(gaps[g].at - 1, 0, { title: gaps[g].place, order: gaps[g].order, missing: gaps[g].missing }); // the numbers nobody knows a book for
    for (var i = 0; i < list.length; i++) {
      if (list[i].mine === "finished") read++;
      if (list[i].id && list[i].id === d.next) { list[i].next = true; if (!s.books.length) s.start = i; }
    }
    s.heading = d.name;
    s.right = read + " of " + list.length + " read";
    return list;
  } });
}
