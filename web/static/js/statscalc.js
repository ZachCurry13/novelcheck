// Reading stats maths. Every day and hour is worked out in this device's own
// time zone: the server only keeps the reading by the hour (UTC).
const pad = (n) => String(n).padStart(2, "0");
export const dayKey = (ms) => {
  const d = new Date(ms);
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
};
export const keyDate = (k) => {
  const [y, m, d] = k.split("-").map(Number);
  return new Date(y, m - 1, d);
};
export const startOfDay = (ms) => {
  const d = new Date(ms);
  d.setHours(0, 0, 0, 0);
  return d.getTime();
};

// prepare turns the server's [hour, book, seconds, pages, lacks] rows into objects. lacks (internal/api/otherreading.go):
// 1 = nobody knows the pages, 2 = there is no clock time, only the day (sent as noon UTC; here its own noon), 3 = both.
// paged is the time the pages were counted in.
export function prepare(data) {
  const rows = data.hours.map(([h, b, s, p, lacks]) => {
    const d = new Date(h * 1000);
    const allDay = Boolean(lacks & 2);
    return { ms: allDay ? new Date(d.getUTCFullYear(), d.getUTCMonth(), d.getUTCDate(), 12).getTime() : h * 1000, book: b, sec: s, pages: p, paged: lacks & 1 ? 0 : s, allDay };
  });
  return { books: data.books, rows };
}

export function byDay(rows) {
  const days = new Map();
  for (const r of rows) {
    const k = dayKey(r.ms);
    const e = days.get(k) || { sec: 0, pages: 0, paged: 0, books: new Set() };
    e.sec += r.sec;
    e.pages += r.pages;
    e.paged += r.paged;
    e.books.add(r.book);
    days.set(k, e);
  }
  return days;
}

const READING_DAY = 60; // seconds that make a day count for a streak

export function streaks(days) {
  const keys = [...days.keys()].filter((k) => days.get(k).sec >= READING_DAY).sort();
  let longest = 0, run = 0, prev = null;
  for (const k of keys) {
    const d = keyDate(k);
    run = prev && Math.round((d - prev) / 864e5) === 1 ? run + 1 : 1;
    prev = d;
    longest = Math.max(longest, run);
  }
  const d = new Date();
  d.setHours(0, 0, 0, 0);
  if (!(days.get(dayKey(d.getTime()))?.sec >= READING_DAY)) d.setDate(d.getDate() - 1); // today may not be read yet
  let current = 0;
  while (days.get(dayKey(d.getTime()))?.sec >= READING_DAY) {
    current++;
    d.setDate(d.getDate() - 1);
  }
  return { current, longest };
}

// FINISHED is how far through a book counts as finished (KOReader's statistics rarely reach exactly 100%).
export const FINISHED = 0.97;

// finishes is every finished book once, with the day it was finished: the one the server knows (done_at, or done_on for
// a day), else the last hour it was read; a book finished elsewhere (an imported list, Hardcover, "I read this":
// statselsewhere.js) on its finish day. Every count of "books finished" in Reading stats, Records, Wrapped, trophies and the Library banner comes
// from this one list, so they always agree. [{ book (index into m.books), ms }]
export function finishes(m) {
  if (m.finishes) return m.finishes;
  const last = new Map();
  for (const r of m.rows) last.set(r.book, Math.max(last.get(r.book) || 0, r.ms));
  const out = [];
  m.books.forEach((b, i) => {
    if (!b || b.elsewhere || (b.percent || 0) < FINISHED) return;
    // No reading hours for it (statistics from before NovelCheck kept them): the day KOReader last opened it.
    const ms = (b.done_on ? new Date(`${b.done_on}T12:00:00`).getTime() : b.done_at * 1000) || (last.get(i) ?? (b.last_open ? b.last_open * 1000 : 0));
    if (ms) out.push({ book: i, ms });
  });
  for (const d of m.done || []) out.push(d);
  return (m.finishes = out.sort((a, b) => a.ms - b.ms));
}

// within sums rows from `from` up to (not including) `to` (ms).
export function within(m, from, to = Infinity) {
  const rows = m.rows.filter((r) => r.ms >= from && r.ms < to);
  const perBook = new Map();
  let sec = 0, pages = 0, paged = 0;
  for (const r of rows) {
    sec += r.sec;
    pages += r.pages;
    paged += r.paged;
    const b = perBook.get(r.book) || { book: r.book, sec: 0, pages: 0, last: 0 };
    b.sec += r.sec;
    b.pages += r.pages;
    b.last = Math.max(b.last, r.ms);
    perBook.set(r.book, b);
  }
  const books = [...perBook.values()].sort((a, b) => b.sec - a.sec);
  // Books finished in that time, each once, on the day it was finished (see finishes): a book read across two
  // months counts as finished only in the month it ended.
  const finishedList = finishes(m).filter((d) => d.ms >= from && d.ms < to);
  const elsewhere = finishedList.filter((d) => m.books[d.book]?.elsewhere);
  // Finished books whose pages nobody knows (Hardcover, an imported list, the Kindle's own reader, some on an Xteink): the
  // book's length counts instead, so a month read on a plain Kindle doesn't say 0 pages.
  m.counted ??= new Set(m.rows.filter((r) => r.pages).map((r) => r.book));
  const pagesElsewhere = finishedList.reduce((a, d) => a + (m.counted.has(d.book) ? 0 : m.books[d.book]?.pages || 0), 0);
  return { sec, pages, paged, pagesElsewhere, books, finished: finishedList.length, finishedList, elsewhere, days: byDay(rows).size, rows };
}

// byHourOfDay leaves out reading that came without a clock time (all zeros: there is none with one).
export function byHourOfDay(rows) {
  const out = new Array(24).fill(0);
  for (const r of rows) if (!r.allDay) out[new Date(r.ms).getHours()] += r.sec;
  return out;
}

export function byWeekday(rows) {
  const out = new Array(7).fill(0);
  for (const r of rows) out[new Date(r.ms).getDay()] += r.sec;
  return out;
}

// timeline is one day's seconds per hour (as far as they are known), and the books read that day.
export function timeline(m, key) {
  const rows = m.rows.filter((r) => dayKey(r.ms) === key);
  const perBook = new Map();
  for (const r of rows) perBook.set(r.book, (perBook.get(r.book) || 0) + r.sec);
  return { hours: byHourOfDay(rows), books: [...perBook].map(([book, sec]) => ({ book, sec })).sort((a, b) => b.sec - a.sec) };
}

export function fmtDur(sec) {
  if (sec > 0 && sec < 60) return `${Math.round(sec)} sec`;
  const m = Math.round(sec / 60);
  if (m < 60) return `${m} min`;
  const h = Math.floor(m / 60);
  return m % 60 ? `${h} h ${pad(m % 60)} min` : `${h} h`;
}
