package puzzle

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/razzie-cloud/gomoku/internal/game"
)

func TestReplacementsKeepOriginalPositionsTacticsAndBookmarks(t *testing.T) {
	expected := map[int]string{3: "D9", 14: "C11", 15: "H6", 22: "L9", 25: "B13"}
	if len(All) != 30 || len(Original) != 30 || len(Replacements) != len(expected) {
		t.Fatal("collection size changed")
	}
	for i, current := range All {
		original := Original[i]
		old, ok := Get(original.ID)
		if !ok || !reflect.DeepEqual(old, original) {
			t.Fatal("original bookmark changed", original.ID)
		}
		coordinate, replaced := expected[current.Number]
		if !replaced {
			if !reflect.DeepEqual(current, original) {
				t.Fatal("unaffected puzzle changed", current.Number)
			}
			continue
		}
		if current.ID == original.ID || current.Number != original.Number || current.Turns != original.Turns || current.Initial.Size != original.Initial.Size || current.Initial.Turn != original.Initial.Turn || !reflect.DeepEqual(current.Proof, original.Proof) {
			t.Fatal("replacement changed identity/shape/tactic", current.Number)
		}
		edits := 0
		for cell, c := range []byte(current.Initial.Cells) {
			if c == original.Initial.Cells[cell] {
				continue
			}
			edits++
			if original.Initial.Cells[cell] != '.' || c != game.Other(original.Initial.Turn)[0] || game.Coordinate(current.Initial.Size, cell) != coordinate {
				t.Fatal("unexpected replacement edit", current.Number, cell)
			}
		}
		if edits != 1 {
			t.Fatal("replacement must differ by exactly one added stone", current.Number, edits)
		}
	}
	definitions := map[string]bool{}
	for _, p := range Definitions() {
		if definitions[p.ID] {
			t.Fatal("duplicate seed", p.ID)
		}
		definitions[p.ID] = true
	}
	if len(definitions) != 67 {
		t.Fatal("missing legacy/current definitions", len(definitions))
	}
	// The complete original bundle remains structurally identical when encoded.
	encoded, err := json.Marshal(Original)
	if err != nil {
		t.Fatal(err)
	}
	var canonical any
	if err := json.Unmarshal(prepared, &canonical); err != nil {
		t.Fatal(err)
	}
	expectedJSON, err := json.Marshal(canonical)
	if err != nil {
		t.Fatal(err)
	}
	var actual any
	json.Unmarshal(encoded, &actual)
	actualJSON, _ := json.Marshal(actual)
	if string(actualJSON) != string(expectedJSON) {
		t.Fatal("published originals changed")
	}
}
