// At the end of a book the reader offers your star rating, once, and only when you have not rated it yet.
import { starsHTML, bindStars } from "./stars.js";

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
    if (!me || !data || me.role === "restricted" || data.my_rating) return; // kids don't rate, as in the book's window
    const panel = document.getElementById("reader-panel");
    if (!panel.hidden) return;
    panel.innerHTML = `<h2 class="mb-2 text-base font-medium">The end. How was it?</h2>${starsHTML(0)}
      <button type="button" data-end-close class="btn-text mt-2">Close</button>`;
    panel.onclick = (e) => {
      if (e.target.closest("[data-end-close]")) panel.hidden = true;
    };
    bindStars(panel, id);
    panel.hidden = false;
  };
}
