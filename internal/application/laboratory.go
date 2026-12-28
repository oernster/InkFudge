package application

import (
	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/told"

	"inkfudge/internal/domain/boiling"
)

// The views of the experiments that are this app's own.
const (
	syrupView  = "syrup"
	heightView = "height"
	yieldView  = "yield"
	trayView   = "tray"
)

// The dials of those experiments.
const (
	sugarDial    = "syrup.sugar"
	waterDial    = "syrup.water"
	boilsDial    = "syrup.boils"
	syrupByDial  = "syrup.by"
	heightDial   = "height.height"
	pressureDial = "height.pressure"
	ownDial      = "height.water"
	heightByDial = "height.by"
	endDial      = "height.end"
	inDial       = "yield.in"
	outDial      = "yield.out"
	longDial     = "tray.long"
	wideDial     = "tray.wide"
	deepDial     = "tray.deep"
	rowsDial     = "tray.rows"
	columnsDial  = "tray.columns"
	slabDial     = "tray.mass"
)

// What the experiment of the mountain is set by.
const (
	byHeight = iota
	byPressure
	byWater
)

const (
	mostHeight = 5000
	mostMass   = 10_000
	tenth      = 10 // the steps of a dial that goes by tenths
	soft       = 114
)

// ownRack is the dials of the app's own experiments, within the limits of FR-081.
func ownRack(r dials.Rack) {
	grams := func(first int) dials.Dial {
		return dials.Dial{First: first, Most: mostMass, Per: 1, Taps: compendium.ByWeight}
	}
	side := dials.Dial{Least: 5, First: 20, Most: 100, Per: 1, Taps: [][2]int{{100, 1}}}
	count := dials.Dial{Least: 1, First: 8, Most: 30, Per: 1, Taps: [][2]int{{30, 1}}}
	mode := func(most int) dials.Dial { return dials.Dial{Most: most, Per: 1, Taps: [][2]int{{most, 1}}} }
	r[sugarDial], r[waterDial], r[syrupByDial] = grams(400), grams(100), mode(1)
	r[boilsDial] = dials.Dial{Least: 100 * tenth, First: 1094, Most: 1193, Per: tenth, Taps: [][2]int{{1193, 1}}}
	r[heightDial] = dials.Dial{First: 2000, Most: mostHeight, Per: 1, Taps: [][2]int{{mostHeight, 100}}}
	r[pressureDial] = dials.Dial{Least: 500, First: 795, Most: 1100, Per: 1, Taps: [][2]int{{1100, 5}}}
	r[ownDial] = dials.Dial{Least: 81 * tenth, First: 933, Most: 102 * tenth, Per: tenth, Taps: [][2]int{{102 * tenth, 1}}}
	r[heightByDial] = mode(byWater)
	r[endDial] = dials.Dial{Least: 100, First: soft, Most: 180, Per: 1, Taps: [][2]int{{180, 1}}}
	r[inDial], r[outDial], r[slabDial] = grams(1000), grams(780), grams(800)
	r[longDial], r[wideDial], r[rowsDial], r[columnsDial] = side, side, count, count
	r[deepDial] = dials.Dial{Least: 5, First: 20, Most: 100, Per: tenth, Taps: [][2]int{{100, 5}}}
}

// ownSettled turns the other two of a height, a pressure and a boiling point to the one that was turned and
// the boiling point of a syrup to what is in it.
func ownSettled(r dials.Rack, s dials.Set, turned string) dials.Set {
	var hecto float64
	switch turned {
	case sugarDial, waterDial:
		percent, _ := boiling.Share(r.In(s, sugarDial), r.In(s, waterDial))
		return r.With(s, boilsDial, r[boilsDial].Of(boiling.Point(boiling.SeaLevel)+boiling.Rise(percent)))
	case heightDial:
		hecto = boiling.Air(r.In(s, heightDial))
	case pressureDial:
		hecto = r.In(s, pressureDial)
	case ownDial:
		hecto = boiling.Pressure(r.In(s, ownDial))
	default:
		return s
	}
	for dial, to := range map[string]float64{heightDial: boiling.Height(hecto), pressureDial: hecto, ownDial: boiling.Point(hecto)} {
		if dial != turned {
			s = r.With(s, dial, r[dial].Of(to))
		}
	}
	return s
}

var (
	sugarFill = leaves.Fill{Hue: leaves.White, Pattern: "dots"}
	fudgeFill = leaves.Fill{Hue: leaves.Orange, Pattern: "up"}
	white     = leaves.Fill{Hue: leaves.White}
	ballFill  = leaves.Fill{Hue: leaves.Yellow}
)

// laboratory is the experiments that every kitchen has, as this app starts them (FR-082, FR-083, FR-090).
func (b *Book) laboratory() *compendium.Laboratory {
	const american = "us-"
	l := &compendium.Laboratory{
		Pages: b.pages, Subject: Laboratory, Foods: usda + ".", Want: 1500,
		Scale: []compendium.Start{{Food: "us-white-sugar", Grams: 450}, {Food: "us-butter-salted", Grams: 150}},
		Mixed: []compendium.Start{{Food: "us-white-sugar", Grams: 450}, {Food: "us-condensed-milk", Grams: 397}, {Food: "us-butter-salted", Grams: 115}},
		Marks: []compendium.Mark{
			{From: 112, To: 116, Words: "soft ball", Fill: ballFill}, {From: 121, To: 130, Words: "hard ball", Fill: leaves.Fill{Hue: leaves.Orange}},
			{From: 146, To: 154, Words: "hard crack", Fill: leaves.Fill{Hue: leaves.Red}}, {From: 99, To: 101, Words: "water boils", Fill: leaves.Fill{Hue: leaves.Cyan}},
		},
		Cold: 90, Hot: 160, Each: 10, Warm: soft, MarksCredit: "Marks: " + wiki + ".",
		Under: map[string]compendium.Around{
			compendium.ScalerView: {Says: []string{"Amounts grow evenly. Boiling times and pans do not: a mix with milk swells as it boils, so it wants a far larger pan; a deeper one loses water more slowly."}, See: []told.Ref{"page/tray", "fault/boiled-over"}},
			compendium.TimesView:  {Says: []string{"A recipe in cups stays in cups: what a cup weighs depends on how it is filled. An amount such as the size of a walnut is left as printed."}, See: []told.Ref{"moment/fudges-in-a-church-cook-book", "page/recipes"}},
			compendium.MixView:    {Says: []string{"This is the mix before it is cooked. Boiling drives water off, so the fudge holds less. The condensed milk's own sugar is counted."}, See: []told.Ref{"page/yield", "page/inside"}},
			compendium.WarmthView: {Says: []string{"The marks are one source of eight; others put the same names elsewhere."}, See: []told.Ref{"page/stages", "tool/thermometer", "page/altitude"}},
		},
	}
	for _, f := range b.Almanac.Foods.All() {
		if f.ID[:len(american)] == american {
			l.Offered = append(l.Offered, b.Almanac.Foods.One(f.ID))
		}
	}
	for _, p := range parts {
		l.Parts = append(l.Parts, compendium.Shown{Holds: p.holds, Name: capital(p.name), Fill: p.fill})
	}
	return l
}

// experiments are the seven, which the subject opens on (FR-080).
func (b *Book) experiments(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return seven(), true
	case syrupView:
		return b.syrup(d), true
	case heightView:
		return b.mountain(d), true
	case yieldView:
		return b.yield(d), true
	case trayView:
		return b.cutting(d), true
	}
	return b.lab.Leaf(at, d)
}

func seven() leaves.Leaf {
	cards := leaves.Grid{Low: 260, Px: 42}
	for _, e := range []struct {
		name, under, view string
		draw              leaves.Drawing
	}{
		{"Recipe scaler", "more or less of a recipe", compendium.ScalerView, compendium.Scales},
		{"Make-up of a mix", "sugar, fat and water", compendium.MixView, compendium.Stack(compendium.Share{Of: 60, Fill: sugarFill}, compendium.Share{Of: 15, Fill: ballFill}, compendium.Share{Of: 25, Fill: leaves.Fill{Hue: leaves.Cyan}})},
		{"Boiling syrup", "how hot for how much sugar", syrupView, kettle}, {"On a mountain", "height and air pressure", heightView, hills},
		{"Yield", "what went in, what came out", yieldView, compendium.Stack(compendium.Share{Of: 78, Fill: fudgeFill}, compendium.Share{Of: 22, Fill: white})},
		{"Cutting a tray", "pieces, size and weight", trayView, squares}, {"Temperature", "Celsius, Fahrenheit, kelvin", compendium.WarmthView, compendium.Thermometer},
	} {
		cards.Cards = append(cards.Cards, leaves.Card{Name: e.name, Under: []string{e.under}, Draw: e.draw, Act: leaves.To(leaves.At(Laboratory, e.view, ""))})
	}
	wide, tall := cards, cards
	wide.Across, tall.Across = 4, 2
	return leaves.Leaf{
		Title: "Laboratory", Kind: compendium.WorkedOut, Credit: "Every experiment works out arithmetic from figures you set. None foretells how a batch will turn out.",
		Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{wide}}}, Tall: []leaves.Block{tall}, Foot: []leaves.Button{way("A recipe, more or less", Laboratory, compendium.TimesView, "")},
	}
}
