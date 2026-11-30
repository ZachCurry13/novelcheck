// The wish feed card (admins, on the Wishlist page): a secret link to an RSS list of books still wanted. It shows only the
// title, author and format, never who asked, and a book leaves it once it is in the library.
import { get, post, del } from "./api.js";
import { esc, attempt } from "./ui.js";

export async function wishFeedCard(view) {
  const host = document.createElement("section");
  host.className = "card mt-6 space-y-2";
  view.append(host);
  const draw = (f) => {
    host.innerHTML = `<h2 class="font-semibold">Share the wanted list</h2>
      <p class="text-sm text-slate-400">A link to an RSS feed of the books and audiobooks still wanted: each item is just the book's title and author (no format in it), never who asked. A book leaves it once it is in the library. Anyone who has the link can read it without signing in, so share it only with people you trust; making a new link stops the old one.</p>
      ${f.enabled ? `${[["All wanted books", ""], ["E-books only", "?type=ebook"], ["Audiobooks only", "?type=audiobook"]].map(([label, q]) =>
        `<div><span class="label">${label}</span><div class="flex gap-2"><input readonly class="input min-w-0 flex-1 text-sm" value="${esc(f.url + q)}" data-url>
          <button type="button" data-copy="${esc(f.url + q)}" class="btn-secondary py-1 text-sm">Copy</button></div></div>`).join("")}
        <p class="text-xs text-slate-400">For a downloader such as LazyLibrarian: use the e-books link for an e-book provider and the audiobooks link for an audiobook provider (or the first for both). Each title is plain "Title by Author".</p>
        <div class="flex flex-wrap gap-2">
        <button type="button" data-new class="btn-ghost py-1 text-sm">Make a new link</button>
        <button type="button" data-off class="btn-ghost py-1 text-sm">Turn off</button></div>`
        : `<button type="button" data-new class="btn-secondary py-1 text-sm">Turn on the feed</button>`}`;
    host.querySelectorAll("[data-url]").forEach((i) => i.addEventListener("focus", (e) => e.target.select()));
    host.querySelectorAll("[data-copy]").forEach((b) => b.addEventListener("click", async () => {
      try { await navigator.clipboard.writeText(b.dataset.copy); b.textContent = "Copied"; } catch { b.previousElementSibling.select(); }
    }));
    host.querySelector("[data-new]")?.addEventListener("click", async () => {
      if (f.enabled && !confirm("Make a new link? The old one stops working.")) return;
      const n = await attempt(() => post("/api/admin/wish-feed"));
      if (n) draw(n);
    });
    host.querySelector("[data-off]")?.addEventListener("click", async () => {
      const n = await attempt(() => del("/api/admin/wish-feed"), "Feed turned off");
      if (n) draw(n);
    });
  };
  const f = await attempt(() => get("/api/admin/wish-feed"));
  if (f) draw(f);
}
