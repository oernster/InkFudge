package application

import (
	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/told"
)

// The views of History that are this app's own.
const (
	firstView  = "first"
	tabletView = "tablet"
	costView   = "cost"
	labourKind = "slavery and labour"
)

// told is the line of time with the pages behind it (FR-070, FR-071, FR-075).
func (b *Book) told() compendium.History {
	return compendium.History{
		Pages: b.pages, Subject: History, Credit: "Words: " + wiki + ", with old books and patents. Each moment is credited on its own page.",
		Pace: dates.Pace{{From: -4000, To: 1400, Step: 1000, Share: 22}, {From: 1400, To: 1750, Step: 50, Share: 24}, {From: 1750, To: 2000, Step: 50, Share: 54}},
		Regions: []compendium.Region{
			{Name: "Europe", Of: "Europe"}, {Name: "North America", Of: "North America"}, {Name: "Caribbean, Mexico", Of: "Caribbean and Mexico"}, {Name: "Oceania", Of: "Oceania"},
			{Name: "Asia", Of: "Asia"}, {Name: "Middle East", Of: "Middle East"}, {Name: "Africa", Of: "Africa"}, {Name: "South America", Of: "South America"},
		},
		Ways: []told.Ref{"page/first", "page/tablet", "page/labour", "page/cost"},
	}
}

func (b *Book) past(at leaves.Link) (leaves.Leaf, bool) {
	switch at.View {
	case firstView:
		return b.first(), true
	case tabletView:
		return b.tablet(), true
	case costView:
		return b.cost(), true
	}
	return b.history.Leaf(at)
}

// The rows of the page on who made fudge first: the year, what it is and what it shows (FR-072).
var witnesses = [][]string{
	{"1836", "Panochitas de leche, Mexico", "Sugar boiled in milk to the ball, then beaten. No butter and not called fudge."},
	{"1886", "A box of fudge, Baltimore", "A student's letter tells of it, sold at 40 cents a pound."},
	{"1891", "Fudges, Oshkosh", "The oldest recipe under the name found so far. An older one may turn up."},
	{"1895", "A Wisconsin newspaper", "It calls the origin a mystery and gives fudge to Vassar."},
	{"1896", "Fannie Farmer's cook book", "No fudge in it yet."},
}

func (b *Book) first() leaves.Leaf {
	table := leaves.Table{Heads: []string{"Year", "What", "What it shows"}, Rows: witnesses, Shares: []float64{.4, 1.15, 2}, Px: 36, Low: 104, Most: 170}
	return both(leaves.Leaf{
		Title: "Who made it first?", Kind: compendium.Sourced, Credit: "Old books and newspapers, public domain. Words: " + wiki + ".", Middle: back(History),
		Foot: []leaves.Button{way("Early witnesses", Recipes, witnessesView, ""), way("People", History, compendium.PeopleView, ""), way("Traditions", World, traditionsView, "")},
	}, flat([]leaves.Block{says("Nobody can say. Beaten milk sweets are older than the name; the name turns up in the United States late in the 19th century."), table},
		b.pages.See("Look at one", "moment/panochitas-de-leche-in-print", "moment/a-box-of-fudge-in-baltimore", "recipe/oshkosh-fudges", "moment/their-origin-is-wrapped-in-mystery", "moment/fannie-farmer-has-no-fudge-yet", "moment/fudges-at-vassar"))...)
}

// The rows of the page on tablet: the year, what goes in and whether that holds milk (FR-073).
var tablets = [][]string{
	{"1791", "Sugar and cinnamon, poured on marble", "no"}, {"1828", "Sugar with cinnamon, ginger or lemon", "no"}, {"1903", "Sugar, milk, butter and vanilla", "yes"},
	{"1904", "Sugar, milk and coconut", "yes"}, {"1907", "Sugar, butter and water, stirred till it grains", "no"},
}

const cheapTablet = "samaritan-cheap-tablet"

func (b *Book) tablet() leaves.Leaf {
	table := leaves.Table{Heads: []string{"Printed", "What goes in", "Milk?"}, Rows: tablets, Shares: []float64{.5, 2.4, .5}, Px: 38, Low: 62, Most: 110}
	one := b.Almanac.Recipes.One(cheapTablet)
	words := flat([]leaves.Block{says("Tablet is far older in print than fudge. The oldest recipes hold no milk at all."), table, bar("As printed in 1903, Cheap Tablet", ""), leaves.Say{Words: one.Printed}},
		b.pages.See("See also", "recipe/frazer-cinnamon-tablet", "recipe/dods-tablet", "recipe/"+cheapTablet, "person/frazer", "page/two"))
	face := b.one(sweet, firstRight).Photographs[0]
	shot := append(b.pages.Shot(face, 380, 0, 1), leaves.Facts{Rows: [][2]string{{"Named in accounts", "1692 to 1733"}, {"Oldest recipe held", tablets[0][0]}}})
	out := beside(leaves.Leaf{
		Title: "Tablet through time", Kind: compendium.Sourced, Credit: b.pages.Credit(nil, face) + " Old cookery books of Edinburgh and Glasgow, public domain.", Middle: back(History),
		Foot: []leaves.Button{way("Its recipes", Recipes, ofView, firstRight), way("Scotland", World, countryView, scotland)},
	}, 1.5, words, shot)
	out.Tall = flat(shot, words)
	return out
}

const scotland = "Scotland"

// The moments of the page on what sugar cost, with the picture over them.
var costs = []string{"drax-buys-a-mill-in-dutch-brazil", "the-barbados-slave-code", "do-not-buy-slave-sugar", "leicester-gives-up-slave-sugar", "slavery-abolished-in-the-british-empire", "indentured-labour-from-india"}

// cost is what sugar cost those who grew it; its button leads to every moment of that kind (FR-074).
func (b *Book) cost() leaves.Leaf {
	const dates, low = 270, 88
	rows := leaves.Items{First: dates, Low: low, Most: 126}
	for _, id := range costs {
		m := b.Almanac.Moments.One(id)
		rows.Rows = append(rows.Rows, leaves.Item{Before: m.Date, Name: m.Name, Under: m.Place, Act: b.pages.Act(told.Ref(almanac.MomentSort + "/" + id))})
	}
	picture := b.Almanac.Moments.One("slavery-abolished-in-the-british-empire").Photographs
	return beside(leaves.Leaf{
		Title: "What sugar cost", Kind: compendium.Sourced, Credit: b.pages.Credit(b.Almanac.Moments.One("britain-eats-five-times-the-sugar").Words, picture...), Middle: back(History),
		Foot: []leaves.Button{{Label: "Labour and slavery", Act: leaves.To(b.history.OfKind(labourKind))}},
	}, 1.1, b.pages.Shot(picture[0], 520, 0, 1),
		flat([]leaves.Block{says("Great Britain ate five times as much sugar in 1770 as in 1710. It was grown by enslaved people. Some refused to buy it."), rows}, b.pages.See("Look at one", "person/mary-prince", "person/toussaint", "person/heyrick")))
}
