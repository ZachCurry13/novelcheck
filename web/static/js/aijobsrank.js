// The ranked list on Admin → AI & Scans → Machines & costs: for each job, the installed models best first, with how
// they did on the known-answer test (six well-known books, two passages, one drawn cover), how fast, and whether they
// fit the card. "Use this" fills in the setting; the page's Save bar keeps it.
import { esc } from "./ui.js";
import { jobsOf } from "./modeljobs.js";

export const JOBS = [
  { key: "llm_model", icon: "📖", title: "Rating books", short: "Rating books", right: "rating_right", tried: "rating_tried", time: "rating_s", grade: "rate" },
  { key: "deep_read_model", icon: "🔍", title: "Deep Scan", short: "Deep Scan", right: "part_right", tried: "part_tried", time: "part_s", grade: "deep", blank: "llm_model" },
  { key: "vision_model", icon: "📷", title: "Cover photos", short: "Reading cover photos", right: "photo_right", tried: "photo_tried", grade: "photos" },
];
const secs = (s) => (s >= 90 ? `${Math.round(s / 60)} min` : `${s.toFixed(s < 10 ? 1 : 0)} s`);

// how says how a model did on a job's questions: right (all), some (half or more), wrong, or none (not asked yet).
export function how(job, b) {
  if (!b) return "none";
  if (b.error) return "failed";
  const n = b[job.tried] || 0;
  if (!n) return "none";
  const r = b[job.right] || 0;
  return r === n ? "right" : r * 2 >= n ? "some" : "wrong";
}
const WORD = {
  right: ["text-emerald-300", "✓ read it right"], some: ["text-amber-300", "⚠ missed parts"], wrong: ["text-rose-300", "✗ mostly wrong"],
  failed: ["text-rose-300", "✗ failed"], none: ["text-slate-400", "not tested yet"],
};
const ORDER = { right: 0, some: 1, none: 2, wrong: 3, failed: 4 };

// reason turns a model's error into a sentence.
export function reason(err) {
  if (/terminated|failed to load|load model/i.test(err)) return "It would not start on this computer. Try another model.";
  if (/deadline|timed out|timeout/i.test(err)) return "It took too long to answer.";
  return `It gave an error: ${err.slice(0, 120)}`;
}

function fitText(m, vram) {
  if (!vram || !m?.fit) return "";
  if (m.fit === "too_big") return "Bigger than your card: mostly runs on the processor, very slow";
  if (m.fit === "tight") return `Tight: needs about ${m.need_gb} GB with working room, so part runs on the processor`;
  return "Fits your card";
}

// rankJob returns the job's models best first: read it right, missed parts, not tested, mostly wrong, failed; models
// that fit the card beat ones that don't; the faster one wins a tie.
export function rankJob(job, models, bench) {
  const rows = models.filter((m) => job.grade !== "photos" || jobsOf(m.name).photos).map((m) => {
    const b = bench.find((x) => x.model === m.name);
    return { m, b, h: how(job, b) };
  });
  const rank = (r) => ORDER[r.h] * 10 + (r.m.fit === "too_big" ? 5 : r.m.fit === "tight" ? 2 : 0);
  return rows.sort((a, z) => rank(a) - rank(z) || (a.b?.[job.time] || 999) - (z.b?.[job.time] || 999));
}

export function renderRanked(jobs, models, bench, current, vram) {
  return jobs.map((job) => {
    const cur = current[job.key];
    const rows = rankJob(job, models, bench);
    const body = rows.slice(0, 4).map(({ m, b, h }) => {
      const [tone, word] = WORD[h], used = m.name === cur;
      const t = b && !b.error && b[job.time] ? ` · ${secs(b[job.time])}` : "";
      return `<div class="border-t border-slate-800 py-2"><div class="flex items-baseline justify-between gap-2"><span class="font-semibold break-all">${esc(m.name)}</span><span class="whitespace-nowrap text-sm"><span class="${tone}">${word}</span>${t}</span></div>
        ${h === "failed" ? `<p class="text-sm text-amber-300">${esc(reason(b.error))}</p>` : ""}<p class="text-xs text-slate-400">${esc(fitText(m, vram))}</p>
        ${used ? `<span class="mt-1 inline-block rounded-full bg-slate-800 px-3 py-1 text-sm">In use</span>` : `<button type="button" data-use="${job.key}" data-list="${job.list ? 1 : ""}" data-name="${esc(m.name)}" class="btn-ghost mt-1 py-1 text-sm">Use this</button>`}</div>`;
    }).join("");
    return `<div><p class="mt-2 text-sm text-slate-400">${job.icon} ${job.title}</p>${body || `<p class="py-2 text-sm text-slate-400">${job.grade === "photos" ? "No installed model that can read photos." : "No models installed."}</p>`}</div>`;
  }).join("");
}
