// Check a book: the main screen for parents. Snap the cover (or type the
// title) in a shop and see the rating. Known books answer at once; new ones
// are looked up, rated by the AI, and kept under "Looked up".
import { get, post, del, qs } from "./api.js";
import { postCheck } from "./checkasync.js";
import { $, esc, attempt, classChip, flagChips, ageChip, canManage } from "./ui.js";
import { PEPPERS, whyChip, openPepperGuide } from "./peppers.js";
import { loadFlags, customChips } from "./customflags.js";
import { loadContent, contentLine } from "./content.js";
import { blurbHTML } from "./blurb.js";
import { openBook } from "./bookdialog.js";
import { liveBlocker, scanLive } from "./barcode.js";
import { coverImg } from "./covers.js";
import { shrinkPhoto, barcodeInPhoto } from "./photo.js";
import { pickBook } from "./bookchoices.js";

export async function renderCheck(view, state) {
  view.innerHTML = `
    <div class="mx-auto max-w-xl space-y-4">
      <div>
        <h1 class="page-title">Check a book</h1>
        <p class="text-sm text-slate-400">At the shop? Scan the barcode, snap the cover, or type the title.</p>
      </div>
      <div class="grid gap-2 sm:grid-cols-2">
        <button id="scan" class="btn-primary py-4 text-lg"><span class="ms" aria-hidden="true">barcode_scanner</span>Scan the barcode</button>
        <button id="snap" class="btn-tonal py-4 text-lg"><span class="ms" aria-hidden="true">photo_camera</span>Photo of the cover</button>
      </div>
      <button id="pick" class="btn-ghost w-full text-sm">Or choose a photo you already took</button>
      ${canManage(state.user) ? `<a href="#/aiapp" class="btn-ghost block w-full text-center text-sm">Rate with my AI app (copy and paste)</a>` : ""}
      <dialog id="scan-dialog" class="dialog"></dialog>
      <input id="photo" type="file" accept="image/*" capture="environment" class="hidden">
      <input id="library-photo" type="file" accept="image/*" multiple class="hidden">
      <form id="check-form" class="flex gap-2">
        <input name="q" type="search" enterkeyhint="search" placeholder="Title, author or ISBN" class="input min-w-0 flex-1" autocomplete="off">
        <button class="btn-primary">Check</button>
      </form>
      <div id="check-result" aria-live="polite"></div>
      <section id="recent"></section>
      <section id="want"></section>
    </div>`;
  await Promise.all([loadFlags(true), loadContent()]);
  const out = $("#check-result", view); // a card per check, newest first, so several photos in a row all keep their answer
  const form = $("#check-form", view);

  const newSlot = (text) => {
    const s = document.createElement("div");
    s.dataset.slot = "";
    s.className = "mb-3";
    out.prepend(s);
    if (text) s.innerHTML = status(text);
    return s;
  };

  const failCard = (slot, e, image) => {
    const detail = e.body?.detail ? `<details class="text-xs text-slate-400"><summary class="cursor-pointer">Why?</summary><p class="mt-1 break-words">${esc(e.body.detail)}</p></details>` : "";
    slot.innerHTML = `<div class="card space-y-2 text-sm text-rose-300"><p>${esc(e.message)}</p>${detail}
      <div class="flex flex-wrap gap-2">${image ? `<button type="button" data-act="retry-slot" class="btn-secondary px-3 py-1 text-sm">↻ Try again</button>` : ""}
        <button type="button" data-act="dismiss" class="btn-ghost px-3 py-1 text-sm">✕ Dismiss</button></div></div>`;
  };

  const check = async (body, working, slot = newSlot()) => {
    const mine = (slot._run = (slot._run || 0) + 1); // a newer check in this card cancels the polling of an older one
    slot._body = body;
    slot.innerHTML = status(working);
    let res;
    try {
      res = await postCheck(body);
    } catch (e) {
      failCard(slot, e, Boolean(body.image));
      if (!body.image) form.q.focus();
      return;
    }
    if (res.choices) { // not sure which book was meant: ask
      slot.innerHTML = "";
      const pick = await pickBook(res.choices, res.query, res.read);
      if (!pick) return slot.remove();
      return check({ ...body, pick }, working, slot);
    }
    const found = `Found <b>${esc(res.book.title)}</b>${res.book.author ? ` by ${esc(res.book.author)}` : ""}.`;
    let book = res.book;
    if (res.rating) {
      slot.innerHTML = status(`${found} Rating it now… this usually takes 10–30 seconds.`);
      for (let i = 0; i < 90 && mine === slot._run; i++) { // up to ~3 minutes
        await new Promise((r) => setTimeout(r, 2000));
        const d = await get(`/api/books/${book.id}`).catch(() => null);
        if (d && d.book.status !== "processing") {
          book = d.book;
          break;
        }
      }
      if (mine !== slot._run) return;
    }
    slot._last = res;
    slot.innerHTML = resultCard(book, res);
    loadRecent(view, state);
  };

  // Photos are read one at a time, in the order they were taken; each keeps its own card.
  const photoQueue = [];
  let reading = false;
  const readPhoto = async (file, slot) => {
    const isbn = await barcodeInPhoto(file); // Android can read the barcode on the back, free and instant
    if (isbn) return check({ query: isbn }, "Reading the barcode…", slot);
    const image = await shrinkPhoto(file).catch(() => "");
    if (!image) {
      slot.innerHTML = `<p class="card text-sm text-rose-300">That photo couldn't be opened (some phones save photos in a format the browser can't read).
        Try <b>Choose a photo</b>, take the picture again, or type the title below.</p>`;
      return;
    }
    return check({ image }, "Reading the cover…", slot);
  };
  const pump = async () => {
    if (reading) return;
    reading = true;
    while (photoQueue.length) {
      const { file, slot } = photoQueue.shift();
      await readPhoto(file, slot);
    }
    reading = false;
  };
  const onPhoto = (e) => {
    const files = [...e.target.files];
    e.target.value = "";
    for (const file of files) {
      const slot = newSlot(photoQueue.length || reading ? "Waiting for the photos before it…" : "Getting the photo ready…");
      photoQueue.push({ file, slot });
    }
    pump();
  };

  $("#snap", view).addEventListener("click", () => $("#photo", view).click());
  $("#pick", view).addEventListener("click", () => $("#library-photo", view).click());
  $("#photo", view).addEventListener("change", onPhoto);
  $("#library-photo", view).addEventListener("change", onPhoto);
  form.addEventListener("submit", (e) => {
    e.preventDefault();
    const q = form.q.value.trim();
    if (q) check({ query: q }, "Looking it up…");
  });
  const asked = new URLSearchParams(location.hash.split("?")[1] || "").get("q"); // from "More like this"
  if (asked) {
    form.q.value = asked.slice(0, 200);
    form.requestSubmit();
  }
  out.addEventListener("click", (e) => {
    const slot = e.target.closest("[data-slot]");
    const act = e.target.closest("[data-act]")?.dataset.act;
    const id = Number(e.target.closest("[data-id]")?.dataset.id);
    if (act === "open") openBook(id, state);
    else if (act === "peppers") openPepperGuide();
    else if (act === "queue") attempt(() => post("/api/queue", { book_id: id }), "Added to your Nightstand");
    else if (act === "wish" || act === "unwish") toggleWish(act, id, slot);
    else if (act === "free") addFree(e.target.closest("[data-act]"), slot);
    else if (act === "retry") check({ query: e.target.dataset.q }, "Trying again…", slot);
    else if (act === "retry-slot" && slot?._body) check(slot._body, "Trying again…", slot);
    else if (act === "dismiss") slot?.remove();
    else if (act === "another") {
      slot?.remove();
      form.q.value = "";
      form.q.focus();
    }
  });
  // addFree puts the public-domain copy in the library; the book shows in the Library a minute later.
  const addFree = async (btn, slot) => {
    const b = slot?._last?.book;
    if (!b || !btn) return;
    btn.disabled = true;
    btn.textContent = "Adding…";
    const r = await attempt(() => post("/api/free/add", { title: b.title, author: b.author }), "Added to the library; it shows up in a minute");
    if (r) btn.textContent = "Added: it shows in the Library soon";
    else { btn.disabled = false; btn.textContent = "Add the free copy to the library"; }
  };
  const toggleWish = async (act, id, slot) => {
    const last = slot?._last;
    if (!last) return;
    if (act === "wish") {
      const note = prompt("Add a note for the family? (optional)", "");
      if (note === null) return;
      const r = await attempt(() => post(`/api/books/${id}/wish`, { note }), "Added to the family wishlist");
      if (r) last.my_wish = r.wish;
    } else if (await attempt(() => del(`/api/books/${id}/wish`), "Removed from your wishlist")) {
      last.my_wish = null;
    }
    const d = await get(`/api/books/${id}`).catch(() => null);
    if (d) slot.innerHTML = resultCard(d.book, last);
  };

  // Live barcode scanning, with the photo options as the fallback.
  $("#scan", view).addEventListener("click", async () => {
    const why = liveBlocker();
    if (why) {
      newSlot().innerHTML = `<p class="card text-sm text-amber-200">${esc(why)}</p>`;
      return;
    }
    const isbn = await scanLive($("#scan-dialog", view));
    if (isbn) check({ query: isbn }, "Looking up the barcode…");
  });
  loadRecent(view, state);
  if (state.user.role !== "friend") import("./wanttoread.js").then((m) => m.wantCard($("#want", view), state)); // it compares with the family's library
}

const status = (text) => `<p class="card flex items-center gap-3 text-sm text-slate-300"><span class="animate-pulse text-xl">⏳</span><span>${text}</span></p>`;

// The verdict first, big and plain; then the details.
function resultCard(b, res) {
  const where = res.friend ? "" : res.in_library ? `<p class="text-sm text-emerald-300">✓ In your library: ${esc(res.catalogs.join(", "))}</p>`
    : `<p class="text-sm text-slate-400">Not in your library. It's saved under <b>Looked up</b>, so checking it again is instant.</p>`;
  if (b.status === "error" || b.spice_level === null || b.spice_level === undefined) {
    const why = b.status === "error" ? `Rating failed: ${esc(b.analysis_error)}` : b.status === "processing" ? "The AI is still working on it." : "It hasn't been rated yet.";
    return `<div class="card space-y-3" data-id="${b.id}">
      <div class="flex gap-3">${coverImg(b.id, "h-28 w-20", true)}<div class="min-w-0"><h2 class="text-xl font-semibold">${esc(b.title)}</h2><p class="text-sm text-slate-400">${esc(b.author || "")}</p></div></div>
      <p class="text-sm text-amber-200">${why}</p>${where}
      <div class="flex flex-wrap gap-2"><button data-act="retry" data-q="${esc(`${b.title} ${b.author || ""}`.trim())}" class="btn-primary">Try again</button>
        <button data-act="another" class="btn-ghost">Check another</button></div></div>`;
  }
  const p = PEPPERS[b.spice_level];
  // Green up to Level 2 (the Strict Family Preset's cap), amber at 3, red when explicit.
  const tone = b.spice_level <= 2 ? ["bg-emerald-950/60 text-emerald-200", "✓"]
    : b.spice_level === 3 ? ["bg-amber-950/60 text-amber-200", "⚠"] : ["bg-rose-950/60 text-rose-200", "✕"];
  const verdict = [tone[0], `${tone[1]} Level ${b.spice_level}: ${p.name}`];
  return `<div class="card space-y-3" data-id="${b.id}">
    <div class="flex gap-3">${coverImg(b.id, "h-28 w-20", true)}<div class="min-w-0"><h2 class="text-xl font-semibold">${esc(b.title)}</h2><p class="text-sm text-slate-400">${esc(b.author || "Unknown author")}</p></div></div>
    <p class="rounded-lg p-3 text-lg font-semibold ${verdict[0]}">${verdict[1]}</p>
    <div class="flex flex-wrap gap-1">${classChip(b)} ${whyChip(b)} ${ageChip(b)} ${flagChips(b)} ${customChips(b)}</div>
    ${b.spice_reason ? `<p class="text-sm"><b>Why:</b> ${esc(b.spice_reason)}</p>` : ""}
    ${contentLine(b)}
    ${blurbHTML(b, "rounded-lg bg-slate-800 p-3 text-slate-200")}
    ${b.summary_verdict ? `<p class="text-xs text-slate-400"><b class="text-slate-300">Rating note:</b> ${esc(b.summary_verdict)}</p>` : ""}
    <p class="text-xs text-slate-400">${esc(p.name)}: ${esc(p.desc)} <button data-act="peppers" class="underline">About peppers</button></p>
    ${where}
    <div class="flex flex-wrap gap-2">${actions(res)}<button data-act="open" class="btn-secondary">Open details</button>
      <button data-act="another" class="btn-ghost">Check another</button></div>
  </div>`;
}

// Owned books go straight to your Nightstand; others can be wished for or queued
// as "to get". Nothing here ever offers deleting or removing.
function actions(res) {
  if (res.friend) return `<button data-act="queue" class="btn-primary">＋ Add to your Nightstand</button>`; // no family wishlist
  if (res.in_library) return `<button data-act="queue" class="btn-primary">＋ Add to your Nightstand</button>`;
  const free = res.free ? `<button data-act="free" class="btn-primary" title="A public-domain copy from Project Gutenberg goes into the library">Add the free copy to the library</button>` : "";
  const wish = res.my_wish
    ? `<button data-act="unwish" class="btn-secondary" title="Remove it from your wishlist">On your wishlist${res.my_wish.status === "approved" ? " (to get)" : ""}</button>`
    : `<button data-act="wish" class="btn-primary">Add to Wishlist</button>`;
  return `${free}${wish}<button data-act="queue" class="btn-secondary" title="Add it to your Nightstand until you get a copy">＋ Nightstand (to get)</button>`;
}

// The last few books checked that aren't in the library.
async function loadRecent(view, state) {
  const host = $("#recent", view);
  const cat = ((await attempt(() => get("/api/catalogs"))) || []).find((c) => c.name === "Looked up");
  if (!host || !cat) return;
  const data = await attempt(() => get("/api/books" + qs({ catalog: cat.id, sort: "recent", limit: 8 })));
  if (!data?.books.length) return;
  host.innerHTML = `<h2 class="mb-2 mt-4 text-sm font-medium text-slate-400">Recently checked</h2>
    <ul class="space-y-2">${data.books.map((b) => `<li><button data-open="${b.id}" class="card flex w-full items-start gap-3 text-left">
      ${coverImg(b.id, "h-16 w-11 shrink-0")}
      <span class="min-w-0 flex-1"><span class="line-clamp-2 break-words font-semibold">${esc(b.title)}</span><span class="block truncate text-xs text-slate-400">${esc(b.author || "")}</span>
      <span class="mt-1 block">${classChip(b)}</span></span></button></li>`).join("")}</ul>`;
  host.onclick = (e) => {
    const id = e.target.closest("[data-open]")?.dataset.open;
    if (id) openBook(Number(id), state);
  };
}
