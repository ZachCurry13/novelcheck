// Admin control panel in tabs: AI & Scans, People & Rules, Library cleanup, Delivery &
// Services, System. Each tab shows only its own notices; the others carry a count on their tab. Editors see the first two, without technical
// settings, secrets, backups or the destructive queue wipe. Admins other than
// the main admin see what their areas cover (the main admin gives areas).
import { once } from "./inflight.js";
import { get, post } from "./api.js";
import { $, $$, esc, attempt, toast, fmtNum, fmtMoney, can } from "./ui.js";
import { renderUsers } from "./users.js";
import { renderCalibrePicker } from "./calibrepicker.js";
import { renderRemoteAccess } from "./remoteaccess.js";
import { renderCalibreServer } from "./calibreserver.js";
import { renderErrors } from "./errors.js";
import { kindleAdminHTML, bindKindleAdmin } from "./kindleadmin.js";
import { on } from "./modules.js";
import { renderFlagsAdmin } from "./customflags.js";
import { renderSettingsTab } from "./adminsettings.js";
import { renderStats, perBookCost } from "./adminstats.js";
import { adminNavHTML, markAdminSection, tabsFor } from "./adminnav.js";
import { AREA_NAMES } from "./adminaccess.js";

const TABS = [["ai", "AI & Scans"], ["users", "People & Rules"], ["cleanup", "Library"], ["delivery", "E-readers & Delivery"], ["system", "System"]];

// The open tab lives in the address (#/admin?tab=users) so a reload keeps it.
const tabFromHash = () => new URLSearchParams(location.hash.split("?")[1] || "").get("tab");

export async function renderAdmin(view, state) {
  const u = state.user;
  const isAdmin = u.role === "admin";
  const inArea = (area, html) => (can(u, area) ? html : "");
  const tabs = TABS.filter(([k]) => tabsFor().some(([t]) => t === k));
  const hasTab = (k) => tabs.some(([t]) => t === k);
  const access = isAdmin && !u.owner ? `<p class="mb-3 text-sm text-slate-400">Your access: ${(u.areas || []).map((a) => esc(AREA_NAMES[a] || a)).join(" · ") || "kids' accounts only"}.
    The main admin can change it.</p>` : "";
  let current = tabs.some(([k]) => k === tabFromHash()) ? tabFromHash() : tabs[0][0];
  view.innerHTML = `
    <h1 class="sr-only">${isAdmin ? "Admin Control Panel" : "Manage NovelCheck"}</h1>
    ${adminNavHTML(current)}
    ${access}
    <div id="job-banner" class="mb-2 hidden rounded-lg bg-sky-950/50 p-3 text-sm"></div>
    <section data-panel="ai" class="space-y-4">
      <div id="deep-banner" class="hidden rounded-lg bg-slate-800/60 p-3 text-sm"></div>
      ${hasTab("cleanup") ? "" : `<div id="box-banner" class="hidden rounded-lg bg-slate-800/60 p-3 text-sm"></div>`}
      <div id="stats" class="grid grid-cols-2 gap-3 lg:grid-cols-4"></div>
      <div id="errors"></div>
      <div class="card space-y-3">
        <p id="worker" class="text-sm text-slate-300"></p>
        <div class="flex flex-wrap items-center gap-2">
          <button data-act="batch" id="batch-btn" class="btn-primary">Rate waiting books now</button>
          <button data-act="sync" class="btn-secondary">Check Calibre for new books</button>
        </div>
        <details class="text-sm"><summary class="cursor-pointer text-slate-400">More actions</summary>
          <div class="mt-2 space-y-2">
            <p><button data-act="rerate-all" class="btn-secondary py-1 text-sm">Re-rate the whole library…</button>
              <span class="text-xs text-slate-400">Rates every AI-rated book again, for example after changing the AI or its rules. Asks first.</span></p>
            ${inArea("ai", `<p><button data-act="wipe" class="btn-secondary py-1 text-sm">Empty the rating queue…</button>
              <span class="text-xs text-slate-400">Books queued for rating go back to waiting. No rating is lost.</span></p>`)}
          </div></details>
        <div id="rerate" class="hidden rounded-lg bg-slate-800/60 p-3 text-sm"></div>
        <div id="genres-banner" class="hidden rounded-lg bg-slate-800/60 p-3 text-sm"></div>
      </div>
      ${inArea("ai", `<div id="settings-ai"></div>`)}
    </section>
    <section data-panel="users"><div id="users"></div></section>
    ${hasTab("cleanup") ? `<section data-panel="cleanup"><div id="cleanup-tab"></div></section>` : ""}
    ${hasTab("delivery") ? `<section data-panel="delivery" class="space-y-4">
      <div id="settings-delivery"></div>
      ${can(u, "calibre") ? `<h2 class="text-lg font-semibold">Kindles of the family</h2>${kindleAdminHTML}` : ""}
      <div class="card space-y-1 text-sm${on(state.user, "koreader") ? "" : " module-off"}" data-module="koreader">
        <p class="font-semibold">KOReader</p>
        <p class="text-slate-400">Nothing to set up here: each reader finds their private catalog address and QR code under
          <b>Settings → KOReader setup</b>. For kids' e-readers, use the <b>KOReader</b> button on their card in <b>Users &amp; Rules</b>.</p></div>
      ${inArea("system", `<div id="remote-access"></div>`)}
    </section>` : ""}
    ${inArea("system", `<section data-panel="system" class="space-y-4">
      <div id="problems-banner" class="hidden rounded-lg bg-slate-800/60 p-3 text-sm"></div>
      <div id="settings-system"></div>
      <details id="diagnostics" class="card"><summary class="cursor-pointer text-lg font-semibold">Diagnostics and bug reports</summary><div id="diagnostics-body" class="mt-3 grid gap-4 lg:grid-cols-2"></div></details>
      <div class="card flex flex-wrap gap-2">
        <a href="/api/admin/backup" class="btn-secondary" download>Download novelcheck.db (backup)</a>
        <a href="#/system" class="btn-ghost">Integrations</a><a href="#/usage" class="btn-ghost">Usage</a>
      </div>
    </section>`)}`;

  if ($("#ka-unknown", view)) bindKindleAdmin(view);
  $("#diagnostics", view)?.addEventListener("toggle", (e) => {
    const box = $("#diagnostics-body", view);
    if (e.target.open && box && !box.dataset.done) { box.dataset.done = "1"; import("./devsettings.js").then((m) => m.renderDevTab(box, u, { admin: true })); }
  });
  if (can(u, "calibre")) import("./jobbanner.js").then((m) => m.watchJob($("#job-banner", view)));
  let cleanupLoaded = false;
  const show = (tab, push) => {
    current = tab;
    $$("[data-panel]", view).forEach((p) => p.classList.toggle("hidden", p.dataset.panel !== tab));
    $$("[data-tab]", view).forEach((b) => b.classList.toggle("active", b.dataset.tab === tab));
    markAdminSection(view, tab);
    history[push ? "pushState" : "replaceState"](null, "", `#/admin?tab=${tab}`); // a tab you chose is a step Back returns to
    if (tab === "cleanup" && !cleanupLoaded) {
      cleanupLoaded = true; // opened once; the tools inside refresh themselves
      import("./cleanuptab.js").then((m) => m.renderCleanupTab($("#cleanup-tab", view), state));
    }
  };
  show(current);
  $("#admin-tabs", view).addEventListener("click", (e) => {
    const t = e.target.closest("[data-tab]")?.dataset.tab;
    if (t) {
      e.preventDefault(); // a section of this page: switch in place
      if (t !== current) show(t, true);
    }
  });

  view.addEventListener("click", async (e) => {
    const act = e.target.closest("[data-act]")?.dataset.act;
    if (!act) return;
    if (act === "problem-reports") {
      import("./problems.js").then((m) => m.openProblemReports());
    } else if (act === "genres-hardcover") {
      await attempt(() => post("/api/admin/genres/hardcover"), "Looking the books up on Hardcover in the background");
    } else if (act === "genres-fill" || act === "genres-stop") {
      if (act === "genres-fill" && !confirm("Fill in genres for books with no Calibre tags? It runs in the background and can be stopped.")) return;
      await attempt(() => post(`/api/admin/genres/${act === "genres-fill" ? "fill" : "stop"}`), act === "genres-fill" ? "Filling in genres…" : "Stopping after the current batch");
    } else if (act === "box-sets") {
      import("./boxsets.js").then((m) => m.openBoxSets(undefined, 0, state));
    } else if (act === "cover-reports") {
      import("./covers.js").then((m) => m.openCoverReports());
    } else if (act === "tidy-titles") {
      import("./titlefix.js").then((m) => m.openTitleFixes());
    } else if (act === "batch") {
      const r = await attempt(() => post("/api/admin/analyze-batch"));
      if (r) toast(`Queued ${r.queued} books`);
    } else if (act === "wipe") {
      if (!confirm("Send every queued book back to waiting? No rating is lost.")) return;
      const r = await attempt(() => post("/api/admin/wipe-queue"));
      if (r) toast(`Reset ${r.reset} books to pending`);
    } else if (act === "rerate-language") {
      const r = await attempt(() => post("/api/admin/rerate", { which: "language" }));
      if (r) toast(`Re-rating ${r.queued} books so their summaries are in English`);
    } else if (act === "rerate-trial") {
      (await import("./trialrate.js")).tryNewRules(20);
    } else if (act === "rerate-night") {
      const r = await attempt(() => post("/api/admin/rerate", { which: "library", overnight: true }));
      if (r) toast(`${r.queued} books will be re-rated during your automatic-rating hours (Admin → AI & Scans), 50 at a time`);
    } else if (act === "rerate-library") {
      const r = await attempt(() => post("/api/admin/rerate", { which: "library" }));
      if (r) toast(`Re-rating ${r.queued} books in your libraries with the current pepper rules`);
    } else if (act === "rerate") {
      const r = await attempt(() => post("/api/admin/rerate"));
      if (r) toast(`Re-rating ${r.queued} books with the current pepper rules`);
    } else if (act === "rerate-all") {
      const s = await attempt(() => get("/api/admin/status"));
      if (!s) return;
      const est = perBookCost(s) * s.ai_rated;
      if (!confirm(`Re-rate all ${fmtNum(s.ai_rated)} AI-rated books?${est ? ` Estimated cost ≈ ${fmtMoney(est)}.` : ""}\n\nThey stay in the library with their current rating until the new one arrives. Hand-rated books are left alone.`)) return;
      const r = await attempt(() => post("/api/admin/rerate", { which: "all" }));
      if (r) toast(`Re-rating ${r.queued} books`);
    } else if (act === "sync") {
      await attempt(() => post("/api/admin/calibre-sync"), "Calibre sync started");
    } else if (act === "backup-use-deep") {
      if (!confirm("Replace the backup AI with your Deep Scan machine? The backup's current address, key and models are replaced (the main AI is not touched).")) return;
      const r = await attempt(() => post("/api/admin/backup-ai/use-deep"));
      if (r) toast("The backup AI is now your Deep Scan machine. Reload this page to see it in the fields.");
    } else if (act === "backup-use-google") {
      const r = await attempt(() => post("/api/admin/backup-ai/use-google", { key: $("#google-key", view)?.value || "" }));
      if (r) toast("The backup AI is now Google's Gemini. Reload this page to see it in the fields.");
    } else if (act === "rerate-trial-backup") {
      (await import("./trialrate.js")).tryNewRules(20, "backup");
    } else if (act === "main-use-google") {
      if (!confirm("Make Google's free Gemini the main AI? Your current AI becomes the backup. Existing ratings stay.")) return;
      const r = await attempt(() => post("/api/admin/main-ai/use-google", { key: $("#google-key", view)?.value || "" }));
      if (r) toast(`Google is now the main AI (${r.models}). Reload this page to see it in the fields.`);
    } else if (act === "mail-use-smtp") {
      const r = await attempt(() => post("/api/admin/events-mail/use-smtp"));
      if (r) { // show what was saved (the password stays on the server)
        const set = (k, v) => { const f = $(`[data-key="${k}"]`, view); if (f) f.value = v; };
        set("events_mail_user", r.user);
        set("events_mail_host", r.host);
        set("events_mail_password", "********");
        const on = $(`[data-key="events_auto_bookbub"]`, view);
        if (on) on.checked = true;
        toast(`BookBub's emails will be read from ${r.user} (saved)`);
      }
    } else if (act === "smtp-test") {
      const to = prompt("Send test email to:");
      const val = (k) => $(`[data-key="${k}"]`, view)?.value ?? ""; // test what's on screen, even before Save
      if (to) {
        await attempt(() => post("/api/admin/smtp-test", {
          to, smtp_host: val("smtp_host"), smtp_port: val("smtp_port"), smtp_username: val("smtp_username"),
          smtp_password: val("smtp_password"), smtp_from: val("smtp_from"),
        }), "Test email sent. If it looks right, click Save settings.");
      }
    }
    refresh();
  });

  async function refresh() {
    const s = await attempt(() => get("/api/admin/status"));
    if (s) renderStats(view, s);
  }
  await refresh();
  renderErrors($("#errors", view), can(u, "system"), refresh);
  let stopRemote = null;
  if (isAdmin) {
    // Only the settings in this admin's areas come back; their cards are the ones shown.
    const settings = (await attempt(() => get("/api/admin/settings"))) || {};
    const n = Number(settings.batch_size ?? 20);
    $("#batch-btn", view).textContent = n > 0 ? `Rate the next ${n} waiting books` : "Rate all waiting books now";
    for (const tab of ["ai", "delivery", "system"]) {
      const host = $(`#settings-${tab}`, view);
      if (host) renderSettingsTab(host, tab, settings, u);
    }
    const here = (id) => $(id, view);
    if (here("#custom-flags")) renderFlagsAdmin(here("#custom-flags"), refresh);
    if (here("#calibre-picker")) renderCalibrePicker(here("#calibre-picker"), refresh);
    if (here("#calibre-server")) renderCalibreServer(here("#calibre-server"));
    if (here("#remote-access")) stopRemote = await renderRemoteAccess(here("#remote-access"));
  }
  const poll = once(refresh); // a slow answer must not stack more behind it
  const timer = setInterval(poll, 5000);
  await renderUsers($("#users", view), state.user);
  return () => {
    clearInterval(timer);
    stopRemote?.();
  };
}
