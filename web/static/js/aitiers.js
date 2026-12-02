// The three machines on Admin → AI & Scans → Machines & costs, in the order a question travels: the main AI (often an
// online service), the backup AI (often your own computer), and the Deep Scan machine. Each one shows its models, how
// to set it up and test it, and its models best first. Which machine is which comes from the settings already there.
import { esc } from "./ui.js";
import { JOBS, renderRanked } from "./aijobsrank.js";

const split = (s) => (s || "").split(",").map((x) => x.trim()).filter(Boolean);
// isLocal: an address on this network (a name with no dot, localhost, a private address) rather than a service on the internet.
export const isLocal = (url) => {
  try {
    const h = new URL(url).hostname;
    return !h.includes(".") || h === "localhost" || /^(127\.|10\.|192\.168\.|172\.(1[6-9]|2\d|3[01])\.)/.test(h) || /\.(local|lan|home|internal)$/.test(h);
  } catch { return false; }
};
export const ollamaBase = (url, provider) => (provider === "openai" && url ? url.replace(/\/+$/, "").replace(/\/v1$/, "") : "");

const job = (i, over) => ({ ...JOBS[i], ...over });
// tiersOf lists the machines that are switched on, with the settings each one's jobs write to.
export function tiersOf(s) {
  const out = [{ id: "main", bench: "main", which: "main", url: s.llm_base_url, provider: s.llm_provider, modelKey: "llm_model", deepOn: s.deep_llm_enabled === "true",
    jobs: [job(0, { list: true }), ...(s.deep_llm_enabled === "true" ? [] : [job(1, {})]), job(2, {})] }];
  if (s.backup_llm_enabled === "true") out.push({ id: "backup", bench: "backup", which: "backup", url: s.backup_llm_base_url, provider: s.backup_llm_provider, modelKey: "backup_llm_model", jobs: [job(0, { key: "backup_llm_model", list: true })] });
  if (s.deep_llm_enabled === "true") out.push({ id: "deep", bench: "Deep Scan", which: "deep", url: s.deep_llm_base_url, provider: s.deep_llm_provider, modelKey: "deep_llm_model", jobs: [job(1, { key: "deep_llm_model", list: true })] });
  out.forEach((t, i) => {
    t.local = isLocal(t.url);
    t.base = t.local ? ollamaBase(t.url, t.provider) : "";
    t.title = t.id === "deep" ? "Deep Scan machine" : t.local ? (i === 0 ? "Main AI, on your computer" : "Local AI") : i === 0 ? "Online AI" : "Backup AI, online";
    t.sub = t.id === "deep" ? "reads whole books" : i === 0 ? "asked first" : "backup, when the one before fails";
    t.when = t.id === "deep" ? "Deep Scans go straight here. They wait while this machine is off." : i === 0 ? "Ratings and Check a book are asked here first." : "Takes over when the AI before it can't answer.";
    t.n = i + 1;
    if (!t.local) t.jobs = t.jobs.filter((j) => j.grade !== "photos"); // only a model on your own computer reads photos
  });
  return out;
}

const fmt = (iso) => new Date(iso).toLocaleTimeString([], { hour: "numeric", minute: "2-digit" });
const BTN = "btn-secondary py-1 text-sm";

// renderTier draws one machine. info: { models, vram, bench, resting, busy }.
export function renderTier(t, s, info, current) {
  const { models, vram, bench, resting, busy } = info;
  const names = split(s[t.modelKey] || (t.id === "main" ? s.llm_model : ""));
  const rest = names.map((m) => resting[m]).find(Boolean);
  const status = t.local
    ? `🎮 ${vram ? `Graphics memory: ${vram} GB.` : "I don't know this machine's graphics memory yet."} <select data-vram="${t.id}" class="input w-auto py-0.5 text-sm"><option value="">${vram ? "change…" : "Choose…"}</option>${[0, 4, 6, 8, 10, 12, 16, 24, 32, 48].map((n) => `<option value="${n}">${n ? n + " GB" : "No graphics card"}</option>`).join("")}</select>`
    : rest ? `<span class="text-amber-300">⏸ Used up its credit or daily limit. Skipped until ${fmt(rest)}, then tried again.</span>`
    : `<span class="text-emerald-300">✓</span> ${esc(s[t.id === "backup" ? "backup_llm_provider" : "llm_provider"] === "anthropic" ? "Claude" : "Online service")}: <b>${esc(names.join(", ") || "no model set")}</b>`;
  const buttons = t.local
    ? `<button type="button" data-setup="${t.id}" class="${BTN} font-semibold">💻 ${t.id === "deep" ? "Set up on that machine" : "Set up on my computer"}</button>`
    : `<button type="button" data-online="${t.id}" class="${BTN}">☁️ Change online service</button>`;
  return `<div class="rounded-xl border border-slate-700 p-3 space-y-1"><p class="font-semibold"><span class="mr-1 inline-flex h-5 w-5 items-center justify-center rounded-full bg-indigo-500 text-xs text-white">${t.n}</span>${esc(t.title)} <span class="text-sm font-normal text-slate-400">${esc(t.sub)}</span></p>
    <p class="text-xs text-slate-400">${esc(t.when)}</p><p class="text-sm">${status}</p>
    <div class="flex flex-wrap gap-2 pt-1">${buttons}<button type="button" data-test="${t.id}" class="${BTN}" ${busy ? "disabled" : ""}>⏱ ${t.local ? "Test the models" : "Test it"}</button></div><div data-setup-out="${t.id}" class="text-sm"></div>
    <details class="pt-2" open><summary class="cursor-pointer text-xs font-semibold uppercase tracking-wide text-slate-400">Tested models, best first</summary>${renderRanked(t.jobs, models, bench, current, vram)}</details></div>`;
}
