package inventory

import "testing"

// TestFilterDoesNotOverwriteItsInput checks the promise Filter makes to its callers. An
// inventory is filtered many times over, once per plot, per year and per species, and every
// one of those calls reads the same records. A filter that hands back a view of the slice it
// was given would leave the second caller reading the answer of the first.
func TestFilterDoesNotOverwriteItsInput(t *testing.T) {
	stems := []Stem{
		{ID: "S1", PlotID: "P1", Cohort: "C1", Species: "pinus",
			PlantedYear: 2015, MeasuredYear: 2024, DiameterCm: 10, HeightM: 8, Status: StatusLive},
		{ID: "S2", PlotID: "P1", Cohort: "C1", Species: "pinus",
			PlantedYear: 2015, MeasuredYear: 2024, Status: StatusDead},
		{ID: "S3", PlotID: "P2", Cohort: "C2", Species: "quercus",
			PlantedYear: 2015, MeasuredYear: 2024, DiameterCm: 12, HeightM: 9, Status: StatusLive},
		{ID: "S4", PlotID: "P2", Cohort: "C2", Species: "quercus",
			PlantedYear: 2015, MeasuredYear: 2024, Status: StatusMissing},
	}
	original := append([]Stem(nil), stems...)

	live := Live(stems)
	if len(live) != 2 {
		t.Fatalf("Live kept %d of 4 record(s), want 2", len(live))
	}
	for index := range stems {
		if stems[index] != original[index] {
			t.Fatalf("position %d of the input became %+v, it was %+v",
				index, stems[index], original[index])
		}
	}

	// The second filter reads the records the first one was given, not its answer.
	oaks := Filter(stems, func(stem Stem) bool { return stem.Species == "quercus" })
	if len(oaks) != 2 || oaks[0].ID != "S3" || oaks[1].ID != "S4" {
		t.Fatalf("Filter by species came back with %d record(s): %+v", len(oaks), oaks)
	}
	if live[0].ID != "S1" || live[1].ID != "S3" {
		t.Fatalf("the earlier answer became %s and %s", live[0].ID, live[1].ID)
	}
	for index := range stems {
		if stems[index] != original[index] {
			t.Fatalf("position %d of the input became %+v, it was %+v",
				index, stems[index], original[index])
		}
	}

	// Writing to the answer does not reach the records it came from.
	live[0].DiameterCm = 99
	if stems[0].DiameterCm != 10 {
		t.Fatalf("the input diameter became %g, it was 10", stems[0].DiameterCm)
	}
}
