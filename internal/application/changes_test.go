package application_test

import (
	"fmt"
	"testing"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/domain/record"

	"inkfudge/testkit"
)

// changedFrom is a batch made from the first of two with one thing changed.
func changedFrom(what, name string, was, now record.Entry) *testkit.Mine {
	return testkit.Over(was, now.With("change", what).With("changed", name).Linked("before", was.No))
}

// FR-095: a batch is copied with the one thing that is changed; what it did names it.
func TestOneChangeAtATime(t *testing.T) {
	t.Parallel()
	m := testkit.Over(testkit.Batches()[:secondGo]...)
	r := reads(t, m).Tap("One change at a time").Sees("Vanilla fudge, second go").Misses("It was", "It will be")
	if r.Offers("Begin the batch") {
		t.Error("a batch without a change can be begun")
	}
	r.Tap("Beating began at").Sees("60 °C").Tap("It will be").Sees("It was 60 °C.", "From 0 to 250.").Types("60")
	if r.Offers("Begin the batch") {
		t.Error("the same again is taken for a change")
	}
	r.Tap("It will be", "Leave it as it was", "It will be").Types("45").Tap("Begin the batch").Sees("45 °C", "What the change did")
	if e := kept(t, m, secondGo+1); e.Facts["beat-at"] != "45" || e.Facts["change"] != "beat-at" || e.Refs["before"] != secondGo {
		t.Errorf("begun as %+v", e)
	}
	r.Tap("What the change did").Sees("Beating began at", "60 °C", "45 °C", "Nothing else you wrote down differs.").Tap("Their logs").Sees("Side by side")
	reads(t, m).Tap("One change at a time").Sees("Beating began at").Tap("Change one thing", "Leave it").Sees("latest first")
}

// FR-095: a second difference is named, a third as well; the grain says how it came out.
func TestWhateverElseDiffersIsNamed(t *testing.T) {
	t.Parallel()
	r := on(reads(t, testkit.Over(testkit.Batches()...)), mine("changed", thirdGo, ""))
	r.Sees("3 things", "Room", "End point", "Beaten for", "Three other things were not the same, so the smoother grain").Tap("Try it again").Sees("Beating began at", "60 °C", "45 °C")
	was := batch(1, "Fudge, one").With("pan", "steel").With("grain", "fine")
	one := changedFrom("beat-at", "", was, batch(2, "Toffee").With("beat-at", "45").With("pan", "copper").With("grain", "coarse"))
	on(reads(t, one), mine("changed", 2, "")).Sees("1 thing", "One other thing was not the same, so the coarser grain", "copper").Tap("Side by side").Sees("Two batches prove little")
	still := changedFrom("beat-at", "", was, batch(2, "Fudge, two").With("beat-at", "45").With("pan", "copper"))
	on(reads(t, still), mine("changed", 2, "")).Sees("so how it came out cannot")
}

// FR-095: more differences than the page has room for are counted.
func TestManyDifferences(t *testing.T) {
	t.Parallel()
	now := batch(2, "Two").With("beat-at", "45")
	for i := range 12 {
		now = now.Holding(i, record.Ingredient{Name: fmt.Sprintf("Thing %d", i), Grams: "5"})
	}
	on(reads(t, changedFrom("beat-at", "", batch(1, "One"), now)), mine("changed", 2, "")).Sees("12 things", "4 more differ.", "12 other things")
}

// FR-095: an ingredient is the one change, by its grams or by another in its place.
func TestAnIngredientIsChanged(t *testing.T) {
	t.Parallel()
	m := testkit.Over(append(testkit.Batches()[:secondGo], batch(5, "Bare"))...)
	r := on(reads(t, m), mine("change", 0, "")).Misses("An ingredient").Tap("Start from", "Vanilla fudge, second go", "An ingredient", "Butter").Sees("50 g")
	r.Tap("It will be").Sees("Butter, g").Types("60").Tap("Begin the batch").Sees("Butter 60 g")
	if e := kept(t, m, 6); e.Facts["before"] != "715" {
		t.Errorf("%s g went in", e.Facts["before"])
	}
	r.Tap("What the change did").Sees("Butter", "50 g", "60 g", "Nothing else").Tap("Try it again").Sees("60 g").Tap("Start from", "Bare").Misses("It will be")

	loose := batch(1, "Loose").Holding(0, record.Ingredient{Name: "a cup of milk"}).Holding(1, record.Ingredient{Name: "a pinch of salt"})
	m = testkit.Over(loose)
	r = on(reads(t, m), mine("change", 0, "")).Tap("An ingredient", "a cup of milk", "It will be").Types("CREAM").Tap("Begin the batch").Sees("CREAM")
	r.Tap("What the change did").Sees("a cup of milk", "CREAM").Tap("Try it again")
	on(r, mine("which", 0, "")).Sees("a cup of milk")
}

// FR-095: ingredients that came, went or changed stand by name; a change that was put back since says so.
func TestIngredientsThatDiffer(t *testing.T) {
	t.Parallel()
	has := func(e record.Entry, of ...record.Ingredient) record.Entry {
		e.Lines = of
		return e
	}
	sugar, milk, honey := record.Ingredient{Name: "Sugar", Grams: "500"}, record.Ingredient{Name: "Milk"}, record.Ingredient{Name: "Honey", Grams: "20"}
	more := changedFrom("ingredient", "Sugar", has(batch(1, "One"), sugar, milk), has(batch(2, "Two"), record.Ingredient{Name: "Sugar"}, record.Ingredient{Name: "Milk", Grams: "90"}, honey))
	on(reads(t, more), mine("changed", 2, "")).Sees("Sugar", "500 g", "Milk", "90 g", "Honey 20 g", "none", "2 things")
	less := changedFrom("ingredient", "Sugar", has(batch(1, "One"), sugar, milk), has(batch(2, "Two"), sugar))
	on(reads(t, less), mine("changed", 2, "")).Sees("as it was", "Milk", "none", "One other thing")
	gone := changedFrom("ingredient", "Sugar", has(batch(1, "One"), sugar), has(batch(2, "Two"), honey))
	on(reads(t, gone), mine("changed", 2, "")).Tap("Try it again").Sees("Sugar")
	never := changedFrom("ingredient", "Cream", has(batch(1, "One"), sugar), has(batch(2, "Two"), sugar))
	on(reads(t, never), mine("changed", 2, "")).Sees("Cream").Tap("Try it again").Misses("It will be")
}

// FR-095: a change that is no measure is written in words, one of a short fact as well.
func TestSomethingElseIsChanged(t *testing.T) {
	t.Parallel()
	m := testkit.Over(batch(1, "Fudge").With("pan", "steel"))
	r := on(reads(t, m), mine("change", 0, "")).Tap("Something else", "It will be").Sees("It was not written down.").Types("STIRRED LESS").Sees("STIRRED LESS").Tap("Begin the batch")
	r.Tap("What the change did").Sees("Something else", "STIRRED LESS").Tap("Try it again").Sees("STIRRED LESS").Tap("Leave it")
	on(r, mine("change", 0, "")).Tap("Start from", "Fudge", "Pan", "It will be").Sees("It was steel.").Types("COPPER").Tap("Begin the batch")
	if e := kept(t, m, 3); e.Facts["pan"] != "COPPER" || e.Words[diary.Name].Typed != "Fudge, again" {
		t.Errorf("begun as %+v", e)
	}
}
