// Free books: the catalogs an admin adds (OPDS: Standard Ebooks, a library's, a friend's Calibre-Web). Shown at the bottom of the page.
import { get, put } from "./api.js";
import { esc, attempt } from "./ui.js";

export async function catalogEditor(host, onChange) {
  const d = await attempt(() => get("/api/admin/free-catalogs"));
  if (!d) return;
  let list = d.catalogs;
  const draw = () => {
    host.innerHTML = `<details class="card mt-6"><summary class="cursor-pointer font-semibold">Other catalogs (admin)</summary>
      <p class="mt-2 text-sm text-slate-400">Add an OPDS catalog (for example Standard Ebooks: https://standardebooks.org/feeds/opds) and everyone can search it here. A password stays on the server. Only books from that catalog's own site are fetched. Add catalogs of books that are free to share (public domain or openly licensed).</p>
      <ul class="mt-2 space-y-1 text-sm">${list.map((c, i) => `<li class="flex items-center justify-between gap-2"><span class="min-w-0 truncate"><b>${esc(c.name)}</b> <span class="text-slate-400">${esc(c.url)}</span>${c.auto ? ` <span class="chip-none">searched for wishes</span>` : ""}</span><button type="button" data-rm="${i}" class="btn-ghost py-0.5 text-xs">Remove</button></li>`).join("") || `<li class="text-slate-400">None yet.</li>`}</ul>
      <div class="mt-3 grid gap-2 sm:grid-cols-2"><input id="fc-name" class="input" placeholder="Name" maxlength="40"><input id="fc-url" class="input" placeholder="https://…/opds" maxlength="300">
      <input id="fc-user" class="input" placeholder="User (if it needs one)" maxlength="80" autocomplete="off"><input id="fc-pass" type="password" class="input" placeholder="Password" maxlength="120" autocomplete="new-password"></div>
      <label class="mt-2 flex items-center gap-2 text-sm"><input type="checkbox" id="fc-auto" checked> Search it by itself: when someone wishes for a book or checks one, and a free copy found here is added to the library for the wish</label>
      <button type="button" id="fc-add" class="btn-secondary mt-2 py-1 text-sm">Add the catalog</button></details>`;
  };
  const save = async (next) => {
    const r = await attempt(() => put("/api/admin/free-catalogs", { catalogs: next }), "Saved");
    if (r) { list = r.catalogs; draw(); onChange(); }
  };
  host.onclick = (e) => {
    const rm = e.target.closest("[data-rm]");
    if (rm) return save(list.filter((_, i) => i !== Number(rm.dataset.rm)).map(({ has_pass, ...c }) => c));
    if (!e.target.closest("#fc-add")) return;
    const v = (id) => host.querySelector(id).value.trim();
    save([...list.map(({ has_pass, ...c }) => c), { name: v("#fc-name"), url: v("#fc-url"), user: v("#fc-user"), pass: host.querySelector("#fc-pass").value, auto: host.querySelector("#fc-auto").checked }]);
  };
  draw();
}
