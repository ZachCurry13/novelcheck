// ⚙ Settings: everything you can set, in sections so it isn't one long page:
// General (look, delivery, notifications), Account (password, family device and
// PIN), Kindle & KOReader (sync, the plugin, your e-readers) and Connections
// (Hardcover, Libby).
// Profile keeps who you are; Admin keeps the technical settings.
import { put } from "./api.js";
import { $, esc, attempt, canHere } from "./ui.js";
import { refreshUser } from "./app.js";
import { on, deliveryOptions } from "./modules.js";
import { renderPushCard } from "./push.js";
import { renderSummaryPrefs } from "./summaryprefs.js";
import { renderNoticePrefs } from "./noticeprefs.js";
import { amazonStepsHTML, openKOReaderSetup } from "./delivery.js";
import { profileExtrasHTML, bindProfileExtras } from "./profileextras.js";
import { familyCardHTML, bindFamilyCard } from "./familysettings.js";
import { renderSyncStatus } from "./syncstatus.js";
import { renderPluginCard } from "./pluginmanage.js";
import { renderHardcover } from "./hardcover.js";
import { renderReadwise } from "./readwisecard.js";
import { renderKeys } from "./keyscard.js";
import { renderLibbyCard } from "./libby.js";
import { renderABSCard } from "./absaccount.js";
import { renderDevTab } from "./devsettings.js";
import { tabStrip } from "./tabs.js";
import { renderSharingCard } from "./sharing.js";

const SECTIONS = { general: "General", account: "Account", kindle: "My Kindle & KOReader", connections: "Connections", developer: "Report a problem" };

// sectionFromHash reads #/settings?s=kindle.
const sectionFromHash = (u) => {
  const s = new URLSearchParams(location.hash.split("?")[1] || "").get("s");
  return sectionsFor(u)[s] ? s : "general";
};

// A friend's account has no Kindle sync or family device: no Kindle & KOReader tab.
const sectionsFor = (u) => (u?.role === "friend" ? Object.fromEntries(Object.entries(SECTIONS).filter(([k]) => k !== "kindle")) : SECTIONS);

function generalHTML(u) {
  return `${profileExtrasHTML(u)}
    <form id="delivery" class="card space-y-3${on(u, "queue") ? "" : " module-off"}">
      <h2 class="text-lg font-semibold">"Start Reading" delivery</h2>
      <select name="delivery_method" class="input">${deliveryOptions(u, u.delivery_method)}</select>
      <div><label class="label" for="kindle-email">Send-to-Kindle address</label>
        <input id="kindle-email" name="kindle_email" class="input" placeholder="name@kindle.com"></div>
      <details class="text-xs text-slate-400${on(u, "send_to_kindle") ? "" : " module-off"}"><summary class="cursor-pointer">Books are emailed from
        <b>${esc(u.delivery_from || "the admin's sender address")}</b>. How to approve it on Amazon</summary>
        <div class="mt-2">${amazonStepsHTML(u.delivery_from)}</div></details>
      <button class="btn-primary">Save delivery settings</button>
    </form>
    <div class="card space-y-2 lg:col-span-2"><h2 class="text-lg font-semibold">My Library</h2>
      <p class="text-sm text-slate-400">Which libraries your Library opens with: tick them in the Library's Filters and tap <b>Save these as my default</b>. Which libraries show on your pages at all: the list on the Import page.</p>
      <div class="flex flex-wrap gap-2"><a href="#/library" class="btn-secondary">Open my Library</a><a href="#/import" class="btn-ghost">Libraries on my pages</a></div></div>
    <div id="push-card" class="card space-y-3 lg:col-span-2"></div>
    <div id="notice-card" class="card space-y-3 lg:col-span-2"></div>
    <div id="summary-card" class="card space-y-3 lg:col-span-2"></div>`;
}

const accountHTML = (u) => `<form id="password" class="card space-y-3">
    <h2 class="text-lg font-semibold">Change password</h2>
    <input name="current_password" type="password" required placeholder="Current password" class="input" autocomplete="current-password">
    <input name="new_password" type="password" required minlength="8" placeholder="New password (8+ chars)" class="input" autocomplete="new-password">
    <button class="btn-primary">Update password</button>
  </form>
  ${u.role === "friend" ? "" : `<div id="sharing-card" class="card space-y-3 lg:col-span-2"></div>
  ${familyCardHTML(u)}`}`;

// Every e-reader tool in one place: the plugin and the Kindle app (downloads, your e-readers, matching, books that
// left), the Kindle remote (yours or a family member's), for admins the unknown Kindle books and backups, reading
// sync, and last the manual KOReader setup for those without the plugin.
function kindleHTML(u) {
  const off = on(u, "koreader") ? "" : " module-off";
  return `<div id="plugin-card" class="card space-y-2${off}"></div>
    <div class="card space-y-2${off}"><details id="remote-card"><summary class="cursor-pointer text-lg font-semibold">Kindle remote: tell an e-reader what to do</summary>
      <p class="mt-1 text-sm text-slate-400">Runs on the e-reader at its next sync. Parents can pick a family member's.</p><div id="remote-body" class="mt-2 text-sm text-slate-300"></div></details></div>
    <div id="sync-card" class="card space-y-2${off}"></div>
    <div class="card space-y-2${off}"><details><summary class="cursor-pointer text-lg font-semibold">Without the plugin: manual KOReader setup</summary>
      <p class="mt-1 text-sm text-slate-400">The catalog address, QR code and reading-sync steps, for a phone or an e-reader without the plugin. With the plugin, <b>NovelCheck → Settings → Set up</b> does all of it.</p>
      <button type="button" id="ko-setup" class="btn-secondary mt-2">Open KOReader setup</button></details></div>`;
}

const connectionsHTML = () => `<div id="hardcover-card" class="card space-y-2"></div><div id="readwise-card" class="card space-y-2"></div><div id="keys-card" class="card space-y-2"></div><div id="libby-card" class="card space-y-2"></div><div id="abs-card" class="card space-y-2" hidden></div>`;

export async function renderSettings(view, state) {
  const u = state.user;
  let section = sectionFromHash(u);
  const draw = () => {
    view.innerHTML = `<h1 class="mb-3 page-title">Settings</h1>
      ${tabStrip({ id: "settings-tabs", attr: "data-section", label: "Settings", active: section, tabs: Object.entries(sectionsFor(u)) })}
      <div class="grid gap-4 lg:grid-cols-2">${{ general: () => generalHTML(u), account: () => accountHTML(u), kindle: () => kindleHTML(u), connections: connectionsHTML, developer: () => `<div id="dev-tab" class="contents"></div>` }[section]()}</div>`;
    bind();
  };
  const bind = () => {
    if (section === "general") {
      const dform = $("#delivery", view);
      dform.kindle_email.value = u.kindle_email;
      dform.addEventListener("submit", async (e) => {
        e.preventDefault();
        const ok = await attempt(() => put("/api/me/delivery", {
          delivery_method: dform.delivery_method.value,
          kindle_email: dform.kindle_email.value.trim(),
        }), "Delivery settings saved");
        if (ok) await refreshUser();
      });
      bindProfileExtras(view, u);
      renderPushCard($("#push-card", view), u);
      renderNoticePrefs($("#notice-card", view), u);
      renderSummaryPrefs($("#summary-card", view));
    } else if (section === "account") {
      if (u.role !== "friend") {
        renderSharingCard($("#sharing-card", view), u);
        bindFamilyCard(view, draw);
      }
      $("#password", view).addEventListener("submit", async (e) => {
        e.preventDefault();
        const ok = await attempt(() => put("/api/me/password", Object.fromEntries(new FormData(e.target))), "Password updated");
        if (ok) e.target.reset();
      });
    } else if (section === "developer") {
      renderDevTab($("#dev-tab", view), u, { admin: false }); // the logs, bug reports and server tools are in Admin → System
    } else if (section === "kindle") {
      $("#ko-setup", view).addEventListener("click", () => openKOReaderSetup());
      if (on(u, "koreader")) {
        renderSyncStatus($("#sync-card", view));
        renderPluginCard($("#plugin-card", view));
        $("#remote-card", view)?.addEventListener("toggle", (e) => {
          if (e.target.open) import("./kindletasks.js").then((m) => m.renderKindleTasks($("#remote-body", view)));
        });
      }
    } else {
      renderHardcover($("#hardcover-card", view));
      renderReadwise($("#readwise-card", view));
      renderKeys($("#keys-card", view));
      renderLibbyCard($("#libby-card", view));
      if (u.role !== "friend") renderABSCard($("#abs-card", view)); // the family's audiobook server
    }
  };
  view.onclick = (e) => {
    const k = e.target.closest("[data-section]")?.dataset.section;
    if (!k || k === section) return;
    section = k;
    history.pushState(null, "", `#/settings?s=${k}`); // shareable, without reloading the page; Back returns to the last section
    draw();
  };
  draw();
}
