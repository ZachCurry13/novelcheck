// At the end of a book the reader offers your star rating, once, and only when you have not rated it yet, and names the next
// book of the series.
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
    const series = name ? await json(`/api/series/one?name=${encodeURIComponent(name)}`) : null;
    const books = series?.books || [];
    const next = series?.next === id // the last page isn't saved yet, so this one still counts as the next to read
      ? books.slice(books.findIndex((b) => b.id === id) + 1).find((b) => b.my_status !== "finished")
      : books.find((b) => b.id === series?.next);
    const panel = document.getElementById("reader-panel");
    if (!(rate || next) || !panel.hidden) return;
    panel.innerHTML = `<h2 class="mb-2 text-base font-medium">The end.${rate ? " How was it?" : ""}</h2>${rate ? starsHTML(0) : ""}
      ${next ? `<p class="mt-2 text-sm">Next in the series: <a class="underline" href="/#/series?name=${encodeURIComponent(name)}">${esc(next.title)}</a></p>` : ""}
      <button type="button" data-end-close class="btn-text mt-2">Close</button>`;
    panel.onclick = (e) => {
      if (e.target.closest("[data-end-close]")) panel.hidden = true;
    };
    if (rate) bindStars(panel, id);
    panel.hidden = false;
  };
}
