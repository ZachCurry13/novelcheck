// Admin → System → Background jobs: one list of what NovelCheck is doing by itself, what is waiting, and what is off.
// The smart library can be paused here; the others show their state and where their own switch is.
import { once } from "./inflight.js";
import { adminNavHTML } from "./adminnav.js";
import { get, put } from "./api.js";
import { $, esc, attempt } from "./ui.js";

const WORD = { running: "Running", waiting: "Waiting", idle: "Idle", off: "Off" };

const card = (j) => `<div class="card" data-job="${esc(j.id)}">
  <div class="flex items-center justify-between gap-3"><p class="font-semibold">${esc(j.name)}</p><span class="chip">${WORD[j.state] || esc(j.state)}</span></div>
  <p class="mt-1 text-sm text-slate-400">${esc(j.detail)}</p>
  ${j.of && j.state === "running" ? `<div class="meter-track bg-indigo-950 mt-2"><div class="meter-fill bg-indigo-500" data-w="${Math.round((100 * j.done) / j.of)}"></div></div>` : ""}
  ${j.can_pause ? `<button type="button" class="btn-secondary mt-2 py-1 text-sm" data-switch="${j.state === "off" ? "on" : "off"}">${j.state === "off" ? "Switch on" : "Pause"}</button>` : ""}
</div>`;

export async function renderJobs(view) {
  view.innerHTML = `${adminNavHTML("@jobs")}<h1 class="page-title">Background jobs</h1>
    <p class="mb-3 text-sm text-slate-400">What NovelCheck is doing by itself. Only the smart library can be paused here; the other jobs have their own switches in Admin.</p>
    <div id="jobs" class="space-y-2"><p class="text-slate-400">Loading…</p></div>`;
  const refresh = async () => {
    const r = await attempt(() => get("/api/admin/jobs"));
    if (!r || !view.isConnected) return;
    $("#jobs", view).innerHTML = r.jobs.map(card).join("");
    view.querySelectorAll("[data-w]").forEach((el) => (el.style.width = `${el.dataset.w}%`)); // the page's security rules allow no inline styles
  };
  view.addEventListener("click", async (e) => {
    const b = e.target.closest("[data-switch]");
    if (!b) return;
    b.disabled = true;
    await attempt(() => put("/api/admin/jobs/smart-read", { on: b.dataset.switch === "on" }));
    refresh();
  });
  await refresh();
  const timer = setInterval(once(refresh), 5000);
  return () => clearInterval(timer);
}
