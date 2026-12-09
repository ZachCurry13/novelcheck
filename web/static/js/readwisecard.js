// Settings → Readwise: paste your Readwise access token and the highlights you make on an e-reader go to Readwise by
// themselves. The token stays on the server and is only used to send your own highlights.
import { get, put, post } from "./api.js";
import { attempt } from "./ui.js";

export async function renderReadwise(host) {
  const draw = (s) => {
    host.innerHTML = `<h2 class="text-lg font-semibold">Readwise</h2>
      ${s.connected ? `<p class="text-sm">Connected. New highlights from your e-readers go to Readwise by themselves${s.waiting ? `; <b>${s.waiting}</b> waiting` : "; none waiting"}.</p>
        <div class="flex flex-wrap gap-2">${s.waiting ? `<button type="button" data-rw="send" class="btn-secondary">Send them now</button>` : ""}<button type="button" data-rw="off" class="btn-ghost">Disconnect</button></div>`
      : `<p class="text-sm text-slate-400">Readwise keeps your highlights from every book in one place. Only your own highlights, with the book's title and author, are sent.</p>
        <ol class="list-decimal space-y-1 pl-5 text-sm text-slate-300"><li>On readwise.io, open <b>Settings → Readwise access token</b> (readwise.io/access_token) and copy it.</li><li>Paste it here and press <b>Connect</b>.</li></ol>
        <form data-rw-form class="flex flex-wrap gap-2"><input name="token" type="password" required autocomplete="off" class="input min-w-0 flex-1" placeholder="Readwise access token"><button class="btn-primary">Connect</button></form>`}`;
  };
  const s = await get("/api/me/readwise").catch(() => null);
  if (!s) return;
  draw(s);
  host.onclick = async (e) => {
    const act = e.target.closest("[data-rw]")?.dataset.rw;
    if (act === "send") {
      const r = await attempt(() => post("/api/me/readwise/send"), "Sent to Readwise");
      if (r) draw(r);
    } else if (act === "off" && confirm("Disconnect Readwise? NovelCheck forgets your token; highlights already sent stay in Readwise.")) {
      const r = await attempt(() => put("/api/me/readwise", { token: "" }), "Disconnected");
      if (r) draw(r);
    }
  };
  host.onsubmit = async (e) => {
    e.preventDefault();
    const r = await attempt(() => put("/api/me/readwise", { token: e.target.token.value }), "Readwise connected");
    if (r) draw(r);
  };
}
