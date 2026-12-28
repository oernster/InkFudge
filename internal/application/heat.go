package application

import (
	"strconv"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"

	"inkfudge/internal/domain/boiling"
)

// The views of Heat.
const (
	stagesView   = "stages"
	stageView    = "stage"
	namesView    = "names"
	booksView    = "books"
	pansView     = "pans"
	altitudeView = "altitude"
)

// degreesDial is whether the stages are shown in °C or in °F.
const degreesDial = "heat.degrees"

func heatRack(r dials.Rack) {
	r[degreesDial] = dials.Dial{Most: 1, Per: 1, Taps: [][2]int{{1, 1}}}
}

func (b *Book) heat(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.panToTray(), true
	case stagesView:
		return b.stagesByBook(d), true
	case namesView:
		return b.stageNames(), true
	case stageView:
		return b.stage(at.ID, d)
	case booksView:
		return b.stageBooks(), true
	case pansView:
		return b.pans(), true
	case altitudeView:
		return b.altitude(), true
	}
	return leaves.Leaf{}, false
}

// step is a part of the way from pan to tray: where its number stands on the drawing, by the time as a part
// of the whole and the warmth. Also what it leads to.
type step struct {
	name       string
	time, warm float64
	act        leaves.Act
}

func (b *Book) steps() []step {
	return []step{
		{"Dissolving", .1, 60, b.pages.Act("technique/dissolving")}, {"Boiling", .36, 107, leaves.To(leaves.At(Sugar, riseView, ""))}, {"The end point", .48, 114, leaves.To(leaves.At(Heat, stagesView, ""))},
		{"Cooling, untouched", .63, 76, b.pages.Act("technique/cooling")}, {"Beating", .8, 42, b.pages.Act("technique/beating")}, {"Set", .95, 26, b.pages.Act("tool/tray")},
	}
}

// panToTray is the page Heat opens on: a drawing that explains, with no scale of time (FR-050).
func (b *Book) panToTray() leaves.Leaf {
	const most, softLow, softHigh, reach = 130, 112, 116, 60
	steps := b.steps()
	path := [][2]float64{{0, 20}, {.2, 100}, {.3, 103}, {.46, 114}, {.5, 114}, {.74, 45}, {.86, 38}, {1, 22}}
	chart := leaves.Charted(leaves.Axes{X: [2]float64{0, 1}, Y: [2]float64{0, most}, YTicks: leaves.Ticks(120, 6), XName: "time, with no scale", YName: "warmth, °C"}, func(c leaves.Chart, _ leaves.Room) []leaves.Mark {
		from, to := c.At(0, softHigh), c.At(1, softLow)
		out := []leaves.Mark{leaves.Box(from[0], from[1], to[0]-from[0], to[1]-from[1], leaves.Fill{Hue: leaves.Yellow}, 2)}
		var at [][2]float64
		for _, p := range path {
			at = append(at, c.At(p[0], p[1]))
		}
		out = append(out, curve(at, leaves.Red)...)
		for i, s := range steps {
			p := c.At(s.time, s.warm)
			out = append(out, leaves.Disc{X: p[0], Y: p[1], R: 28, Fill: leaves.Fill{Hue: leaves.White}, Edge: 5}, leaves.Text{Words: strconv.Itoa(i + 1), X: p[0], Y: p[1] + 13, Px: 36, Looks: leaves.Bold, Anchor: leaves.Middle},
				leaves.Tap{X: p[0] - reach/2, Y: p[1] - reach/2, W: reach, H: reach, Act: s.act})
		}
		return out
	})
	rows := leaves.Items{First: 60, Low: 60, Most: 84}
	for i, s := range steps {
		rows.Rows = append(rows.Rows, leaves.Item{Before: strconv.Itoa(i + 1), Name: s.name, Act: s.act})
	}
	drawing := []leaves.Block{bar("A fudge from pan to tray", ""), leaves.Draw{What: chart, Low: 520, Weight: 1}, leaves.Key{Across: 1, Rows: []leaves.Keyed{{Fill: leaves.Fill{Hue: leaves.Yellow}, Words: "soft ball, 112 to 116 °C, Wikipedia"}}}}
	told := flat([]leaves.Block{rows, leaves.Say{Words: []string{"Drawn to explain; no measured curve was found."}, Looks: leaves.Slanted, Whole: true}, says("As water boils away the syrup boils hotter, so its temperature tells how much sugar it holds.")},
		b.pages.See("See also", "page/burns", "technique/testing", "technique/thermometer-check"))
	return leaves.Leaf{
		Title: "Heat", Kind: compendium.Schematic, Credit: drawn + " Stage: " + wiki + ". Time has no scale.",
		Wide: []leaves.Column{{Share: 1.7, Blocks: drawing}, {Share: 1, Blocks: told}}, Tall: flat(drawing, told),
		Foot: []leaves.Button{way("Stages by book", Heat, stagesView, ""), way("Pans", Heat, pansView, ""), way("On a mountain", Heat, altitudeView, ""), way("Burnt sugar", Science, principleView, "browning")},
	}
}

// pans is how well the metals of pans carry heat (FR-052).
func (b *Book) pans() leaves.Leaf {
	const most = 400
	set := b.Sets.Metals
	chart := func(r leaves.Room) (out []leaves.Mark) {
		each := r.H / float64(len(set))
		for i, m := range set {
			top, deep := each*float64(i), min(each-80, 110)
			long := (r.W - 160) * m.Conducts / most
			out = append(out, leaves.Text{Words: capital(m.Name), Y: top + 40, Px: 42, Looks: leaves.Bold}, leaves.Box(0, top+56, long, deep, leaves.Fill{Hue: leaves.Orange, Pattern: "up"}, 4),
				leaves.Text{Words: leaves.Num(m.Conducts), X: long + 16, Y: top + 56 + deep/2 + 15, Px: 42, Looks: leaves.Bold})
		}
		return out
	}
	pan := b.one(tool, "copper-pan")
	words := pan.Says()
	drawing := []leaves.Block{bar("Heat carried, watts per metre and kelvin", ""), leaves.Draw{What: chart, Low: 430, Most: 760, Weight: 1}}
	told := flat(b.pages.Shot(pan.Photographs[0], 260, 420, 1), []leaves.Block{leaves.Say{Words: words[:min(2, len(words))]}, says("Nearly pure metals at 27 °C. An alloy, cast iron or steel conducts less than its pure metal.")},
		b.pages.See("See also", "tool/copper-pan", "tool/heavy-pan", "tool/marble-slab"))
	return leaves.Leaf{
		Title: "How well a pan carries heat", Kind: compendium.Measured, Credit: "Metals: NBSIR 84-3007, public domain. " + b.pages.Credit(pan.Words, pan.Photographs[0]), Middle: back(Heat), Foot: []leaves.Button{way("The studies", Science, studiesView, "")},
		Wide: []leaves.Column{{Share: 1.3, Blocks: drawing}, {Share: 1, Blocks: told}}, Tall: flat(drawing, told),
	}
}

const airCredit = "U.S. Standard Atmosphere, 1976. Water: IAPWS, Industrial Formulation 1997."

// altitude is where water boils by the pressure of the air and by the height (FR-051).
func (b *Book) altitude() leaves.Leaf {
	const steps = 60
	byPressure := leaves.Charted(leaves.Axes{X: [2]float64{50, 110}, Y: [2]float64{80, 104}, XTicks: []float64{50, 60, 70, 80, 90, 100, 110}, YTicks: []float64{80, 85, 90, 95, 100}, XName: "pressure of the air, kilopascals", YName: "water boils at, °C"}, func(c leaves.Chart, _ leaves.Room) []leaves.Mark {
		return curve(c.Line(steps, func(kpa float64) float64 { return boiling.Point(kpa * tenHecto) }), leaves.Blue)
	})
	foot := []leaves.Block{says("99.97 °C at 101.325 kilopascals, the standard day at the sea. The weather moves the pressure as well: a deep low takes about one degree away.")}
	charts := leaves.Split{Weight: 1, Parts: []leaves.Column{
		{Share: 1, Blocks: []leaves.Block{bar("By height above the sea", ""), leaves.Draw{What: heightChart(nil), Low: 520, Weight: 1}}}, {Share: 1, Blocks: []leaves.Block{bar("By pressure", ""), leaves.Draw{What: byPressure, Low: 520, Weight: 1}}},
	}}
	see := b.pages.See("See also", "page/height", "principle/mountain", "technique/thermometer-check")
	return leaves.Leaf{
		Title: "On a mountain", Kind: compendium.WorkedOut, Credit: airCredit, Middle: back(Heat), Wide: []leaves.Column{{Share: 1, Blocks: append([]leaves.Block{charts, foot[0]}, see...)}},
		Tall: append([]leaves.Block{bar("By height above the sea", ""), leaves.Draw{What: heightChart(nil), Low: 420, Weight: 1}, bar("By pressure", ""), leaves.Draw{What: byPressure, Low: 420, Weight: 1}, foot[0]}, see...),
	}
}

// tenHecto is how many hectopascals a kilopascal has.
const tenHecto = 10

// place is a height and where water boils there.
type place struct{ height, boils float64 }

// heightChart is where water boils by height, with one place marked where there is one.
func heightChart(now *place) leaves.Drawing {
	const foot, steps = 80, 50
	return leaves.Charted(leaves.Axes{X: [2]float64{0, mostHeight}, Y: [2]float64{foot, 104}, XTicks: leaves.Ticks(mostHeight, 5), YTicks: []float64{80, 85, 90, 95, 100}, XName: "height above the sea, metres", YName: "water boils at, °C"}, func(c leaves.Chart, _ leaves.Room) []leaves.Mark {
		out := curve(c.Line(steps, func(m float64) float64 { return boiling.Point(boiling.Air(m)) }), leaves.Cyan)
		if now == nil {
			return out
		}
		p, down, side := c.At(now.height, now.boils), c.At(now.height, foot), c.At(0, now.boils)
		out = append(out, leaves.Poly{At: [][2]float64{down, p, side}, Edge: 4, Dash: [2]float64{14, 10}})
		out = append(out, leaves.Dot(p[0], p[1], leaves.Round, leaves.Yellow, 20)...)
		text := leaves.Text{Words: leaves.Digits(now.boils, 4) + " °C", X: p[0] + 26, Y: p[1] - 26, Px: 44, Looks: leaves.Bold, Halo: true}
		if now.height > mostHeight/2 {
			text.X, text.Anchor = p[0]-26, leaves.End
			text.Y = p[1] + 60
		}
		return append(out, text)
	})
}
