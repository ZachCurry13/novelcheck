// The Reading stats tab strip (2.1.88): the five tabs of stats.js, then Highlights, Reading log and Challenges, pages
// of their own that used to be buttons in the corner. The pages of their own show the same strip at their top.
import { tabStrip } from "./tabs.js";

// "report" was called Highlights until 2.1.88; Highlights now means only the passages you marked.
export const STATS_TABS = { report: "Summary", books: "Books", calendar: "Calendar", records: "Records", trophies: "Trophies" };
export const statsPageTabs = () => [["highlights", "Highlights"], ["readinglog", "Reading log"], ["challenges", "Challenges"]].map(([k, l]) => [k, l, `#/${k}`, false]);

// statsTabsHTML is the strip for a page of its own (active is its key): every tab is a link.
export const statsTabsHTML = (active) => tabStrip({
  id: "stats-tabs", label: "Reading stats", active,
  tabs: [...Object.entries(STATS_TABS).map(([k, l]) => [k, l, `#/stats?tab=${k}`, false]), ...statsPageTabs()],
});
