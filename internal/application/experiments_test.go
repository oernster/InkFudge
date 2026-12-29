package application_test

import (
	"math"
	"remarkablepro-common/testkit/leafkit"
	"slices"
	"strconv"
	"strings"
	"testing"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	commonkit "remarkablepro-common/testkit"

	"inkfudge/internal/application"
	"inkfudge/testkit"
)

// tried is an experiment with some dials set.
func tried(t *testing.T, view string, sets ...leaves.Preset) leafkit.Page {
	t.Helper()
	return page(t, at(application.Laboratory, view), with(sets))
}

// FR-080, FR-081: seven experiments, each with a way back to its first settings; no dial leaves its limits.
func TestTheExperiments(t *testing.T) {
	t.Parallel()
	b := testkit.Book()
	views := []string{}
	for _, a := range tried(t, "").Acts {
		if a.Link.View != "" && a.Link.View != "times" && !slices.Contains(views, a.Link.View) {
			views = append(views, a.Link.View)
		}
	}
	if len(views) != 7 {
		t.Errorf("the experiments are %v", views)
	}
	for _, v := range views {
		if !slices.ContainsFunc(tried(t, v).Acts, func(a leaves.Act) bool { return a.Kind == leaves.Resets }) {
			t.Errorf("%s has no Reset", v)
		}
	}
	for dial, d := range b.Rack() {
		for _, to := range []int{d.Least - 1, d.Most + 1} {
			if now := b.Rack().With(nil, dial, to)[dial]; now < d.Least || now > d.Most {
				t.Errorf("%s goes to %d", dial, now)
			}
		}
	}
	holds(t, tried(t, "scaler"), "1 g to 10,000 g")
}

// FR-082 to FR-084, FR-086, FR-087, FR-089, FR-090: the worked examples of the requirements.
func TestTheWorkedExamples(t *testing.T) {
	t.Parallel()
	holds(t, tried(t, "scaler"), "450 g", "1,125 g", "2.5 times over")
	holds(t, tried(t, "times"), "1½ times over", "¾ cup of milk")
	holds(t, tried(t, "mix"), "not known", "%")
	holds(t, tried(t, "syrup", leaves.Preset{Dial: "syrup.sugar", To: 400}), "9.44", "80")
	holds(t, tried(t, "height", leaves.Preset{Dial: "height.height", To: 2000}), "795 hPa", "106.7 °C", "93.32 °C")
	holds(t, tried(t, "yield"), "78%", "220 g")
	holds(t, tried(t, "tray"), "64", "2.5 cm", "12.5 g")
	for _, a := range tried(t, "").Acts {
		if a.Link.View == "temperature" || a.Link.View == "warmth" {
			holds(t, page(t, a.Link, nil), "387.15 K", "237.2 °F")
		}
	}
}

// FR-009: a setting stays while other pages are looked at.
func TestASettingStays(t *testing.T) {
	t.Parallel()
	kept := &commonkit.Kept[dials.Set]{}
	desk := leafkit.Desk(testkit.Book(), kept)
	for _, a := range []leaves.Act{leaves.To(at(application.Laboratory, "height")), leaves.Put(leaves.Preset{Dial: "height.height", To: 3000}), leaves.To(at(application.Laboratory, "")), leaves.To(at(application.Laboratory, "height"))} {
		desk.Do(a)
	}
	if now := testkit.Book().Rack().At(kept.State, "height.height"); now != 3000 {
		t.Errorf("the height is %d", now)
	}
}

// FR-083: the shares of a mix, what is not known among them, make 100%.
func TestTheSharesMakeAWhole(t *testing.T) {
	t.Parallel()
	of, _ := testkit.Book().Leaf(at(application.Laboratory, "mix"), nil)
	sum := 0.0
	for _, block := range of.Tall {
		if key, is := block.(leaves.Key); is {
			for _, row := range key.Rows {
				share, err := strconv.ParseFloat(strings.TrimSuffix(row.End, "%"), 64)
				if err != nil {
					t.Fatal(err)
				}
				sum += share
			}
		}
	}
	if math.Abs(sum-100) > .05 { // each is shown to four digits
		t.Errorf("they make %v%%", sum)
	}
}

// FR-085: up to the most sugar that was measured a syrup has a boiling point; beyond it none is given.
func TestTooMuchSugar(t *testing.T) {
	t.Parallel()
	in := tried(t, "syrup", leaves.Preset{Dial: "syrup.sugar", To: 900}, leaves.Preset{Dial: "syrup.water", To: 100})
	over := tried(t, "syrup", leaves.Preset{Dial: "syrup.sugar", To: 910}, leaves.Preset{Dial: "syrup.water", To: 100})
	holds(t, in, "119.2")
	lacks(t, in, "No more than 90%")
	holds(t, over, "119.2", "No more than 90%", "Nothing was measured beyond 90%")
	holds(t, tried(t, "syrup", leaves.Preset{Dial: "syrup.sugar", To: 0}, leaves.Preset{Dial: "syrup.water", To: 0}), "0%")
	holds(t, tried(t, "syrup", leaves.Preset{Dial: "syrup.by", To: 1}, leaves.Preset{Dial: "syrup.boils", To: 1094}), "80")
}

// FR-088: as much as went in is a yield; more is not.
func TestMoreThanWentIn(t *testing.T) {
	t.Parallel()
	holds(t, tried(t, "yield", leaves.Preset{Dial: "yield.out", To: 1000}), "100%")
	lacks(t, tried(t, "yield", leaves.Preset{Dial: "yield.out", To: 1001}), "100.1%", "100%")
}

// FR-086: whichever of the three is turned, the other two follow.
func TestHeightPressureAndWater(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		dial string
		to   int
		want map[string]int
	}{
		{"height.height", 0, map[string]int{"height.pressure": 1013, "height.water": 1000}},
		{"height.pressure", 795, map[string]int{"height.height": 2000, "height.water": 933}},
		{"height.water", 933, map[string]int{"height.height": 2006, "height.pressure": 794}},
	} {
		set := with([]leaves.Preset{{Dial: c.dial, To: c.to}})
		for dial, want := range c.want {
			if got := set[dial]; got < want-6 || got > want+6 {
				t.Errorf("%s at %d puts %s at %d, not %d", c.dial, c.to, dial, got, want)
			}
		}
	}
}
