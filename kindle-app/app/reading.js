/* NovelCheck Kindle app: the first screen. The books being read on any reader, what comes next in the series and, in the room that is
   left, the first books of the Nightstand. ES5 only. */
var MOST_CARDS = 3; // on a page

function reading() {
  var s = nightstand();
  s.title = "Reading";
  s.tab = "reading";
  s.draw = drawReading;
  return s;
}

// dayText is the day n days ago, as NovelCheck writes it: "2026-12-25"
function dayText(n) {
  var d = new Date();
  d.setDate(d.getDate() - n);
  return d.getFullYear() + "-" + two(d.getMonth() + 1) + "-" + two(d.getDate());
}
// placeText says where the person is in a book: on this Kindle when that was, else how far on which reader
function placeText(b) {
  var t = b.there, d = t && t.day.split("-");
  if (!t) return onKindle(b) ? "On Kindle" : "Not on this Kindle";
  if (!t.here) return t.percent + "% on " + t.device;
  return t.day === dayText(0) ? "Read today" : t.day === dayText(1) ? "Last read yesterday" : "Last read " + MONTHS3[d[1] - 1] + " " + +d[2];
}

// card is a book being read: its series opens the list of it, everything else its page
function card(b) {
  var c = el("div", "card"), pic = c.appendChild(el("div", "pic")), box = c.appendChild(el("div", "in")), at = b.there ? b.there.percent : 0;
  pic.appendChild(el("span", "", b.short || b.title)); // shows until the cover is there
  cover(pic.appendChild(el("img")), b.id, "s");
  box.appendChild(el("div", "t", b.short || b.title));
  box.appendChild(el("div", "a", b.author));
  if (b.series) box.appendChild(el("div", "l series", seriesText(b.series) + " ›")).onclick = function (e) { e.stopPropagation(); showSeries(b.id); };
  box.appendChild(el("div", "l", placeText(b)));
  var bar = box.appendChild(el("div", "bar"));
  bar.appendChild(el("b", "", at + "%"));
  bar.appendChild(el("i")).appendChild(el("u")).style.width = at + "%";
  c.onclick = function () { details(b.id); };
  return c;
}

function drawReading(m, s) {
  var cards = [], after = null, rest = [], list = shown(s), i;
  for (i = 0; i < s.books.length; i++) if (s.books[i].status === "reading") cards.push({ b: s.books[i], i: i, day: (s.books[i].there || {}).day || "" });
  cards.sort(function (x, y) { return x.day < y.day ? 1 : x.day > y.day ? -1 : x.i - y.i; }); // the last one read first
  for (i = 0; i < cards.length; i++) {
    cards[i] = cards[i].b;
    if (cards[i].after && !after) after = { book: cards[i].after, words: i ? "Next after " + (cards[i].short || cards[i].title) : "Next in the series" };
  }
  for (i = 0; i < list.length; i++) if (list[i].status !== "reading" && !(after && after.book.id === list[i].id)) rest.push(list[i]);

  if (newest) m.appendChild(el("button", "main wide", "Version " + newest.version + " is here: update")).onclick = function () { update(newest); };
  if (!cards.length) m.appendChild(el("p", "", s.books.length ? "You are not reading a book right now." : s.busy ? "One moment…" : s.err || s.empty));
  drawRows(m, s, cards, card, MOST_CARDS);
  var titles = m.querySelectorAll(".card .t");
  for (i = 0; i < titles.length; i++) if (titles[i].scrollWidth > titles[i].clientWidth) titles[i].className = "t long";
  if (after && !s.page) addIfRoom(m, [heading(after.words, after.book.of ? after.book.n + " of " + after.book.of : ""), row(after.book, s)]);
  if (!rest.length) return;
  var over = heading("Your Nightstand", count(s.books.length, "book"));
  over.onclick = function () { tab("up-next"); };
  if (addIfRoom(m, [over, row(rest[0], s)])) for (i = 1; i < rest.length && addIfRoom(m, [row(rest[i], s)]); i++);
}
