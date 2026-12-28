// Home: the daily reading goal card: today's minutes against the goal, the streak, the last 7 days, and the goal's
// settings (minutes, an evening reminder on your phones, whether listening counts). Fetched apart, so Home stays quick.
import { get, put } from "./api.js";
import { attempt } from "./ui.js";
import { setBars } from "./progress.js";

const tz = () => Intl.DateTimeFormat().resolvedOptions().timeZone || "";

function cardHTML(d) {
  const g = d.goal, mins = Math.floor(d.today_seconds / 60);
  const form = `<details class="mt-2"><summary class="cursor-pointer text-sm text-slate-400">${g.minutes ? "Change the goal" : "Set a daily goal"}</summary>
    <form data-goal class="mt-2 space-y-2"><div class="grid grid-cols-2 gap-2">
      <label class="block text-sm">Minutes a day<input name="minutes" type="number" min="0" max="1440" class="input mt-1" value="${g.minutes || 20}"></label>
      <label class="block text-sm">Remind me at<input name="remind_at" type="time" class="input mt-1" value="${g.remind_at || ""}"></label></div>
      <label class=" flex items-center gap-2 text-sm"><input name="listening" type="checkbox" ${g.minutes === 0 || g.listening ? "checked" : ""}> Listening to audiobooks counts</label>
      <p class="text-xs text-slate-400">The reminder comes to your phones only if the goal isn't met by then. KOReader's reading counts once its statistics have synced. 0 minutes removes the goal.</p>
      <button class="btn-primary">Save</button></form></details>`;
  if (!g.minutes) return `<section class="card"><h2 class="font-semibold">📖 Daily reading goal</h2><p class="text-sm text-slate-400">Pick a few minutes a day and keep a streak going.${d.streak > 1 ? ` You've read ${d.streak} days in a row.` : ""}</p>${form}</section>`;
  const left = Math.max(0, g.minutes - mins);
  const week = d.week.map((w) => `<span class="block h-2 flex-1 rounded-full ${w.seconds >= g.minutes * 60 ? "bg-indigo-400" : w.seconds > 0 ? "bg-slate-700" : "bg-slate-800"}" title="${w.day}: ${Math.floor(w.seconds / 60)} min"></span>`).join("");
  return `<section class="card space-y-1"><div class="flex items-baseline justify-between"><h2 class="font-semibold">📖 Today's reading</h2><span class="text-sm text-slate-400">🔥 ${d.streak} ${d.streak === 1 ? "day" : "days"}</span></div>
    <span class="block h-2 overflow-hidden rounded-full bg-slate-800"><span class="block h-2 bg-indigo-400" data-pct="${Math.min(100, (100 * mins) / g.minutes).toFixed(1)}"></span></span>
    <div class="flex justify-between text-sm text-slate-400"><span>${mins} of ${g.minutes} min</span><span>${left ? `${left} min to go` : "Goal met ✓"}</span></div>
    <div class="flex gap-1 pt-1" aria-label="The last 7 days">${week}</div>
    <a href="#/readinglog" class="text-xs text-slate-400 underline">Reading log</a>${form}</section>`;
}

export async function mountGoalCard(host) {
  const d = await get("/api/me/goal").catch(() => null);
  if (!d || !host.isConnected) return;
  host.querySelector("[data-goalcard]")?.remove();
  const box = document.createElement("div");
  box.dataset.goalcard = "1";
  box.innerHTML = cardHTML(d);
  host.prepend(box);
  setBars(box);
  box.querySelector("[data-goal]").onsubmit = async (e) => {
    e.preventDefault();
    const f = e.target;
    const r = await attempt(() => put("/api/me/goal", { minutes: Number(f.minutes.value), remind_at: f.remind_at.value, listening: f.listening.checked, tz: tz() }), "Saved");
    if (r) mountGoalCard(host);
  };
}
