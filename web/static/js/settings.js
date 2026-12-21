// ⚙ Settings: everything you can set, in sections so it isn't one long page:
// General (look, notifications), Account (password, family device and PIN) and Connections (Hardcover, Libby,
// Readwise, keys). Your e-reader is on Kindle → Setup; who you are on Family; Admin keeps the technical settings.
import { put } from "./api.js";
import { $, attempt, canManage } from "./ui.js";
import { renderPushCard } from "./push.js";
import { renderSummaryPrefs } from "./summaryprefs.js";
import { renderNoticePrefs } from "./noticeprefs.js";
import { profileExtrasHTML, bindProfileExtras } from "./profileextras.js";
import { familyCardHTML, bindFamilyCard } from "./familysettings.js";
import { deliveryHTML, bindDelivery } from "./kindlesetup.js";
import { renderHardcover } from "./hardcover.js";
import { renderReadwise } from "./readwisecard.js";
import { renderKeys } from "./keyscard.js";
import { renderAgentCard } from "./agentcard.js";
import { renderLibbyCard } from "./libby.js";
import { renderABSCard } from "./absaccount.js";
import { renderDevTab } from "./devsettings.js";
import { tabStrip } from "./tabs.js";
import { renderSharingCard } from "./sharing.js";

const SECTIONS = { general: "General", account: "Account", connections: "Connections", developer: "Report a problem" }; // Kindle & KOReader moved to Kindle → Setup (2.1.88)

// sectionFromHash reads #/settings?s=account.
const sectionFromHash = () => {
  const s = new URLSearchParams(location.hash.split("?")[1] || "").get("s");
  return SECTIONS[s] ? s : "general";
};

function generalHTML(u) {
  return `${profileExtrasHTML(u)}
    ${u.role === "friend" ? deliveryHTML(u) : ""}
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

const connectionsHTML = (u) => `<div id="hardcover-card" class="card space-y-2"></div>${u.role === "friend" ? "" : `<div id="readwise-card" class="card space-y-2"></div>${canManage(u) ? `<div id="agent-card" class="card space-y-2"></div>` : ""}<div id="keys-card" class="card space-y-2"></div>`}<div id="libby-card" class="card space-y-2"></div><div id="abs-card" class="card space-y-2" hidden></div>`;

export async function renderSettings(view, state) {
  const u = state.user;
  if (sectionFromHash() === "general" && location.hash.includes("s=kindle")) return void location.replace("#/kindle?tab=setup"); // old links
  let section = sectionFromHash();
  const draw = () => {
    view.innerHTML = `<h1 class="mb-3 page-title">Settings</h1>
      ${tabStrip({ id: "settings-tabs", attr: "data-section", label: "Settings", active: section, tabs: Object.entries(SECTIONS) })}
      <div class="grid gap-4 lg:grid-cols-2">${{ general: () => generalHTML(u), account: () => accountHTML(u), connections: () => connectionsHTML(u), developer: () => `<div id="dev-tab" class="contents"></div>` }[section]()}</div>`;
    bind();
  };
  const bind = () => {
    if (section === "general") {
      if (u.role === "friend") bindDelivery(view, u);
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
      renderDevTab($("#dev-tab", view), u, { admin: false }); // the logs, bug reports and server tools are in Admin → Server
    } else {
      renderHardcover($("#hardcover-card", view));
      renderLibbyCard($("#libby-card", view));
      if (u.role === "friend") return; // the server refuses a friend the rest
      renderReadwise($("#readwise-card", view));
      if (canManage(u)) renderAgentCard($("#agent-card", view), u); // an AI app's ratings count for the whole family
      renderKeys($("#keys-card", view), state);
      renderABSCard($("#abs-card", view)); // the family's audiobook server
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
