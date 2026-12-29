package titles

import "testing"

func TestWithoutSeries(t *testing.T) {
	const logs = "Tidewater: The Lost Logs"
	for _, c := range []struct {
		title, series string
		index         float64
		want          string
	}{
		{"The Lost Logs: Low Water", logs, 1, "Low Water"},
		{"The Iron Quay: The Lost Logs: The Last Days of the Pier", logs, 5, "The Last Days of the Pier"},
		{"Tidewater: The Lost Logs 11: The Pilot", logs, 11, "The Pilot"},
		{"Tidewater - The Lost Logs, Book 3 - Ebb: A Story", logs, 3, "Ebb: A Story"},
		{"Low Water", logs, 2, "Low Water"},
		{"The Lost Logs", logs, 2, "The Lost Logs"},
		{"The Iron Quay: A Pier Story", logs, 2, "The Iron Quay: A Pier Story"},
		{"Tidewater #10: The Slope", "Tidewater", 10, "The Slope"},
		{"Tidewater: The Far Shore", "The Tidewater", 2, "The Far Shore"},
		{"Tidewater: 2", "Tidewater", 2, "Tidewater: 2"},
		{"Tidewater: How a Harbor Dried Up", "Tidewater", 1, "Tidewater: How a Harbor Dried Up"}, // the book gives the series its name
		{"Tidewater: How a Harbor Dried Up", "Tidewater", 0, "Tidewater: How a Harbor Dried Up"},
		{"The Lost Logs: Low Water", "", 0, "The Lost Logs: Low Water"},
	} {
		if got := WithoutSeries(c.title, c.series, c.index); got != c.want {
			t.Errorf("%q in %q #%g: %q, want %q", c.title, c.series, c.index, got, c.want)
		}
	}
}

func TestOnlyPlace(t *testing.T) {
	for _, c := range []struct {
		title, series string
		n             float64
		want          bool
	}{
		{"The Lost Logs # 10", "Tidewater The Lost Logs", 10, true},
		{"Lost logs 05", "Tidewater: The Lost Logs", 5, true},
		{"Tidewater 5.7", "Tidewater", 5.7, true},
		{"The Lost Logs # 10", "Tidewater The Lost Logs", 11, false},
		{"Low Water 10", "Tidewater: The Lost Logs", 10, false},
		{"The Lost Logs 10: Low Water", "Tidewater: The Lost Logs", 10, false},
		{"The Lost Logs", "Tidewater: The Lost Logs", 10, false},
		{"", "", 0, false},
	} {
		if got := OnlyPlace(c.title, c.series, c.n); got != c.want {
			t.Errorf("%q in %q #%g: %v", c.title, c.series, c.n, got)
		}
	}
}
