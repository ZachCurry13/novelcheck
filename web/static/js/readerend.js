// At the end of a book the reader offers your star rating, once, and only when you have not rated it yet, asks a parent whether the
// spice level was right, and names the next book of the series.
import { levelAskHTML, bindLevelAsk } from "./levelask.js";
import { starsHTML, bindStars } from "./stars.js";
import { esc } from "./ui.js";

const END = 0.985; // the last pages: many books end with a few of extras

export function endOfBook(id, api) {
  let before = null, asked = false;
  const json = (path) => api(path).then((r) => (r.ok ? r.json() : null)).catch(() => null);
  return async (fraction) => {
    const crossed = before !== null && before < END && fraction >= END; // opening a finished book at its end asks nothing
    before = fraction;
    if (!crossed || asked) return;
    asked = true;
    const [me, data] = await Promise.all([json("/api/me"), json(`/api/books/${id}`)]);
    if (!me || !data) return;
    const rate = me.role !== "restricted" && !data.my_rating; // kids don't rate, as in the book's window
    const name = data.book.series;
    const series = name ? await json(`/api/series/one?name=${encodeURIComponent(name)}&after=${id}`) : null;
    const next = series?.books.find((b) => b.id === series.next);
    const panel = document.getElementById("reader-panel");
    if (!(rate || next || data.ask_level) || !panel.hidden) return;
    panel.innerHTML = `<h2 class="mb-2 text-base font-medium">The end.${rate ? " How was it?" : ""}</h2>${rate ? starsHTML(0) : ""}
      ${data.ask_level ? `<div class="mt-2" data-levels><p class="text-sm font-medium">Was the spice level right?</p>${levelAskHTML({ id, level: data.book.spice_level })}</div>` : ""}
      ${next ? `<p class="mt-2 text-sm">Next in the series: <a class="underline" href="/#/series?name=${encodeURIComponent(name)}">${esc(next.short || next.title)}</a>${next.missing ? `. ${esc(next.missing)}.` : ""}</p>` : ""}
      <button type="button" data-end-close class="btn-text mt-2">Close</button>`;
    panel.onclick = (e) => {
      if (e.target.closest("[data-end-close]")) panel.hidden = true;
    };
    if (rate) bindStars(panel, id);
    const levels = panel.querySelector("[data-levels]");
    if (levels) bindLevelAsk(levels, () => levels.remove());
    panel.hidden = false;
  };
}
