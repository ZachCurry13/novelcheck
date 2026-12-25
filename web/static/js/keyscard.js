// Settings → Keys: for your own scripts and dashboards. A key reads what you can read and changes nothing, except one made
// by the Agent connection card, with which an AI app also looks up, rates and deep scans books.
// It is shown once, when it is made.
import { get, post, del } from "./api.js";
import { esc, attempt, canManage } from "./ui.js";

export async function renderKeys(host, state) {
  let fresh = null;
  const draw = (keys) => {
    host.innerHTML = `<h2 class="text-lg font-semibold">Keys</h2>
      <p class="text-sm text-slate-400">For your own scripts. A script sends <code>Authorization: Bearer KEY</code> and can read your library; it can't change anything or open the admin pages.${canManage(state.user) ? ` A key marked "AI app" comes from Agent connection: it can also look up, rate and deep scan books.` : ""}</p>
      ${fresh ? `<div class="rounded-lg bg-slate-800 p-3 text-sm"><p>Copy this key now. It is not shown again.</p><p class="break-all font-mono select-all">${esc(fresh)}</p></div>` : ""}
      <ul class="space-y-1 text-sm">${keys.map((k) => `<li class="flex items-center justify-between gap-2"><span>${esc(k.name)}${k.agent ? " (AI app)" : ""}${k.outdated ? ` <span class="text-amber-300">older connector</span>` : ""}${k.diagnostics ? " (reads errors)" : ""} <span class="text-xs text-slate-500">${k.expires_at ? "expires " + new Date(k.expires_at * 1000).toLocaleDateString() + ", " : ""}${k.last_used ? "last used " + new Date(k.last_used * 1000).toLocaleDateString() : "never used"}</span></span>
        <button type="button" class="btn-ghost py-1 text-sm" data-key-del="${k.id}">Delete</button></li>`).join("") || `<li class="text-slate-500">No keys yet.</li>`}</ul>
      <form data-key-form class="flex flex-wrap gap-2"><input name="name" required maxlength="60" class="input min-w-0 flex-1" placeholder="What it is for, like home dashboard"><select name="days" class="input" aria-label="Expires"><option value="0">Never expires</option><option value="30">Expires in 30 days</option><option value="90">Expires in 90 days</option><option value="365">Expires in 1 year</option></select>
        <button class="btn-secondary">Make a key</button>
        ${state.user.role === "admin" ? `<label class="flex w-full items-center gap-2 text-sm text-slate-400"><input type="checkbox" name="diagnostics"> Can also read the server's errors and health, and the reports e-readers send (for fixing problems; still changes nothing)</label>` : ""}</form>`;
  };
  const reload = async () => draw((await attempt(() => get("/api/me/keys"))) || []);
  await reload();
  document.addEventListener("keys-changed", () => { if (host.isConnected) reload(); });
  host.onsubmit = async (e) => {
    e.preventDefault();
    const r = await attempt(() => post("/api/me/keys", { name: e.target.name.value, diagnostics: !!e.target.diagnostics?.checked, days: +e.target.days.value }));
    if (r) { fresh = r.key; await reload(); }
  };
  host.onclick = async (e) => {
    const id = e.target.closest("[data-key-del]")?.dataset.keyDel;
    if (id && confirm("Delete this key? The script or AI app using it stops working.") && (await attempt(() => del(`/api/me/keys/${id}`)))) { fresh = null; reload(); }
  };
}
