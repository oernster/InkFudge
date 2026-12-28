package application

import (
	"fmt"
	"strconv"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/geography"
	"remarkablepro-common/domain/harvests"

	"inkfudge/internal/domain/lands"
)

const (
	hatched   = "A hatched bar is a figure that FAO worked out or estimated itself."
	faoCredit = "Harvests: FAO, FAOSTAT, CC BY 4.0."
	million   = 1e6
	topShown  = 3
	cutWords  = "The weight is of the crop as it is cut, not of the sugar that comes from it."
)

// grownCrop is a crop with its name and its fill on the maps.
type grownCrop struct {
	crop  lands.Crop
	name  string // over a chart
	short string // within a sentence
	fill  leaves.Fill
}

var (
	crops = []grownCrop{
		{lands.Cane, "Sugar cane", "cane", leaves.Fill{Hue: leaves.Green, Pattern: "grid"}},
		{lands.Beet, "Sugar beet", "beet", leaves.Fill{Hue: leaves.Purple, Pattern: "dots"}},
	}
	bothCrops = leaves.Fill{Hue: leaves.Yellow, Pattern: "up"}
	// stepFills are those of the five steps of a harvest, the least first.
	stepFills = []leaves.Fill{{Hue: leaves.White, Pattern: "dots"}, {Hue: leaves.Yellow}, {Hue: leaves.Orange, Pattern: "up"}, {Hue: leaves.Green, Pattern: "grid"}, {Hue: leaves.Blue}}
	stepWords = []string{"under 100,000 t", "100,000 t to 1 million t", "1 to 10 million t", "10 to 100 million t", "100 million t and more"}
	noHarvest = leaves.Keyed{Fill: leaves.Fill{Hue: leaves.White}, Words: "none or not known"}
)

// tonnes is a harvest in words.
func tonnes(v float64) string {
	if v < million {
		return leaves.Num(v) + " t"
	}
	return leaves.Num(v/million) + " million t"
}

// grown is the map of cane and beet: which country grows which or how much it cuts of one (FR-024).
func (b *Book) grown(d leaves.Reckoner) leaves.Leaf {
	year, shown := d.At(yearDial), d.At(cropDial)
	fills, key, words := b.which(year)
	if shown > 0 {
		fills, key = b.stepped(crops[shown-1].crop, year)
		words = "Each country by what it harvested of " + crops[shown-1].short + " in that year."
	}
	map_ := []leaves.Block{leaves.Draw{What: b.atlas(worldOf, geography.View{}, fills, 1), Low: 460, Weight: 1}, key, says(words)}
	set := leaves.Settings{Rows: [][]leaves.Setting{{d.Setting(yearDial, "Year", func(v float64) string { return strconv.Itoa(int(v)) })}}}
	var tops [][]leaves.Block
	for _, c := range crops {
		tops = append(tops, b.top(c, year))
	}
	foot := []leaves.Button{way("Countries as a list", World, harvestsView, ""), way(fmt.Sprintf("Harvests since %d", b.Lands.First), World, sinceView, "")}
	for i, label := range []string{"Both", "Cane", "Beet"} {
		foot = append(foot, pick(label, cropDial, i, shown))
	}
	return leaves.Leaf{
		Title: "Sugar cane and beet", Kind: compendium.Sourced, Credit: fmt.Sprintf("Harvests of %d: FAO, FAOSTAT, CC BY 4.0. %s", year, outlines), Middle: back(World), Foot: foot,
		Wide: []leaves.Column{{Share: 1.7, Blocks: map_}, {Share: 1, Blocks: flat([]leaves.Block{set}, tops[0], tops[1], []leaves.Block{says(cutWords)})}},
		Tall: flat(map_, []leaves.Block{set, leaves.Split{Parts: []leaves.Column{{Share: 1, Blocks: tops[0]}, {Share: 1, Blocks: tops[1]}}}, says(cutWords)}),
	}
}

// pick is a button that sets a dial; the one that is set is on and does nothing.
func pick(label, dial string, to, now int) leaves.Button {
	if to == now {
		return leaves.Button{Label: label, On: true}
	}
	return leaves.Button{Label: label, Act: leaves.Put(leaves.Preset{Dial: dial, To: to})}
}

// which fills each country by what it harvests in a year.
func (b *Book) which(year int) (map[string]leaves.Fill, leaves.Key, string) {
	fills := map[string]leaves.Fill{}
	var many [2]int
	n := 0
	for i, c := range crops {
		for _, h := range b.Lands.Harvests(c.crop, year) {
			if _, has := fills[h.Land.Code]; has && h.Land.Code != "" {
				fills[h.Land.Code] = bothCrops
				many[0]--
				n++
				continue
			}
			if h.Land.Code != "" {
				fills[h.Land.Code] = c.fill
				many[i]++
			}
		}
	}
	key := leaves.Key{Across: 2}
	for i, c := range crops {
		key.Rows = append(key.Rows, leaves.Keyed{Fill: c.fill, Words: "sugar " + c.short, End: figure(many[i])})
	}
	key.Rows = append(key.Rows, leaves.Keyed{Fill: bothCrops, Words: "both", End: figure(n)}, leaves.Keyed{Fill: noHarvest.Fill, Words: "neither or not known"})
	return fills, key, fmt.Sprintf("%d countries harvest both: cane in one part, beet in another.", n)
}

// stepped fills each country by how much it harvests of a crop in a year.
func (b *Book) stepped(c lands.Crop, year int) (map[string]leaves.Fill, leaves.Key) {
	fills, many := map[string]leaves.Fill{}, make([]int, len(lands.Steps))
	for _, h := range b.Lands.Harvests(c, year) {
		if h.Land.Code != "" {
			step := lands.Step(h.Value)
			fills[h.Land.Code] = stepFills[step]
			many[step]++
		}
	}
	key := leaves.Key{Across: 2}
	for i, fill := range stepFills {
		key.Rows = append(key.Rows, leaves.Keyed{Fill: fill, Words: stepWords[i], End: figure(many[i])})
	}
	key.Rows = append(key.Rows, noHarvest)
	return fills, key
}

// top is the world's harvest of a crop with those of the greatest.
func (b *Book) top(c grownCrop, year int) []leaves.Block {
	all, known := b.Lands.World().In(c.crop, year)
	right := notKnown
	if known {
		right = tonnes(all.Value)
	}
	rows := leaves.Facts{}
	of := b.Lands.Harvests(c.crop, year)
	for _, h := range of[:min(topShown, len(of))] {
		rows.Rows = append(rows.Rows, [2]string{h.Land.Name, tonnes(h.Value)})
	}
	return []leaves.Block{bar(c.name, right), rows}
}

// harvests is every country with its harvest and the letter FAO gives it, in words (FR-024, FR-026).
func (b *Book) harvests(from int, d leaves.Reckoner) leaves.Leaf {
	year, shown := d.At(yearDial), max(d.At(cropDial), 1)
	c := crops[shown-1]
	l := compendium.List{
		Title: fmt.Sprintf("%s in %d", c.name, year), Credit: faoCredit + " China is the mainland alone.", Middle: leaves.Button{Label: "The map", Act: leaves.To(leaves.At(World, grownView, ""))},
		Foot: []leaves.Button{pick("Sugar cane", cropDial, 1, shown), pick("Sugar beet", cropDial, 2, shown)}, Wide: 16, Tall: 15,
	}
	if all, known := b.Lands.World().In(c.crop, year); known {
		l.Over = []leaves.Block{bar("The world, by FAO's own sum", tonnes(all.Value))}
	}
	for _, h := range b.Lands.Harvests(c.crop, year) {
		row := leaves.Item{Name: h.Land.Name, End: tonnes(h.Value), Act: leaves.To(leaves.At(World, countryView, h.Land.ID()))}
		if h.Flag != harvests.Official {
			row.Under = h.Flag.Said()
		}
		l.Rows = append(l.Rows, row)
	}
	return l.Leaf(from)
}

// since is the world's harvest of each crop by year.
func (b *Book) since() leaves.Leaf {
	var blocks []leaves.Block
	for _, c := range crops {
		unit, drawing := b.yearly(b.Lands.World().Of(c.crop), c.fill.Hue)
		blocks = append(blocks, bar(c.name+", the whole world, "+unit, ""), leaves.Draw{What: drawing, Low: 300, Weight: 1})
	}
	blocks = append(blocks, says(hatched, cutWords))
	return both(leaves.Leaf{Title: fmt.Sprintf("Harvests since %d", b.Lands.First), Kind: compendium.Sourced, Credit: faoCredit, Middle: leaves.Button{Label: "Cane and beet", Act: leaves.To(leaves.At(World, grownView, ""))}}, blocks...)
}
