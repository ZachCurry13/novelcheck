// Admin → Integrations: the secret bug-report link, at the top where it is easy to find. It is the same link as the
// card under Admin → Server → Switches → Diagnostics (one link, two places), so a new or extended link shows in both.
import { renderLink, handleDevLink } from "./devlink.js";

export function bugLinkCard(view) {
  const card = document.createElement("div");
  card.className = "card mb-4 space-y-2";
  card.innerHTML = `<h2 class="text-lg font-semibold">Bug link</h2>
    <p class="text-sm text-slate-400">A secret link to the server report, server errors and the latest reports from phones and e-readers, as plain text with no sign-in. Paste it to whoever is fixing a problem. It switches itself off after 7 days; press Extend to keep it.</p>
    <div id="dev-link" class="space-y-2"></div>`;
  view.querySelector("h1 + p").insertAdjacentElement("afterend", card);
  card.addEventListener("click", (e) => handleDevLink(e, card));
  renderLink(card.querySelector("#dev-link"));
}
