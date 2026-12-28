package application

import (
	"fmt"
	"slices"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/geography"
	"remarkablepro-common/domain/told"

	"inkfudge/internal/domain/lands"
)

// The views of World.
const (
	traditionView   = "tradition"
	traditionsView  = "traditions"
	classesView     = "classes"
	countryView     = "country"
	itsHarvestsView = "its-harvests"
	itsMomentsView  = "its-moments"
	grownView       = "grown"
	harvestsView    = "harvests"
	sinceView       = "since"
)

// The dials of World: the year of the harvests, what of them the map shows and how close a country's map is.
const (
	yearDial   = "world.year"
	cropDial   = "world.crop"
	closerDial = "world.closer"
)

// class is a kind of sweet: its group in the data, its names, what it means and its fill.
type class struct {
	group, name, one, map_, means string
	fill                          leaves.Fill
}

// classes are in the order in which the first of them fills a country (FR-022, FR-030).
var classes = []class{
	{"fudge", "Fudges", "a fudge", "a fudge", "Sugar, milk and butter, set by fine crystals.", leaves.Fill{Hue: leaves.Orange, Pattern: "up"}},
	{"related", "Close kin", "close kin", "close kin, no fudge", "Crystals or cooked milk, by another way.", leaves.Fill{Hue: leaves.Cyan, Pattern: "level"}},
	{"other", "Other sweets", "another sweet", "other sweets only", "Set by chocolate, by condensed milk or as a glass.", leaves.Fill{Hue: leaves.Yellow}},
}

func classOf(group string) class {
	return classes[slices.IndexFunc(classes, func(c class) bool { return c.group == group })]
}

// The parts of the world the maps show: all of it with sweets, then the south of Asia, which is drawn closer
// in the portrait layout.
var (
	worldOf = geography.Extent{West: -130, South: -45, East: 178, North: 66, Squeeze: 1, MostZoom: 1}
	asiaOf  = geography.Extent{West: 58, South: -10, East: 128, North: 36, Squeeze: 1, MostZoom: 1}
)

func (b *Book) worldRack(r dials.Rack) {
	const ten = 10
	first, last := b.Lands.First, b.Lands.Last
	r[yearDial] = dials.Dial{Least: first, First: last, Most: last, Per: 1, Taps: [][2]int{{last, 1}}}
	r[cropDial] = dials.Dial{Most: len(crops), Per: 1, Taps: [][2]int{{len(crops), 1}}}
	r[closerDial] = dials.Dial{Least: -1, Most: closest, Per: 1, Taps: [][2]int{{ten, 1}}}
}

func (b *Book) world(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.map_(), true
	case traditionsView:
		return b.traditions(at.From), true
	case classesView:
		return b.byClass(), true
	case traditionView:
		return b.thing(tradition, at.ID, b.all(tradition), func(t *almanac.Thing, p *compendium.Page) {
			if of := b.Lands.Holding(t.ID); len(of) > 0 {
				p.Foot = []leaves.Button{way("On the map", World, countryView, of[0].ID())}
			}
		})
	case countryView:
		return b.country(at.ID, d)
	case itsHarvestsView:
		return b.itsHarvests(at.ID, d)
	case itsMomentsView:
		return b.itsMoments(at.ID, at.From)
	case grownView:
		return b.grown(d), true
	case harvestsView:
		return b.harvests(at.From, d), true
	case sinceView:
		return b.since(), true
	}
	return leaves.Leaf{}, false
}

// best is the class that fills a country: the first that any of its traditions is of.
func (b *Book) best(l *lands.Land) class {
	return classes[slices.IndexFunc(classes, func(c class) bool {
		return slices.ContainsFunc(l.Traditions, func(t string) bool { return b.one(tradition, t).Group == c.group })
	})]
}

// atlas is a map with a fill for each country and a tap on it that opens its page.
func (b *Book) atlas(of geography.Extent, view geography.View, fills map[string]leaves.Fill, edge float64) leaves.Drawing {
	return func(r leaves.Room) []leaves.Mark {
		acts := map[string]leaves.Act{}
		for code := range fills {
			if b.Lands.One(code) != nil {
				acts[code] = leaves.To(leaves.At(World, countryView, code))
			}
		}
		return []leaves.Mark{leaves.Lands{W: r.W, H: r.H, Extent: of, View: view, Of: b.Outlines, Fills: fills, Acts: acts, Edge: edge}}
	}
}

// filled is the fill of each country with a tradition, with how many wear each.
func (b *Book) filled() (map[string]leaves.Fill, map[string]int) {
	fills, many := map[string]leaves.Fill{}, map[string]int{}
	for _, l := range b.Lands.With() {
		c := b.best(l)
		fills[l.Code] = c.fill
		many[c.group]++
	}
	return fills, many
}

// map_ is the page World opens on (FR-022, FR-023).
func (b *Book) map_() leaves.Leaf {
	fills, many := b.filled()
	key := leaves.Key{Across: 2}
	for _, c := range classes {
		key.Rows = append(key.Rows, leaves.Keyed{Fill: c.fill, Words: c.map_, End: figure(many[c.group])})
	}
	key.Rows = append(key.Rows, leaves.Keyed{Fill: leaves.Fill{Hue: leaves.White}, Words: "none held here"})
	all, wide := b.all(tradition), 0
	for _, t := range all {
		if len(b.Lands.Holding(t.ID)) == 0 {
			wide++
		}
	}
	told := []leaves.Block{
		says(fmt.Sprintf("%d traditions. A filled country has one that a source tells of; that does not say the sweet was invented there.", len(all))),
		says(fmt.Sprintf("The number is how many countries wear that fill. %d more are told of a whole region and stand in the list. White means only that no free source was found.", wide)),
	}
	whole, closer := b.atlas(worldOf, geography.View{}, fills, 1), b.atlas(asiaOf, geography.View{}, fills, 2)
	return leaves.Leaf{
		Title: "World", Kind: compendium.Sourced, Credit: "Words: " + wiki + ". " + outlines,
		Wide: []leaves.Column{{Share: 1, Blocks: flat([]leaves.Block{leaves.Draw{What: whole, Low: 560, Weight: 1}, key}, told)}},
		Tall: flat([]leaves.Block{leaves.Draw{What: whole, Low: 480, Most: 600}, bar("Closer: South and Southeast Asia", ""), leaves.Draw{What: closer, Low: 380, Most: 620, Weight: 1}, key}, told),
		Foot: []leaves.Button{way("Traditions as a list", World, traditionsView, ""), way("Sugar cane and beet", World, grownView, ""), way("By class", World, classesView, "")},
	}
}

// eaten is where a tradition is eaten.
func eaten(t *almanac.Thing) string {
	i := slices.IndexFunc(t.Facts, func(f told.Fact) bool { return f.Name == "Eaten in" })
	return t.Facts[i].Value
}

func (b *Book) traditions(from int) leaves.Leaf {
	all := b.all(tradition)
	rows := b.pages.Rows(tradition, all)
	for i, t := range all {
		rows[i].Under = eaten(t)
	}
	return compendium.List{Title: "Traditions", Credit: "Words: " + wiki + ". " + eachOwn, Rows: rows, Wide: 14, Tall: 14, Middle: back(World)}.Leaf(from)
}

// byClass is the traditions in three groups.
func (b *Book) byClass() leaves.Leaf {
	out := leaves.Leaf{Title: "Traditions by class", Kind: compendium.Sourced, Credit: "Words: " + wiki + ".", Middle: back(World), Foot: []leaves.Button{way("As a list", World, traditionsView, "")}}
	for _, c := range classes {
		of := b.Almanac.Group(tradition, c.group)
		rows := leaves.Items{Low: 56, Most: 84}
		for _, t := range of {
			rows.Rows = append(rows.Rows, leaves.Item{Name: t.Name, Act: b.pages.Act(told.Ref(tradition + "/" + t.ID))})
		}
		blocks := []leaves.Block{bar(c.name, figure(len(of))), rows}
		out.Wide = append(out.Wide, leaves.Column{Share: 1, Blocks: blocks})
		rows.Across = 2
		out.Tall = append(out.Tall, bar(c.name, figure(len(of))), rows)
	}
	return out
}
