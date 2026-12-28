package application

import (
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/told"
)

// The views of Ingredients.
const (
	ingredientView = "ingredient"
	groupView      = "group"
	everyView      = "every"
	insideView     = "inside"
	usedView       = "used"
)

// insideDial is which group of foods stands side by side.
const insideDial = "inside.group"

// kinds are the six groups of ingredients, each with the one whose photograph stands for it (FR-035).
var kinds = []struct{ group, name, face string }{
	{"sugars", "Sugars", "white-sugar"}, {"syrups", "Syrups", "golden-syrup"}, {"milk", "Milk and cream", "condensed-milk"},
	{"butter", "Butter and chocolate", "butter"}, {"nuts", "Nuts and fruit", "pistachio"}, {"flavours", "Flavours and salt", "vanilla"},
}

// held is a part of a food with its fill on a bar.
type held struct {
	holds, name string
	fill        leaves.Fill
}

var parts = []held{
	{"fat", "fat", leaves.Fill{Hue: leaves.Yellow}}, {"sugars", "sugars", leaves.Fill{Hue: leaves.White, Pattern: "dots"}},
	{"protein", "protein", leaves.Fill{Hue: leaves.Red, Pattern: "level"}}, {"water", "water", leaves.Fill{Hue: leaves.Cyan}},
}

// tableCredits are the food tables with their terms.
var tableCredits = map[string]string{
	"CoFID 2021":     "McCance and Widdowson's Composition of Foods, CoFID 2021, OGL v3.0",
	"USDA SR Legacy": usda,
}

const usda = "USDA FoodData Central, SR Legacy, public domain"

func (b *Book) insideRack(r dials.Rack) {
	last := len(b.Made.Groups) - 1
	r[insideDial] = dials.Dial{Most: last, Per: 1, Taps: [][2]int{{last, 1}}}
}

func (b *Book) ingredients(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.six(), true
	case groupView:
		for _, k := range kinds {
			if k.group == at.ID {
				return b.ingredientList(k.name, b.Almanac.Group(ingredient, k.group), at.From), true
			}
		}
	case everyView:
		return b.ingredientList("Every ingredient", b.all(ingredient), at.From), true
	case ingredientView:
		return b.thing(ingredient, at.ID, b.all(ingredient), b.made)
	case insideView:
		return b.inside(d), true
	case usedView:
		if t := b.one(ingredient, at.ID); t != nil && len(b.Made.Used[at.ID]) > 0 {
			return b.uses(t, at.From), true
		}
	}
	return leaves.Leaf{}, false
}

func (b *Book) six() leaves.Leaf {
	const named = 3
	cards := leaves.Grid{Low: 300, Px: 44}
	for _, k := range kinds {
		of := b.Almanac.Group(ingredient, k.group)
		var some []string
		for _, t := range of[:min(named, len(of))] {
			some = append(some, strings.ToLower(t.Name))
		}
		cards.Cards = append(cards.Cards, leaves.Card{Name: k.name, Under: []string{figure(len(of)) + ": " + strings.Join(some, ", ") + " and more"}, Picture: b.pages.Face(b.one(ingredient, k.face)), Act: leaves.To(leaves.At(Ingredients, groupView, k.group))})
	}
	wide, tall := cards, cards
	wide.Across, tall.Across = 3, 2
	return leaves.Leaf{
		Title: "Ingredients", Kind: compendium.Sourced, Credit: "Words: " + wiki + ". " + eachOwn, Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{wide}}}, Tall: []leaves.Block{tall},
		Foot: []leaves.Button{way("What each is", Ingredients, everyView, ""), way("What is in it", Ingredients, insideView, "")},
	}
}

func (b *Book) ingredientList(title string, of []*almanac.Thing, from int) leaves.Leaf {
	return compendium.List{Title: title, Credit: "Words: " + wiki + ". " + eachOwn, Rows: b.pages.Rows(ingredient, of), Wide: 14, Tall: 14, Middle: back(Ingredients)}.Leaf(from)
}

// made is what an ingredient's page adds to its words: what is in it and which sweets use it (FR-036).
func (b *Book) made(t *almanac.Thing, p *compendium.Page) {
	if f := b.Almanac.Foods.One(b.Made.Makeup[t.ID]); f != nil {
		p.More = append(p.More, bar("In 100 g: "+strings.ToLower(f.Name), ""), leaves.Draw{What: bars(f), Low: 130, Most: 170}, parted(5))
		if len(f.Holds) < len(parts) {
			p.More = append(p.More, leaves.Note{Words: "White: the rest and what the table does not give."})
		}
		p.Credit = "Food: " + tableCredits[f.Table] + "."
		p.Foot = append(p.Foot, way("Side by side", Ingredients, insideView, ""))
	}
	if n := len(b.Made.Used[t.ID]); n > 0 {
		p.Facts = append(p.Facts, [2]string{"Named in recipes of", count(n, "sweets")})
		if n == 1 {
			p.Facts[0][1] = "one sweet"
		}
		p.More = append(p.More, leaves.See{Ways: []leaves.Button{way("Sweets with it", Ingredients, usedView, t.ID)}})
	}
}

func (b *Book) uses(t *almanac.Thing, from int) leaves.Leaf {
	l := compendium.List{Title: "Sweets with " + strings.ToLower(t.Name), Credit: byRecipes, Middle: leaves.Button{Label: "Its page", Act: b.pages.Act(told.Ref(ingredient + "/" + t.ID))}}
	var of []*almanac.Thing
	for _, s := range b.Made.Used[t.ID] {
		of = append(of, b.one(sweet, s))
	}
	l.Rows = b.pages.Rows(sweet, of)
	return l.Leaf(from)
}

// parted is the key of the bars.
func parted(across int) leaves.Key {
	k := leaves.Key{Across: across}
	for _, p := range parts {
		k.Rows = append(k.Rows, leaves.Keyed{Fill: p.fill, Words: p.name})
	}
	k.Rows = append(k.Rows, leaves.Keyed{Fill: leaves.Fill{Hue: leaves.White}, Words: "the rest"})
	return k
}

// bars are foods as bars of 100 g, one under the other; more than one have their names.
func bars(of ...*almanac.Food) leaves.Drawing {
	const named, least, tall, px, digits, edge, up = 52, 60, 110, 38, 34, 4, 12
	const box, boxTall, roomy, drop = 92, 46, 110, 11
	return func(r leaves.Room) (out []leaves.Mark) {
		each, over := r.H/float64(len(of)), float64(named)
		if len(of) == 1 {
			over = edge
		}
		for i, f := range of {
			top := each*float64(i) + over
			deep := min(each-over-up, tall)
			if len(of) > 1 {
				out = append(out, leaves.Text{Words: f.Name, Y: top - up, Px: px, Looks: leaves.Bold, Room: r.W, Least: digits})
			}
			at := 0.0
			for _, p := range parts {
				wide := r.W * f.Holds[p.holds] / hundred
				if wide <= 0 {
					continue
				}
				out = append(out, leaves.Box(at, top, wide, deep, p.fill, edge))
				if wide > roomy {
					mid := at + wide/2
					out = append(out, leaves.Box(mid-box/2, top+deep/2-boxTall/2, box, boxTall, leaves.Fill{Hue: leaves.White}, 0),
						leaves.Text{Words: leaves.Digits(f.Holds[p.holds], 3), X: mid, Y: top + deep/2 + drop, Px: digits, Looks: leaves.Bold, Anchor: leaves.Middle})
				}
				at += wide
			}
			if r.W-at > edge {
				out = append(out, leaves.Box(at, top, r.W-at, deep, leaves.Fill{Hue: leaves.White}, edge))
			}
		}
		return out
	}
}

const hundred = 100

// inside is the foods of a group side by side, all from one table.
func (b *Book) inside(d leaves.Reckoner) leaves.Leaf {
	now := d.At(insideDial)
	g := b.Made.Groups[now]
	var words []string
	if g.Name == kinds[2].name {
		words = append(words, "Evaporating milk takes water away; condensed milk has sugar added as well. That sugar counts in a fudge as much as the sugar you weigh.")
	}
	words = append(words, "One food table at a time: the British and American tables count sugars in different ways.")
	drawing := []leaves.Block{bar(g.Name+", in 100 g", g.Table), leaves.Draw{What: bars(b.pages.Foods(g.Foods...)...), Low: 700, Most: 1000, Weight: 2}}
	told := flat([]leaves.Block{says(words...)}, b.pages.See("See also", "ingredient/condensed-milk", "ingredient/clotted-cream", "page/mix"))
	out := leaves.Leaf{
		Title: "Side by side", Called: g.Name + ", side by side", Kind: compendium.Measured, Credit: capital(tableCredits[g.Table]) + ". Each bar is 100 g.", Middle: back(Ingredients),
		Wide: []leaves.Column{{Share: 1.8, Blocks: drawing}, {Share: 1, Blocks: flat([]leaves.Block{parted(1)}, told)}}, Tall: flat(drawing, []leaves.Block{parted(5)}, told),
	}
	var table []leaves.Button
	for i, o := range b.Made.Groups {
		switch {
		case o.Table == g.Table:
			short, _, _ := strings.Cut(o.Name, " and ")
			out.Foot = append(out.Foot, pick(short, insideDial, i, now))
		case o.Name == g.Name:
			table = append(table, pick("Table: "+o.Table, insideDial, i, now))
		}
	}
	out.Foot = append(out.Foot, table...)
	return out
}
