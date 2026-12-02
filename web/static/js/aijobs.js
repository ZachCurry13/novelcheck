// Admin → AI & Scans → Machines & costs, top: what the AI is doing now, three buttons (set up on my computer, use an
// online service, test the models), the card's memory, and the installed models best first for each job. The
// manual menus and the other controls sit under "More options".
import { get, post, qs } from "./api.js";
import { esc, attempt, toast } from "./ui.js";
import { renderAICards, box } from "./aijobscards.js";
import { JOBS, renderRanked } from "./aijobsrank.js";
import { setup, setField } from "./aisetup.js";

const vramKey = (u) => `nc:vram:${u}`; // the same place the Ollama finder remembers it
const mem = (fn) => { try { return fn(); } catch { return ""; } };
const ollamaBase = (s) => (s.llm_provider === "openai" && s.llm_base_url ? s.llm_base_url.replace(/\/+$/, "").replace(/\/v1$/, "") : "");

async function cardMemory(base) {
  const saved = Number(mem(() => localStorage.getItem(vramKey(base))));
  if (saved > 0) return saved;
  const g = await get("/api/admin/ollama/gpu" + qs({ url: base })).catch(() => null);
  return g && ["about", "at_least", "manual"].includes(g.gpu.kind) ? Math.round(g.gpu.vram_bytes / (1 << 30)) : 0;
}
const BTN = "btn-secondary py-2 text-left text-sm";

export async function renderAIJobs(host, form, settings) {
  const base = ollamaBase(settings);
  if (!base) return void (host.innerHTML = box("Your models", `<p class="text-sm text-slate-400">Your AI is not a local Ollama, so there is no graphics card to size models for. Choose its models under Your AI.</p>`));
  const val = (k) => form.querySelector(`[data-key="${k}"]`)?.value ?? settings[k] ?? "";
  let timer = 0, fresh = false; // the status answer is kept for minutes; ask afresh while a test runs
  const paint = async () => {
    clearTimeout(timer);
    const vram = await cardMemory(base);
    const [inst, st] = await Promise.all([
      get("/api/admin/ollama/models" + qs({ url: base, ...(vram ? { vram_gb: vram } : {}) })).catch((e) => ({ error: e.message })),
      get("/api/admin/aitools" + (fresh ? "?fresh=1" : "")).catch(() => ({})),
    ]);
    if (!host.isConnected) return;
    if (inst.error) return void (host.innerHTML = box("Your models", `<p class="text-sm text-amber-300">Couldn't reach Ollama at ${esc(base)}: ${esc(inst.error)}. The model boxes under Your AI still work.</p>`));
    const models = inst.models, bench = Object.values(st.results || {});
    const current = Object.fromEntries(JOBS.map((j) => [j.key, val(j.key).split(",")[0].trim()]));
    const shown = (j) => current[j.key] || (j.blank && current[j.blank]) || "";
    const manual = JOBS.map((j) => `<label class="block text-sm">${j.icon} ${j.title}<select data-job="${j.key}" class="input mt-1 w-full max-w-full py-1 text-sm"><option value="">${j.key === "llm_model" ? "Choose…" : j.key === "deep_read_model" ? "Same as rating books" : "Picked automatically"}</option>
      ${models.map((m) => `<option value="${esc(m.name)}" ${m.name === current[j.key] ? "selected" : ""}>${esc(m.name)} · ${(m.size / 1e9).toFixed(1)} GB</option>`).join("")}</select></label>`).join("");
    const pct = st.bench_total ? Math.round((100 * st.bench_done) / st.bench_total) : 0;
    host.innerHTML = `<div class="card space-y-1"><h3 class="text-lg font-semibold">🤖 AI</h3>
      ${JOBS.map((j) => `<p>${shown(j) ? "✓" : "–"} ${j.icon} ${j.short}: <b>${esc(shown(j) || "not set")}</b></p>`).join("")}
      <div class="grid gap-2 pt-2"><button type="button" data-setup class="${BTN} font-semibold">💻 Set up on my computer (free, private)</button>
        <div class="grid grid-cols-2 gap-2"><button type="button" data-online class="${BTN}">☁️ Use an online service</button><button type="button" data-test class="${BTN}" ${st.benching ? "disabled" : ""}>⏱ Test the models</button></div></div>
      <div data-setup-out class="text-sm"></div>
      ${st.benching ? `<div class="rounded-lg bg-slate-800/60 p-3"><p class="text-sm font-semibold">Testing… ${st.bench_done} of ${st.bench_total}</p><div class="my-1 h-2 overflow-hidden rounded bg-slate-800"><div class="h-2 bg-indigo-500" style="width:${pct}%"></div></div>
        <p class="text-xs text-slate-400">Trying ${esc(st.bench_model || "")}. You can leave this page.</p></div>` : ""}
      <p class="pt-2 text-sm text-slate-400">🎮 ${vram ? `Graphics memory: ${vram} GB.` : "I don't know your card's memory yet."}</p>
      <select data-vram class="input w-auto py-1 text-sm"><option value="">${vram ? "change…" : "Choose…"}</option>${[0, 4, 6, 8, 10, 12, 16, 24].map((n) => `<option value="${n}">${n ? n + " GB" : "No graphics card"}</option>`).join("")}</select>
      <p class="pt-3 text-xs font-semibold uppercase tracking-wide text-slate-400">Tested models, best first</p>${renderRanked(models, bench, Object.fromEntries(JOBS.map((j) => [j.key, shown(j)])), vram)}
      <p class="text-xs text-slate-400">"Read it right" means the answer matched on six well-known books, two short passages and one drawn cover. That is a small sample: a good hint, not proof for your own books. Fit uses each model's file size plus about 1.5 GB of working room. "Use this" fills in a setting; press Save at the bottom to keep it.</p>
      <details class="pt-2"><summary class="cursor-pointer text-sm text-slate-400">More options</summary><div class="mt-2 space-y-3"><div class="space-y-2 rounded-lg bg-slate-800/60 p-3"><p class="font-semibold">Choose by hand</p>${manual}</div><div data-cards class="space-y-3"></div></div></details></div>`;
    renderAICards(host.querySelector("[data-cards]"), settings, st, vram);
    fresh = !!st.benching;
    if (st.benching) timer = setTimeout(paint, 4000);
    host.onchange = (e) => {
      if (e.target.matches("[data-job]")) { setField(form, e.target.dataset.job, e.target.value); paint(); }
      else if (e.target.matches("[data-vram]") && e.target.value !== "") { mem(() => localStorage.setItem(vramKey(base), e.target.value)); paint(); }
    };
    host.onclick = async (e) => {
      const use = e.target.closest("[data-use]");
      if (use) { setField(form, use.dataset.use, use.dataset.name); return void paint(); }
      if (e.target.closest("[data-setup]")) return setup(host, form, base, vram, models, paint);
      if (e.target.closest("[data-online]")) {
        const f = form.querySelector('[data-key="llm_provider"]');
        f?.scrollIntoView({ behavior: "smooth", block: "center" });
        return toast("Choose your online provider and key under Your AI below, then press Save.");
      }
      if (e.target.closest("[data-test]")) {
        const names = models.filter((m) => m.fit !== "too_big").map((m) => m.name);
        if (!names.length) return toast("No installed model fits your card. Install one first.");
        if (!confirm(`Test ${names.length} installed model${names.length === 1 ? "" : "s"} on a few questions with known answers? It can take several minutes, and your AI is busy meanwhile. Nothing is changed.`)) return;
        if (await attempt(() => post("/api/admin/aitools/bench", { which: "main", models: names }), "Test started")) { fresh = true; paint(); }
      }
    };
  };
  await paint();
}
