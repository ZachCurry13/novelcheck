package ollama

// NeedGB is the graphics memory a model of sizeGB needs to run entirely on the card: its size plus working room.
func NeedGB(sizeGB float64) float64 { return sizeGB + headroomGB }

// FitOf says how a model of sizeGB sits on a card with vramGB: "fits" (with working room, so it runs fast), "tight"
// (the model itself fits but its working room does not, so part runs on the processor) or "too_big".
func FitOf(sizeGB, vramGB float64) string {
	switch {
	case NeedGB(sizeGB) <= vramGB:
		return "fits"
	case sizeGB <= vramGB:
		return "tight"
	}
	return "too_big"
}

// CatalogWritten is when the hand-written Catalog was last reviewed. Update it with the list, so the page can say
// how old the suggestions are.
const CatalogWritten = "2026-09-24"
