package application

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/molecules"

	"inkfudge/internal/domain/boiling"
	"inkfudge/internal/domain/measured"
)

// The views of Sugar.
const (
	observersView = "observers"
	riseView      = "rise"
	splitView     = "split"
	invertView    = "invert"
)

const (
	gramsInWater = "grams of sugar in 100 g of water"
	pureWater    = "For sugar and water alone: milk, butter and glucose are not in it."
	thick, thin  = 12, 6 // a curve's black edge and the hue within
	dotSize      = 17
)

func (b *Book) sugar(at leaves.Link) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.dissolves(), true
	case observersView:
		return b.observers(), true
	case riseView:
		return b.rises(), true
	case splitView:
		return b.split(), true
	case invertView:
		return b.withInvert(), true
	}
	return leaves.Leaf{}, false
}

// curve is a line of a hue with a black edge.
func curve(at [][2]float64, hue string) []leaves.Mark {
	return []leaves.Mark{leaves.Poly{At: at, Edge: thick}, leaves.Poly{At: at, Edge: thin, Ink: hue}}
}

// grams is how much sugar water holds at a temperature that the table has.
func (b *Book) grams(celsius float64) float64 {
	of := b.Sets.Dissolves
	return of[slices.IndexFunc(of, func(r [3]float64) bool { return r[0] == celsius })][1]
}

// dissolves is the page Sugar opens on (FR-040).
func (b *Book) dissolves() leaves.Leaf {
	const most = 540
	chart := leaves.Charted(leaves.Axes{X: [2]float64{0, 100}, Y: [2]float64{0, most}, XTicks: leaves.Ticks(100, 5), YTicks: leaves.Ticks(500, 5), XName: "warmth of the water, °C", YName: gramsInWater}, func(c leaves.Chart, _ leaves.Room) []leaves.Mark {
		var at [][2]float64
		for _, r := range b.Sets.Dissolves {
			at = append(at, c.At(r[0], r[1]))
		}
		out := curve(at, leaves.Cyan)
		for _, t := range []float64{20, 60, 100} {
			p := c.At(t, b.grams(t))
			words := leaves.Text{Words: fmt.Sprintf("%s g at %s °C", leaves.Num(b.grams(t)), leaves.Num(t)), X: p[0] - 24, Y: p[1] - 22, Px: 38, Looks: leaves.Bold, Anchor: leaves.End, Halo: true}
			if t == 20 {
				words.X, words.Y, words.Anchor = p[0]+24, p[1]+62, leaves.Start
			}
			out = append(out, append(leaves.Dot(p[0], p[1], leaves.Round, leaves.Yellow, dotSize), words)...)
		}
		return out
	})
	facts := leaves.Facts{}
	for _, t := range []float64{0, 20, 60, 100} {
		facts.Rows = append(facts.Rows, [2]string{"At " + leaves.Num(t) + " °C", leaves.Num(b.grams(t)) + " g"})
	}
	told := flat([]leaves.Block{leaves.Name{Name: "From bowl to syrup", Under: "sucrose in pure water"}, facts,
		says("Hot water holds far more sugar than cold. A hot syrup left to cool in peace holds more than cold water could have dissolved: it is ready to form crystals.", "Fudge is that syrup, with milk and butter, set by crystals.")},
		b.pages.See("See also", "page/observers", "principle/supersaturation", "page/split"))
	return leaves.Leaf{
		Title: "Sugar", Kind: compendium.Measured, Credit: nbs + ", table 134.",
		Wide: []leaves.Column{{Share: 1.7, Blocks: []leaves.Block{bar("How much sugar will dissolve?", ""), leaves.Draw{What: chart, Low: 620, Weight: 1}}}, {Share: 1, Blocks: told}},
		Tall: append([]leaves.Block{bar("How much sugar will dissolve?", ""), leaves.Draw{What: chart, Low: 560, Weight: 1}}, told...),
		Foot: []leaves.Button{way("Kinds of sugar", Ingredients, groupView, "sugars"), way("Boiling syrup", Sugar, riseView, ""), way("Molecules", Science, moleculesView, ""), way("Studies", Science, studiesView, "")},
	}
}

// ranged are the least and the greatest of some lines at the points of the first of them.
func ranged(of []measured.Line, x float64) (low, high float64) {
	low = math.Inf(1)
	for _, l := range of {
		for _, p := range l.Points {
			if p[0] == x {
				low, high = min(low, p[1]), max(high, p[1])
			}
		}
	}
	return low, high
}

// observers is what each of those who measured it found.
func (b *Book) observers() leaves.Leaf {
	table := leaves.Table{Heads: []string{"Who measured"}, Shares: []float64{2}, Low: 60, Most: 100}
	at := []float64{0, 20, 50, 80, 100}
	for _, t := range at {
		table.Heads = append(table.Heads, leaves.Num(t)+" °C")
		table.Shares = append(table.Shares, 1)
	}
	for _, o := range b.Sets.Observers {
		row := []string{o.Name}
		for _, t := range at {
			said := notKnown
			for _, p := range o.Points {
				if p[0] == t {
					said = leaves.Num(p[1])
				}
			}
			row = append(row, said)
		}
		table.Rows = append(table.Rows, row)
	}
	low, high := ranged(b.Sets.Observers, 100)
	return both(leaves.Leaf{Title: "Eight who measured it", Kind: compendium.Measured, Credit: nbs + ", table 135.", Middle: back(Sugar)},
		append([]leaves.Block{bar("Sugar in 100 g of water, grams", ""), table, says(fmt.Sprintf("The hotter the water, the further they part: at 100 °C they run from %s to %s g. The chart of this subject is Herzfeld's.", leaves.Num(low), leaves.Num(high)))}, b.pages.See("See also", "page/solubility")...)...)
}

// rises is the chart of the boiling syrup (FR-041).
func (b *Book) rises() leaves.Leaf {
	chart := boilingChart(nil)
	table := leaves.Table{Heads: []string{"Sugar in 100 g of water", "Share", "Above water"}, Shares: []float64{1.6, 1, 1}, Low: 54, Most: 84}
	for _, r := range b.Sets.Rise {
		percent, past := boiling.Share(r[0], hundred)
		if int(r[0])%hundred == 0 && !past {
			table.Rows = append(table.Rows, []string{leaves.Num(r[0]) + " g", leaves.Num(percent) + "%", leaves.Num(r[1]) + " °C"})
		}
	}
	told := flat([]leaves.Block{table, says("The more sugar, the hotter it boils. " + pureWater + " Nothing was measured beyond 90%.")}, b.pages.See("See also", "page/syrup", "principle/rise", "page/stages"))
	return beside(leaves.Leaf{Title: "The boiling syrup", Kind: compendium.Measured, Credit: nbs + ", table 145: an equation fitted to measurements of 15 to 90%.", Middle: back(Sugar)}, 1.4,
		[]leaves.Block{bar("Sugar and boiling point", ""), leaves.Draw{What: chart, Low: 520, Weight: 1}}, told)
}

// boilingChart is where a syrup boils by its share of sugar, with one that is marked where now is one.
func boilingChart(now *float64) leaves.Drawing {
	const least, most, steps = 100, 124, 75
	return leaves.Charted(leaves.Axes{X: [2]float64{0, boiling.MostSugar}, Y: [2]float64{least, most}, XTicks: leaves.Ticks(boiling.MostSugar, 9), YTicks: []float64{100, 105, 110, 115, 120}, XName: "sugar in the syrup, percent by weight", YName: "boils at, °C"}, func(c leaves.Chart, _ leaves.Room) []leaves.Mark {
		hot := func(percent float64) float64 { return boiling.Point(boiling.SeaLevel) + boiling.Rise(percent) }
		at := [][2]float64{c.At(0, least)}
		for i := range steps + 1 {
			p := boiling.LeastSugar + (boiling.MostSugar-boiling.LeastSugar)*float64(i)/steps
			at = append(at, c.At(p, max(hot(p), least)))
		}
		out := curve(at, leaves.Orange)
		if now != nil {
			y := max(hot(*now), least)
			out = append(out, marked(c, *now, y, least, leaves.Digits(hot(*now), 4)+" °C")...)
		}
		return out
	})
}

// marked is a point of a chart with dashes to its axes and what it is.
func marked(c leaves.Chart, x, y, foot float64, words string) []leaves.Mark {
	const half = 2
	p, down, side := c.At(x, y), c.At(x, foot), c.At(0, y)
	out := []leaves.Mark{leaves.Poly{At: [][2]float64{down, p, side}, Edge: 4, Dash: [2]float64{14, 10}}}
	out = append(out, leaves.Dot(p[0], p[1], leaves.Round, leaves.Yellow, 20)...)
	text := leaves.Text{Words: words, X: p[0] - 26, Y: p[1] - 26, Px: 44, Looks: leaves.Bold, Anchor: leaves.End, Halo: true}
	if p[0] < (c.At(0, 0)[0]+c.At(boiling.MostSugar, 0)[0])/half {
		text.X, text.Anchor = p[0]+26, leaves.Start
	}
	return append(out, text)
}

// The letters of a molecule's atoms.
var atoms = leaves.Key{Across: 3, Rows: []leaves.Keyed{{Fill: leaves.Fill{Hue: leaves.Black}, Words: "carbon"}, {Fill: leaves.Fill{Hue: leaves.Red}, Words: "oxygen"}, {Fill: leaves.Fill{Hue: leaves.White}, Words: "hydrogen"}}}

// drawnAs is a molecule as a drawing.
func drawnAs(m *molecules.Molecule) leaves.Drawing {
	var out leaves.Molecule
	place := map[int]int{}
	for i, a := range m.Atoms {
		place[a.N] = i
		out.Atoms = append(out.Atoms, leaves.Atom{Sign: a.Sign, X: a.X, Y: a.Y})
	}
	for _, o := range m.Bonds {
		out.Bonds = append(out.Bonds, leaves.Bond{A: place[o.From], B: place[o.To], Order: o.Order})
	}
	return out.Draw
}

// shape is the drawing of a molecule by its ID.
func (b *Book) shape(id string) *molecules.Molecule {
	return b.Molecules[slices.IndexFunc(b.Molecules, func(m *molecules.Molecule) bool { return m.ID == id })]
}

// pictured is a molecule with its name over it and its formula under it.
func (b *Book) pictured(id, title string, low, most int) []leaves.Block {
	m := b.shape(id)
	return []leaves.Block{bar(title, ""), leaves.Draw{What: drawnAs(m), Low: low, Most: most, Weight: 1}, leaves.Facts{Rows: [][2]string{{"Formula", formula(m.Formula)}}}}
}

// split is one sugar that becomes two.
func (b *Book) split() leaves.Leaf {
	of := b.one(principle, "inverting")
	shapes := append(b.pictured("sucrose", "Sucrose, with water", 280, 460), leaves.Split{Weight: 1, Parts: []leaves.Column{{Share: 1, Blocks: b.pictured("glucose", "Glucose", 240, 400)}, {Share: 1, Blocks: b.pictured("fructose", "Fructose", 240, 400)}}}, atoms)
	told := flat([]leaves.Block{leaves.Name{Name: "One sugar becomes two"}, leaves.Say{Words: of.Says()}, says("Glucose and fructose get in the way of sucrose crystals, so a little of them keeps a fudge smooth.")},
		b.pages.See("See also", "ingredient/invert-sugar", "ingredient/cream-of-tartar", "ingredient/golden-syrup", "ingredient/corn-syrup"))
	return beside(leaves.Leaf{
		Title: "Inverting sugar", Kind: compendium.Sourced, Credit: "Molecules: " + pubchem + ". Words: " + wiki + ".", Middle: back(Sugar), Article: of.Article(),
		Foot: []leaves.Button{way("How fast it splits", Science, inversionView, ""), way("With other sugar", Sugar, invertView, ""), {Label: compendium.ReadAbout, Act: leaves.Read()}},
	}, 1.7, shapes, told)
}

// withInvert is how much sugar dissolves where some has split already.
func (b *Book) withInvert() leaves.Leaf {
	hues := []string{leaves.Cyan, leaves.Yellow, leaves.Red}
	shapes := []leaves.Shape{leaves.Round, leaves.Square, leaves.Diamond}
	chart := leaves.Charted(leaves.Axes{X: [2]float64{0, 420}, Y: [2]float64{100, 280}, XTicks: leaves.Ticks(400, 4), YTicks: []float64{100, 150, 200, 250}, XName: "grams of invert sugar in the water", YName: gramsInWater}, func(c leaves.Chart, _ leaves.Room) (out []leaves.Mark) {
		for i, l := range b.Sets.WithInvert {
			out = append(out, plotted(c, l.Points, shapes[i], hues[i])...)
		}
		return out
	})
	key := leaves.Key{Across: 3}
	for i, l := range b.Sets.WithInvert {
		key.Rows = append(key.Rows, leaves.Keyed{Fill: leaves.Fill{Hue: hues[i]}, Words: l.Name + " °C"})
	}
	return both(leaves.Leaf{Title: "Where some has split", Kind: compendium.Measured, Credit: nbs + ", table 143.", Middle: leaves.Button{Label: "Inverting", Act: leaves.To(leaves.At(Sugar, splitView, ""))}},
		append([]leaves.Block{bar("Sugar that dissolves beside invert sugar", ""), leaves.Draw{What: chart, Low: 520, Weight: 1}, key,
			says("The more invert sugar is in the water, the less sucrose it takes; both together it takes more than of sucrose alone.")}, b.pages.See("See also", "ingredient/invert-sugar", "page/stops")...)...)
}

// plotted is a line through its points, each with a mark of its own shape.
func plotted(c leaves.Chart, points [][2]float64, of leaves.Shape, hue string) []leaves.Mark {
	at := make([][2]float64, len(points))
	for i, p := range points {
		at[i] = c.At(p[0], p[1])
	}
	out := curve(at, hue)
	for _, p := range at {
		out = append(out, leaves.Dot(p[0], p[1], of, hue, dotSize-3)...)
	}
	return out
}

// formula is one as it is printed, how many of each atom set low.
func formula(plain string) string {
	const lowest = 0x2080 // the figure nought, set low
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r - '0' + lowest
		}
		return r
	}, plain)
}
