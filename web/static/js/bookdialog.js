// Book detail modal: verdict, blurb, catalog copies and actions.
import { PEPPERS, openPepperGuide, whyChip } from "./peppers.js";
import { copyText } from "./copy.js";
import { diagnoseLater } from "./diagnose.js";
import { get, post, put, del } from "./api.js";
import { $, esc, attempt, classChip, flagChips, ageChip, canManage, can } from "./ui.js";
import { verdictFormHTML, bindVerdictForm } from "./verdictform.js";
import { ageAndNotesHTML, bindAgeAndNotes } from "./booknotes.js";
import { myFieldsHTML, bindMyFields } from "./myfields.js";
import { on } from "./modules.js";
import { customChips } from "./customflags.js";
import { renderDeepSection, deepChip } from "./deepscan.js";
import { askBox } from "./askbook.js";
import { mountSmart } from "./smartbook.js";
import { reviewChip } from "./librarycard.js";
import { disagreeHTML, bindDisagree } from "./disagree.js";
import { reduceMotion } from "./appearance.js";
import { seriesLine, seriesText, openTitleEdit } from "./titlefix.js";
import { genreChips, authorLinks, seriesLink } from "./genres.js";
import { coverImg, reportCover } from "./covers.js";
import { openCoverPicker } from "./coverpicker.js";
import { loadContent, contentIcons, contentSection } from "./content.js";
import { blurbHTML } from "./blurb.js";
import { bookCollectionsHTML, bindBookCollections } from "./bookcollections.js";
import { progressText } from "./progress.js";
import { renderBookLibby } from "./libby.js";
import { buyLinksHTML } from "./buylinks.js";
import { borrowNote } from "./borrownote.js";
import { starsHTML, bindStars } from "./stars.js";
import { finishedHTML, bindFinished } from "./finished.js";
import { renderAudioSection } from "./bookaudio.js";
import { hcTagsHTML, renderHCMore } from "./hcextras.js";
import { renderBookHighlights } from "./bookhighlights.js";

// Lists that aren't the family's libraries: books only looked up (Check a
// book) or on a Discover list.
const HIDDEN_LISTS = ["Looked up", "Discover", "Events"];

// newCover shows the cover as it is now, not the one the browser kept.
const newCover = (dlg, id) => dlg.querySelector("img")?.setAttribute("src", `/api/books/${id}/cover?size=l&v=${Date.now()}`);

export async function openBook(id, state, onChange) {
  let libbyAnswer = Promise.resolve(null); // the Libby check of this book (set when the window opens), asked again before a wish
  const dlg = $("#book-dialog");
  const [data] = await Promise.all([attempt(() => get(`/api/books/${id}`)), loadContent()]);
  if (!data) return;
  const b = data.book;
  const isAdmin = state.user.role === "admin";
  const manager = canManage(state.user);
  const friend = state.user.role === "friend"; // a friend's account: none of the family's tools
  const parents = on(state.user, "parents"); // age groups and parents' notes
  // One row per catalog entry (a Calibre book id, or a Kindle/drive catalog), listing its formats.
  const entries = new Map();
  for (const c of data.copies.filter((c) => !HIDDEN_LISTS.includes(c.catalog_name))) {
    const key = (c.source === "calibre" ? `${c.catalog_id}#${c.external_id}` : String(c.catalog_id)) + (c.from_box ? "|box" : "");
    if (!entries.has(key)) entries.set(key, { ...c, formats: [], paths: [] });
    const e = entries.get(key);
    if (c.format && c.format !== "list") e.formats.push(c.format === "paper" ? "Paper" : c.format.toUpperCase());
    if (c.path && c.path !== "paper" && !c.path.startsWith("list:") && !c.path.startsWith("calibre-entry:")) e.paths.push(c.path);
  }
  // A split box set's book shows the box set's copies (📦) but never edits or removes them.
  const own = [...entries.values()].filter((e) => !e.from_box);
  const calibreCount = own.filter((e) => e.source === "calibre").length;
  const calibreIds = own.filter((e) => e.source === "calibre" && /^\d+$/.test(e.external_id)).map((e) => e.external_id);
  // Only looked up (Check a book) or on a Discover list, not owned: offer the
  // wishlist, never deleting or removing it. The server knows.
  const owned = Boolean(data.owned);
  const cw = data.calibre_web_url; // set by an admin; only sent to admins and editors
  // The reader (reader.html) opens a Calibre file in a format it knows.
  const readable = data.copies.some((c) => c.source === "calibre" && ["epub", "mobi", "azw3", "azw", "fb2", "cbz"].includes((c.format || "").toLowerCase()));
  const copies = [...entries.values()].map((e) => `
    <li class="text-sm">
      <div class="flex flex-wrap items-center gap-2">
        <span class="chip-cat">${esc(e.catalog_name)}</span>
        ${e.source === "calibre" && e.external_id ? `<span class="text-xs text-slate-500">Calibre #${esc(e.external_id)}</span>` : ""}
        ${cw && e.source === "calibre" && /^\d+$/.test(e.external_id) ? `<a href="${esc(cw)}/book/${e.external_id}" target="_blank" rel="noopener noreferrer" class="text-xs text-sky-300 underline">Open in Calibre-Web ↗</a>` : ""}
        ${e.formats.length ? e.formats.map((f) => `<span class="chip-fmt">${esc(f)}</span>`).join(" ") : `<span class="text-xs text-slate-500">no file</span>`}
        ${e.from_box ? `<span class="text-xs text-slate-400">in the box set “${esc(e.from_box)}”</span>` : ""}
      </div>
      ${isAdmin && realPaths(e).length ? `<p class="mt-0.5 break-all text-xs text-slate-500">${realPaths(e).map(esc).join("<br>")}</p>` : ""}
    </li>`).join("");
  const dupNote = calibreCount > 1
    ? `<p class="mt-2 text-sm text-orange-300">This book is in Calibre ${calibreCount} times.${manager ? ` <a href="#/duplicates" data-close class="underline">Review duplicates</a>` : ""}</p>` : "";
  dlg.innerHTML = `
    <button data-close class="btn-ghost absolute right-2 top-2 z-10 h-10 w-10 rounded-full bg-slate-900/80 p-0 text-xl" aria-label="Close">✕</button>
    <div class="max-h-[85vh] overflow-y-auto p-6 space-y-4">
      <div class="flex items-start justify-between gap-4">
        <div class="flex shrink-0 flex-col items-center gap-1">
          ${coverImg(b.id, "h-36 w-24 sm:h-44 sm:w-28", true)}
          ${friend ? "" : data.my_cover_report ? `<span class="text-xs text-slate-500">Cover reported</span>`
            : `<button type="button" data-act="wrong-cover" class="text-xs text-slate-500 underline">Wrong cover?</button>`}
          ${friend ? "" : `<button type="button" data-act="change-cover" class="text-xs text-slate-500 underline">Change cover</button>`}
        </div>
        <div class="min-w-0 flex-1 pr-8">
          <h2 class="text-xl font-semibold">${esc(b.title)}</h2>
          ${b.series ? `<p>${seriesLink(b, seriesText(b))}</p>` : seriesLine(b)}
          <p class="text-slate-400">${authorLinks(b.author)}${b.isbn ? " · ISBN " + esc(b.isbn) : ""}</p>
          ${friend ? "" : owned
            ? `<p class="mt-1 text-sm text-emerald-300">${own.length && own.every((e) => e.formats.length && e.formats.every((f) => f === "Paper")) ? "✓ On your shelf" : "✓ In the library"}${[...new Set(own.map((e) => e.catalog_name))].length ? ": " + [...new Set(own.map((e) => e.catalog_name))].map(esc).join(", ") : ""}</p>`
            : `<p class="mt-1 text-sm text-amber-300">Not in your library. It was only looked up (Check a book) or is on a Discover list or a wishlist, so there is no file to read or download.</p>`}
          ${b.hc_rating > 0 ? `<p class="text-sm text-slate-300">★ ${b.hc_rating.toFixed(2)} from ${Number(b.hc_ratings).toLocaleString()} Hardcover readers</p>` : ""}
          ${data.my_progress ? `<p class="mt-1 text-sm text-indigo-300" title="From your e-reader's sync">Your progress: ${progressText(data.my_progress)}</p>` : ""}
          ${can(state.user, "calibre") && calibreIds.length ? `<p class="mt-1 text-xs ${b.title_fix ? "text-amber-300" : "text-slate-500"}">${b.title_fix ? `In Calibre: “${esc(b.title_fix)}” · ` : ""}<button type="button" data-act="calibre-title" class="underline">${b.title_fix ? "Tidy it in Calibre" : "Edit title in Calibre"}</button> · <button type="button" data-act="confirm-book" class="underline" title="Reads its first pages to see if it is filed as the right book">Confirm book with AI</button></p>` : ""}
          ${manager && !(data.copies || []).some((c) => c.source === "calibre") ? `<p class="mt-1 text-xs text-slate-500"><button type="button" data-act="rename" class="underline">Edit title and author</button></p>` : ""}
        </div>
      </div>
      <div class="flex flex-wrap gap-1">${classChip(b)} ${reviewChip(b)} ${deepChip(b)} ${whyChip(b)} ${ageChip(b)} ${flagChips(b)} ${customChips(b)} ${contentIcons(b)}</div>
      ${b.genres || b.kind ? `<div class="flex flex-wrap gap-1">${genreChips(b)}</div>` : ""}
      ${hcTagsHTML(b)}
      ${b.spice_level !== null && b.spice_level !== undefined
        ? `<p class="text-xs text-slate-400">${b.spice_reason ? `<b class="text-slate-200">Why ${b.spice_level} 🌶️:</b> ${esc(b.spice_reason)}. ` : ""}${esc(PEPPERS[b.spice_level].desc)} <button type="button" data-peppers class="underline">About peppers</button></p>` : ""}
      ${blurbHTML(b, "rounded-lg bg-slate-800 p-3 text-slate-200")}
      ${b.summary_verdict ? `<p class="text-xs text-slate-400"><b class="text-slate-300">Rating note:</b> ${esc(b.summary_verdict)}</p>` : ""}
      ${(data.heads_up || []).length ? `<div class="rounded-lg border border-amber-500/40 bg-amber-900/20 p-2 text-sm text-amber-100"><b>Heads-up:</b> ${data.heads_up.map(esc).join(" · ")}</div>` : ""}
      ${b.old_rules ? `<p class="text-xs text-amber-300">Older rating: made under earlier rating rules.${manager ? " Re-analyze rates it with the current ones." : " A parent can re-rate it."}</p>` : ""}
      ${reviewChip(b) ? `<p class="rounded-lg bg-amber-900/30 p-2 text-sm text-amber-200">The AI wasn't sure of this rating${b.blurb || b.description ? "" : " (it had little to go on)"}.${!manager ? "" : data.big_model
        ? ` <button type="button" data-act="rerate-big" class="underline">Re-rate with the big model (${esc(data.big_model)})</button>` : " Check it and edit it, or mark it OK."}</p>` : ""}
      ${contentSection(b)}
      <div id="smart-section"></div>
      <div id="ask-section"></div>
      ${b.status === "error" && manager ? `<p class="text-sm text-rose-400">Last error: ${esc(b.analysis_error)}
        <button type="button" data-copy-err class="ml-1 text-xs underline">Copy</button>${can(state.user, "system") ? ` <button type="button" data-dx-err class="text-xs underline">Diagnose</button>` : ""}</p>` : ""}
      ${(b.blurb || b.description) ? `<div><span class="label">Blurb</span>
        <p class="text-sm leading-relaxed text-slate-300 whitespace-pre-line">${esc(b.blurb || b.description)}</p></div>` : ""}
      ${friend ? "" : bookCollectionsHTML(data.collections || [], manager)}
      <div><span class="label">In libraries</span><ul class="space-y-2">${copies || "<li class='text-sm text-slate-500'>Not in your libraries yet</li>"}</ul>${dupNote}
        ${manager && data.box_state === "found" ? `<button type="button" data-act="box-split" class="mt-1 block text-xs font-semibold text-sky-300 underline">This is a box set: split it into its books…</button>` : ""}
        ${manager && data.box_state === "split" ? `<p class="mt-1 text-xs text-slate-400">Split into its books (they show in the Library instead). <button type="button" data-act="box-split" class="underline">Change</button></p>` : ""}
        ${manager ? `<button type="button" data-act="same-as" class="mt-1 text-xs text-slate-400 underline">Same book as another title? (a TV tie-in, a reissue)</button>` : ""}</div>
      ${b.analysis_model ? `<p class="text-xs text-slate-500">${b.analysis_model.startsWith("manual: ")
        ? "Rated by hand by " + esc(b.analysis_model.slice(8)) : b.analysis_model.startsWith("deep: ") ? "Deep Scanned (whole book) by " + esc(b.analysis_model.slice(6)) : "Rated from the description by " + esc(b.analysis_model)}${b.analyzed_at ? " · " + esc(new Date(b.analyzed_at).toLocaleDateString()) : ""}</p>` : ""}
      ${b.approved ? `<p class="text-xs text-emerald-400">✓ Marked OK by ${esc(b.approved_by)}: shown to everyone, even if it matches their hide filters or content rules.</p>` : ""}
      ${friend ? "" : `<div id="deep-section"></div>
      <div id="audio-section"></div>`}
      <div id="libby-section"></div>
      ${!owned && !friend && state.user.role !== "restricted" ? buyLinksHTML(b, true) : ""}
      <div id="hc-more" class="space-y-2"></div>
      ${friend ? "" : `<div id="hl-section"></div>`}
      ${state.user.role === "restricted" ? "" : starsHTML(data.my_rating || 0)}
      ${friend || state.user.role === "restricted" || b.spice_level == null ? "" : `<div id="disagree-box" class="space-y-2">${disagreeHTML()}</div>`}
      ${finishedHTML(data)}
      ${manager ? verdictFormHTML(b) : ""}
      ${friend || state.user.role === "restricted" ? "" : myFieldsHTML()}
      ${parents ? ageAndNotesHTML(b, data.notes || [], manager, state.user) : ""}
      <div class="flex flex-wrap gap-2">
        ${data.downloadable ? `<a href="/api/books/${b.id}/download" class="btn-secondary">${data.has_audio ? "Download e-book" : "Download"}</a>` : ""}
        ${manager ? `<button data-act="analyze" class="btn-secondary">${b.classification ? "Re-analyze" : "Analyze now"}</button>
          <button data-act="approve" class="btn-secondary" title="Show this book even when it matches someone's hide filters or content rules">${b.approved ? "Remove OK mark" : "✓ Mark as OK"}</button>` : ""}
        ${data.my_delete_request && !friend
            ? `<button data-act="cancel-delete" class="btn-ghost" title="${esc(data.my_delete_request.reason || "")}">Delete requested · Cancel</button>`
            : friend ? "" : `<button data-act="remove" class="btn-ghost">Remove…</button>`}
        ${owned && can(state.user, "calibre") && b.delete_requests ? `<a href="#/deletions" data-close class="btn-ghost">Review delete requests (${b.delete_requests})</a>` : ""}
      </div>
      ${friend ? "" : removePanel(b, data, entries, owned, state.user)}
      ${!owned && !friend ? `<p data-free-status class="mb-2 text-xs text-slate-500"></p>` : ""}
      <div class="sticky -bottom-6 -mx-6 -mb-6 flex flex-wrap gap-2 border-t border-slate-800 bg-slate-900/95 px-6 py-3 backdrop-blur">
        ${readable ? `<a href="/reader.html?id=${b.id}" class="btn-primary"><span class="ms" aria-hidden="true">local_library</span>Read</a>` : ""}
        ${on(state.user, "queue") ? `<button data-act="queue" class="${readable ? "btn-secondary" : "btn-primary"}">${owned || friend ? "＋ Nightstand" : "＋ Nightstand (to get)"}</button>` : ""}
        ${data.free && !owned && !friend ? `<button data-act="free" class="btn-primary" title="A public-domain copy from Project Gutenberg goes into the library">Add to NovelCheck (free)</button>` : ""}
        ${!owned && !friend ? (data.my_wish ? `<button data-act="unwish" class="btn-ghost" title="Remove it from your wishlist">On your wishlist · Remove</button>` : `<button data-act="wish" class="btn-secondary">Add to Wishlist</button>`) : ""}
        ${manager ? `<button data-act="edit-verdict" class="btn-secondary">Edit rating</button>` : ""}
      </div>
    </div>`;
  const refresh = () => {
    dlg.close();
    onChange?.();
  };
  if (dlg.querySelector("#disagree-box")) bindDisagree(dlg.querySelector("#disagree-box"), b);
  if (manager) bindVerdictForm(dlg, b.id, refresh);
  if (parents) bindAgeAndNotes(dlg, b, data.notes || [], state.user, onChange);
  bindMyFields(dlg, b.id);
  // The free-copy answer is looked up after the window is open (it can take seconds), then the button is added to the footer.
  if (!data.free && !owned && !friend) {
    const status = dlg.querySelector("[data-free-status]");
    if (status) status.textContent = "Looking for a free copy…";
    get(`/api/free?title=${encodeURIComponent(b.title)}&author=${encodeURIComponent(b.author || "")}`).then((r) => {
      const foot = dlg.querySelector(".sticky.border-t");
      if (status) status.textContent = !r || r.can_add === false ? "" : r.free ? `A free copy is available (${r.from || "free"}).` : `No free copy found in ${r.looked_in > 1 ? `Project Gutenberg or your ${r.looked_in - 1} other catalog${r.looked_in > 2 ? "s" : ""}` : "Project Gutenberg"}.`;
      if (!r?.free || !foot || foot.querySelector('[data-act="free"]')) return;
      foot.insertAdjacentHTML("afterbegin", `<button data-act="free" class="btn-primary" title="A free copy (${esc(r.from || "public domain")}) goes into the library">Add to NovelCheck (free)</button>`);
    }).catch(() => { if (status) status.textContent = ""; });
  }
  dlg.onclick = async (e) => {
    if (e.target === dlg || e.target.closest("[data-close]")) return dlg.close();
    if (e.target.closest("[data-peppers]")) return openPepperGuide();
    if (e.target.closest("[data-copy-err]")) return copyText(`${b.title}: ${b.analysis_error}`);
    if (e.target.closest("[data-dx-err]")) {
      dlg.close();
      return diagnoseLater(`Rating "${b.title}" failed: ${b.analysis_error}`);
    }
    const act = e.target.closest("[data-act]")?.dataset.act;
    if (act === "rerate-big") {
      if (await attempt(() => post(`/api/books/${b.id}/rerate-big`), "Re-rating on the Deep Scan machine; the new rating shows when it's done")) e.target.closest("[data-act]").remove();
    } else if (act === "box-split") {
      import("./boxsets.js").then((m) => m.openBoxSets(refresh, b.id, state));
    } else if (act === "same-as") {
      import("./sameas.js").then((m) => m.openSameAs(b, (kept) => {
        dlg.close();
        openBook(kept, state, onChange);
        onChange?.();
      }));
    } else if (act === "rename") {
      import("./bookrename.js").then((m) => m.openRename(b, (id) => {
        dlg.close();
        openBook(id, state, onChange);
        onChange?.();
      }));
    } else if (act === "confirm-book") {
      import("./confirmbook.js").then((m) => m.openConfirm(b, cw, async (id) => {
        dlg.close();
        await openBook(id, state, onChange);
        newCover(dlg, id);
        onChange?.();
      }));
    } else if (act === "calibre-title") {
      openTitleEdit(b, calibreIds, cw, refresh);
    } else if (act === "remove-from") {
      const cat = e.target.closest("[data-cat]").dataset.cat;
      const name = data.copies.find((c) => String(c.catalog_id) === cat)?.catalog_name || "this library";
      if (!confirm(`Take "${b.title}" out of ${name}? Nothing is deleted from your device or Calibre.`)) return;
      if (await attempt(() => del(`/api/catalogs/${cat}/books/${b.id}`), `Removed from ${name}`)) refresh();
    } else if (act === "change-cover") {
      openCoverPicker(b, () => { newCover(dlg, b.id); onChange?.(); });
    } else if (act === "wrong-cover") {
      if (await reportCover(b)) e.target.closest("[data-act]").replaceWith(Object.assign(document.createElement("span"),
        { className: "text-xs text-slate-500", textContent: "Cover reported" }));
    } else if (act === "edit-verdict" || act === "cancel-verdict") {
      const form = $("#verdict-form", dlg);
      form.classList.toggle("hidden", act === "cancel-verdict");
      if (act === "edit-verdict") form.scrollIntoView({ block: "start", behavior: reduceMotion() ? "auto" : "smooth" });
    } else if (act === "approve") {
      const ok = await attempt(() => put(`/api/books/${b.id}/approval`, { approved: !b.approved }),
        b.approved ? "OK mark removed" : "Marked OK: it will show even when filters would hide it");
      if (ok) refresh();
    } else if (act === "request-delete") {
      const reason = prompt("Why should this book be deleted? (optional)\nAn admin will review it.", "");
      if (reason === null) return;
      const ok = await attempt(() => post(`/api/books/${b.id}/delete-request`, { reason }), state.user.role === "admin" ? "Delete requested." : "Delete requested. It is hidden from your pages while an admin reviews it.");
      if (ok) refresh();
    } else if (act === "remove") {
      $("#remove-panel", dlg).classList.toggle("hidden");
    } else if (act === "delete-files") {
      if (!confirm(`Delete "${b.title}" from Calibre for good? It goes to Calibre's recycle bin; its rating and cover stay in NovelCheck.`)) return;
      if (await attempt(() => post(`/api/books/${b.id}/delete-request`, { reason: "Main admin: delete the files" }))) { dlg.close(); location.hash = "#/deletions"; }
    } else if (act === "hide-book") {
      if (await attempt(() => post("/api/me/left", { book_id: b.id, choice: "hide" }), "Removed from your library. The Kindle page shows it again.")) { dlg.close(); onChange?.(); }
    } else if (act === "free") {
      const btn = e.target.closest("[data-act]");
      btn.disabled = true;
      btn.textContent = "Adding…";
      const ok = await attempt(() => post("/api/free/add", { title: b.title, author: b.author }), "Added to the library; it shows up in a minute");
      if (ok) {
        btn.textContent = "Added: it shows in the Library soon";
        const q = dlg.querySelector('[data-act="queue"]');
        if (q) q.textContent = "＋ Nightstand"; // it is in the library now: the Nightstand button no longer says "to get"
      }
      else { btn.disabled = false; btn.textContent = "Add to NovelCheck (free)"; }
    } else if (act === "wish") {
      // Before asking the family to buy it: say where it can be had for free or borrowed, and let the person choose.
      const have = borrowNote(await libbyAnswer, data.free);
      if (have && !confirm(`${have}\n\nAdd it to the family wishlist anyway?`)) return;
      const note = prompt("Add a note for the family? (optional)", "");
      if (note === null) return;
      if (await attempt(() => post(`/api/books/${b.id}/wish`, { note }), "Added to the family wishlist")) refresh();
    } else if (act === "unwish") {
      if (await attempt(() => del(`/api/books/${b.id}/wish`), "Removed from your wishlist")) refresh();
    } else if (act === "cancel-delete") {
      const ok = await attempt(() => del(`/api/books/${b.id}/delete-request`), "Delete request canceled");
      if (ok) refresh();
    } else if (act === "queue") {
      const btn = e.target.closest("[data-act]");
      if (await attempt(() => post("/api/queue", { book_id: b.id }), "Added to your Nightstand")) {
        btn.textContent = "✓ On your Nightstand";
        btn.disabled = true;
      }
    } else if (act === "analyze") {
      const ok = await attempt(() => post(`/api/books/${b.id}/analyze`), "In line to be rated");
      if (ok) {
        dlg.close();
        onChange?.();
      }
    }
  };
  dlg.showModal();
  if (!friend) {
    renderDeepSection($("#deep-section", dlg), b.id, state.user, b.title);
    askBox($("#ask-section", dlg), b, state.user);
    mountSmart($("#smart-section", dlg), b.id);
    renderAudioSection($("#audio-section", dlg), data, b, state);
    bindBookCollections(dlg, b.id, manager, data.collections || []);
  }
  libbyAnswer = renderBookLibby($("#libby-section", dlg), b.id);
  if (!friend) renderBookHighlights($("#hl-section", dlg), b);
  if (!friend) renderHCMore($("#hc-more", dlg), b, { hasAudio: data.has_audio, open: (other) => (dlg.close(), openBook(other, state, onChange)) });
  bindStars(dlg, b.id);
  bindFinished(dlg, b.id);
}

// realPaths are a copy's files, without the markers of books that came from a
// list (claimed from an event, or listed on one).
const realPaths = (e) => e.paths.filter((p) => !/^(claimed|event|discover|list):/.test(p));

// removePanel is the one Remove… button's choices: what "remove" can mean for this person and book.
function removePanel(b, data, entries, owned, user) {
  const lists = [...entries.values()].filter((e) => !e.from_box && (data.editable_catalogs || []).includes(e.catalog_id) && e.source !== "calibre");
  const choice = (act, label, note, extra = "") => `<button type="button" data-act="${act}" ${extra} class="block w-full rounded-lg bg-slate-800/60 p-2 text-left hover:bg-slate-800">
    <span class="font-medium">${label}</span><span class="block text-xs text-slate-400">${note}</span></button>`;
  return `<div id="remove-panel" class="hidden space-y-2 rounded-lg border border-slate-700 p-3 text-sm"><p class="font-semibold">Remove “${esc(b.title)}”</p>
    ${choice("hide-book", "From my library", "Only you stop seeing it. The Kindle page can show it again.")}
    ${lists.map((e) => choice("remove-from", `From “${esc(e.catalog_name)}”`, "It leaves that list; nothing is deleted.", `data-cat="${e.catalog_id}"`)).join("")}
    ${owned && !data.my_delete_request ? choice("request-delete", "Ask to delete it for good", "It's hidden from you at once; the main admin decides.") : ""}
    ${user.owner && owned ? choice("delete-files", "Delete its files (main admin)", "From Calibre; you confirm on the delete list.") : ""}
    <p class="text-xs text-slate-500">Its rating and cover always stay in NovelCheck.</p></div>`;
}
