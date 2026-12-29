package titles

import "testing"

func TestSeriesInName(t *testing.T) {
	want := Guess{Title: "Low Water", Author: "Mara Ellison"}
	for _, name := range []string{
		"Harbor_Lights_The_Lost_Logs_10_Low_Water_-_Mara_Ellison.epub",
		"Harbor Lights The Lost Logs #10 Low Water - Mara Ellison (z-lib.org).epub",
		"Mara Ellison - Harbor Lights The Lost Logs 10 Low Water.epub",
		"Mara Ellison - Harbor Lights The Lost Logs 10 - Low Water.epub",
	} {
		if got, series, n := SeriesInName(name); got != want || series != "Harbor Lights The Lost Logs" || n != 10 {
			t.Errorf("%s: %+v %q %g", name, got, series, n)
		}
	}
	for _, name := range []string{"", "Low Water - Mara Ellison.epub", "1984 - George Orwell.epub", "Catch 22 - Joseph Heller.epub", "Low Water 10.epub", "Harbor Lights 10 Low Water.epub"} {
		if got, series, _ := SeriesInName(name); series != "" {
			t.Errorf("%q gives no series: %+v %q", name, got, series)
		}
	}
}
