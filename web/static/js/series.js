// 🗂 Series: every series in the family's libraries (with how far you've
// read), and one series in the order to read it, with the novellas and the
// sequel series that belong to it: the numbers you don't have, what you've
// read, and Next up with ＋ Nightstand.
import { get, post } from "./api.js";
import { $, esc, attempt, toast, classChip } from "./ui.js";
import { coverImg } from "./covers.js";
import { openBook } from "./bookdialog.js";
import { on } from "./modules.js";
import { loadContent, contentIcons } from "./content.js";
import { shelfTabsHTML } from "./shelftabs.js";
import { gapRow, bindGap, novellaChip } from "./seriesgap.js";
import { markLibby } from "./libby.js";

const q = () => new URLSearchParams(location.hash.split("?")[1] || "");
// FormatIndex writes a series number: 3, or 2.5 for a novella between books.
const FormatIndex = (i) => (Number.isInteger(i) ? String(i) : String(Number(i.toFixed(1))));
const names = (list) => (list.length < 2 ? list.join("") : `${list.slice(0, -1).join(", ")} and ${list.at(-1)}`);

export async function renderSeries(view, state) {
  const name = q().get("name");
  if (name) return renderOne(view, state, name);
  view.innerHTML = `${shelfTabsHTML("series")}
    <h1 class="mb-1 page-title">Series</h1>
    <p class="mb-3 text-sm text-slate-400">Every series in your libraries, in order. Open one to see which books you have, what you've read, and what's next.</p>
    <input id="series-q" type="search" class="input mb-3" placeholder="Find a series" autocomplete="off">
    <ul id="series" class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3"><li class="text-slate-400">Loading…</li></ul>`;
  const list = (await attempt(() => get("/api/series"))) || [];
  const paint = (text) => {
    const want = text.trim().toLowerCase();
    const shown = list.filter((s) => !want || [s.name, ...(s.with || [])].join(" ").toLowerCase().includes(want));
    $("#series", view).innerHTML = shown.map((s) => `<li><a href="#/series?name=${encodeURIComponent(s.name)}" class="card flex items-center gap-3 hover:ring-indigo-600">
      <span class="flex shrink-0 gap-1">${s.covers.map((id) => coverImg(id, "h-16 w-11")).join("")}</span>
      <span class="min-w-0 flex-1"><span class="block font-semibold leading-snug">${esc(s.name)}</span>
        ${s.with ? `<span class="block text-xs text-slate-400">with ${esc(names(s.with))}</span>` : ""}
        <span class="block text-xs text-slate-400">${s.books} book${s.books === 1 ? "" : "s"}${s.top > s.books ? ` (up to #${FormatIndex(s.top)})` : ""}${s.read ? ` · you've read ${s.read}` : ""}${s.reading ? " · reading one" : ""}</span>
        ${s.read ? `<span class="mt-1 block h-1.5 overflow-hidden rounded-full bg-slate-800"><span class="block h-full rounded-full bg-emerald-500" data-pct="${Math.round((100 * s.read) / s.books)}"></span></span>` : ""}</span>
      <span aria-hidden="true">›</span></a></li>`).join("")
      || `<li class="card text-sm text-slate-400">${list.length ? "No series match." : "No series yet. Books get their series from Calibre (the Series field)."}</li>`;
    // Widths are set here: the page's strict security rules allow no inline styles in HTML.
    view.querySelectorAll("[data-pct]").forEach((el) => (el.style.width = `${el.dataset.pct}%`));
  };
  paint("");
  $("#series-q", view).addEventListener("input", (e) => paint(e.target.value));
}

async function renderOne(view, state, name) {
  const [data] = await Promise.all([attempt(() => get(`/api/series/one?name=${encodeURIComponent(name)}`)), loadContent()]);
  if (!data) return (location.hash = "#/series");
  const queueOn = on(state.user, "queue");
  const rows = data.books.flatMap((b) => [...data.gaps.filter((gap) => gap.before === b.id).map((gap) => ({ gap })), { b }]);
  const read = data.books.filter((b) => b.my_status === "finished").length;
  const here = data.books.filter((b) => b.owned).length;
  const status = (b) => ({ finished: `<span class="chip-none">✓ Read</span>`, reading: `<span class="chip-busy">▶ Reading</span>`,
    queued: `<span class="chip-cat">Nightstand</span>` })[b.my_status] || "";
  view.innerHTML = `${shelfTabsHTML("series")}
    <a href="#/series" class="mb-2 inline-block text-sm text-slate-400 hover:text-white">← All series</a>
    <h1 class="page-title">${esc(data.name)}</h1>
    <p class="mb-4 text-sm text-slate-400">${here} book${here === 1 ? "" : "s"} in your libraries${read ? ` · you've read ${read}` : ""}
      ${data.with.length ? `· in the order to read them, with ${esc(names(data.with))}` : `· <a href="#/library?series=${encodeURIComponent(data.name)}" class="underline">show them in the Library</a>`}</p>
    <div class="mb-4"><button type="button" data-fill class="btn-secondary py-1 text-sm" title="Looks the series up at Hardcover and adds the books you don't have, so you can request them or find them at your library">Find the missing books</button>
      <span id="fill-note" class="ml-2 text-xs text-slate-400"></span></div>
    <ol id="books" class="space-y-2">${rows.map(({ b, gap }) => gap
      ? gapRow(gap, !state.user.role.startsWith("restricted"))
      : `<li class="card flex gap-3 p-3 ${b.id === data.next ? "ring-2 ring-indigo-500" : ""}" data-book="${b.id}">
          <span class="w-8 shrink-0 pt-1 text-center font-semibold text-slate-400">${b.order}</span>
          <button type="button" data-open class="shrink-0">${coverImg(b.id, "h-20 w-14")}</button>
          <div class="min-w-0 flex-1 space-y-1">
            <div class="flex items-start justify-between gap-2"><div class="min-w-0 space-y-1">
            ${b.id === data.next ? `<p class="text-xs font-medium text-indigo-300">Next up</p>` : ""}
            ${b.also ? `<p class="text-xs text-slate-400">${esc(b.also)}</p>` : ""}
            <button type="button" data-open class="text-left font-semibold leading-snug">${esc(b.short || b.title)}</button>
            <p class="truncate text-xs text-slate-400">${esc(b.author || "")}</p>
            </div><span data-status class="shrink-0">${status(b)}</span></div>
            <div class="flex flex-wrap gap-1">${classChip(b)} ${novellaChip(b)} ${contentIcons(b)} ${b.missing ? `<span class="chip-pending">${esc(b.missing)}</span>` : ""}</div>
            ${b.missing ? `<div class="flex flex-wrap items-center gap-2"><button type="button" data-wish class="btn-secondary py-1 text-sm" ${b.asked ? "disabled" : ""}>${b.asked ? "On the wishlist" : "Request it"}</button>${queueOn && !b.my_status ? `<button type="button" data-queue class="btn-secondary py-1 text-sm">＋ Nightstand</button>` : ""}<span data-libby="${b.id}" class="flex flex-wrap gap-1"></span></div>`
              : queueOn && !b.my_status ? `<button type="button" data-queue class="btn-secondary py-1 text-sm">＋ Nightstand</button>` : ""}
          </div></li>`).join("")}</ol>`;
  markLibby(view); // 📚 🎧 is it at your library? (the books you don't have)
  view.onclick = async (e) => {
    if (bindGap(e)) return;
    if (e.target.closest("[data-fill]")) {
      const btn = e.target.closest("[data-fill]");
      btn.disabled = true;
      $("#fill-note", view).textContent = "Looking it up…";
      const r = await attempt(() => post(`/api/series/fill?name=${encodeURIComponent(name)}`));
      if (r) {
        toast(r.added ? `Added ${r.added} book${r.added === 1 ? "" : "s"} to the series`
          : r.found ? "Nothing missing: the series is complete as far as Hardcover knows" : "Hardcover has no series by this name and author");
        return renderOne(view, state, name);
      }
      btn.disabled = false;
      $("#fill-note", view).textContent = "";
      return;
    }
    const li = e.target.closest("[data-book]");
    if (!li) return;
    const id = Number(li.dataset.book);
    if (e.target.closest("[data-open]")) return openBook(id, state, () => renderOne(view, state, name));
    const wish = e.target.closest("[data-wish]");
    if (wish) {
      wish.disabled = true;
      if (await attempt(() => post(`/api/books/${id}/wish`, {}), "Added to the wishlist")) wish.textContent = "On the wishlist";
      else wish.disabled = false;
      return;
    }
    const add = e.target.closest("[data-queue]");
    if (add && (await attempt(() => post("/api/queue", { book_id: id })))) {
      li.querySelector("[data-status]").innerHTML = `<span class="chip-cat">Nightstand</span>`;
      add.remove();
      toast("Added to your Nightstand", false, { label: "View Nightstand", href: "#/queue" });
    }
  };
}
