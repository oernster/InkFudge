package application

import (
	"strconv"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/told"

	"inkfudge/internal/domain/boiling"
)

// The views of Science.
const (
	principleView = "principle"
	moleculeView  = "molecule"
	moleculesView = "molecules"
	studiesView   = "studies"
	freeView      = "free"
	inversionView = "inversion"
	milkView      = "milk"
)

// principles are the six groups (FR-055).
var principles = []struct{ group, name, under string }{
	{"sugars", "Sugars", "one molecule or two"}, {"crystals", "Crystals", "how they start and grow"}, {"heat", "Heat", "what a boiling point tells"},
	{"browning", "Browning", "two ways to turn brown"}, {"milk", "Milk and fat", "lactose, the sugar of milk"}, {"water", "Water", "less of it, firmer sweet"},
}

func (b *Book) science(at leaves.Link) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.groups(), true
	case groupView:
		for _, g := range principles {
			if g.group == at.ID {
				return b.principlesOf(g.group, g.name), true
			}
		}
	case principleView:
		return b.principle(at.ID)
	case moleculesView:
		return b.moleculeList(at.From), true
	case moleculeView:
		return b.molecule(at.ID)
	case studiesView:
		return b.studies(at.From), true
	case freeView:
		return b.free(), true
	case inversionView:
		return b.inversion(), true
	case milkView:
		return b.milkSugar(), true
	}
	return leaves.Leaf{}, false
}

func (b *Book) groups() leaves.Leaf {
	rows := leaves.Items{First: 70, Low: 100, Most: 170}
	for i, g := range principles {
		rows.Rows = append(rows.Rows, leaves.Item{Before: strconv.Itoa(i + 1), Name: g.name, Under: g.under, End: figure(len(b.Almanac.Group(principle, g.group))), Act: leaves.To(leaves.At(Science, groupView, g.group))})
	}
	left := []leaves.Block{bar("Six groups", ""), rows}
	right := flat([]leaves.Block{bar("Molecules", figure(len(b.Molecules))), leaves.Draw{What: drawnAs(b.shape("sucrose")), Low: 300, Weight: 1}, says("Sucrose, the sugar in the bowl: glucose and fructose joined.")},
		b.pages.See("Look at one", "molecule/glucose", "molecule/fructose", "molecule/lactose", "molecule/maltol", "molecule/diacetyl", "molecule/water"))
	out := beside(leaves.Leaf{Title: "Science", Kind: compendium.Sourced, Credit: "Words: " + wiki + ". Molecules: " + pubchem + ". Papers are named on their own pages."}, 1.25, left, right)
	out.Foot = []leaves.Button{way("Molecules", Science, moleculesView, ""), way("Studies", Science, studiesView, "")}
	return out
}

func (b *Book) principlesOf(group, name string) leaves.Leaf {
	rows := b.pages.Rows(principle, b.Almanac.Group(principle, group))
	return compendium.List{Title: name, Credit: "Words: " + wiki + ".", Rows: rows, Middle: back(Science), Wide: 6, Tall: 6}.Leaf(0)
}

// principle is the page of one, with the drawing or the formula it has and the experiment that shows it
// (FR-056).
func (b *Book) principle(id string) (leaves.Leaf, bool) {
	switch id {
	case "supersaturation":
		return b.over(), true
	case "browning":
		return b.brown(), true
	case "drier":
		return b.drier(), true
	}
	return b.thing(principle, id, b.all(principle), func(_ *almanac.Thing, p *compendium.Page) {
		p.Title = "Science"
		switch id {
		case "rise":
			p.More = []leaves.Block{bar("Its formula, for sugar and water", ""), says("log E = 2.6157 x³ ÷ 10⁶ − 4.0185 x² ÷ 10⁴ + 4.2567 x ÷ 10² − 1.1979"), leaves.Facts{Rows: [][2]string{{"E", "how far above water it boils, °C"}, {"x", "sugar, percent by weight, 15 to 90"}}}}
			p.Credit = "Formula: " + nbs + "."
			p.Foot = []leaves.Button{way("Try it", Laboratory, syrupView, "")}
		case "mountain":
			p.More = []leaves.Block{bar("By height above the sea", ""), leaves.Draw{What: heightChart(nil), Low: 320, Most: 620, Weight: 1}}
			p.Credit = airCredit
			p.Foot = []leaves.Button{way("Try it", Laboratory, heightView, "")}
		case "inverting":
			p.Foot = []leaves.Button{way("As it was measured", Science, inversionView, ""), way("Its molecules", Sugar, splitView, "")}
		case "water-activity":
			p.Foot = []leaves.Button{way("As it was measured", Science, freeView, "")}
		case "lactose":
			p.Foot = []leaves.Button{way("As it was measured", Science, milkView, "")}
		case "glass":
			rows := leaves.Facts{}
			for _, g := range b.Sets.Glass {
				rows.Rows = append(rows.Rows, [2]string{capital(g.Name), g.Celsius + " °C"})
			}
			p.More = []leaves.Block{bar("Where the dry glass softens", ""), rows, says("Water in it brings the figure down, so a sweet with more water softens sooner. Different laboratories, different ways of measuring.")}
			p.Credit = "Softening: two papers of 2022 and 2024, CC BY 4.0; Studies names them."
			p.Foot = []leaves.Button{way("The studies", Science, studiesView, "")}
		}
	})
}

// The syrup of the drawing of supersaturation: what is in 100 g of its water and how far it cools.
const over, cooled = 600, 40

// over is a syrup that cools past what its water can hold (FR-056).
func (b *Book) over() leaves.Leaf {
	of := b.one(principle, "supersaturation")
	percent, _ := boiling.Share(over, hundred)
	hot, still := hundred+boiling.Rise(percent), b.grams(cooled)
	chart := leaves.Charted(leaves.Axes{X: [2]float64{20, 115}, Y: [2]float64{0, 700}, XTicks: []float64{20, 40, 60, 80, 100}, YTicks: leaves.Ticks(over, 6), XName: "warmth, °C", YName: gramsInWater}, func(c leaves.Chart, _ leaves.Room) []leaves.Mark {
		var at [][2]float64
		for _, r := range b.Sets.Dissolves {
			if r[0] >= 20 {
				at = append(at, c.At(r[0], r[1]))
			}
		}
		out := curve(at, leaves.Cyan)
		p, q, s := c.At(min(hot, 115), over), c.At(cooled, over), c.At(cooled, still)
		out = append(out, leaves.Poly{At: [][2]float64{p, q}, Edge: 8, Dash: [2]float64{18, 12}})
		out = append(out, curve([][2]float64{q, s}, leaves.Red)...)
		for i, m := range []struct {
			at     [2]float64
			shape  leaves.Shape
			hue    string
			dx, dy float64
		}{{p, leaves.Square, leaves.Orange, -8, -32}, {q, leaves.Round, leaves.Yellow, -8, -32}, {s, leaves.Diamond, leaves.Cyan, 34, 44}} {
			out = append(out, append(leaves.Dot(m.at[0], m.at[1], m.shape, m.hue, 18), leaves.Text{Words: strconv.Itoa(i + 1), X: m.at[0] + m.dx, Y: m.at[1] + m.dy, Px: 44, Looks: leaves.Bold, Anchor: leaves.Middle, Halo: true})...)
		}
		return out
	})
	rows := leaves.Items{First: 60, Low: 90, Most: 130, Rows: []leaves.Item{
		{Before: "1", Name: "The syrup boils at " + leaves.Digits(hot, 3) + " °C", Under: count(over, "g of sugar in 100 g of water")},
		{Before: "2", Name: "It cools to " + figure(cooled) + " °C, undisturbed", Under: "every gram is still dissolved"},
		{Before: "3", Name: "Beaten, it forms crystals", Under: "water holds " + leaves.Num(still) + " g here; " + leaves.Num(over-still) + " g is too much"},
	}}
	words := of.Says()
	drawing := []leaves.Block{bar("More than cold water can hold", ""), leaves.Draw{What: chart, Low: 520, Weight: 1}}
	told := flat([]leaves.Block{rows, says("For sugar and water alone. Milk, butter and syrup change the figures; the path is the same."), leaves.Say{Words: words[:1]}}, b.pages.See("See also", "page/solubility", "page/crystals", "fault/grainy"))
	return b.own(principle, of, leaves.Leaf{
		Title: "Supersaturation", Kind: compendium.WorkedOut, Credit: nbs + ", tables 134 and 145. Words: " + wiki + ".",
		Wide: []leaves.Column{{Share: 1.5, Blocks: drawing}, {Share: 1, Blocks: told}}, Tall: flat(drawing, told),
	})
}

// own makes a page that of a thing: its arrows, its article, its notes and its way back.
func (b *Book) own(sort string, of *almanac.Thing, out leaves.Leaf) leaves.Leaf {
	like := b.pages.Leaf(compendium.Page{Ref: told.Ref(sort + "/" + of.ID), Thing: of, Beside: compendium.Refs(sort, b.all(sort))})
	out.Matter, out.Article, out.Middle, out.Arrows, out.Before, out.After = like.Matter, like.Article, like.Middle, true, like.Before, like.After
	out.Foot = append(out.Foot, leaves.Button{Label: compendium.ReadAbout, Act: leaves.Read()})
	return out
}

// brown is caramelising and the reaction of Maillard, each by itself (FR-055, FR-056).
func (b *Book) brown() leaves.Leaf {
	const most = 3
	of := b.one(principle, "browning")
	tell := func(i int, title, own string) []leaves.Block {
		words := of.Words[i].Sentences
		return []leaves.Block{bar(title, ""), says(own), leaves.Say{Words: words[:min(most, len(words))]}}
	}
	left, right := tell(0, "Caramelization", "Sugar alone, heated."), tell(1, "Maillard reaction", "A sugar and a part of protein, heated together. Milk brings both.")
	one, other := b.pictured("maltol", "Maltol, a flavour of it", 240, 420), b.pictured("furaneol", "Furaneol, a flavour of it", 240, 420)
	see := b.pages.See("See also", of.See...)
	return b.own(principle, of, leaves.Leaf{
		Title: "Two ways to turn brown", Kind: compendium.Sourced, Credit: "Words: " + wiki + ". Molecules: " + pubchem + ".",
		Wide: []leaves.Column{{Share: 1, Blocks: flat(left, one)}, {Share: 1, Blocks: flat(right, other, see)}},
		Tall: flat([]leaves.Block{leaves.Split{Parts: []leaves.Column{{Share: 1, Blocks: left}, {Share: 1, Blocks: right}}}, leaves.Split{Weight: 1, Parts: []leaves.Column{{Share: 1, Blocks: one}, {Share: 1, Blocks: other}}}, atoms}, see),
	})
}
