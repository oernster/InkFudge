package fit

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/testkit/leafkit"
	"remarkablepro-common/testkit/leafkit/ledger"
	"remarkablepro-common/ui/leaf"
	"remarkablepro-common/ui/screens"

	"inkfudge/internal/application"
	"inkfudge/internal/ui/shot"
	"inkfudge/testkit"
)

// longest is more than any line holds: what a reader types may be of any length.
var longest = ink.Words{Typed: strings.TrimSpace(strings.Repeat("WIDE WORDS ", 9))}

// wordy are entries in which everything is as long as it gets: names that no line holds, every fact with its
// widest figure, many ingredients, a long log and more entries of each sort than a page has.
func wordy(each int) (all []record.Entry) {
	const lines, short, many = 13, 3, 99
	for i := range each {
		rows := short
		if i == each-1 {
			rows = many
		}
		recipe := record.Entry{No: 1000 + i, Sort: "recipe", Day: testkit.Today}.Writing(diary.Name, longest).Writing(diary.How, longest).With(diary.Pieces, "10000")
		for k := range lines {
			recipe = recipe.Holding(k, record.Ingredient{Name: longest.Typed + strconv.Itoa(k), Grams: "99999.9", Price: "9999.99"})
		}
		made := recipe
		made.No, made.Sort, made.Rating = 2000+i, "batch", 5
		for _, f := range [][2]string{
			{"pan", longest.Typed}, {"heat", longest.Typed}, {"room", longest.Typed}, {"height", longest.Typed}, {"end", "249.5"}, {"cooled", "1439.5"}, {"beat-at", "249.5"}, {"beaten", "1439.5"},
			{"before", "99999.9"}, {"after", "88888.8"}, {"grain", "smooth"}, {"firmness", "just firm"},
		} {
			made = made.With(f[0], f[1])
		}
		for _, slot := range []string{"saw", "taste", "next"} {
			made = made.Writing(slot, longest)
		}
		for minute := range rows {
			made.Log = append(made.Log, record.Reading{Minute: float64(minute) + .25, Celsius: float64(minute%249) + .25})
		}
		if i > 0 {
			made = made.Linked("before", made.No-1).With("change", "ingredient").With("changed", longest.Typed+"0")
			made.Lines = append(made.Lines[1:lines:lines], record.Ingredient{Name: longest.Typed, Grams: "1.5"})
			for _, id := range []string{"pan", "heat", "room", "height", "end", "cooled", "beat-at", "beaten"} {
				if i%2 > 0 {
					made = made.With(id, "123.5")
				}
			}
		}
		all = append(all, recipe, made)
	}
	return all
}

// copies are those of two days, the latest with batches that are new and one that is here with other words.
func copies(of []record.Entry) map[string][]record.Entry {
	other := of[len(of)-1]
	other.Rating = 1
	return map[string][]record.Entry{"2026-12-20": nil, "2026-12-24": append(of[:len(of)-1:len(of)-1], other, record.Entry{No: 9000, Sort: "batch", Day: testkit.Today})}
}

// others leaves out the pages of batches side by side that are others over again: those of any but the first
// three.
func others(at leaves.Link) bool {
	if at.With == "" || at.View != diary.PickView && at.View != "side" {
		return false
	}
	return slices.ContainsFunc(strings.Split(at.With, ","), func(no string) bool { return !slices.Contains([]string{"3", "4", "5", "2000", "2001", "2002"}, no) })
}

// only leaves out whatever the pages looked at lead to.
func only(leaves.Link) bool { return true }

// goes through My batches alone, from its own first page and from some further ones.
func goes(t *testing.T, name string, m *testkit.Mine, without func(leaves.Link) bool, further ...leaves.Link) {
	t.Run(name, func(t *testing.T) {
		leafkit.Crawl{Book: reached{m, further}, Name: application.Name, Motto: application.Motto, Kinds: []string{diary.Yours}, Least: 1 + len(further), Only: application.Mine, Leaves: without}.Everywhere(t)
	})
}

// reached is the app with pages that only an act leads to among those to look at.
type reached struct {
	*testkit.Mine
	further []leaves.Link
}

func (r reached) Entries(of leaves.Subject) []leaves.Entry {
	out := r.Mine.Entries(of)
	if of == application.Mine {
		for _, to := range r.further {
			out = append(out, leaves.Entry{Name: to.View, Link: to})
		}
	}
	return out
}

// FR-091 to FR-095, NFR-LEGIBLE-001: every page of the reader's own in both layouts, over nothing, over the batches
// of the pictures and over some in which everything is as long as it gets.
func TestEveryPageOfMineFits(t *testing.T) {
	for name, all := range map[string][]record.Entry{"empty": nil, "of some weeks": shot.Entries(), "wordy": wordy(8)} {
		m := testkit.Over(all...)
		if len(all) > 0 {
			m.Copies.Kept = copies(all)
		}
		goes(t, name, m, others)
	}
}

// FR-091: a copy of every recipe held here with a batch made from it holds its words.
func TestEveryCopyOfAHeldRecipeFits(t *testing.T) {
	m := testkit.Over()
	r := &leafkit.Reader{TB: t, Book: m, At: leaves.At(application.Mine, diary.HeldView, "")}
	var makes []leaves.Act
	for rows := r.Leaf().Listing.Rows; r.At.From < rows; r.At.From += r.Leaf().Listing.Wide {
		for _, c := range r.Leaf().Wide {
			for _, b := range c.Blocks {
				if of, is := b.(leaves.Items); is {
					for _, row := range of.Rows {
						makes = append(makes, row.Act)
					}
				}
			}
		}
	}
	var further []leaves.Link
	for _, act := range makes {
		copied := act.Do()
		r.At = copied
		made := r.Tap("Make a batch").At
		id := func(view string) leaves.Link { return leaves.At(application.Mine, view, made.ID) }
		further = append(further, copied, made, id(diary.CostView), id(diary.LinesView), leaves.Link{Subject: application.Mine, Place: leaves.Place{View: diary.ScaleView, ID: copied.ID, With: "0"}})
	}
	if len(makes) == 0 {
		t.Fatal("there is no recipe to copy")
	}
	goes(t, "copied", m, only, further...)
}

// FR-093, FR-095, FR-097 to FR-100: the pages that stand only while something is under way.
func TestThePagesUnderWayFit(t *testing.T) {
	all := wordy(2)
	last := all[len(all)-1]
	open := func() (*testkit.Mine, *leafkit.Reader) {
		m := testkit.Over(all...)
		return m, &leafkit.Reader{TB: t, Book: m, At: leaves.At(application.Mine, "", "")}
	}
	at := func(view string) leaves.Link { return leaves.At(application.Mine, view, strconv.Itoa(last.No)) }
	bad := diary.Broken{File: longest.Typed[:60] + ".csv", Where: "line 1001", Found: strings.Repeat("9", 30) + "...", Wanted: "a time and a temperature that a boil may have"}

	for _, what := range []string{"Pan", "Beating began at", "Something else"} {
		m, r := open()
		r.At = at("change")
		r.Tap(what, "It will be")
		will := r.At
		words := "45.5"
		if what != "Beating began at" {
			words = longest.Typed[:60]
		}
		change := r.Types(words).At
		goes(t, "a change of "+what, m, only, will, change)
	}
	m, r := open()
	r.At = at("change")
	which := r.Tap("An ingredient").At
	r.Tap(last.Lines[0].Name, "It will be")
	will := r.At
	goes(t, "a change of an ingredient", m, only, which, will, r.Types("99999.5").At)

	for name, logs := range map[string]testkit.Logs{
		"no file":    {},
		"a file":     {All: []string{"a.csv", "b.csv"}, Of: map[string]application.FileLog{"a.csv": {Units: "minutes, fahrenheit", Begins: []string{"minutes,fahrenheit", bad.Found, bad.Found}, All: last.Log}}},
		"a fault":    {All: []string{"a.csv", "b.csv"}, Faults: map[string]*application.FileFault{"a.csv": {Broken: bad}}},
		"a unitless": {All: []string{"a.csv", "b.csv"}, Faults: map[string]*application.FileFault{"a.csv": {Broken: bad, Unitless: true}}},
	} {
		m, r := open()
		*m.Logs = logs
		r.At = at("log")
		goes(t, name, m, only, r.Tap("From a file").At)
	}
	for name, broken := range map[string]*diary.Broken{"a copy": nil, "a broken copy": &bad} {
		m, r := open()
		m.Copies.Kept, m.Copies.Bad = copies(m.Store.All), broken
		goes(t, name, m, only, r.Tap("A copy", "Bring a copy in").At)
	}
	m, r = open()
	m.Store.Err = ledger.ErrFull
	r.At = at("outcome")
	r.Tap("smooth")
	atlaskit.Over(t, 1, func(f atlaskit.Fit, l surface.Layout, _ int) {
		d := leafkit.Desk(m, &commonkit.Kept[dials.Set]{})
		d.Do(leaves.To(r.At))
		drawn := leaf.Shown(d, leaf.New(l, f.Fonts, screens.About{}, application.Motto, leafkit.Grey), "").Drawn
		f.Boxes("not saved", drawn)
		f.Fits("not saved", drawn)
	})
}
