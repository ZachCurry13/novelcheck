// Kindle → Setup → Xteink app: NovelCheck for an Xteink reader (xteink-app/) as one file made for one person, how to put it
// on the reader, and the reader's own sync for the page, highlights and bookmarks. A kid's setup shows the same (delivery.js).
import { get } from "./api.js";
import { esc } from "./ui.js";
import { copyText } from "./copy.js";
import { bindAppName } from "./pluginmanage.js";

// xteinkHTML: url is the app for that person, sync their name and sync code ({username, code, path}).
export const xteinkHTML = (url, sync) => `<div data-app class="space-y-2 text-sm">
    <p class="text-slate-400">For an Xteink whose own firmware has <b>Ink App</b> in its menu, like the X4 Pro. Nothing on the reader is replaced. Browse, check the spice level, download, give stars, send your reading time and back up.</p>
    <label class="block text-xs text-slate-400">Name of this reader
      <input data-app-name class="input mt-1" maxlength="40" placeholder="Sam's Xteink"></label>
    <a href="${esc(url)}" data-app-zip download class="btn-primary inline-flex">⬇ Download the Xteink app</a>
    <p class="text-xs text-slate-500">Already connected to this account; nothing to type on the reader. Keep the file private: it holds the sign-in.</p>
    <ol class="list-decimal space-y-1 pl-5 text-slate-300">
      <li>Connect the reader to a computer by USB, or put its memory card in the computer. Copy the file to the top of the card, not into a folder, and eject it.</li>
      <li>On the reader, open <b>All Files</b>, set the filter to <b>All</b>, tap the <b>NovelCheck</b> file, then <b>OK</b>.</li>
      <li>Open <b>NovelCheck</b> under <b>Ink App</b> in the reader's menu.</li>
      <li>It syncs while it is open. To make that happen after every book, tap <b>More → Settings → NovelCheck as home screen</b> in the app.</li>
      <li>When something goes wrong, the app tells this NovelCheck by itself: what it was doing, its last steps (they can name books) and the firmware, never the sign-in. An admin finds it under <b>Admin → Server → Switches</b>, in Diagnostics and bug reports. <b>More → Settings → Something not working?</b> in the app also tests the reader and sends the result.</li>
    </ol>
    <p class="text-xs text-slate-500">The reader opens EPUB and TXT books, not PDF, MOBI or AZW3. A new version of the app comes with a sync; tap the button on its first screen to install it.</p>
    ${sync ? `<details class="rounded bg-slate-800/60 p-2"><summary class="cursor-pointer font-semibold">Your page, highlights and bookmarks</summary>
      <p class="mt-2 text-slate-300">These travel with the reader's own sync, not with the app. On the reader, open <b>Settings → Network → KOReader progress sync</b> and fill in:</p>
      <ul class="mt-1 list-disc space-y-1 pl-5 text-slate-300">
        <li>Server: <code class="break-all rounded bg-slate-900 px-2 py-0.5 text-xs">${esc(location.origin + sync.path)}</code> <button type="button" data-xt-copy="${esc(location.origin + sync.path)}" class="btn-ghost py-0.5 text-xs">Copy</button></li>
        <li>User name: <code class="rounded bg-slate-900 px-2 py-0.5">${esc(sync.username)}</code></li>
        <li>Password: <code class="rounded bg-slate-900 px-2 py-0.5">${esc(sync.code)}</code> (the sync code)</li>
      </ul>
      <p class="mt-2 text-slate-300">Then, under <b>CrossPoint extras</b>, set the server type to <b>CrossPoint Sync</b>, switch on <b>Sync reading stats</b>, <b>Upload clippings</b> and <b>Sync bookmarks</b>, and tap <b>Save options</b>. Firmware without these extras syncs the page only.</p>
      <p class="mt-2 text-xs text-slate-400">The sync knows a book by its file, so use the copy you downloaded from NovelCheck on every e-reader. The app shows these steps too, under <b>More → Reading place</b>.</p></details>` : ""}</div>`;

export function bindXteink(root) {
  bindAppName(root);
  root.querySelectorAll("[data-xt-copy]").forEach((b) => (b.onclick = () => copyText(b.dataset.xtCopy)));
}

export async function renderXteinkCard(host) {
  const sync = await get("/api/me/kosync").catch(() => null);
  host.innerHTML = `<h2 class="text-lg font-semibold">Xteink app</h2>${xteinkHTML("/api/me/xteink-app.xtapp", sync)}`;
  bindXteink(host);
}
