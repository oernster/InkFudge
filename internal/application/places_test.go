package application_test

import (
	"remarkablepro-common/testkit/leafkit"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/dates"

	"inkfudge/internal/application"
	"inkfudge/internal/domain/lands"
	"inkfudge/testkit"
)

// FR-001, FR-004, FR-014, FR-016: twelve tiles, each with who is behind its figures; what is looked for is found.
func TestTheFrontPageAndFind(t *testing.T) {
	t.Parallel()
	b := testkit.Book()
	f := b.Front()
	if len(f.Tiles) != 12 || len(b.Subjects()) != 12 || f.Name == "" || !f.Picture.Has() || len(f.Words) == 0 || b.NotFor() == "" {
		t.Errorf("%d tiles over %d subjects, with %q", len(f.Tiles), len(b.Subjects()), f.Name)
	}
	found := func(words, key string) {
		for i := range b.Subjects() {
			for _, e := range b.Entries(leaves.Subject(i + 1)) {
				if e.Key == key && slices.ContainsFunc(append(e.Also, e.Name), func(s string) bool { return strings.Contains(strings.ToLower(s), words) }) {
					return
				}
			}
		}
		t.Errorf("%q does not find %s", words, key)
	}
	for words, key := range map[string]string{"tablet": "sweet/tablet", "penuche": "sweet/penuche", "panocha": "sweet/penuche", "candy thermometer": "tool/thermometer"} {
		found(words, key)
	}
	for _, s := range []leaves.Subject{application.Sugar, application.Crystals, application.Laboratory} {
		for _, e := range b.Entries(s) {
			if e.Name == "" || e.Key != "" {
				t.Errorf("%+v is found, with notes of its own", e)
			}
		}
	}
}

// FR-019: the same date gives the same one; none comes twice before each has come.
func TestTheSweetOfTheDay(t *testing.T) {
	t.Parallel()
	h := testkit.Held()
	many := 0
	for _, sort := range []string{"sweet", "ingredient", "tool", "tradition"} {
		many += len(h.Almanac.Of(sort).Where(func(t *almanac.Thing) bool { return len(t.Photographs) > 0 && len(t.Words) > 0 }))
	}
	seen, today := map[leaves.Link]bool{}, testkit.Today
	m := testkit.Over()
	b := application.New(h, diary.Deps{Store: m.Store, Books: m.Notes, Copies: m.Copies, Today: func() dates.Date { return today }, Log: m.Log}, m.Logs)
	for range many {
		at := b.Front().Link
		if seen[at] || b.Front().Link != at {
			t.Fatalf("%v comes twice", at)
		}
		seen[at] = true
		today = today.AddDays(1)
	}
}

// FR-021: a page there is not is answered as that.
func TestThePagesThereAreNot(t *testing.T) {
	t.Parallel()
	b := testkit.Book()
	views := []string{"none", "country", "its-harvests", "its-moments", "stage", "molecule", "tradition", "sweet", "class", "alike", "recipe", "of", "ingredient", "group", "tool", "technique", "fault", "principle"}
	for s := range leaves.Subject(13) {
		for _, v := range views {
			if of, has := b.Leaf(leaves.At(s, v, "none"), nil); has {
				t.Errorf("%d %s: there is %q", s, v, of.Title)
			}
		}
	}
	if at := leads("sweet/none"); at != (leaves.Link{}) {
		t.Errorf("nothing is at %v", at)
	}
}

// FR-005: a harvest or a fact that nobody told of is not known; never 0.
func TestNotKnownIsSaid(t *testing.T) {
	t.Parallel()
	fresh := testkit.Fresh()
	fresh.Almanac.Of("sweet").One("tablet").Facts = nil
	m := testkit.Over()
	of, _ := application.New(fresh, diary.Deps{Store: m.Store, Books: m.Notes, Copies: m.Copies, Today: func() dates.Date { return testkit.Today }, Log: m.Log}, m.Logs).Leaf(leaves.At(application.Sweets, "two", ""), nil)
	holds(t, leafkit.Of(of), "not known")
	holds(t, page(t, leaves.At(application.World, "its-harvests", "PT"), nil), "In 2024 | not known")
}

// FR-022, FR-025, FR-026: the countries, their traditions and moments; the world is FAO's own row and China its
// mainland alone.
func TestCountries(t *testing.T) {
	t.Parallel()
	for id, class := range map[string]string{"tablet": "related", "sandesh": "other"} {
		if got := testkit.Held().Almanac.Of("tradition").One(id).Group; got != class {
			t.Errorf("%s stands among the %s", id, got)
		}
	}
	holds(t, page(t, application.Country("MX"), nil), "1836", "anochitas de leche")
	l := testkit.Held().Lands
	world, china := l.World(), l.One("CN")
	const caneOfTheWorld, caneOfTheMainland = 1_964_000_000, 104_000_000 // FAOSTAT, 2024, to the million
	for what, c := range map[string]struct {
		of   *lands.Land
		want float64
	}{"the world": {world, caneOfTheWorld}, "China": {china, caneOfTheMainland}} {
		if h, known := c.of.In(lands.Cane, 2024); !known || h.Value < c.want*.98 || h.Value > c.want*1.02 {
			t.Errorf("%s cut %.0f", what, h.Value)
		}
	}
	sum := 0.0
	for _, h := range l.Harvests(lands.Cane, 2024) {
		sum += h.Value
	}
	if h, _ := world.In(lands.Cane, 2024); sum > h.Value*1.0001 {
		t.Errorf("the countries cut %.0f of the world's %.0f", sum, h.Value)
	}
}

// FR-024: who cuts the most, in the newest year and in the first; a figure that FAO worked out says so.
func TestWhereSugarGrows(t *testing.T) {
	t.Parallel()
	l := testkit.Held().Lands
	for year, want := range map[int]string{2024: "BR", 1961: "IN"} {
		if got := l.Harvests(lands.Cane, year)[0].Land.Code; got != want {
			t.Errorf("%s is first for cane in %d", got, year)
		}
	}
	grown := leaves.At(application.World, "grown", "")
	holds(t, page(t, grown, nil), "2024", "Brazil")
	holds(t, page(t, leaves.At(application.World, "harvests", ""), with([]leaves.Preset{{Dial: "world.crop", To: 2}})), "Russia | worked out by FAO")
	holds(t, page(t, grown, with([]leaves.Preset{{Dial: "world.year", To: 1961}})), "Harvests of 1961", "India")
	holds(t, page(t, leaves.At(application.World, "since", ""), nil), "1961")
}

// FR-033: what the books of tablet hold and what a source names stand side by side.
func TestWhereSourcesDiffer(t *testing.T) {
	t.Parallel()
	holds(t, see(t, "sweet/tablet"), "uses just sugar and cream", "No milk, 1791", "No milk, 1828", "No milk, 1907")
	holds(t, see(t, "page/tablet"), "1791", "1903")
}
