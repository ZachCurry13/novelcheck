// Profile: the KOReader plugin, the Kindle app and your e-readers. Download the plugin already
// connected to your account, see each device that reported, which plugin
// version it runs, and when the plugin there is out of date.
import { get, put } from "./api.js";
import { esc, attempt } from "./ui.js";
import { ago } from "./progress.js";
import { openKindleBooks } from "./kindlebooks.js";
import { renderLeftBooks } from "./leftbooks.js";
import { devicesHTML, bindDevices, kindOf, versionOf, KIND_NAME } from "./kindlegroups.js";

// semverLess says whether version a is older than b ("1.2.0" < "1.10.0").
export function older(a, b) {
  const x = String(a || "0").split(".").map(Number), y = String(b || "0").split(".").map(Number);
  for (let i = 0; i < 3; i++) {
    if ((x[i] || 0) !== (y[i] || 0)) return (x[i] || 0) < (y[i] || 0);
  }
  return false;
}

// pluginStepsHTML is the install steps with a download button for zipUrl.
export function pluginStepsHTML(zipUrl, latest) {
  return `<a href="${esc(zipUrl)}" download class="btn-primary inline-flex">⬇ Download the plugin${latest ? ` (${esc(latest)})` : ""}</a>
    <p class="text-xs text-slate-500">Already connected to your account; nothing to type on the e-reader. Keep the file private.</p>
    <ol class="list-decimal space-y-1 pl-5 text-sm text-slate-300">
      <li>Unzip it, and connect the e-reader to the computer by USB.</li>
      <li>Copy the <b>novelcheck.koplugin</b> folder into <b>koreader/plugins/</b> on the e-reader (replace the old one when updating).</li>
      <li>Restart KOReader. It offers <b>Set up NovelCheck sync?</b>: tap <b>Set up</b>. That connects progress sync and reading statistics for you (no WebDAV or catalog to add by hand) and asks to restart once more. You find the same button later under <b>NovelCheck's icon → More → Settings → Set up</b>.</li>
    </ol>`;
}

// whichHTML says when to use the KOReader plugin, the Kindle app, or both, and that an Xteink has an app of its own.
export const whichHTML = `<div class="space-y-1 rounded bg-slate-800/60 p-2 text-sm text-slate-300"><p class="font-medium">Plugin or app?</p>
    <ul class="list-disc space-y-1 pl-5">
      <li><b>KOReader plugin:</b> the Kindle reads in KOReader. Does the most: Nightstand downloads, reading progress and stats, highlights, stars at the end of a book, backups and tidying.</li>
      <li><b>Kindle app:</b> a jailbroken Kindle with KindleForge and no KOReader, reading in Amazon's own reader. Browse, check the spice level, download (as AZW3), and send NovelCheck the Kindle's books (Amazon store books too), how far you are, and your highlights.</li>
      <li><b>Both:</b> KOReader is installed but some books are read in Amazon's reader (store or Kindle Unlimited books). The plugin covers KOReader; the app reports the store books and puts books in Amazon's library.</li>
      <li><b>Xteink:</b> it has its own app; see <b>Xteink app</b>.</li>
    </ul></div>`;

// kindleAppHTML offers the Kindle app (kindle-app/) set up for the person zipUrl belongs to. Naming the Kindle
// ("Sam Paperwhite", the name its KOReader plugin uses) lets NovelCheck see the app and the plugin as one Kindle.
export const kindleAppHTML = (zipUrl) => `<div data-app class="space-y-2 border-t border-slate-800 pt-2 text-sm"><p class="font-semibold">Kindle app (no KOReader)</p>
    <label class="block text-xs text-slate-400">Name of this Kindle (the same name as its KOReader plugin, if it has one)
      <input data-app-name class="input mt-1" maxlength="40" placeholder="Sam Paperwhite"></label>
    <a href="${esc(zipUrl)}" data-app-zip download class="btn-primary inline-flex">⬇ Download the Kindle app</a>
    <p class="text-xs text-slate-500">Already connected to this account; nothing to type on the Kindle. Keep the file private.</p>
    <ol class="list-decimal space-y-1 pl-5 text-slate-300">
      <li>Connect the Kindle to the computer by USB and unzip the file onto it, merging the <b>documents</b> and <b>extensions</b> folders.</li>
      <li>Eject the Kindle. <b>NovelCheck</b> shows in its library: tap it. It updates itself from then on.</li>
      <li>If downloads say they need KindleForge's helper, open KindleForge once, then NovelCheck again.</li>
      <li>Something not working? In the app, <b>More → Settings → Something not working?</b> tests the Kindle and sends the result to NovelCheck's bug log.</li>
    </ol></div>`;

export async function renderPluginCard(host) {
  const s = await get("/api/me/reading-sync").catch(() => null);
  if (!s) return;
  const devices = s.devices || [];
  const newest = { plugin: s.plugin_latest, app: s.app_latest, xteink: s.xteink_latest };
  const how = { plugin: "It fetches updates by itself and starts with them the next time KOReader starts. A plugin before 1.84.0: More > Settings > Update, once", app: "Open NovelCheck on the Kindle: it updates when it opens (an app before 1.3.2 shows an Update button to tap once)", xteink: "Open NovelCheck on the reader and let it sync, then tap the button to install it" };
  const badge = (d) => {
    const k = kindOf(d), v = versionOf(d), name = k === "plugin" ? "plugin" : KIND_NAME[k];
    if (!v) return `<span class="chip-pending">plugin before 1.38</span>`;
    return older(v, newest[k]) ? `<span class="chip-wait" title="${how[k]}">${name} ${esc(v)}: update to ${esc(newest[k])}</span>` : `<span class="chip-none">${name} ${esc(v)}</span>`;
  };
  host.innerHTML = `<h2 class="text-lg font-semibold">KOReader plugin and Kindle app</h2>
    <p class="text-sm text-slate-400">Nightstand on your e-reader, one-tap downloads, a list of what's on it with delete, and reports back to NovelCheck.</p>
    ${whichHTML}
    ${pluginStepsHTML("/api/me/koplugin.zip", s.plugin_latest)}
    ${kindleAppHTML("/api/me/kindle-app.zip")}
    <label class="toggle min-h-[2.5rem] text-sm"><input type="checkbox" data-autoadd ${s.kindle_autoadd ? "checked" : ""}> Add the books on my e-reader to your Nightstand (started ones show as Currently reading)</label>
    <button type="button" data-match class="btn-secondary w-full text-sm">Match books on my e-readers${s.kindle_attention ? ` (${s.kindle_attention} to look at)` : ""}</button>
    <div class="space-y-1 border-t border-slate-800 pt-2 text-sm"><p class="label">Your e-readers</p>
      <div data-devices>${devicesHTML(devices, s.links || {}, badge)}</div></div>
    <div data-left-books></div>`;
  renderLeftBooks(host.querySelector("[data-left-books]"));
  bindDevices(host.querySelector("[data-devices]"), devices, s.links || {}, () => renderPluginCard(host));
  bindAppName(host);
  host.querySelector("[data-match]").onclick = () => openKindleBooks(() => renderPluginCard(host));
  host.querySelector("[data-autoadd]").onchange = (e) => attempt(() => put("/api/me/kindle-autoadd", { enabled: e.target.checked }), e.target.checked ? "Books on your e-reader will join your Nightstand" : "Switched off");
}

// bindAppName puts the typed name of the e-reader into the app download's address, in each [data-app] part.
export function bindAppName(root) {
  root.querySelectorAll("[data-app]").forEach((part) => {
    const input = part.querySelector("[data-app-name]"), a = part.querySelector("[data-app-zip]");
    const base = a.getAttribute("href").split("?")[0];
    input.oninput = () => a.setAttribute("href", input.value.trim() ? `${base}?name=${encodeURIComponent(input.value.trim())}` : base);
  });
}
