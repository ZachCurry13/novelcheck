/* NovelCheck Kindle app: the frame around every screen, and the way from one to the next. At the top the screen's name (with ‹ when
   there is a way back), at the bottom the message line, the pages and the five tabs. ES5 only. */
function $(id) { return document.getElementById(id); }
function el(tag, cls, text) {
  var e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text != null) e.textContent = text;
  return e;
}

// ----- the screens: {title, draw(main, screen)} and what else draw needs. The last one shows, ‹ goes to the one before it, and the
// first one is a tab.
var screens = [], findOf = null; // findOf: the screen the text in the search box belongs to
function nowScreen() { return screens[screens.length - 1] || {}; }
function openScreen(s) { screens.push(s); drawScreen(); }
function goBack() { if (screens.length > 1) { screens.pop(); note(""); drawScreen(); } }

function drawScreen() {
  var s = nowScreen(), m = $("main"), under = screens[screens.length - 2], tabs = $("tabs").children;
  $("title").textContent = (under ? "‹ " : "") + (s.title || under.title); // a book's page says where ‹ goes
  for (var i = 0; i < tabs.length; i++) tabs[i].className = tabs[i].getAttribute("data-tab") === screens[0].tab ? "on" : "";
  $("find").hidden = !s.find;
  $("q").setAttribute("placeholder", s.ask || "Title or author");
  if (s.find && findOf !== s) $("q").value = s.q || ""; // not at every drawing: someone may be typing
  findOf = s;
  m.innerHTML = "";
  window.scrollTo(0, 0);
  s.page = s.page || 0;
  s.pages = 1;
  s.draw(m, s);
  paintPages();
}

// ----- pages: a list is as many books as fit (e-ink redraws a scrolling page over and over); a longer page, such as a book's, is
// moved by most of a screen at once
function bottomLine() { return $("tabs").getBoundingClientRect().top - $("pages").offsetHeight; }
function room() { return bottomLine() - $("main").getBoundingClientRect().bottom; } // under what is drawn so far

// drawRows adds a page of items to m, each drawn by make and all of the same height; most: no more than that many on a page
function drawRows(m, s, items, make, most) {
  if (!items.length) return;
  var space = room(), probe = m.appendChild(make(items[0])), high = space - room();
  m.removeChild(probe);
  var per = Math.max(1, Math.min(most || 99, Math.floor((space + 2) / high)));
  s.pages = Math.ceil(items.length / per);
  if (s.start != null) { s.page = Math.floor(s.start / per); s.start = null; } // the row to open the list at
  s.page = Math.min(s.page, s.pages - 1);
  for (var i = s.page * per; i < items.length && i < (s.page + 1) * per; i++) m.appendChild(make(items[i]));
}
// addIfRoom adds all of these, or none when there is no room for them
function addIfRoom(m, list) {
  for (var i = 0; i < list.length; i++) m.appendChild(list[i]);
  if (room() >= 0) return true;
  for (var j = 0; j < list.length; j++) m.removeChild(list[j]);
  return false;
}

function screenful() { return Math.round(bottomLine() * 0.9); }
function paintPages() {
  var s = nowScreen(), at = s.page + 1, of = s.pages, y = window.pageYOffset || 0;
  if (!of) return; // the sign-in
  var over = Math.max(document.body.scrollHeight, document.documentElement.scrollHeight) - window.innerHeight;
  if (of < 2 && over > 10) {
    of = 1 + Math.ceil(over / screenful());
    at = y >= over - 2 ? of : 1 + Math.floor(y / screenful());
  }
  var words = at + " of " + of;
  if ($("page").textContent !== words) $("page").textContent = words; // this runs all the time, and writing the same again would make e-ink flicker
  $("prev").hidden = $("next").hidden = of < 2;
  $("prev").style.visibility = at > 1 ? "visible" : "hidden";
  $("next").style.visibility = at < of ? "visible" : "hidden";
}
function turn(by) {
  var s = nowScreen();
  if (s.pages > 1) { s.page += by; return drawScreen(); }
  window.scrollTo(0, (window.pageYOffset || 0) + by * screenful());
  paintPages();
}

// ----- the message line. What is still going on ends with … and stays; everything else goes by itself once it can be read.
var state = { offline: false, from: "", levels: {}, show: "" }; // levels: the spice levels shown ({"1": true}); none ticked = all
var noteTimer = null;
function note(text) {
  clearTimeout(noteTimer);
  $("note").textContent = text || (state.offline ? "Offline" + state.from : "");
  if (text && !/…$/.test(text)) noteTimer = setTimeout(function () { note(""); }, Math.max(8000, text.length * 90));
}
// setOffline shows (or clears) that there is no connection, and from when the saved copy on the screen is.
function setOffline(on, at) {
  var was = state.offline;
  state.offline = on;
  state.from = on && at ? ": this is from " + dateText(at) : "";
  if (on || was) note("");
}

// applyScale grows the page to the screen: the Kindle's browser reports a bigger window than the 758 x 1024 the layout is drawn for,
// and every size in style.css is in rem (KindleForge's way).
function applyScale() {
  var w = window.innerWidth || 758, h = window.innerHeight || 1024;
  var scale = Math.max(0.75, Math.min(2.2, Math.min(w / 758, h / 1024)));
  document.documentElement.style.fontSize = Math.round(16 * scale * 100) / 100 + "px";
}
