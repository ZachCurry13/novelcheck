// Times a sitting in NovelCheck's reader for the reading log: page turns no more than ten minutes apart are one
// sitting, a page counts at most five minutes (the book was put down), and time with the app hidden doesn't count.
// The sitting is sent as it goes on (each minute and when the app is hidden); offline it is simply lost.
const GAP = 10 * 60;
const PAGE_MAX = 5 * 60;
const now = () => Math.floor(Date.now() / 1000);
let s = null; // the sitting
let last = 0; // when the current page was turned to
let dirty = false;
let here = ""; // the place last counted
let lastMs = 0; // a new chapter makes the reader report two places in one burst: count one page for it

function send() {
  if (!s || !dirty || s.seconds < 1) return;
  dirty = false;
  fetch("/api/me/reading-sessions", {
    method: "POST", credentials: "same-origin", keepalive: true,
    headers: { "X-NovelCheck": "1", "Content-Type": "application/json" }, body: JSON.stringify(s),
  }).catch(() => {});
}

function tick(t) {
  s.seconds += Math.min(t - last, PAGE_MAX);
  s.ended_at = t;
  last = t;
  dirty = true;
}

// sessionTurn is called on every page turn with the book, how far in it is (0..1) and the place's own key.
export function sessionTurn(bookId, fraction, place = "") {
  const t = now();
  if (document.hidden || (place && place === here)) return;
  here = place;
  if (s && (s.book_id !== bookId || t - last > GAP)) {
    send();
    s = null;
  }
  if (!s) {
    const sid = globalThis.crypto?.randomUUID?.() || `${t}-${Math.random().toString(36).slice(2)}`;
    s = { sid, book_id: bookId, started_at: t, ended_at: t, seconds: 0, pages: 0, from_pct: fraction, to_pct: fraction, device: "NovelCheck" };
    last = t;
    lastMs = Date.now();
    return;
  }
  tick(t);
  if (Date.now() - lastMs > 400) s.pages += 1;
  lastMs = Date.now();
  s.to_pct = fraction;
  s.from_pct = Math.min(s.from_pct, fraction);
}

document.addEventListener("visibilitychange", () => {
  if (!s) return;
  if (document.hidden) {
    tick(now()); // the page being read when the app was put away
    send();
  } else if (now() - s.ended_at > GAP) {
    s = null; // a new sitting starts with the next page turn
  } else {
    last = now();
  }
});
setInterval(send, 60 * 1000);
