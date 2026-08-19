package domain

import "testing"

func TestNormalizeLabelsCopiesAndCleansValues(t *testing.T) {
	labels := map[string]string{" Chip_Lot ": " North ", "": "ignored", "empty": " "}
	got := NormalizeLabels(labels)
	if got["chip_lot"] != "North" || len(got) != 1 {
		t.Fatalf("labels=%v", got)
	}
	got["chip_lot"] = "changed"
	if labels[" Chip_Lot "] != " North " {
		t.Fatal("source labels were mutated")
	}
}
