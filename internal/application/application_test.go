package application_test

import (
	"remarkablepro-common/testkit/leafkit"
	"strings"
	"testing"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/told"

	"inkfudge/testkit"
)

// page is one of the app's own with some dials set.
func page(t *testing.T, at leaves.Link, set dials.Set) leafkit.Page {
	t.Helper()
	b := testkit.Book()
	of, has := b.Leaf(at, b.Rack().Mended(set))
	if !has {
		t.Fatalf("there is no page at %v", at)
	}
	return leafkit.Of(of)
}

// see is the page of what a name of the data leads to.
func see(t *testing.T, ref string, sets ...leaves.Preset) leafkit.Page {
	t.Helper()
	return page(t, leads(ref), with(sets))
}

func leads(ref string) leaves.Link { return testkit.Book().Leads(told.Ref(ref)) }

func with(sets []leaves.Preset) dials.Set {
	set := dials.Set{}
	for _, s := range sets {
		set = testkit.Book().Settled(testkit.Book().Rack().With(set, s.Dial, s.To), s.Dial)
	}
	return set
}

// holds says which of some words a page has not.
func holds(t *testing.T, p leafkit.Page, want ...string) {
	t.Helper()
	said := p.Says()
	for _, w := range want {
		if !strings.Contains(said, w) {
			t.Errorf("%q is not in: %.900s", w, said)
		}
	}
}

func lacks(t *testing.T, p leafkit.Page, never ...string) {
	t.Helper()
	for _, w := range never {
		if strings.Contains(p.Says(), w) {
			t.Errorf("%q is on the page: %.900s", w, p.Says())
		}
	}
}

// FR-005, FR-018, FR-020, FR-021, FR-081, NFR-COLOUR-001: every page that a tap leads to is there and is told by somebody, each dial of it at its
// least and its most as well.
func TestEveryPageIsThere(t *testing.T) {
	leafkit.Walk{Book: testkit.Book(), Least: 1000}.Everywhere(t)
}
