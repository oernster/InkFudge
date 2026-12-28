package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"

	"inkfudge/internal/application"
	"inkfudge/testkit"
)

// everything is the rows of a list, whatever page they are on.
func everything(t *testing.T, at leaves.Link) (out []leaves.Act) {
	t.Helper()
	b := testkit.Book()
	for {
		of, has := b.Leaf(at, b.Rack().Mended(nil))
		if !has {
			t.Fatalf("there is no page at %v", at)
		}
		for _, block := range of.Tall {
			if rows, is := block.(leaves.Items); is {
				for _, r := range rows.Rows {
					out = append(out, r.Act)
				}
			}
		}
		if at.From += of.Listing.Tall; at.From >= of.Listing.Rows || of.Listing.Tall == 0 {
			return out
		}
	}
}

// FR-030, FR-035: each sweet stands in one class and each ingredient in one group.
func TestEachInOneGroup(t *testing.T) {
	t.Parallel()
	b := testkit.Book()
	for _, c := range []struct {
		s          leaves.Subject
		sort, view string
	}{{application.Sweets, "sweet", "class"}, {application.Ingredients, "ingredient", "group"}} {
		seen := map[string]int{}
		groups := map[string]bool{}
		for _, a := range page(t, leaves.At(c.s, "", ""), nil).Acts {
			if a.Link.View != c.view || groups[a.Link.ID] {
				continue
			}
			groups[a.Link.ID] = true
			for _, row := range everything(t, a.Link) {
				if row.Link.View == c.sort {
					seen[row.Link.ID]++
				}
			}
		}
		for _, one := range b.Almanac.Of(c.sort).Where(func(*almanac.Thing) bool { return true }) {
			if seen[one.ID] != 1 {
				t.Errorf("%s stands in %d groups", one.ID, seen[one.ID])
			}
		}
	}
	holds(t, see(t, "sweet/rocky-road"), "set by chocolate or condensed milk")
}

// FR-031, FR-065: a sweet has a way to its recipes where there is one; every recipe with no caution is in the
// lists once.
func TestTheRecipesAreReached(t *testing.T) {
	t.Parallel()
	b := testkit.Book()
	for _, s := range b.Almanac.Of("sweet").Where(func(*almanac.Thing) bool { return true }) {
		held := slices.ContainsFunc(b.Almanac.Recipes.All(), func(r almanac.Recipe) bool { return string(r.Of) == "sweet/"+s.ID && r.Group != "Witnesses" })
		_, way := see(t, "sweet/"+s.ID).Ways["Its recipes"]
		if held != way {
			t.Errorf("%s: recipes %v, a way to them %v", s.ID, held, way)
		}
	}
	seen := map[string]int{}
	for _, v := range []string{"today", "old", "witnesses"} {
		for _, a := range everything(t, leaves.At(application.Recipes, v, "")) {
			seen[a.Link.ID]++
		}
	}
	for _, r := range b.Almanac.Recipes.All() {
		if seen[r.ID] != 1 {
			t.Errorf("%s is in the lists %d times", r.ID, seen[r.ID])
		}
	}
}

// FR-032: a sentence of a source tells fudge from tablet.
func TestTwoSideBySide(t *testing.T) {
	t.Parallel()
	b := testkit.Book()
	sweets := b.Almanac.Of("sweet")
	p := page(t, leaves.At(application.Sweets, "two", ""), with([]leaves.Preset{{Dial: "two.left", To: sweets.Place("vanilla-fudge")}, {Dial: "two.right", To: sweets.Place("tablet")}}))
	holds(t, p, "Vanilla fudge", "Scottish tablet", "crystallise", "Tablet differs from fudge in that it has a brittle, grainy texture")
	if _, has := p.Ways["Swap"]; !has {
		t.Error("the two cannot be swapped")
	}
}

// FR-036: honey and golden syrup have different sugars; what has no row in a table has no bar.
func TestWhatIsInAnIngredient(t *testing.T) {
	t.Parallel()
	b := testkit.Book()
	honey, golden := see(t, "ingredient/honey"), see(t, "ingredient/golden-syrup")
	holds(t, honey, "In 100 g")
	holds(t, golden, "In 100 g")
	if honey.Says() == golden.Says() {
		t.Error("honey and golden syrup are alike")
	}
	for _, i := range b.Almanac.Of("ingredient").Where(func(*almanac.Thing) bool { return true }) {
		_, has := b.Made.Makeup[i.ID]
		if shown := strings.Contains(see(t, "ingredient/"+i.ID).Says(), "In 100 g"); shown != has {
			t.Errorf("%s: a row %v, a bar %v", i.ID, has, shown)
		}
	}
}

// FR-061, FR-068: hot sugar burns: every recipe that is boiled and every way of making that boils says so, with
// the authority and the day; so does every recipe with raw egg.
func TestTheWarnings(t *testing.T) {
	t.Parallel()
	b := testkit.Book()
	hot, eggs := 0, 0
	for _, r := range b.Almanac.Recipes.All() {
		said := strings.ToLower(strings.Join(slices.Concat(r.Amounts, r.Steps, r.Printed), " "))
		if strings.Contains(strings.ReplaceAll(said, "double boil", ""), "boil") {
			hot++
			holds(t, see(t, "recipe/"+r.ID), "20 minutes", "NHS website")
		}
		if strings.Contains(said, "egg") && !strings.Contains(said, "egg beater") && !strings.Contains(said, "size of") {
			eggs++
			holds(t, see(t, "recipe/"+r.ID), "U.S. FDA")
		}
	}
	if hot < 100 || eggs < 10 {
		t.Errorf("%d are boiled and %d hold egg", hot, eggs)
	}
	for _, w := range []string{"boiled-beaten", "testing", "washing-down", "microwave", "tablet"} {
		holds(t, see(t, "technique/"+w), "20 minutes", "NHS website")
	}
	holds(t, page(t, leaves.At(application.Workshop, "burns", ""), nil), "20 minutes", "31 March 2026")
}

// FR-066, FR-067: a recipe in cups shows cups and is scaled by batches; an old one names its page.
func TestARecipeIsAsPrinted(t *testing.T) {
	t.Parallel()
	old := see(t, "recipe/oshkosh-fudges")
	holds(t, old, "284", "1891")
	cups := see(t, "recipe/chocolate-fudge-1")
	holds(t, cups, "½ a cup of milk")
	scaled := false
	for _, a := range cups.Ways {
		if a.Link.Subject == application.Laboratory {
			scaled = a.Link.View == "times"
		}
	}
	if !scaled {
		t.Error("cups are not scaled by batches")
	}
}

// FR-060: the numbers on the doors are those of the data.
func TestTheDoorsOfTheWorkshop(t *testing.T) {
	t.Parallel()
	p := page(t, leaves.At(application.Workshop, "", ""), nil)
	for label, sort := range map[string]string{"Techniques": "technique", "Tools": "tool", "When it goes wrong": "fault"} {
		n := len(testkit.Book().Almanac.Of(sort).Where(func(*almanac.Thing) bool { return true }))
		at := slices.Index(p.Words, label)
		if at < 0 || p.Words[at+1] != leaves.Num(float64(n)) {
			t.Errorf("%s: %d in the data; the page says %v", label, n, p.Words[at:at+2])
		}
	}
	lacks(t, p, "Stage by stage")
}
