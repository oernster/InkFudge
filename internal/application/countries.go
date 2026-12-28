package application

import (
	"slices"
	"strconv"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/geography"
	"remarkablepro-common/domain/harvests"
	"remarkablepro-common/domain/told"

	"inkfudge/internal/domain/lands"
)

// closest is how many times a country's map is doubled in size at the most, both ways.
const closest = 2

// The room round a country on its map, as a part of its own size; also the least of it in degrees.
const (
	around       = 0.25
	leastDegrees = 0.1
)

// frame is the part of the world a country's map shows at first, with room to step back; also its middle.
func (b *Book) frame(l *lands.Land) (geography.Extent, geography.Place) {
	const doubled = 2
	e := geography.Extent{Squeeze: 1, MostZoom: 2 * closest}
	if len(l.Frame) > 0 {
		e.West, e.South, e.East, e.North = l.Frame[0], l.Frame[1], l.Frame[2], l.Frame[3]
	} else {
		const u = geography.UnitsPerDegree
		on := b.Outlines.Main(b.Outlines.Land(l.Code))
		wide, tall := max((on.East-on.West)*around, leastDegrees*u), max((on.North-on.South)*around, leastDegrees*u)
		e.West, e.East, e.South, e.North = (on.West-wide)/u, (on.East+wide)/u, (on.South-tall)/u, (on.North+tall)/u
	}
	return widened(e, doubled), geography.Place{Lon: (e.West + e.East) / 2, Lat: (e.South + e.North) / 2}
}

// largest is the middle of the largest piece of a country, which a closer map shows: that of all of a country
// of islands may lie in the sea.
func (b *Book) largest(l *lands.Land) geography.Place {
	const u = 2 * geography.UnitsPerDegree // half the sum of two sides
	var on geography.Box
	size := func(b geography.Box) float64 { return (b.East - b.West) * (b.North - b.South) }
	for _, n := range b.Outlines.Land(l.Code).Rings {
		if box := b.Outlines.Rings[n].Box; size(box) > size(on) {
			on = box
		}
	}
	return geography.Place{Lon: (on.West + on.East) / u, Lat: (on.South + on.North) / u}
}

// nearest is what a closer map goes to: the first of a country's places. Where it has none, its largest piece.
func (b *Book) nearest(l *lands.Land) geography.Place {
	if len(l.Places) > 0 {
		return geography.Place{Lon: l.Places[0].Lon, Lat: l.Places[0].Lat}
	}
	return b.largest(l)
}

// widened is an extent with room to step back from it, held within the world.
func widened(e geography.Extent, by float64) geography.Extent {
	const world, pole = 180, 85
	wide, tall := (e.East-e.West)*(by-1)/2, (e.North-e.South)*(by-1)/2
	e.West, e.East = max(e.West-wide, -world), min(e.East+wide, world)
	e.South, e.North = max(e.South-tall, -pole), min(e.North+tall, pole)
	return e
}

// mapped is a country's map with its places by number, closer or wider.
func (b *Book) mapped(l *lands.Land, closer int) leaves.Drawing {
	code := l.Code
	if l.Within != "" {
		code = l.Within
	}
	fills := map[string]leaves.Fill{code: {Hue: leaves.White, Pattern: "dots"}}
	if len(l.Places) > 0 {
		fills[code] = leaves.Fill{Hue: leaves.White} // its places are what the map shows
	}
	for _, c := range crops {
		if l.Of(c.crop) != nil {
			fills[code] = c.fill
			break
		}
	}
	if len(l.Traditions) > 0 && l.Within == "" {
		fills[code] = b.best(l).fill
	}
	of, middle := b.frame(l)
	if closer > 0 {
		middle = b.nearest(l)
	}
	view := geography.View{Middle: middle, Zoom: closer + 1}
	return func(r leaves.Room) []leaves.Mark {
		out := []leaves.Mark{leaves.Lands{W: r.W, H: r.H, Extent: of, View: view, Of: b.Outlines, Fills: fills, Edge: 3}}
		on := of.On(view, int(r.W), int(r.H))
		for i, p := range l.Places {
			const round, edge, drop, px = 26, 4, 12, 34
			if x, y := on.Pixel(geography.Place{Lon: p.Lon, Lat: p.Lat}); x > round && y > round && x < r.W-round && y < r.H-round {
				out = append(out, leaves.Disc{X: x, Y: y, R: round, Fill: leaves.Fill{Hue: leaves.Yellow}, Edge: edge}, leaves.Text{Words: strconv.Itoa(i + 1), X: x, Y: y + drop, Px: px, Looks: leaves.Bold, Anchor: leaves.Middle})
			}
		}
		return out
	}
}

const (
	momentsShown  = 5
	momentsFirst  = 300
	momentLow     = 64
	countryShot   = 240
	countryMapLow = 380
)

// country is the page of one (FR-025): its map, what is eaten there and what happened there. One of which no
// tradition is held shows its harvests at once.
func (b *Book) country(id string, d leaves.Reckoner) (leaves.Leaf, bool) {
	l := b.Lands.One(id)
	if l == nil {
		return leaves.Leaf{}, false
	}
	var left, right []leaves.Block
	if b.placed(l) {
		left = append(left, leaves.Draw{What: b.mapped(l, d.At(closerDial)), Low: countryMapLow, Most: 900, Weight: 2})
	}
	if len(l.Places) > 0 {
		places := leaves.Items{First: 60, Low: 56, Most: 76}
		for i, p := range l.Places {
			places.Rows = append(places.Rows, leaves.Item{Before: strconv.Itoa(i + 1), Name: p.Name})
		}
		left = append(left, places)
	}
	out := leaves.Leaf{Title: l.Name, Kind: compendium.Sourced, Credit: outlines, Middle: back(World), Foot: b.zoomed(l, d)}
	grows := l.Of(lands.Cane) != nil || l.Of(lands.Beet) != nil
	switch {
	case len(l.Traditions) > 0:
		of := b.one(tradition, l.Traditions[0])
		if len(of.Photographs) > 0 {
			right = append(right, b.pages.Shot(of.Photographs[0], countryShot, 0, 1)...)
		}
		right = append(right, leaves.Say{Words: of.Says(), Most: 4})
		out.Credit = b.pages.Credit(of.Words, of.Photographs[:min(1, len(of.Photographs))]...) + " " + outlines
		if grows {
			out.Foot = append(out.Foot, way("Its harvests", World, itsHarvestsView, id))
		}
	case grows:
		right = append(right, b.grownHere(l, d.At(yearDial))...)
		out.Credit = faoCredit + " " + outlines
	}
	eaten := len(right)
	if near := b.moments(l); len(near) > 0 {
		right = append(right, bar("Moments", figure(len(near))), leaves.Items{Rows: near[:min(len(near), momentsShown)], First: momentsFirst, Low: momentLow, Most: 100})
		if len(near) > momentsShown {
			out.Foot = append(out.Foot, way("All its moments", World, itsMomentsView, id))
		}
	}
	if ways := b.eatenHere(l); len(ways) > 0 {
		right = append(right, leaves.See{Title: "Look at", Ways: ways})
	}
	if len(left) == 0 {
		return both(out, right...), true
	}
	out = beside(out, 1, left, right)
	if len(l.Traditions) > 0 { // the map upright, beside what is eaten there
		out.Tall = append([]leaves.Block{leaves.Split{Weight: 2, Parts: []leaves.Column{{Share: 1, Blocks: left}, {Share: 1, Blocks: right[:eaten]}}}}, right[eaten:]...)
	}
	return out, true
}

// placed says whether there is a map of a country.
func (b *Book) placed(l *lands.Land) bool {
	return l.Within != "" || b.Outlines.Land(l.Code) != nil
}

// eatenHere are the ways to a country's traditions and to the parts of it with a page of their own.
func (b *Book) eatenHere(l *lands.Land) (out []leaves.Button) {
	for _, t := range l.Traditions {
		out = append(out, leaves.Button{Label: b.one(tradition, t).Name, Act: b.pages.Act(told.Ref(tradition + "/" + t))})
	}
	for _, p := range b.Lands.Parts(l.Code) {
		out = append(out, way(p.Name, World, countryView, p.ID()))
	}
	return out
}

// grownHere is what a country harvested of each crop: in one year and in every year.
func (b *Book) grownHere(l *lands.Land, year int) (out []leaves.Block) {
	for _, c := range crops {
		if s := l.Of(c.crop); s != nil {
			unit, drawing := b.yearly(s, c.fill.Hue)
			out = append(out, bar(c.name+" harvested, "+unit, ""), leaves.Facts{Rows: [][2]string{{"In " + figure(year), harvested(l, c.crop, year)}}}, leaves.Draw{What: drawing, Low: 220, Most: 560, Weight: 1})
		}
	}
	return out
}

// itsHarvests is a page of them alone.
func (b *Book) itsHarvests(id string, d leaves.Reckoner) (leaves.Leaf, bool) {
	l := b.Lands.One(id)
	if l == nil || l.Of(lands.Cane) == nil && l.Of(lands.Beet) == nil {
		return leaves.Leaf{}, false
	}
	return both(leaves.Leaf{Title: l.Name + ": harvests", Kind: compendium.Sourced, Credit: faoCredit, Middle: way(l.Name, World, countryView, id), Foot: []leaves.Button{way("Every country", World, harvestsView, "")}},
		append(b.grownHere(l, d.At(yearDial)), says(hatched))...), true
}

// itsMoments is a list of what happened in a country.
func (b *Book) itsMoments(id string, from int) (leaves.Leaf, bool) {
	l := b.Lands.One(id)
	if l == nil || len(l.Moments) == 0 {
		return leaves.Leaf{}, false
	}
	const wide, tall = 13, 13
	return compendium.List{Title: l.Name + ": moments", Credit: "Words: " + wiki + ", with old books. Each moment is credited on its own page.", Rows: b.moments(l), Wide: wide, Tall: tall, First: momentsFirst, Middle: way(l.Name, World, countryView, id)}.Leaf(from), true
}

// zoomed are the buttons that bring a country's map closer or take it further.
func (b *Book) zoomed(l *lands.Land, d leaves.Reckoner) (out []leaves.Button) {
	if !b.placed(l) {
		return nil
	}
	if now := d.At(closerDial); now < closest {
		out = append(out, leaves.Button{Label: "Closer", Act: leaves.Turn(1, closerDial)})
	}
	if d.At(closerDial) > -1 {
		out = append(out, leaves.Button{Label: "Wider", Act: leaves.Turn(-1, closerDial)})
	}
	return out
}

// harvested is a country's harvest of a year in words, with how FAO came by it where it is not official.
func harvested(l *lands.Land, c lands.Crop, year int) string {
	f, known := l.In(c, year)
	switch {
	case !known:
		return notKnown
	case f.Flag == harvests.Official:
		return tonnes(f.Value)
	}
	return tonnes(f.Value) + ", " + f.Flag.Said()
}

// moments are those of a country as rows.
func (b *Book) moments(l *lands.Land) (out []leaves.Item) {
	for _, m := range l.Moments {
		of := b.Almanac.Moments.One(m)
		out = append(out, leaves.Item{Before: of.Date, Name: of.Name, Act: b.pages.Act(told.Ref(almanac.MomentSort + "/" + m))})
	}
	return out
}

// units are what the charts of the harvests count in, the greatest first.
var units = []struct {
	name string
	of   float64
}{{"million tonnes a year", million}, {"thousand tonnes a year", 1e3}, {"tonnes a year", 1}}

// yearly is a series as a bar for each year, in the greatest unit of which there is one; a year that is not
// official is hatched.
func (b *Book) yearly(s *harvests.Series, hue string) (string, leaves.Drawing) {
	unit := units[len(units)-1]
	for _, u := range units {
		if slices.Max(s.Values) >= u.of {
			unit = u
			break
		}
	}
	years := make([]leaves.Year, len(s.Years))
	for i, y := range s.Years {
		years[i] = leaves.Year{Year: y, Value: s.Values[i] / unit.of, Estimate: harvests.Flag(s.Flags[i]) != harvests.Official}
	}
	return unit.name, leaves.Years(years, hue, b.Lands.First, b.Lands.Last, 1980, 2000)
}

// countryEntries are the countries as Find finds them.
func (b *Book) countryEntries() (out []leaves.Entry) {
	for _, l := range b.Lands.All() {
		out = append(out, leaves.Entry{Name: l.Name, Under: "a country", Key: "country/" + l.ID(), Link: leaves.At(World, countryView, l.ID())})
	}
	return slices.Clip(out)
}
