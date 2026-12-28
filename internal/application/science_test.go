package application_test

import (
	"remarkablepro-common/testkit/leafkit"
	"slices"
	"testing"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"

	"inkfudge/internal/application"
	"inkfudge/testkit"
)

func at(s leaves.Subject, view string) leaves.Link { return leaves.At(s, view, "") }

// FR-040, FR-046 to FR-048, FR-050 to FR-052, FR-058: the measured figures, as the tables and the papers print them.
func TestMeasuredFigures(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		at   leaves.Link
		want []string
	}{
		{at(application.Sugar, ""), []string{"C440 (1942)", "203.9 g at 20 °C", "287.3 g at 60 °C", "487.2 g at 100 °C"}},
		{at(application.Sugar, "rise"), []string{"90", "C440"}},
		{at(application.Crystals, ""), []string{"17 µm across", "67.6 µm across", "radi"}},
		{at(application.Crystals, "eight"), []string{"108 °C", "flows", "begins to break"}},
		{at(application.Crystals, "growth"), []string{"milligrams on a square metre in a minute"}},
		{at(application.Heat, ""), []string{"Drawn to explain; no measured curve was found", "Schematic"}},
		{at(application.Heat, "altitude"), []string{"99.97 °C", "U.S. Standard Atmosphere", "IAPWS"}},
		{at(application.Science, "studies"), []string{"Hartge", "Silva"}},
		{at(application.Science, "free"), []string{"water"}},
	} {
		holds(t, page(t, c.at, nil), c.want...)
	}
	pans := page(t, at(application.Heat, "pans"), nil)
	if copper, aluminium := slices.Index(pans.Words, "Copper"), slices.Index(pans.Words, "Aluminium"); copper < 0 || copper > aluminium {
		t.Errorf("copper is at %d and aluminium at %d", copper, aluminium)
	}
	if eight := testkit.Held().Sets.Cooked; eight[0].Celsius != 108 || eight[0].Does != "flows" {
		t.Errorf("the coolest is %+v", eight[0])
	}
	for _, c := range testkit.Held().Sets.Cooked {
		if breaks := c.Does == "breaks" || c.Does == "begins to break" || c.Does == "changes to breaking here"; breaks != (c.Celsius >= 118) {
			t.Errorf("at %v °C it %s", c.Celsius, c.Does)
		}
	}
}

// FR-041: nothing is drawn beyond what was measured.
func TestTheRiseEndsWhereItWasMeasured(t *testing.T) {
	t.Parallel()
	of, _ := testkit.Book().Leaf(at(application.Sugar, "rise"), nil)
	rows := 0
	for _, block := range of.Tall {
		if table, is := block.(leaves.Table); is {
			rows = len(table.Rows)
			if last := table.Rows[rows-1]; last[1] != "90%" || last[2] != "19.27 °C" {
				t.Errorf("the last is %v", last)
			}
		}
	}
	if rows == 0 {
		t.Error("no table")
	}
}

// FR-042, FR-043, FR-053: the books do not agree; no table is the right one.
func TestTheStages(t *testing.T) {
	t.Parallel()
	crack := page(t, leaves.At(application.Heat, "stage", "crack"), with([]leaves.Preset{{Dial: "heat.degrees", To: 1}}))
	holds(t, crack, "252", "315")
	soft := page(t, leaves.At(application.Heat, "stage", "soft-ball"), nil)
	if !slices.ContainsFunc(soft.Acts, func(a leaves.Act) bool { return a.Link.Subject == application.Sweets }) {
		t.Error("soft ball leads to no fudge")
	}
	holds(t, page(t, at(application.Heat, "stages"), nil), "Seven books")
	if _, has := see(t, "tool/thermometer").Ways["Checking the thermometer"]; !has {
		t.Error("the thermometer does not lead to its check")
	}
}

func leadsTo(p leafkit.Page, ref string) bool {
	return slices.ContainsFunc(p.Acts, func(a leaves.Act) bool { return a.Link == leads(ref) })
}

// FR-049, FR-056, FR-063, FR-071 to FR-073: ways that a page must have and words that it must say.
func TestWaysAndWords(t *testing.T) {
	t.Parallel()
	for ref, to := range map[string]string{"principle/inverting": "page/inversion"} {
		if !leadsTo(see(t, ref), to) {
			t.Errorf("%s does not lead to %s", ref, to)
		}
	}
	if !slices.ContainsFunc(see(t, "fault/grainy").Acts, func(a leaves.Act) bool { return a.Link.Subject == application.Crystals }) {
		t.Error("grainy does not lead to Crystals")
	}
	holds(t, see(t, "page/first"), "An older one may turn up", "1836", "1891")
	holds(t, see(t, "page/tablet"), "1791", "1828", "1903", "yes")
	if s := testkit.Held().Sets; len(s.Growth) == 0 || len(s.Inversion) == 0 {
		t.Error("no curves")
	}
}

// FR-057: the atoms of sucrose.
func TestSucrose(t *testing.T) {
	t.Parallel()
	holds(t, see(t, "molecule/sucrose"), "C₁₂H₂₂O₁₁")
	for _, m := range testkit.Held().Molecules {
		if m.ID == "sucrose" && m.Formula != "C12H22O11" {
			t.Errorf("sucrose is %s", m.Formula)
		}
	}
}

// FR-055: each principle stands in one group; caramelising and Maillard browning stand apart.
func TestThePrinciples(t *testing.T) {
	t.Parallel()
	for _, p := range testkit.Book().Almanac.Of("principle").Where(func(*almanac.Thing) bool { return true }) {
		if p.Group == "" {
			t.Errorf("%s is in no group", p.ID)
		}
	}
	holds(t, see(t, "principle/browning"), "Maillard", "aramel")
}

// FR-070, FR-071, FR-074, FR-075: the moments and the people.
func TestThePast(t *testing.T) {
	t.Parallel()
	b := testkit.Book()
	contested, labour, about := 0, 0, 0
	for i := range b.Almanac.Moments.All() {
		m := &b.Almanac.Moments.All()[i]
		if m.Contested != "" {
			contested++
			holds(t, see(t, "moment/"+m.ID), "ontested")
		}
		if m.Kind == "slavery and labour" {
			labour++
		}
		if m.Date[:2] == "ab" || m.Date[:2] == "ar" {
			about++
			holds(t, see(t, "moment/"+m.ID), m.Date)
		}
	}
	if contested != 9 || labour != 16 || about == 0 {
		t.Errorf("%d contested, %d of labour, %d about a year", contested, labour, about)
	}
	all := everything(t, see(t, "page/cost").Ways["Labour and slavery"].Link)
	if len(all) != labour {
		t.Errorf("%d moments of labour are reached", len(all))
	}
	faceless := 0
	for _, p := range b.Almanac.People.All() {
		of, _ := b.Leaf(leads("person/"+p.ID), nil)
		if len(p.Photographs) == 0 {
			faceless++
			for _, block := range of.Tall {
				if _, is := block.(leaves.Shot); is {
					t.Errorf("%s has a place for a portrait", p.ID)
				}
			}
		}
	}
	if faceless == 0 {
		t.Error("everybody has a portrait")
	}
}
