package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/told"
)

// The views of Sweets.
const (
	sweetView    = "sweet"
	classView    = "class"
	texturesView = "textures"
	waysView     = "ways"
	alikeView    = "alike" // those of one texture or way of making
	twoView      = "two"
	leftView     = "left"
	rightView    = "right"
)

// The dials that say which two sweets stand side by side, by their places in the list.
const (
	leftDial  = "two.left"
	rightDial = "two.right"
)

// The two that stand side by side at the first start.
const firstLeft, firstRight = "vanilla-fudge", "tablet"

// byRecipes is whose the figures are of what is told by the recipes alone.
const byRecipes = "By the recipes held: Wikibooks Cookbook, CC BY-SA 4.0, with old books."

// The facts of a sweet.
const (
	methodFact  = "Method"
	textureFact = "Texture"
)

func (b *Book) sweetsRack(r dials.Rack) {
	all := b.Almanac.Of(sweet)
	last := len(all.All()) - 1
	for dial, first := range map[string]string{leftDial: firstLeft, rightDial: firstRight} {
		r[dial] = dials.Dial{First: max(all.Place(first), 0), Most: last, Per: 1, Taps: [][2]int{{last, 1}}}
	}
}

func (b *Book) sweets(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.catalogue(), true
	case classView:
		if of := b.Almanac.Group(sweet, at.ID); len(of) > 0 {
			c := classOf(at.ID)
			return b.sweetList(c.name, of, at.From, says(c.means)), true
		}
	case texturesView:
		return b.sorted("By texture", textureFact), true
	case waysView:
		return b.sorted("By way of making", methodFact), true
	case alikeView:
		if of := b.alike(at.ID, at.With); len(of) > 0 {
			return b.sweetList(capital(at.With), of, at.From), true
		}
	case sweetView:
		return b.sweet(at.ID)
	case twoView:
		return b.two(d), true
	case leftView:
		return b.choose("The left one", leftDial, at.From, d), true
	case rightView:
		return b.choose("The right one", rightDial, at.From, d), true
	}
	return leaves.Leaf{}, false
}

// catalogue is the page Sweets opens on: some of each class (FR-030).
func (b *Book) catalogue() leaves.Leaf {
	const wide, tall = 6, 4
	out := leaves.Leaf{Title: "Sweets", Kind: compendium.Sourced, Credit: "Words: " + wiki + ". " + eachOwn}
	for _, c := range classes {
		of := b.Almanac.Group(sweet, c.group)
		head := []leaves.Block{bar(c.name, figure(len(of))), says(c.means)}
		out.Wide = append(out.Wide, leaves.Column{Share: 1, Blocks: append(head[:2:2], leaves.Grid{Cards: b.pages.Cards(sweet, of, wide), Across: 2, Low: 220})})
		out.Tall = append(out.Tall, append(head, leaves.Grid{Cards: b.pages.Cards(sweet, of, tall), Across: tall, Low: 240})...)
		out.Foot = append(out.Foot, way(c.name, Sweets, classView, c.group))
	}
	out.Foot = append(out.Foot, way("By texture", Sweets, texturesView, ""), way("By way of making", Sweets, waysView, ""))
	return out
}

func (b *Book) sweetList(title string, of []*almanac.Thing, from int, over ...leaves.Block) leaves.Leaf {
	rows := b.pages.Rows(sweet, of)
	for i, t := range of {
		rows[i].Under = factOf(t, methodFact)
	}
	return compendium.List{Title: title, Credit: "Words: " + wiki + ". " + eachOwn, Rows: rows, Wide: 14, Tall: 13, Over: over, Middle: back(Sweets)}.Leaf(from)
}

// factOf is a fact of a thing by its name; notKnown where it has none.
func factOf(t *almanac.Thing, name string) string {
	i := slices.IndexFunc(t.Facts, func(f told.Fact) bool { return f.Name == name })
	if i < 0 {
		return notKnown
	}
	return t.Facts[i].Value
}

// alike are the sweets whose fact is a value.
func (b *Book) alike(fact, value string) []*almanac.Thing {
	return b.Almanac.Of(sweet).Where(func(t *almanac.Thing) bool { return factOf(t, fact) == value })
}

// sorted is the values of a fact, each with how many sweets have it (FR-030).
func (b *Book) sorted(title, fact string) leaves.Leaf {
	var values []string
	for _, t := range b.all(sweet) {
		if v := factOf(t, fact); !slices.Contains(values, v) {
			values = append(values, v)
		}
	}
	slices.Sort(values)
	l := compendium.List{Title: title, Credit: "Words: " + wiki + ".", Middle: back(Sweets)}
	for _, v := range values {
		to := leaves.At(Sweets, alikeView, fact)
		to.With = v
		l.Rows = append(l.Rows, leaves.Item{Name: capital(v), End: figure(len(b.alike(fact, v))), Act: leaves.To(to)})
	}
	return l.Leaf(0)
}

func capital(s string) string {
	of := []rune(s)
	return strings.ToUpper(string(of[:1])) + string(of[1:])
}

// sweet is the page of one (FR-031).
func (b *Book) sweet(id string) (leaves.Leaf, bool) {
	return b.thing(sweet, id, b.all(sweet), func(t *almanac.Thing, p *compendium.Page) {
		ref := told.Ref(sweet + "/" + id)
		made := b.Almanac.Making(ref)
		p.Facts = [][2]string{{"Recipes held", figure(len(made))}}
		if len(made) > 0 {
			p.Foot = append(p.Foot, way("Its recipes", Recipes, ofView, id))
		}
		for _, r := range t.See {
			if sort, own := r.Of(); sort == tradition {
				p.Facts = append(p.Facts, [2]string{"Eaten in", eaten(b.one(tradition, own))})
			}
		}
		if len(t.Words) == 0 {
			p.Credit = byRecipes
		}
		dial, other := leftDial, b.Almanac.Of(sweet).Place(firstRight)
		if id == firstRight {
			other = b.Almanac.Of(sweet).Place(firstLeft)
		}
		p.Foot = append(p.Foot, leaves.Button{Label: "Beside another", Act: leaves.To(leaves.At(Sweets, twoView, ""), leaves.Preset{Dial: dial, To: b.Almanac.Of(sweet).Place(id)}, leaves.Preset{Dial: rightDial, To: other})})
	})
}

// two is a pair of sweets side by side (FR-032).
func (b *Book) two(d leaves.Reckoner) leaves.Leaf {
	all := b.Almanac.Of(sweet).All()
	l, r := &all[d.At(leftDial)], &all[d.At(rightDial)]
	pair := []*almanac.Thing{l, r}
	split := leaves.Split{Weight: 1}
	var shots []string
	for _, t := range pair {
		of := []leaves.Block{leaves.Name{Name: t.Name}}
		if len(t.Photographs) > 0 {
			shots = append(shots, t.Photographs[0])
			of = append(of, b.pages.Shot(t.Photographs[0], 300, 0, 1)...)
		}
		split.Parts = append(split.Parts, leaves.Column{Share: 1, Blocks: of})
	}
	table := leaves.Table{Heads: []string{"", l.Name, r.Name}, Shares: []float64{.8, 1.3, 1.3}, Low: 64, Most: 120}
	for _, row := range []struct {
		name string
		of   func(*almanac.Thing) string
	}{
		{"Class", func(t *almanac.Thing) string { return classOf(t.Group).one }}, {"What goes in", b.goesIn}, {"Way of making", func(t *almanac.Thing) string { return factOf(t, methodFact) }},
		{"Texture", func(t *almanac.Thing) string { return factOf(t, textureFact) }}, {"Heat, by a recipe", b.printedHeat},
	} {
		table.Rows = append(table.Rows, []string{row.name, row.of(l), row.of(r)})
	}
	words := append(l.Words[:len(l.Words):len(l.Words)], r.Words...)
	blocks := []leaves.Block{split, table}
	tall := blocks
	if says := b.apart(l, r); says != nil {
		blocks, tall = append(blocks, says), append(tall[:2:2], says)
	}
	see := b.pages.See("See also", told.Ref(sweet+"/"+l.ID), told.Ref(sweet+"/"+r.ID), "page/tablet", "technique/beating")
	out := leaves.Leaf{
		Title: "Side by side", Called: l.Name + " beside " + r.Name, Kind: compendium.Sourced, Credit: b.pages.Credit(words, shots...), Middle: back(Sweets),
		Foot: []leaves.Button{
			way("Choose the left", Sweets, leftView, ""), way("Choose the right", Sweets, rightView, ""),
		},
		Wide: []leaves.Column{{Share: 1, Blocks: append(blocks, see...)}}, Tall: append(tall, see...),
	}
	if l != r {
		out.Foot = append(out.Foot, leaves.Button{Label: "Swap", Act: leaves.Put(leaves.Preset{Dial: leftDial, To: d.At(rightDial)}, leaves.Preset{Dial: rightDial, To: d.At(leftDial)})})
	}
	return out
}

// apart is what a source says of tablet beside fudge; nil for any other two.
func (b *Book) apart(l, r *almanac.Thing) leaves.Block {
	of := []string{l.ID, r.ID}
	if !slices.Contains(of, firstRight) || l.Group != "fudge" && r.Group != "fudge" {
		return nil
	}
	var some []string
	for _, w := range b.one(technique, firstRight).Words {
		some = append(some, w.Sentences...)
	}
	return leaves.Say{Words: some[:min(2, len(some))], Whole: true}
}

// goesIn is what the recipes of a sweet name most often.
func (b *Book) goesIn(t *almanac.Thing) string {
	const most = 4
	var some []string
	for _, i := range b.all(ingredient) {
		if slices.Contains(b.Made.Used[i.ID], t.ID) {
			some = append(some, strings.ToLower(i.Name))
		}
	}
	if len(some) == 0 {
		return notKnown
	}
	if len(some) > most {
		some = append(some[:most], "more")
	}
	return leaves.Joined(some)
}

// inFahrenheit is what the old books print beside a bare figure of it.
var inFahrenheit = strings.NewReplacer("degree of ball ", "", "degree of ", "", " degrees", "", "°", "")

// printedHeat is the first heat that a recipe of a sweet gives; a bare figure is in degrees Fahrenheit.
func (b *Book) printedHeat(t *almanac.Thing) string {
	for _, r := range b.Almanac.Making(told.Ref(sweet + "/" + t.ID)) {
		if len(r.Heat) > 0 {
			if strings.ContainsAny(r.Heat[0], "CF") {
				return r.Heat[0]
			}
			return inFahrenheit.Replace(r.Heat[0]) + " °F"
		}
	}
	return notKnown
}

// choose is the list one of the two is taken from.
func (b *Book) choose(title, dial string, from int, d leaves.Reckoner) leaves.Leaf {
	l := compendium.List{Title: title, Credit: "Words: " + wiki + ".", Middle: way("Side by side", Sweets, twoView, "")}
	for i, t := range b.Almanac.Of(sweet).All() {
		row := leaves.Item{Name: t.Name, End: classOf(t.Group).one, Act: leaves.To(leaves.At(Sweets, twoView, ""), leaves.Preset{Dial: dial, To: i})}
		if i == d.At(dial) {
			row.Under = "chosen now"
		}
		l.Rows = append(l.Rows, row)
	}
	return l.Leaf(from)
}
