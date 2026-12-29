package application_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/testkit/leafkit"
	"remarkablepro-common/testkit/leafkit/ledger"

	"inkfudge/internal/application"
	"inkfudge/testkit"
)

// The entries of the pictures by their numbers.
const (
	byHand      = 1
	firstGo     = 3
	secondGo    = 4
	thirdGo     = 5
	fudgeRecipe = 6
	sample      = 8 // so many there are
)

// mine is a page of My batches.
func mine(view string, no int, with string) leaves.Link {
	id := ""
	if no > 0 {
		id = strconv.Itoa(no)
	}
	return leaves.Link{Subject: application.Mine, Place: leaves.Place{View: view, ID: id, With: with}}
}

// reads is a reader on the page My batches opens on.
func reads(t *testing.T, m *testkit.Mine) *leafkit.Reader {
	t.Helper()
	return &leafkit.Reader{TB: t, Book: m, At: mine("", 0, "")}
}

// on takes a reader to a page.
func on(r *leafkit.Reader, to leaves.Link) *leafkit.Reader {
	r.At = to
	return r
}

// kept is an entry as the store has it.
func kept(t *testing.T, m *testkit.Mine, no int) record.Entry {
	t.Helper()
	i := slices.IndexFunc(m.Store.All, func(e record.Entry) bool { return e.No == no })
	if i < 0 {
		t.Fatalf("there is no entry %d", no)
	}
	return m.Store.All[i]
}

// batch is a batch with only a name.
func batch(no int, name string) record.Entry {
	return record.Entry{No: no, Sort: "batch", Day: testkit.Today}.Writing(diary.Name, testkit.Typed(name))
}

// nowhere fails where a page is there that should not be.
func nowhere(t *testing.T, m *testkit.Mine, to ...leaves.Link) {
	t.Helper()
	for _, at := range to {
		if of, has := m.Leaf(at, nil); has {
			t.Errorf("%v: there is %q", at, of.Title)
		}
	}
}

// FR-091: a copy of a recipe held here is the reader's own; the one held here stays as it is when the copy changes.
func TestARecipeOfOnesOwn(t *testing.T) {
	t.Parallel()
	m := testkit.Over()
	before := leafkit.Of(must(t, m, m.Leads("recipe/tablet-1"))).Says()
	r := reads(t, m)
	r.Tap("A recipe").Sees("No recipe of yours is written down yet.").Tap("Copy one held here")
	r.Tap(ways(r)[0]).Sees("Begun from")
	copied := m.Store.All[0]
	if from := m.Almanac.Recipes.One(copied.Facts[diary.FromHeld]); from == nil || len(from.Amounts) != len(copied.Lines) {
		t.Fatalf("%+v is no copy", copied)
	}
	for i, line := range copied.Lines {
		if line.Name == "" {
			t.Errorf("line %d has no name", i)
		}
	}
	r.Tap("Its name").Types("MINE").Sees("MINE")
	on(r, mine("recipes", 0, "")).Sees("MINE", "begun from ").Tap("New recipe").Tap("Its name").Types("ALL MINE")
	on(r, mine("recipes", 0, "")).Sees("your own from the start")
	if after := leafkit.Of(must(t, m, m.Leads("recipe/tablet-1"))).Says(); after != before {
		t.Errorf("the recipe held here is now %s", after)
	}
}

// must is a page there has to be.
func must(t *testing.T, m *testkit.Mine, at leaves.Link) leaves.Leaf {
	t.Helper()
	of, has := m.Leaf(at, nil)
	if !has {
		t.Fatalf("%v is no page", at)
	}
	return of
}

// ways are the names of the rows of a list.
func ways(r *leafkit.Reader) (out []string) {
	for _, c := range r.Leaf().Wide {
		for _, b := range c.Blocks {
			if of, is := b.(leaves.Items); is {
				for _, row := range of.Rows {
					out = append(out, row.Name)
				}
			}
		}
	}
	return out
}

// FR-091: every recipe held here that says how much goes in can be copied, whole.
func TestEveryRecipeHeldHereCanBeCopied(t *testing.T) {
	t.Parallel()
	want := 0
	for _, of := range testkit.Held().Almanac.Recipes.All() {
		if len(of.Amounts) > 0 {
			want++
		}
	}
	m, seen := testkit.Over(), 0
	r := on(reads(t, m), mine(diary.HeldView, 0, ""))
	for rows := r.Leaf().Listing.Rows; r.At.From < rows; r.At.From += r.Leaf().Listing.Wide {
		seen += len(ways(r))
	}
	if seen != want || want == 0 {
		t.Errorf("%d recipes to copy, not %d", seen, want)
	}
}

// FR-092: a batch keeps what is written down about it, by the pen and by the keys.
func TestABatchIsWrittenDown(t *testing.T) {
	t.Parallel()
	m := testkit.Over()
	r := reads(t, m)
	r.Sees("Nothing written down yet").Misses("One change at a time").Tap("New batch").Misses("Make it again", "Delete", "Came out")
	r.Tap("Its name").Types("FUDGE").Tap("Pan").Types("STEEL").Tap("Before").Types("705").Tap("After").Types("590")
	r.Sees("FUDGE", "STEEL", "83.7%", "705 g went in and 590 g came out").Tap("After").Types("800").Sees("More came out than went in").Misses("%")
	r.Tap("How it set", "smooth", "just firm").Writes("Taste", ledger.Stroke(20, 20)).Rates(4)
	r.Tap("Taste").Types("BUTTER").Sees("BUTTER").Tap("Its measures").Sees("STEEL")
	e := m.Store.All[0]
	if e.Facts["grain"] != "smooth" || e.Facts["firmness"] != "just firm" || e.Rating != 4 || e.Words["taste"].Typed != "BUTTER" {
		t.Errorf("kept is %+v", e)
	}
	r.Tap("How it set", "smooth")
	if m.Store.All[0].Facts["grain"] != "" {
		t.Error("a second tap does not take the choice back")
	}
	older := must(t, testkit.Over(testkit.Batches()...), mine("outcome", thirdGo, ""))
	if older.Before.Does() || older.After.Link != mine("outcome", secondGo, "") {
		t.Errorf("beside it stand %v and %v", older.Before.Link, older.After.Link)
	}
	if !m.Penned(application.Mine) || m.Penned(application.Sweets) {
		t.Error("the pen writes elsewhere than in My batches")
	}
	if on(r, mine("", 0, "")).Sees("FUDGE", "1, latest first").Offers("Sort by rating") || r.Offers("Side by side") {
		t.Error("one batch is offered to be sorted or set beside others")
	}
}

// FR-092: what the pen wrote after the page was drawn is in it when a choice on that page is tapped.
func TestATapKeepsWhatThePenWrote(t *testing.T) {
	t.Parallel()
	m := testkit.Over(batch(1, "Fudge"))
	page := must(t, m, mine("outcome", 1, ""))
	m.Put(page.Pens()[0].Slot, ledger.Stroke(5, 5))
	leafkit.Of(page).Ways["sandy"].Do()
	if e := kept(t, m, 1); e.Facts["grain"] != "sandy" || e.Words["saw"].Empty() {
		t.Errorf("kept is %+v", e)
	}
	again := leafkit.Of(must(t, m, mine("batch", 1, ""))).Ways["Make it again"]
	m.Put(must(t, m, mine("batch", 1, "")).Pens()[0].Slot, ledger.Stroke(9, 9))
	again.Do()
	if e := kept(t, m, 2); len(e.Words[diary.Name].Strokes) == 0 {
		t.Errorf("made again it is %+v", e)
	}
}

// FR-092: a recipe that changes later leaves the batch as it was.
func TestABatchKeepsItsRecipe(t *testing.T) {
	t.Parallel()
	m := testkit.Over(testkit.Batches()...)
	r := on(reads(t, m), mine("recipe", fudgeRecipe, ""))
	r.Tap("Make a batch").Sees("White sugar 500 g", "705 g")
	made := kept(t, m, sample+1)
	if made.Facts["before"] != "705" || made.Refs[diary.OfRecipe] != fudgeRecipe || made.Facts[diary.Pieces] != "36" {
		t.Errorf("begun as %+v", made)
	}
	changed := kept(t, m, fudgeRecipe)
	changed = changed.Holding(0, record.Ingredient{Name: "White sugar", Grams: "900"})
	m.Store.All[slices.IndexFunc(m.Store.All, func(e record.Entry) bool { return e.No == fudgeRecipe })] = changed
	on(reads(t, testkit.Over(m.Store.All...)), mine("batch", sample+1, "")).Sees("White sugar 500 g").Misses("900")

	unweighed := record.Entry{No: 1, Sort: "recipe", Day: testkit.Today, Lines: []record.Ingredient{{Name: "Sugar", Grams: "500"}, {Name: "a cup of milk"}}}
	m = testkit.Over(unweighed)
	on(reads(t, m), mine("recipes", 0, "")).Sees("over 500 g").Tap(ways(on(reads(t, m), mine("recipes", 0, "")))[0], "Make a batch")
	if e := kept(t, m, 2); e.Facts["before"] != "" {
		t.Errorf("%q went in", e.Facts["before"])
	}
	unweighed.Lines = unweighed.Lines[1:]
	on(reads(t, testkit.Over(unweighed)), mine("recipes", 0, "")).Misses(" g |", "over ")
}

// FR-092: the latest batch first or the best; My batches is told what it leads to.
func TestTheListOfBatches(t *testing.T) {
	t.Parallel()
	m := testkit.Over(testkit.Batches()...)
	r := reads(t, m)
	order := func() (out []int) {
		for _, a := range leafkit.Of(r.Leaf()).Acts {
			if no, err := strconv.Atoi(a.Link.ID); err == nil && a.Link.View == "batch" && !slices.Contains(out, no) {
				out = append(out, no)
			}
		}
		return out
	}
	on(r, mine("recipes", 0, "")).Sees("705 g", "1,140 g", "620 g", "begun from Tablet")
	on(r, mine("", 0, "")).Sees("5, latest first", "3 of your own", "1 so far", "two or three batches")
	if got := order(); !slices.Equal(got, []int{5, 4, 3, 2, 1}) {
		t.Errorf("by day they are %v", got)
	}
	r.Tap("Sort by rating").Sees("best first")
	if got := order(); got[0] != thirdGo || got[len(got)-1] != firstGo {
		t.Errorf("by rating they are %v", got)
	}
	r.Tap("Sort by day").Sees("latest first")
	recipes := testkit.Over(testkit.Batches()[fudgeRecipe-1:]...)
	if reads(t, recipes).Sees("No batch is written down yet.").Offers("The last one again") || reads(t, recipes).Offers("One change at a time") {
		t.Error("what no batch leads to is offered")
	}
	lost := testkit.Opened(&ledger.Store{All: testkit.Batches(), ReadErr: ledger.ErrFull, Err: ledger.ErrFull})
	r = reads(t, lost).Sees(diary.NotRead).Tap("New batch", "Its name").Types("FUDGE").Tap("Go back to it")
	on(r, mine("", 0, "")).Sees(diary.NotRead, "FUDGE")
}

// FR-095: a batch made again has all of it but how it came out, with the way back to the one before.
func TestABatchIsMadeAgain(t *testing.T) {
	t.Parallel()
	m := testkit.Over(testkit.Batches()...)
	r := reads(t, m).Tap("The last one again")
	r.Sees("Vanilla fudge, third go, again", "heavy steel, 20 cm", "114.5 °C", "The measures are those of the batch before.").Misses("83.7%", "What the change did")
	e := kept(t, m, sample+1)
	if e.Refs["before"] != thirdGo || len(e.Log) > 0 || e.Rating != 0 || e.Facts["grain"] != "" || e.Day != testkit.Today || !e.Words["taste"].Empty() {
		t.Errorf("made again it is %+v", e)
	}
	if r.Tap("Make it again").Sees("third go, again").Misses("again, again"); kept(t, m, sample+2).Refs["before"] != sample+1 {
		t.Error("the second does not know the first")
	}
}

// FR-094: two or three side by side with their logs on one chart; what one lacks reads as not written down.
func TestBatchesSideBySide(t *testing.T) {
	t.Parallel()
	m := testkit.Over(append(testkit.Batches(), batch(9, "Fudge"), batch(10, "Toffee"))...)
	r := reads(t, m).Tap("Side by side")
	if r.Offers("Put them side by side") {
		t.Error("none is offered side by side")
	}
	on(r, mine("side", 0, "5,4,3")).Sees("Third go", "Second go", "First go", "83.7%", "86.8%", "Three batches prove little", "The first go has no log.", "round marks", "square marks", "Vanilla fudge, three batches")
	r.Tap("Choose others").Sees("3 chosen").Tap("Leave it").Sees("latest first")
	on(r, mine("side", 0, "9,10")).Sees("Two batches of yours", "Fudge has no log.", "Toffee has no log.").Misses("Their logs")
	for _, row := range r.Leaf().Tall[0].(leaves.Side).Rows {
		for _, c := range row.Cells {
			if c.Has() { // the painter says there that it is not written down
				t.Errorf("%s of a batch with only a name is %+v", row.Label, c)
			}
		}
	}
	on(r, mine("side", 0, "5,2")).Sees("Two batches of yours", "Tablet has no log.", "round marks")
	r.Tap("Change one thing").Sees("Vanilla fudge, third go")
	nowhere(t, m, mine("side", 0, "5"), mine("side", 0, ""))
}

// FR-096: half a kilogram at 2.00 a kilogram adds 1.00; a price that is not known is named.
func TestWhatABatchCost(t *testing.T) {
	t.Parallel()
	m := testkit.Over(testkit.Batches()...)
	r := on(reads(t, m), mine("batch", thirdGo, "")).Tap("What it cost")
	r.Sees("2.00 a kg: 1.00", "price not known", "without vanilla extract", "1.63", "One of 36 pieces", "0.045").Tap("Pieces").Types("20").Sees("One of 20 pieces")
	on(r, mine("batch", thirdGo, "")).Tap("What went in").Sees("White sugar")
}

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

// FR-021: what an entry of another sort or none at all would lead to is no page.
func TestNoSuchPageOfMine(t *testing.T) {
	t.Parallel()
	m := testkit.Over(testkit.Batches()...)
	nowhere(t, m, mine("batch", 99, ""), mine("batch", fudgeRecipe, ""), mine("none", thirdGo, ""), mine("recipe", thirdGo, ""), mine("log-end", firstGo, ""),
		mine("log-file", thirdGo, ""), mine("changed", secondGo, ""))
	nowhere(t, testkit.Over(), mine("change", 0, ""), mine("start", 0, ""), mine("which", 0, ""), mine("will", 0, ""), mine("changes", 0, ""))
}
