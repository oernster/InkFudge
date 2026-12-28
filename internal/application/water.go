package application

import (
	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/told"
)

const caramelPaper = "Development of a caramel-based reference material, PMC8306751 (2021), CC BY 4.0"

// drier is the water left in caramel by how hot it was cooked.
func (b *Book) drier() leaves.Leaf {
	const most = 18
	of := b.one(principle, "drier")
	set := b.Sets.Caramel
	chart := func(r leaves.Room) (out []leaves.Mark) {
		each := r.H / float64(len(set))
		for i, c := range set {
			top, deep := each*float64(i), min(each-84, 120)
			long := (r.W - 190) * c.Water / most
			out = append(out, leaves.Text{Words: c.Name, Y: top + 44, Px: 42, Looks: leaves.Bold}, leaves.Box(0, top+60, long, deep, leaves.Fill{Hue: leaves.Cyan, Pattern: "level"}, 4),
				leaves.Text{Words: leaves.Num(c.Water) + "%", X: long + 16, Y: top + 60 + deep/2 + 15, Px: 44, Looks: leaves.Bold})
		}
		return out
	}
	drawing := []leaves.Block{bar("Water left in caramel, by weight", ""), leaves.Draw{What: chart, Low: 480, Most: 900, Weight: 1}}
	told := flat([]leaves.Block{leaves.Name{Name: "Less water, firmer sweet"}, says("Three batches of caramel from one laboratory. Every extra degree boils away more water. The 115 °C bar is the first of two batches; the second held 10.42%."), leaves.Say{Words: of.Says()}}, b.pages.See("See also", of.See...))
	return b.own(principle, of, leaves.Leaf{
		Title: "Cooked further, drier", Kind: compendium.Measured, Credit: caramelPaper + ". Words: " + wiki + ".", Foot: []leaves.Button{way("How free the water is", Science, freeView, "")},
		Wide: []leaves.Column{{Share: 1.4, Blocks: drawing}, {Share: 1, Blocks: told}}, Tall: flat(drawing, told),
	})
}

// middle is the way back from a page of a principle's figures.
func (b *Book) middle(id string) leaves.Button {
	r := told.Ref(principle + "/" + id)
	return leaves.Button{Label: b.one(principle, id).Name, Act: b.pages.Act(r)}
}

// free is how free the water in a caramel is by how much there is (FR-058).
func (b *Book) free() leaves.Leaf {
	chart := leaves.Charted(leaves.Axes{X: [2]float64{7, 11}, Y: [2]float64{0.4, 0.6}, XTicks: []float64{7, 8, 9, 10, 11}, YTicks: []float64{0.4, 0.45, 0.5, 0.55, 0.6}, XName: "water in the caramel, percent by weight", YName: "water activity, from 0 to 1"}, func(c leaves.Chart, _ leaves.Room) (out []leaves.Mark) {
		for i, k := range b.Sets.Kept {
			p := c.At(k.Water, k.Free)
			text := leaves.Text{Words: k.Name, X: p[0] - 28, Y: p[1] - 24, Px: 34, Least: 30, Looks: leaves.Bold, Anchor: leaves.End, Halo: true}
			if k.Water < 8 {
				text.X, text.Anchor = p[0]+28, leaves.Start
				text.Y = p[1] - 24 + 74*float64(i%2)
			}
			out = append(out, append(leaves.Dot(p[0], p[1], leaves.Shape(i), leaves.Cyan, dotSize), text)...)
		}
		return out
	})
	return both(leaves.Leaf{Title: "Free water is not water content", Kind: compendium.Measured, Credit: caramelPaper + ".", Middle: b.middle("water-activity"), Foot: []leaves.Button{way("The studies", Science, studiesView, "")}},
		append([]leaves.Block{bar("Four batches of caramel, on their first day", ""), leaves.Draw{What: chart, Low: 520, Weight: 1},
			says("Water content is how much water there is; water activity is how free it is. Neither tells whether a food is safe to eat or how long it keeps.")}, b.pages.See("See also", "principle/drier", "principle/glass", "sweet/caramel")...)...)
}

// inversion is how fast an acid splits sugar by the warmth.
func (b *Book) inversion() leaves.Leaf {
	table := leaves.Table{Heads: []string{"Warmth", "Nearly all of it has split after"}, Shares: []float64{1, 2}, Low: 54, Most: 84}
	for _, r := range b.Sets.Inversion {
		table.Rows = append(table.Rows, []string{leaves.Num(r[0]) + " °C", leaves.Num(r[2]) + " hours"})
	}
	return both(leaves.Leaf{Title: "How fast sugar splits", Kind: compendium.Measured, Credit: nbs + ", table 12: worked out there from measured constants.", Middle: b.middle("inverting")},
		append([]leaves.Block{bar("Sucrose in a weak acid", ""), table,
			says("Hydrochloric acid of a hundredth of the normal strength, 13 g of sucrose in 80 ml. Nearly all is 99.99 parts in a hundred. Cream of tartar in a pan is another acid of another strength: the path is the same, the hours are not.")},
			b.pages.See("See also", "ingredient/cream-of-tartar", "ingredient/invert-sugar", "page/split")...)...)
}

// milkSugar is how much lactose dissolves, beside sucrose.
func (b *Book) milkSugar() leaves.Leaf {
	chart := leaves.Charted(leaves.Axes{X: [2]float64{0, 100}, Y: [2]float64{0, 90}, XTicks: leaves.Ticks(100, 5), YTicks: leaves.Ticks(80, 4), XName: "warmth, °C", YName: "percent by weight of a full solution"}, func(c leaves.Chart, _ leaves.Room) []leaves.Mark {
		var plain [][2]float64
		for _, r := range b.Sets.Dissolves {
			plain = append(plain, c.At(r[0], r[2]))
		}
		return append(curve(plain, leaves.Cyan), plotted(c, b.Sets.Milk, leaves.Square, leaves.Orange)...)
	})
	key := leaves.Key{Across: 2, Rows: []leaves.Keyed{{Fill: leaves.Fill{Hue: leaves.Cyan}, Words: "sucrose, the plain line"}, {Fill: leaves.Fill{Hue: leaves.Orange}, Words: "lactose, with squares"}}}
	return both(leaves.Leaf{Title: "The sugar of milk", Kind: compendium.Measured, Credit: nbs + ", tables 134 and 140: Herzfeld, Hudson, Saillard and Gillis.", Middle: b.middle("lactose")},
		append([]leaves.Block{bar("Lactose dissolves far less than sucrose", ""), leaves.Draw{What: chart, Low: 520, Weight: 1}, key,
			says("At 25 °C a full solution of lactose holds 17.8% of it, one of sucrose 67.89%.")}, b.pages.See("See also", "molecule/lactose", "ingredient/milk", "ingredient/milk-powder", "page/inside")...)...)
}

func (b *Book) moleculeList(from int) leaves.Leaf {
	const wide, tall = 12, 12
	all := b.all(molecule)
	cards := func(each, across int) []leaves.Block {
		part := leaves.PartOf(len(all), each, from)
		grid := leaves.Grid{Across: across, Low: 240}
		for _, t := range all[part.From:part.To] {
			grid.Cards = append(grid.Cards, leaves.Card{Name: t.Name, Under: []string{formula(b.shape(t.ID).Formula)}, Draw: drawnAs(b.shape(t.ID)), Act: b.pages.Act(told.Ref(molecule + "/" + t.ID))})
		}
		return []leaves.Block{grid, atoms}
	}
	return leaves.Leaf{
		Title: "Molecules", Kind: compendium.Sourced, Credit: "Molecules: " + pubchem + ".", Middle: back(Science), Listing: leaves.Listing{Rows: len(all), Wide: wide, Tall: tall},
		Wide: []leaves.Column{{Share: 1, Blocks: cards(wide, 4)}}, Tall: cards(tall, 3),
	}
}

// molecule is the page of one (FR-057).
func (b *Book) molecule(id string) (leaves.Leaf, bool) {
	t := b.one(molecule, id)
	if t == nil {
		return leaves.Leaf{}, false
	}
	like := b.pages.Leaf(compendium.Page{Ref: told.Ref(molecule + "/" + id), Thing: t, Beside: compendium.Refs(molecule, b.all(molecule))})
	m := b.shape(id)
	facts := leaves.Facts{Rows: [][2]string{{"Formula", formula(m.Formula)}}}
	for _, f := range t.Facts {
		facts.Rows = append(facts.Rows, [2]string{f.Name, f.Value})
	}
	drawing := []leaves.Block{leaves.Draw{What: drawnAs(m), Low: 420, Weight: 1}, atoms}
	told := flat([]leaves.Block{leaves.Name{Name: t.Name, Under: t.Under}, facts, says("The places of its atoms are those PubChem records, laid flat. An angle of the lines with no letter is a carbon atom with its hydrogen.")}, b.pages.See("See also", t.See...))
	like.Credit = "Molecule: " + pubchem + "."
	like.Wide, like.Tall = []leaves.Column{{Share: 1.4, Blocks: drawing}, {Share: 1, Blocks: told}}, flat(drawing, told)
	return like, true
}

// studies are the papers and the tables the figures are from.
func (b *Book) studies(from int) leaves.Leaf {
	l := compendium.List{Title: "Studies", Credit: "Each with its own terms; About these figures lists them.", Middle: back(Science), Wide: 10, Tall: 10}
	for _, s := range b.Studies {
		l.Rows = append(l.Rows, leaves.Item{Name: s.Name, Under: capital(s.For), Line: joined(s.By, s.From.Licence), End: figure(s.Year)})
	}
	return l.Leaf(from)
}

func joined(a, z string) string {
	if a == "" {
		return z
	}
	return a + ", " + z
}
