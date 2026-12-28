// Kindle → Setup → Xteink app: NovelCheck for an Xteink reader (xteink-app/) as one file made for one person, how to put it
// on the reader, what then happens by itself, and the reader's own sync for highlights, bookmarks and a second e-reader. A
// kid's setup shows the same (delivery.js). The names in bold are the ones the reader shows.
import { get } from "./api.js";
import { esc } from "./ui.js";
import { copyText } from "./copy.js";
import { bindAppName } from "./pluginmanage.js";

const copyRow = (label, value, note = "") => `<li>${label}: <code class="break-all rounded bg-slate-900 px-2 py-0.5 text-xs">${esc(value)}</code>${note}
    <button type="button" data-xt-copy="${esc(value)}" class="btn-ghost py-0.5 text-xs">Copy</button></li>`;

// ownSync is the reader's own reading sync, which no app can start or set up.
const ownSync = (sync) => `<details class="rounded bg-slate-800/60 p-2"><summary class="cursor-pointer font-semibold">Highlights, bookmarks and a second e-reader</summary>
      <p class="mt-2 text-slate-300">These travel with the reader's own sync. It runs by itself only while you read with Wi-Fi on, and an app can't start it. Set it up once on the reader, under <b>Settings → Network → KOReader progress sync</b>:</p>
      <ul class="mt-1 list-disc space-y-1 pl-5 text-slate-300">
        ${copyRow("Server", location.origin + sync.path)}
        ${copyRow("User name", sync.username)}
        ${copyRow("Password", sync.code, " (the sync code)")}
        <li><b>Sync options</b>: Auto sync reading progress <b>On</b>, Book matching <b>Content</b>, then <b>Save options</b>.</li>
        <li><b>CrossPoint extras</b>: Server type <b>CrossPoint Sync</b>; switch on <b>Sync reading stats</b>, <b>Upload clippings</b> and <b>Sync bookmarks</b>, then <b>Save options</b>. Firmware without these extras syncs only the page.</li>
      </ul>
      <p class="mt-2 text-xs text-slate-400">The sync knows a book by its file, so use the copy you downloaded from NovelCheck on every e-reader. The app shows these steps too, under <b>More → Reading place</b>.</p></details>`;

// xteinkHTML: url is the app for that person, sync their name and sync code ({username, code, path}).
export const xteinkHTML = (url, sync) => `<div data-app class="space-y-2 text-sm">
    <p class="text-slate-400">For an Xteink whose own firmware has <b>Ink App</b> in its menu, like the X4 Pro. Nothing on the reader is replaced. Browse, check the spice level, download, give stars, keep your place, reading time and passages in NovelCheck, and back up.</p>
    <label class="block text-xs text-slate-400">Name of this reader
      <input data-app-name class="input mt-1" maxlength="40" placeholder="Sam's Xteink"></label>
    <a href="${esc(url)}" data-app-zip download class="btn-primary inline-flex">⬇ Download the Xteink app</a>
    <p class="text-xs text-slate-500">Already connected to this account; nothing to type on the reader. Keep the file private: it holds the sign-in.</p>
    <ol class="list-decimal space-y-1 pl-5 text-slate-300">
      <li>Connect the reader to a computer by USB, or put its memory card in the computer. Copy the file to the top of the card, not into a folder, and eject it.</li>
      <li>On the reader, open <b>All Files</b>, set the filter to <b>All</b>, tap the <b>NovelCheck</b> file, then <b>OK</b>.</li>
      <li>Open <b>NovelCheck</b> under <b>Ink App</b> in the reader's menu. It asks about the sleep screen: tap <b>Use it</b>, then <b>OK</b> when the reader asks as well.</li>
      <li>In the reader's own <b>Settings → Display</b>, set <b>Off wallpaper</b> to <b>Default</b>, or that sleep screen never shows.</li>
    </ol>
    <h3 class="label">What then happens by itself</h3>
    <ul class="list-disc space-y-1 pl-5 text-slate-300">
      <li><b>Each time the reader goes to sleep</b> it shows your book's cover and place. A few minutes later, if it still sleeps, it sends the place, your reading time and the passages you picked to NovelCheck. To pick one, mark text in a book and tap <b>To NovelCheck</b>.</li>
      <li><b>Each time NovelCheck opens there</b> it also reports the reader's books, fetches what you sent it, backs up once a day, and gets its own new version, which a button on its first screen installs.</li>
      <li><b>The backup</b> holds what is in the reader's shared folders (Documents, Downloads, Public, Pushed Books, pictures, music, fonts), the app's settings, your reading history and the list of books from NovelCheck. After a reset, the app asks whether to bring it all back. No app can reach other folders of the card or the reader's own settings.</li>
      <li><b>When something goes wrong</b> it tells this NovelCheck: what it was doing, its last steps (they can name books) and the firmware, never the sign-in. An admin finds it under <b>Admin → Server → Switches</b>, in Diagnostics and bug reports. <b>More → Settings → Something not working?</b> in the app tests the reader and sends the result.</li>
    </ul>
    <p class="text-xs text-slate-500">If the reader does not wake up, hold its power button for about ten seconds, let go, then turn it on again. <b>More → Settings → NovelCheck as sleep screen</b> in the app switches the sleep screen off.</p>
    <p class="text-xs text-slate-500">An app on this reader runs only while it is open or shown as the sleep screen. If it should also open after every book, there is <b>More → Settings → NovelCheck as home screen</b>: the reader then starts in NovelCheck, and the three lines in its top corner open the reader's own menu. The reader opens EPUB and TXT books, not PDF, MOBI or AZW3.</p>
    ${sync ? ownSync(sync) : ""}</div>`;

export function bindXteink(root) {
  bindAppName(root);
  root.querySelectorAll("[data-xt-copy]").forEach((b) => (b.onclick = () => copyText(b.dataset.xtCopy)));
}

export async function renderXteinkCard(host) {
  const sync = await get("/api/me/kosync").catch(() => null);
  host.innerHTML = `<h2 class="text-lg font-semibold">Xteink app</h2>${xteinkHTML("/api/me/xteink-app.xtapp", sync)}`;
  bindXteink(host);
}
