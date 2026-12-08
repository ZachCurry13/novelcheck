// Admin → E-readers & Delivery → Discover: how the lists are doing and a
// refresh button.
import { get, post } from "./api.js";
import { esc, attempt } from "./ui.js";

const GUIDE_URL = "https://github.com/ZachCurry13/novelcheck/blob/main/docs/DISCOVER.md";

export async function renderDiscoverAdmin(host, form) {
  const s = await attempt(() => get("/api/admin/discover"));
  if (!s) return;
  const when = s.updated ? new Date(s.updated).toLocaleString() : "not yet";
  host.innerHTML = `
    <p class="text-xs text-slate-400">${s.has_token ? "The popular, new and age rows come from Hardcover." : "Without Hardcover, the rows come from Open Library and lean older. Connect it in Settings → Hardcover."}
      <a href="${GUIDE_URL}" target="_blank" rel="noopener noreferrer" class="underline">How the lists work</a></p>
    <p class="text-sm">Lists last refreshed: <b>${esc(when)}</b>${s.refreshing ? " (refreshing now…)" : ""}.
      ${s.counts.listed} books listed, ${s.counts.rated} rated, ${s.counts.waiting} waiting.</p>
    ${s.result ? `<p class="text-xs text-slate-400">${esc(s.result)}</p>` : ""}
    <div class="flex flex-wrap gap-2">
      <button type="button" data-dact="refresh" class="btn-secondary" ${s.refreshing ? "disabled" : ""}>Refresh lists now</button>
    </div>`;
  host.onclick = async (e) => {
    const act = e.target.closest("[data-dact]")?.dataset.dact;
    if (act === "refresh") {
      if (await attempt(() => post("/api/admin/discover/refresh"), "Refreshing the lists; this takes a minute or two")) {
        setTimeout(() => renderDiscoverAdmin(host, form), 90_000);
      }
    }
  };
}
