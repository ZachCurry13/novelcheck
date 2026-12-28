// Admin → E-readers & Delivery, for admins with the library area: the books from the e-readers' backups that the library doesn't
// have (added to Calibre by themselves, or waiting for you) and the backups (download as ZIP, or file by file).
import { get, post } from "./api.js";
import { esc, attempt } from "./ui.js";

export const kindleAdminHTML = `<div class="card space-y-2"><details id="ka-unknown"><summary class="cursor-pointer text-lg font-semibold">Books on e-readers that the library doesn't have</summary>
      <div id="ka-unknown-body" class="mt-2 text-sm text-slate-300"></div></details></div>
    <div class="card space-y-2"><details id="ka-copies"><summary class="cursor-pointer text-lg font-semibold">E-reader backups</summary>
      <div id="ka-copies-body" class="mt-2 text-sm text-slate-300"></div></details></div>`;

export function bindKindleAdmin(host) {
  host.querySelector("#ka-unknown").addEventListener("toggle", async (e) => {
    if (!e.target.open) return;
    const body = host.querySelector("#ka-unknown-body");
    const load = async () => {
      const r = await get("/api/admin/kindle-unknown").catch(() => null);
      if (!r) { body.textContent = "Couldn't load that just now."; return; }
      const going = r.books.filter((b) => b.adding).length, waiting = r.books.filter((b) => !b.adding);
      body.innerHTML = `${r.calibre ? `<label class="toggle"><input type="checkbox" data-ku-auto ${r.auto ? "checked" : ""}> When a backup finds a book the library doesn't have, add it to Calibre by itself (as EPUB where Calibre can make one)</label>`
          : `<p>Connect the Calibre Content server (Calibre Library, on this page) and they go into the library by themselves.</p>`}
        ${going ? `<p class="mt-2">${going} on the way into Calibre.</p>` : ""}
        ${!waiting.length ? `<p class="mt-2">Nothing waiting for you.</p>` : `<p class="my-2">These wait for you. Tick the ones to add; leave out any the library has under another name.</p>
        <label class="toggle"><input type="checkbox" data-ku-all> Tick all ${waiting.length}</label>
        <ul class="max-h-96 divide-y divide-slate-800 overflow-auto">${waiting.map((b) => `<li><label class="flex items-center gap-2 py-1.5"><input type="checkbox" data-ku="${b.id}">
          <span class="min-w-0"><span class="block break-words">${esc(b.title || b.filename)}${b.author ? ` <span class="text-slate-400">· ${esc(b.author)}</span>` : ""}</span>
          ${b.why ? `<span class="block break-words text-xs text-amber-300">Not added: ${esc(b.why)}.</span>` : ""}
          <span class="block break-words text-xs text-slate-500">${esc(b.person)} · ${esc(b.device)} · ${esc(b.path)}</span></span></label></li>`).join("")}</ul>
        <p class="mt-2 flex flex-wrap gap-2"><button type="button" data-ku-add class="btn-secondary py-1 text-sm">Add the ticked books</button>
        <button type="button" data-ku-drop class="btn-ghost py-1 text-sm">Leave the ticked ones out (don't ask again)</button></p>`}`;
      body.onchange = (ev) => {
        if (ev.target.matches("[data-ku-auto]")) attempt(() => post("/api/admin/kindle-unknown", { auto: ev.target.checked }), "Saved");
        if (ev.target.matches("[data-ku-all]")) body.querySelectorAll("[data-ku]").forEach((c) => { c.checked = ev.target.checked; });
      };
      body.onclick = async (ev) => {
        const add = ev.target.closest("[data-ku-add]"), drop = ev.target.closest("[data-ku-drop]");
        if (!add && !drop) return;
        const ids = [...body.querySelectorAll("[data-ku]:checked")].map((c) => Number(c.dataset.ku));
        if (!ids.length) return;
        await attempt(() => post("/api/admin/kindle-unknown", add ? { add: ids } : { drop: ids }), add ? "Added" : "Left out");
        load();
      };
    };
    load();
  });
  host.querySelector("#ka-copies").addEventListener("toggle", async (e) => {
    if (!e.target.open) return;
    const body = host.querySelector("#ka-copies-body");
    const r = await get("/api/admin/kindle-backup").catch(() => null);
    const mb = (b) => (b >= 1e9 ? `${(b / 1e9).toFixed(1)} GB` : `${Math.max(1, Math.round(b / 1e6))} MB`);
    const q = (d) => `user=${encodeURIComponent(d.user)}&device=${encodeURIComponent(d.name)}`;
    const count = (d) => r.devices.filter((x) => x.user === d.user && x.kindle === d.kindle).length;
    const grouped = (d) => count(d) > 1;
    const head = (d, i) => (grouped(d) && !(i > 0 && r.devices[i - 1].user === d.user && r.devices[i - 1].kindle === d.kindle) ? `<p class="mb-1 font-semibold text-slate-200">${esc(d.kindle)} (app and plugin, one Kindle)</p>` : "");
    body.innerHTML = !r ? "Couldn't load that just now." : !r.devices.length ? "Nothing copied yet. Back up an e-reader from the Kindle remote."
      : `${r.devices.map((d, i) => `${head(d, i)}<div class="mb-3 ${grouped(d) ? "ml-4" : ""}"><p><b>${esc(d.name)}</b>${d.name === d.kindle ? "" : ` <span class="text-xs text-slate-400">(the same Kindle)</span>`}: ${d.files} file${d.files === 1 ? "" : "s"}, ${mb(d.bytes)}.${d.library ? ` ${d.library} book${d.library === 1 ? " is" : "s are"} in the library, so the backup only notes them.` : ""}</p>
          ${d.maybe ? `<p class="text-xs text-amber-300">This looks like the same Kindle as ${esc(d.maybe)}. Link them (Kindle → Setup, "Same Kindle as…") and Tidy backups drops the doubled files.</p>` : ""}
          <p class="mt-1 flex flex-wrap gap-2">${[["all", "Everything"], ["apps", "Apps and settings"], ["books", "All books"], ["drm", "DRM books"]].map(([p, l]) =>
            `<a class="${p === "all" ? "btn-secondary" : "btn-ghost"} py-1 text-sm" href="/api/admin/kindle-backup/zip?${q(d)}&part=${p}">⬇ ${l} (ZIP)</a>`).join("")}
          <button type="button" data-kb-list="${i}" class="btn-ghost py-1 text-sm">Show the files</button></p><div data-kb-files="${i}" class="mt-2"></div></div>`).join("")}
        <p class="mt-2 text-xs text-slate-400">Saved as-is in the <b>${esc(r.folder)}</b>. 🔒 books open only on a device with your Kindle account; 📚 books come from the library.</p>`;
    body.onclick = async (ev) => {
      const b = ev.target.closest("[data-kb-list]");
      if (!b) return;
      const d = r.devices[Number(b.dataset.kbList)], box = body.querySelector(`[data-kb-files="${b.dataset.kbList}"]`);
      box.textContent = "Loading…";
      const l = await get(`/api/admin/kindle-backup/files?${q(d)}`).catch(() => null);
      box.innerHTML = !l ? "Couldn't load that just now." : `<ul class="max-h-80 divide-y divide-slate-800 overflow-auto text-xs">${l.files.map((f) =>
        `<li class="flex items-center justify-between gap-2 py-1"><span class="min-w-0 break-words">${f.locked ? "🔒 " : ""}${f.library ? "📚 " : ""}${esc(f.path)}</span>
          <a class="shrink-0 underline" href="/api/admin/kindle-backup/file?${q(d)}&path=${encodeURIComponent(f.path)}">${mb(f.size)} ⬇</a></li>`).join("")}</ul>`;
    };
  });
}
