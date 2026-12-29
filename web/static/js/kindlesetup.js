// Kindle → Setup (2.1.88; it was Settings → My Kindle & KOReader, plus the delivery card from Settings → General):
// how books reach your e-reader, the KOReader plugin, the Xteink app, reading sync and the manual KOReader steps. A friend's account
// has no Kindle page, so Settings → General still shows the delivery card for a friend (deliveryHTML, bindDelivery).
import { put } from "./api.js";
import { $, esc, attempt } from "./ui.js";
import { refreshUser } from "./app.js";
import { on, deliveryOptions } from "./modules.js";
import { amazonStepsHTML, openKOReaderSetup } from "./delivery.js";
import { renderSyncStatus } from "./syncstatus.js";
import { renderPluginCard } from "./pluginmanage.js";
import { renderXteinkCard } from "./xteinksetup.js";
import { tabStrip } from "./tabs.js";

export const kindleTabsHTML = (active) => tabStrip({ id: "kindle-tabs", label: "Kindle", active, tabs: [["books", "Books", "#/kindle", false], ["setup", "Setup", "#/kindle?tab=setup", false]] });

export const deliveryHTML = (u) => `<form id="delivery" class="card space-y-3${on(u, "queue") ? "" : " module-off"}">
    <h2 class="text-lg font-semibold">"Start Reading" delivery</h2>
    <select name="delivery_method" class="input">${deliveryOptions(u, u.delivery_method)}</select>
    <div><label class="label" for="kindle-email">Send-to-Kindle address</label>
      <input id="kindle-email" name="kindle_email" class="input" placeholder="name@kindle.com"></div>
    <details class="text-xs text-slate-400${on(u, "send_to_kindle") ? "" : " module-off"}"><summary class="cursor-pointer">Books are emailed from
      <b>${esc(u.delivery_from || "the admin's sender address")}</b>. How to approve it on Amazon</summary>
      <div class="mt-2">${amazonStepsHTML(u.delivery_from)}</div></details>
    <button class="btn-primary">Save delivery settings</button>
  </form>`;

export function bindDelivery(host, u) {
  const dform = $("#delivery", host);
  dform.kindle_email.value = u.kindle_email;
  dform.addEventListener("submit", async (e) => {
    e.preventDefault();
    const ok = await attempt(() => put("/api/me/delivery", {
      delivery_method: dform.delivery_method.value,
      kindle_email: dform.kindle_email.value.trim(),
    }), "Delivery settings saved");
    if (ok) await refreshUser();
  });
}

export function renderKindleSetup(view, state) {
  const u = state.user;
  const off = on(u, "koreader") ? "" : " module-off";
  view.innerHTML = `${kindleTabsHTML("setup")}<h1 class="page-title mb-3">Kindle setup</h1>
    <div class="grid gap-4 lg:grid-cols-2">
      ${deliveryHTML(u)}
      <div id="plugin-card" class="card space-y-2${off}"></div>
      <div id="xteink-card" class="card space-y-2${off}"></div>
      <div id="sync-card" class="card space-y-2${off}"></div>
      <div class="card space-y-2${off}"><details><summary class="cursor-pointer text-lg font-semibold">Without the plugin: manual KOReader setup</summary>
        <p class="mt-1 text-sm text-slate-400">The catalog address, QR code and reading-sync steps, for a phone or an e-reader without the plugin. With the plugin, <b>NovelCheck's icon → More → Settings → Set up</b> does all of it.</p>
        <button type="button" id="ko-setup" class="btn-secondary mt-2">Open KOReader setup</button></details></div>
    </div>`;
  bindDelivery(view, u);
  $("#ko-setup", view).addEventListener("click", () => openKOReaderSetup());
  if (on(u, "koreader")) {
    renderSyncStatus($("#sync-card", view));
    renderPluginCard($("#plugin-card", view));
    renderXteinkCard($("#xteink-card", view));
  }
}
