package application

import (
	"fmt"
	"math"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/told"
)

// The views of Crystals.
const (
	smallView      = "small"
	microscopeView = "microscope"
	eightView      = "eight"
	growthView     = "growth"
	stopsView      = "stops"
)

// cookedDial is which of the eight temperatures is looked at.
const cookedDial = "crystals.cooked"

const (
	hartge = "Hartge and others, 2025, CC BY 4.0"
	silva  = "Silva and others, arXiv 2605.06513, a preprint, CC BY 4.0, tables I and II."
)

func cookedRack(r dials.Rack, n int) {
	r[cookedDial] = dials.Dial{Most: n - 1, Per: 1, Taps: [][2]int{{n, 1}}}
}

func (b *Book) crystals(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.beaten(), true
	case smallView:
		return b.smallOrLarge(), true
	case microscopeView:
		return b.microscope(), true
	case eightView:
		return b.eight(d), true
	case growthView:
		return b.growth(), true
	case stopsView:
		return b.stops(), true
	}
	return leaves.Leaf{}, false
}

// about is what the United States Department of Agriculture says of crystals.
func (b *Book) about() cited.Words {
	words := b.one(technique, "crystals").Words
	return words[len(words)-1]
}

// beaten is the page Crystals opens on: one fondant beaten at four temperatures (FR-046).
func (b *Book) beaten() leaves.Leaf {
	const caption, namePx, sizePx, air, twice = 120, 38, 36, 40, 2
	set := b.Sets.Fondant
	sizes := func(r leaves.Room) (out []leaves.Mark) {
		top := 0.0
		for _, f := range set {
			top = max(top, twice*f[1])
		}
		each := r.W / float64(len(set))
		scale := min((each-air)/top, (r.H-caption)/top)
		for i, f := range set {
			x := each * (float64(i) + .5)
			out = append(out, leaves.Disc{X: x, Y: (r.H - caption) / 2, R: f[1] * scale, Fill: leaves.Fill{Hue: leaves.Cyan, Pattern: "level"}, Edge: 6},
				leaves.Text{Words: "at " + leaves.Num(f[0]) + " °C", X: x, Y: r.H - 62, Px: namePx, Least: 30, Looks: leaves.Bold, Anchor: leaves.Middle, Room: each - 10},
				leaves.Text{Words: leaves.Num(twice*f[1]) + " µm across", X: x, Y: r.H - 16, Px: sizePx, Least: 30, Anchor: leaves.Middle, Room: each - 10})
		}
		return out
	}
	drawing := []leaves.Block{bar("Beaten cooler, finer crystals", "warmth when beaten"), leaves.Draw{What: sizes, Low: 400, Weight: 1},
		says("One fondant, one recipe, beaten at four temperatures. The cooler it was when beaten, the smaller the crystals.", "The paper gives the mean radius; the drawing shows twice that, all to one scale.")}
	told := flat([]leaves.Block{leaves.Name{Name: "Small or large?"}, leaves.Say{Words: b.about().Sentences}}, b.pages.See("See also", "fault/grainy", "principle/supersaturation", "page/eight", "principle/seeding"))
	return leaves.Leaf{
		Title: "Crystals", Kind: compendium.Measured, Credit: hartge + ", table 1. Words: " + b.about().From.Name + ".",
		Wide: []leaves.Column{{Share: 1.7, Blocks: drawing}, {Share: 1, Blocks: told}}, Tall: flat(drawing, told),
		Foot: []leaves.Button{way("Grainy or smooth", Crystals, smallView, ""), way("Under the microscope", Crystals, microscopeView, ""), way("How they start", Science, principleView, "starting"), way("How they grow", Crystals, growthView, ""), way("What stops the grain", Crystals, stopsView, "")},
	}
}

// grains is a square of crystals, so many across, each turned a little from the next.
func grains(across int) leaves.Drawing {
	return func(r leaves.Room) (out []leaves.Mark) {
		const fills, turns, edge = .62, 5, 4
		s := min(r.W, r.H)
		left, top, each := (r.W-s)/2, (r.H-s)/2, s/float64(across)
		out = append(out, leaves.Box(left, top, s, s, leaves.Fill{Hue: leaves.Yellow}, edge))
		for i := range across * across {
			x, y := left+each*(float64(i%across)+.5), top+each*(float64(i/across)+.5)
			turn := float64(i%turns) * math.Pi / (2 * turns)
			var at [][2]float64
			for k := range 4 {
				a := turn + math.Pi/4 + float64(k)*math.Pi/2
				at = append(at, [2]float64{x + each*fills*math.Cos(a)/math.Sqrt2, y + each*fills*math.Sin(a)/math.Sqrt2})
			}
			out = append(out, leaves.Poly{At: at, Fill: &leaves.Fill{Hue: leaves.Cyan}, Edge: edge})
		}
		return out
	}
}

// smallOrLarge is the two drawings of a smooth and of a grainy sweet, with no scale (FR-045).
func (b *Book) smallOrLarge() leaves.Leaf {
	const many, few = 12, 3
	of := func(title string, across int) leaves.Column {
		return leaves.Column{Share: 1, Blocks: []leaves.Block{bar(title, ""), leaves.Draw{What: grains(across), Low: 320, Weight: 1}}}
	}
	split := leaves.Split{Weight: 1, Parts: []leaves.Column{of("Many and small: smooth", many), of("Few and large: grainy", few)}}
	key := leaves.Key{Across: 2, Rows: []leaves.Keyed{{Fill: leaves.Fill{Hue: leaves.Cyan}, Words: "crystals of sugar"}, {Fill: leaves.Fill{Hue: leaves.Yellow}, Words: "syrup and fat between them"}}}
	return both(leaves.Leaf{Title: "Grainy or smooth", Kind: compendium.Schematic, Credit: drawn + " Words: " + b.about().From.Name + ".", Middle: back(Crystals)},
		append([]leaves.Block{split, key, says("Drawn to explain, with no scale."), leaves.Say{Words: b.about().Sentences}}, b.pages.See("See also", "fault/grainy", "page/crystals", "page/stops")...)...)
}

// microscope is the four photographs of the paper (FR-046).
func (b *Book) microscope() leaves.Leaf {
	grid := leaves.Grid{Low: 300}
	for _, f := range b.Sets.Fondant {
		grid.Cards = append(grid.Cards, leaves.Card{
			Name: "Beaten at " + leaves.Num(f[0]) + " °C", Under: []string{fmt.Sprintf("mean radius %s µm, spread %s", leaves.Num(f[1]), leaves.Num(f[2]))}, Picture: b.pages.Picture(fmt.Sprintf("fondant-%.0f", f[0])),
		})
	}
	wide, tall := grid, grid
	wide.Across, tall.Across = 4, 2
	words := says("The bar in each photograph is 100 µm long: a tenth of a millimetre. The sizes are radii, from the middle of a crystal to its edge, not widths.")
	see := b.pages.See("See also", "page/crystals", "principle/seeding", "sweet/fondant")
	return leaves.Leaf{
		Title: "Under the microscope", Kind: compendium.Measured, Credit: hartge + ", figure 2 and table 1.", Middle: back(Crystals),
		Wide: []leaves.Column{{Share: 1, Blocks: append([]leaves.Block{wide, words}, see...)}}, Tall: append([]leaves.Block{tall, words}, see...),
	}
}

// did is what a fudge did under the press, in short, with its fill (FR-047).
var did = map[string]struct {
	words string
	fill  leaves.Fill
}{
	"flows": {"flows", leaves.Fill{Hue: leaves.Cyan}}, "changes from flowing to solid here": {"sets from here", leaves.Fill{Hue: leaves.Yellow, Pattern: "dots"}},
	"squashes": {"squashes", leaves.Fill{Hue: leaves.Orange, Pattern: "up"}}, "squashes, bulges": {"squashes, bulges", leaves.Fill{Hue: leaves.Orange, Pattern: "up"}},
	"changes to breaking here": {"begins to break", leaves.Fill{Hue: leaves.Red, Pattern: "grid"}}, "breaks": {"breaks", leaves.Fill{Hue: leaves.Red, Pattern: "grid"}},
}

// eight is one fudge cooked to eight temperatures, one of them looked at (FR-047).
func (b *Book) eight(d leaves.Reckoner) leaves.Leaf {
	set, now := b.Sets.Cooked, d.At(cookedDial)
	one := set[now]
	all := func(r leaves.Room) (out []leaves.Mark) {
		const foot, first, long, whole, px, edge, box = 58, 150, .5, .6, 38, 4, 110
		each := (r.H - foot) / float64(len(set))
		for i, c := range set {
			top := each * float64(i)
			mid := top + each/2 + 13
			wide := r.W * long * c.Share / whole
			if i == now {
				out = append(out, leaves.Box(0, top+2, r.W, each-4, leaves.Fill{Hue: leaves.White}, 6))
			}
			out = append(out, leaves.Text{Words: leaves.Num(c.Celsius) + " °C", X: 14, Y: mid, Px: px, Looks: leaves.Bold, Room: first - 20, Least: 30},
				leaves.Box(first, top+10, wide, each-20, did[c.Does].fill, edge),
				leaves.Box(first+20, top+each/2-25, box, 50, leaves.Fill{Hue: leaves.White}, 0),
				leaves.Text{Words: leaves.Num(c.Share*hundred) + "%", X: first + 20 + box/2, Y: mid, Px: 36, Looks: leaves.Bold, Anchor: leaves.Middle},
				leaves.Text{Words: did[c.Does].words, X: first + r.W*long + 20, Y: mid, Px: px, Least: 30, Room: r.W*(1-long) - first - 34})
			if i != now {
				out = append(out, leaves.Tap{Y: top, W: r.W, H: each, Act: leaves.Put(leaves.Preset{Dial: cookedDial, To: i})})
			}
		}
		return append(out, leaves.Text{Words: "share that is crystal, worked out by the authors", X: first, Y: r.H - 14, Px: 34, Least: 30, Looks: leaves.Slanted, Room: r.W - first})
	}
	set1 := d.Setting(cookedDial, "Cooked to", func(v float64) string { return leaves.Num(set[int(v)].Celsius) + " °C" })
	set1.Limits = fmt.Sprintf("%s to %s °C", leaves.Num(set[0].Celsius), leaves.Num(set[len(set)-1].Celsius))
	drawing := []leaves.Block{bar("Cooked to, then pressed", ""), leaves.Draw{What: all, Low: 620, Weight: 2}}
	told := flat([]leaves.Block{leaves.Settings{Rows: [][]leaves.Setting{{set1}}}, leaves.Big{Label: "Under the press it", Value: did[one.Does].words},
		says("The same fudge, cooked to eight end points, then cooled and pressed. Below 110 °C it flowed. From 118 °C on it broke rather than squashed.", "The study is a preprint: no journal had checked it when it was read. It is one recipe; another will turn at other temperatures.")},
		b.pages.See("See also", "page/soft-ball", "page/stages", "fault/soft", "fault/hard"))
	return leaves.Leaf{
		Title: "One fudge, eight temperatures", Kind: compendium.Measured, Credit: silva, Middle: back(Crystals), Foot: []leaves.Button{way("The studies", Science, studiesView, "")},
		Wide: []leaves.Column{{Share: 1.7, Blocks: drawing}, {Share: 1, Blocks: told}}, Tall: flat(drawing, told),
	}
}

// growth is how fast a crystal grows (FR-048).
func (b *Book) growth() leaves.Leaf {
	hues := []string{leaves.Purple, leaves.Blue, leaves.Cyan, leaves.Green, leaves.Orange, leaves.Red}
	set := b.Sets.Growth
	most, wide := 0.0, 0.0
	for _, l := range set {
		for _, p := range l.Points {
			most, wide = max(most, p[1]), max(wide, p[0])
		}
	}
	top, n := leaves.Nice(most)
	chart := leaves.Charted(leaves.Axes{X: [2]float64{1, 1.12}, Y: [2]float64{0, top}, XTicks: []float64{1, 1.02, 1.04, 1.06, 1.08, 1.1}, YTicks: leaves.Ticks(top, n), Left: 130, XName: "how far beyond full, 1 being just full", YName: "milligrams on a square metre in a minute"}, func(c leaves.Chart, _ leaves.Room) (out []leaves.Mark) {
		for i, l := range set {
			out = append(out, plotted(c, l.Points, leaves.Shape(i%int(leaves.Crossed+1)), hues[i%len(hues)])...)
			end := l.Points[len(l.Points)-1]
			p := c.At(end[0], end[1])
			out = append(out, leaves.Text{Words: l.Name + " °C", X: p[0] + 24, Y: p[1] + 12, Px: 34, Looks: leaves.Bold, Halo: true})
		}
		return out
	})
	return both(leaves.Leaf{Title: "How fast a crystal grows", Kind: compendium.Measured, Credit: nbs + ", table 136, measured by Kukharenko.", Middle: back(Crystals)},
		append([]leaves.Block{bar("Warmer and further beyond full, faster", ""), leaves.Draw{What: chart, Low: 560, Weight: 1},
			says("Measured on a crystal of sucrose in a syrup of sucrose and water alone, at six temperatures. Beyond full: the sugar the syrup holds, divided by what it could dissolve at that warmth.")}, b.pages.See("See also", "principle/seeding", "principle/supersaturation", "page/crystals", "sweet/rock-candy")...)...)
}

// stopping is what keeps a sweet from graining, each with the thing whose words tell of it and which of them.
var stopping = []struct {
	name string
	of   told.Ref
	at   int
}{
	{"Other sugars, fat and milk", "technique/smoothing", 1}, {"Stirring while it is hot", "fault/grainy", 0}, {"Stirring, even a little", "fault/grainy", 1}, {"A crystal on the wall of the pan", "technique/washing-down", 1}, {"What the acid is", "ingredient/cream-of-tartar", 0},
}

// stops is what stops the grain, each in the words of a source (FR-049).
func (b *Book) stops() leaves.Leaf {
	parts := leaves.Told{}
	var from []cited.Words
	for _, s := range stopping {
		t := b.Almanac.One(s.of)
		words := t.Words
		for _, a := range t.Asides {
			words = append(words[:len(words):len(words)], a.Words)
		}
		from = append(from, words[s.at])
		parts.Parts = append(parts.Parts, [2]string{s.name, words[s.at].Sentences[0]})
	}
	return both(leaves.Leaf{Title: "What stops the grain", Kind: compendium.Sourced, Credit: b.pages.Credit(from), Middle: back(Crystals)},
		append([]leaves.Block{parts}, b.pages.See("See also", "ingredient/corn-syrup", "ingredient/butter", "technique/washing-down", "fault/grainy", "page/split")...)...)
}
