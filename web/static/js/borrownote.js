// Where a book can be had without asking the family to buy it, said in a sentence for the wishlist question.
export function borrowNote(libby, hasFree) {
  const lib = (libby?.libraries || []).find((l) => l.availability?.found) || null;
  const a = libby?.availability?.found ? libby.availability : lib?.availability;
  const parts = [];
  if (a?.found) parts.push(a.available ? `It is available to borrow now at ${a.library || "your library"} (Libby).` : `It is at ${a.library || "your library"} (Libby): ${a.holds} hold${a.holds === 1 ? "" : "s"}.`);
  if (hasFree) parts.push("A free public-domain copy can be added to NovelCheck.");
  return parts.join(" ");
}
