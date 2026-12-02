// Admin → AI & Scans → Machines & costs, top: one row per job (rating books, Deep Scan, reading cover photos) with the
// model it uses, whether that model fits the graphics card, how fast it was, and how often it worked. Choosing a
// model fills in the setting below; the Save bar keeps it. "Set this up for me" picks the best model that fits and
// asks before downloading it.
import { get, post, qs } from "./api.js";
import { esc, attempt, toast } from "./ui.js";
import { jobsOf } from "./modeljobs.js";
import { renderAICards, box } from "./aijobscards.js";

const vramKey = (u) => `nc:vram:${u}`; // the same place the Ollama finder remembers it
const store = (fn) => { try { return fn(); } catch { return ""; } };
const JOBS = [
  { key: "llm_model", title: "Rating books", blank: "", grade: "rate" },
  { key: "deep_read_model", title: "Deep Scan", blank: "Same as rating books", grade: "deep" },
  { key: "vision_model", title: "Reading cover photos", blank: "Picked automatically", grade: "photos" },
];
const secs = (s) => (s >= 90 ? `${Math.round(s / 60)} min` : `${s.toFixed(s < 10 ? 1 : 0)} s`);

const ollamaBase = (s) => (s.llm_provider === "openai" && s.llm_base_url ? s.llm_base_url.replace(/\/+$/, "").replace(/\/v1$/, "") : "");

async function cardMemory(base) {
  const saved = Number(store(() => localStorage.getItem(vramKey(base))));
  if (saved > 0) return saved;
  const g = await get("/api/admin/ollama/gpu" + qs({ url: base })).catch(() => null);
  return g && ["about", "at_least", "manual"].includes(g.gpu.kind) ? Math.round(g.gpu.vram_bytes / (1 << 30)) : 0;
}

// verdict: the chip beside a job: a poor fit on the card first, then how good the model is at the job.
function verdict(job, name, m, vram) {
  if (!name) return ["", ""];
  if (m?.fit === "too_big") return ["no", "Bigger than your card: mostly runs on the processor, very slow"];
  if (m?.fit === "tight") return ["wa", `Tight: needs about ${m.need_gb} GB with working room, your card has ${vram} GB, so part runs on the processor`];
  const j = jobsOf(name);
  if (job.grade === "photos") return j.photos ? ["ok", "Can read cover photos"] : ["wa", "Probably can't read photos"];
  const g = j[job.grade];
  const fast = m?.fit === "fits" ? ", fits your card" : "";
  return g === "good" ? ["ok", `Good fit${fast}`] : g === "ok" ? ["", `Fine${fast}`] : g === "weak" ? ["wa", "Small for this job"] : ["", "Not known"];
}
const CHIP = { ok: "text-emerald-300", wa: "text-amber-300", no: "text-rose-300", "": "text-slate-400" };

export async function renderAIJobs(host, form, settings) {
  const base = ollamaBase(settings);
  if (!base) return void (host.innerHTML = box("Your models", `<p class="text-sm text-slate-400">Your AI is not a local Ollama, so there is no graphics card to size models for. Choose its models under Your AI.</p>`));
  const paint = async () => {
    const vram = await cardMemory(base);
    const [inst, st] = await Promise.all([
      get("/api/admin/ollama/models" + qs({ url: base, ...(vram ? { vram_gb: vram } : {}) })).catch((e) => ({ error: e.message })),
      get("/api/admin/aitools").catch(() => ({})),
    ]);
    if (!host.isConnected) return;
    if (inst.error) return void (host.innerHTML = box("Your models", `<p class="text-sm text-amber-300">Couldn't reach Ollama at ${esc(base)}: ${esc(inst.error)}. The model boxes under Your AI still work.</p>`));
    const models = inst.models, byName = Object.fromEntries(models.map((m) => [m.name, m]));
    const bench = Object.values(st.results || {}), runs = Object.fromEntries((st.models || []).map((r) => [r.model, r]));
    const val = (k) => form.querySelector(`[data-key="${k}"]`)?.value ?? settings[k] ?? "";
    const rows = JOBS.map((job) => {
      const cur = val(job.key).split(",")[0].trim();
      const m = byName[cur], [tone, text] = verdict(job, cur, m, vram), b = bench.find((x) => x.model === cur), r = runs[cur];
      const opts = [...(job.blank ? [`<option value="">${esc(job.blank)}</option>`] : []), ...(cur && !m ? [`<option value="${esc(cur)}" selected>${esc(cur)} (not installed)</option>`] : []),
        ...models.map((x) => `<option value="${esc(x.name)}" ${x.name === cur ? "selected" : ""}>${esc(x.name)} · ${(x.size / 1e9).toFixed(1)} GB</option>`)].join("");
      return `<div class="space-y-1 rounded-lg bg-slate-800/60 p-3"><div class="flex flex-wrap items-center justify-between gap-2"><p class="font-semibold">${job.title}</p><span class="text-xs ${CHIP[tone]}">${esc(text)}</span></div>
        <select data-job="${job.key}" class="input w-auto max-w-full py-1 text-sm">${opts}</select>
        <p class="text-xs text-slate-400">${b && !b.error ? `${secs(b.rating_s)} per rating. ` : "Not speed tested yet. "}${r ? `Usable answers ${r.runs - r.failed} of ${r.runs} tries this month.` : "No tries recorded yet."}</p></div>`;
    }).join("");
    host.innerHTML = `<div class="flex flex-wrap items-center justify-between gap-2"><p class="text-sm text-slate-400">${vram ? `Your card: about ${vram} GB.` : "I don't know your card's memory yet."}
        <select data-vram class="input w-auto py-0.5 text-sm"><option value="">${vram ? "Change…" : "Choose…"}</option>${[0, 4, 6, 8, 10, 12, 16, 24].map((n) => `<option value="${n}">${n ? n + " GB" : "No graphics card"}</option>`).join("")}</select></p>
        <button type="button" data-setup class="btn-secondary py-1 text-sm">Set this up for me</button></div>
      <div data-setup-out class="text-sm"></div>${rows}<p class="text-xs text-slate-400">Changing a model fills in its setting; press Save at the bottom to keep it. Fit uses each model's file size plus about 1.5 GB of working room.</p>
      <div data-cards class="space-y-3"></div>`;
    renderAICards(host.querySelector("[data-cards]"), settings, st, vram);
    host.onchange = (e) => {
      const j = e.target.closest("[data-job]");
      if (j) {
        const f = form.querySelector(`[data-key="${j.dataset.job}"]`);
        if (f) { f.value = j.value; f.dispatchEvent(new Event("input", { bubbles: true })); f.dispatchEvent(new Event("change", { bubbles: true })); }
        paint();
      } else if (e.target.matches("[data-vram]") && e.target.value !== "") {
        store(() => localStorage.setItem(vramKey(base), e.target.value));
        paint();
      }
    };
    host.querySelector("[data-setup]").onclick = () => setup(host, form, base, vram, models, paint);
  };
  await paint();
}

// setup picks the best model that fits, asks before downloading it, then fills in the settings.
async function setup(host, form, base, vram, models, paint) {
  const out = host.querySelector("[data-setup-out]");
  if (!vram) return void (out.innerHTML = `<p class="text-amber-300">Choose your card's memory first (the menu above), so I don't pick a model that is too big.</p>`);
  const rec = await attempt(() => get("/api/admin/ollama/gpu" + qs({ url: base, vram_gb: vram })));
  const pick = rec?.models.find((m) => m.fit === "best" || m.fit === "best_powerful");
  if (!pick) return void (out.innerHTML = `<p class="text-amber-300">No model on my list fits a ${vram} GB card with working room. Pick one by hand below.</p>`);
  const have = models.some((m) => m.name === pick.name || m.name === pick.name + ":latest");
  if (!have && !confirm(`Download ${pick.label} (${pick.size_gb} GB) onto your Ollama machine? It can take a long while. ${pick.note}.\n\nMy list of suggestions was last written ${rec.catalog_written}, so newer models may suit you better.`)) return;
  if (!have) {
    if (!(await attempt(() => post("/api/admin/ollama/pull", { url: base, model: pick.name })))) return;
    for (;;) {
      await new Promise((r) => setTimeout(r, 2000));
      const s = await get("/api/admin/ollama/pull").catch(() => null);
      if (!host.isConnected) return;
      out.textContent = s ? (s.error ? `Problem: ${s.error}` : `Downloading ${pick.name}: ${Math.round(s.percent || 0)}%`) : "";
      if (s && !s.active) { if (s.error || !s.done) return; break; }
    }
  }
  const set = (k, v) => { const f = form.querySelector(`[data-key="${k}"]`); if (f) { f.value = v; f.dispatchEvent(new Event("input", { bubbles: true })); f.dispatchEvent(new Event("change", { bubbles: true })); } };
  set("llm_model", pick.name);
  if (jobsOf(pick.name).deep !== "weak") set("deep_read_model", pick.name);
  const eyes = (await get("/api/admin/ollama/models" + qs({ url: base })).catch(() => ({ models: [] }))).models.find((m) => jobsOf(m.name).photos);
  if (eyes) set("vision_model", eyes.name);
  toast("Filled in. Press Save at the bottom to keep it.");
  paint();
}
