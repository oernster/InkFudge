package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/testkit/leafkit/ledger"

	"inkfudge/testkit"
)

// FR-097: a copy is written with its tables; brought in again it adds nothing, one with a new batch adds that.
func TestACopyOutAndIn(t *testing.T) {
	t.Parallel()
	m := testkit.Over(testkit.Batches()...)
	r := reads(t, m).Tap("A copy").Sees("batches.csv", "logs.csv", "recipes.csv").Tap("Write a copy").Sees("8 entries")
	if len(m.Copies.Tables) != 3 {
		t.Errorf("%d tables were written", len(m.Copies.Tables))
	}
	if r.Tap("Bring a copy in").Sees("Nothing in it is new").Offers("Add the new ones") {
		t.Error("what is here is offered again")
	}
	empty := testkit.Over()
	empty.Copies.Kept = m.Copies.Kept
	in := reads(t, empty).Tap("Bring a copy in").Sees("8 entries").Tap("Add the new ones").Sees("5, latest first")
	if len(empty.Store.All) != sample {
		t.Errorf("%d entries came in", len(empty.Store.All))
	}
	in.Tap("A copy", "Bring a copy in").Sees("Nothing in it is new")
	on(in, mine("changed", 0, ""))
	for _, e := range empty.Store.All {
		if from := e.Refs["before"]; from > 0 && !strings.Contains(kept(t, empty, from).Words[diary.Name].Typed, "second go") {
			t.Errorf("%d is now made from %d", e.No, from)
		}
	}
}

// FR-098: a copy that is not whole says where it breaks off and leaves the entries as they were.
func TestACopyCutShort(t *testing.T) {
	t.Parallel()
	m := testkit.Over(testkit.Batches()...)
	m.Copies.Kept = map[string][]record.Entry{"2026-12-20": nil}
	m.Copies.Bad = &diary.Broken{File: diary.EntriesFile, Where: "line 187", Wanted: "the rest of an entry"}
	r := reads(t, m).Tap("A copy", "Bring a copy in").Sees("This copy is not whole", "line 187", "Nothing was added").Tap("Try again").Sees("line 187")
	if r.Offers("Add the new ones") || !same(m.Store.All, testkit.Batches()) {
		t.Error("something of it was taken in")
	}
}

func same(a, b []record.Entry) bool {
	return slices.EqualFunc(a, b, func(a, b record.Entry) bool { return a.No == b.No && a.Same(b) })
}

// FR-099: it is asked first, with what goes; No leaves everything as it was.
func TestDeletingABatch(t *testing.T) {
	t.Parallel()
	m := testkit.Over(testkit.Batches()...)
	r := on(reads(t, m), mine("batch", thirdGo, "")).Tap("Delete").Sees("Vanilla fudge, third go, 27 December 2026", "11 temperatures", "four other batches", "cannot be brought back")
	if r.Tap("No, keep it").Sees("My batch"); !same(m.Store.All, testkit.Batches()) {
		t.Error("No changed something")
	}
	r.Tap("Delete", "Yes, delete it").Sees("4, latest first").Misses("third go")
	if len(m.Store.All) != sample-1 {
		t.Errorf("%d are left", len(m.Store.All))
	}
	nowhere(t, m, mine("batch", thirdGo, ""))
}

// FR-100: an entry that cannot be saved stays, says so and is saved once that can be done; so do strokes of the
// notes that belong to it.
func TestABatchThatCannotBeSaved(t *testing.T) {
	t.Parallel()
	m := testkit.Over(testkit.Batches()...)
	m.Store.Err = ledger.ErrFull
	r := on(reads(t, m), mine("batch", firstGo, "")).Tap("Pan").Types("COPPER").Sees("This could not be saved", "first go")
	r.Tap("Go back to it").Sees("COPPER")
	m.Store.Err = nil
	r.Tap("Heat").Types("GAS")
	if e := kept(t, m, firstGo); e.Facts["pan"] != "COPPER" || e.Facts["heat"] != "GAS" {
		t.Errorf("kept is %+v", e)
	}
	m.Put("4.saw", ink.Words{})
	if m.Unwrites(func(string) error { return nil }); m.Keep() && !m.Log.Says("") {
		t.Error("nothing was there to keep")
	}
}
