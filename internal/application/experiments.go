package application

import (
	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/told"

	"inkfudge/internal/domain/boiling"
	"inkfudge/internal/domain/trays"
	"inkfudge/internal/domain/yields"
)

// worked is a page of an experiment: its settings and results, what it draws and what it says of itself.
type worked struct {
	title, credit string
	share         float64
	set, drawn    []leaves.Block
	says          []leaves.Block
	see           []told.Ref
	foot          []leaves.Button
}

func (b *Book) worked(w worked) leaves.Leaf {
	under := flat(w.says, b.pages.See("See also", w.see...))
	return leaves.Leaf{
		Title: w.title, Kind: compendium.WorkedOut, Credit: w.credit, Middle: compendium.Lab(Laboratory), Foot: w.foot,
		Wide: []leaves.Column{{Share: 1, Blocks: flat(w.set, under)}, {Share: w.share, Blocks: w.drawn}}, Tall: flat(w.set, w.drawn, under),
	}
}

func again(of ...string) leaves.Button {
	return leaves.Button{Label: compendium.StartAgain, Act: leaves.Reset(of...)}
}

// chosen is a button that puts a dial, for a way to set an experiment that is not the one in use.
func chosen(label, dial string, to int) leaves.Button {
	return leaves.Button{Label: label, Act: leaves.Put(leaves.Preset{Dial: dial, To: to})}
}

const degree = " °C"

// syrup is where sugar and water boil: by what goes in or the other way round by the boiling point (FR-084,
// FR-085).
func (b *Book) syrup(d leaves.Reckoner) leaves.Leaf {
	const digits = 4
	sea := boiling.Point(boiling.SeaLevel)
	percent, past := boiling.Share(d.In(sugarDial), d.In(waterDial))
	settings := [][]leaves.Setting{{d.Setting(sugarDial, "Sugar", compendium.Grams)}, {d.Setting(waterDial, "Water", compendium.Grams)}}
	other := chosen("Set the boiling point", syrupByDial, 1)
	if d.At(syrupByDial) == 1 {
		percent, past = boiling.Sweet(d.In(boilsDial)-sea), false
		settings = [][]leaves.Setting{{d.Setting(boilsDial, "It boils at", leaves.With("°C"))}}
		other = chosen("Set sugar and water", syrupByDial, 0)
	}
	said := []leaves.Block{says("The more sugar, the hotter it boils. That is why a thermometer can tell how far a syrup has cooked."), says("For sugar and water alone, at sea level, up to 90% sugar. Milk, butter and glucose move the line.")}
	if past {
		said = append([]leaves.Block{leaves.Warn{Title: "No more than 90%", Words: "Nothing was measured beyond 90% of sugar, so the line ends there."}}, said...)
	}
	return b.worked(worked{
		title: "Boiling point of a syrup", credit: nbs + ": the table's own equation.", share: 1.3,
		set: []leaves.Block{
			leaves.Settings{Rows: settings}, leaves.Big{Label: "Sugar by weight", Value: leaves.Digits(percent, digits) + "%", Fill: leaves.White},
			leaves.Big{Label: "It boils at", Value: leaves.Digits(sea+boiling.Rise(percent), digits) + degree}, leaves.Facts{Rows: [][2]string{{"Above water", leaves.Digits(boiling.Rise(percent), 3) + degree}}},
		},
		drawn: []leaves.Block{bar("Sugar and boiling point", ""), leaves.Draw{What: boilingChart(&percent), Low: 560, Weight: 2}}, says: said, see: []told.Ref{"page/stages", "page/altitude", "principle/supersaturation"},
		foot: []leaves.Button{other, again(sugarDial, waterDial, boilsDial, syrupByDial)},
	})
}

// mountain is where water boils at a height and where an end point moves to (FR-086).
func (b *Book) mountain(d leaves.Reckoner) leaves.Leaf {
	const digits = 4
	hecto, height := boiling.Air(d.In(heightDial)), d.In(heightDial)
	settings := []struct {
		dial, label, set, unit string
	}{{heightDial, "Height", "Set the height", "m"}, {pressureDial, "Air pressure", "Set the pressure", "hPa"}, {ownDial, "Your water boils at", "Set where water boils", "°C"}}
	by := d.At(heightByDial)
	switch by {
	case byPressure:
		hecto = d.In(pressureDial)
	case byWater:
		hecto = boiling.Pressure(d.In(ownDial))
	}
	if by != byHeight {
		height = min(max(boiling.Height(hecto), 0), mostHeight)
	}
	var foot []leaves.Button
	for i, s := range settings {
		if i != by {
			foot = append(foot, chosen(s.set, heightByDial, i))
		}
	}
	here, sea, atSea := boiling.Point(hecto), boiling.Point(boiling.SeaLevel), d.In(endDial)
	first := says("Water boils at " + leaves.Digits(here, digits) + degree + " here. For sugar and water alone; take it as a guide.")
	if here < sea {
		first = says("Water boils " + leaves.Digits(sea-here, 2) + degree + " lower here; a syrup rises a little less above it. For sugar and water alone; take it as a guide.")
	}
	set := leaves.Settings{Rows: [][]leaves.Setting{{d.Setting(settings[by].dial, settings[by].label, leaves.With(settings[by].unit))}, {d.Setting(endDial, "End point at sea level", leaves.With("°C"))}}}
	return b.worked(worked{
		title: "On a mountain", credit: airCredit + " Syrup: NBS C440, equation 110.", share: 1.3,
		set: []leaves.Block{
			set, leaves.Big{Label: "Cook it to", Value: leaves.Digits(boiling.End(atSea, hecto), digits) + degree}, leaves.Big{Label: "Air pressure", Value: leaves.Digits(hecto, 3) + " hPa", Fill: leaves.White},
		},
		drawn: []leaves.Block{bar("Height and boiling water", ""), leaves.Draw{What: heightChart(&place{height, here}), Low: 560, Weight: 2}},
		says:  []leaves.Block{first, says("Pressure is that of a standard day; real weather moves it. Set the pressure yourself or try your thermometer in boiling water.")}, see: []told.Ref{"tool/thermometer", "technique/testing"},
		foot: append(foot, again(heightDial, pressureDial, ownDial, heightByDial, endDial)),
	})
}

// yield is what came out of what went in (FR-087, FR-088).
func (b *Book) yield(d leaves.Reckoner) leaves.Leaf {
	before, after := d.In(inDial), d.In(outDial)
	y, sound := yields.Of(before, after)
	result := []leaves.Block{leaves.Big{Label: "Yield", Value: leaves.Num(y.Share) + "%"}, leaves.Big{Label: "Lost", Value: compendium.Grams(y.Lost), Fill: leaves.White}}
	if !sound {
		result = []leaves.Block{leaves.Warn{Title: "No share is given", Words: "Nothing went in or more came out than went in: one of the figures needs another look."}}
	}
	return b.worked(worked{
		title: "Yield", credit: compendium.OnTheTablet + " Yield % = 100 × came out ÷ went in.", share: 1.2,
		set:   append([]leaves.Block{leaves.Settings{Rows: [][]leaves.Setting{{d.Setting(inDial, "Went in, all parts", compendium.Grams)}, {d.Setting(outDial, "Came out", compendium.Grams)}}}}, result...),
		drawn: []leaves.Block{bar("By weight", ""), leaves.Draw{What: twoBars(before, after), Low: 460, Weight: 2}, leaves.Key{Across: 2, Rows: []leaves.Keyed{{Fill: fudgeFill, Words: "fudge"}, {Fill: white, Words: "lost"}}}},
		says:  []leaves.Block{says("Most of what is lost is water boiled away; some stays in the pan and on the spoon. The scales cannot tell which."), says("If more came out than went in, no share is given: one of the figures needs another look.")},
		see:   []told.Ref{"page/mix", "principle/drier"}, foot: []leaves.Button{again(inDial, outDial)},
	})
}

// cutting is a slab cut into even pieces (FR-089).
func (b *Book) cutting(d leaves.Reckoner) leaves.Leaf {
	s := trays.Slab{Long: d.In(longDial), Wide: d.In(wideDial), Deep: d.In(deepDial), Mass: d.In(slabDial), Rows: d.At(rowsDial), Columns: d.At(columnsDial)}
	p := s.Cut()
	centi := leaves.With("cm")
	each := leaves.Num(p.Long) + " by " + leaves.Num(p.Wide) + " cm"
	if p.Long == p.Wide {
		each = leaves.Num(p.Long) + " cm square"
	}
	set := leaves.Settings{Rows: [][]leaves.Setting{{d.Setting(longDial, "Tray", centi), d.Setting(wideDial, "by", centi)}, {d.Setting(rowsDial, "Rows", leaves.Num), d.Setting(columnsDial, "Columns", leaves.Num)}, {d.Setting(deepDial, "Depth", centi), d.Setting(slabDial, "Weight", compendium.Grams)}}}
	return b.worked(worked{
		title: "Cutting a tray", credit: compendium.OnTheTablet + " Every piece the same size; the knife's own width is not counted.", share: 1.1,
		set: []leaves.Block{
			set, leaves.Big{Label: "Pieces", Value: figure(p.Count)}, leaves.Big{Label: "Each", Value: each, Fill: leaves.White},
			leaves.Big{Label: "Each weighs", Value: leaves.Num(p.Mass) + " g", Fill: leaves.Cyan}, leaves.Facts{Rows: [][2]string{{"Each holds", leaves.Num(p.Volume) + " cm³"}}},
		},
		drawn: []leaves.Block{bar("Seen from above, one piece in yellow", ""), leaves.Draw{What: slab(s), Low: 560, Weight: 2}}, see: []told.Ref{"tool/tray", "page/scaler", "page/yield"},
		foot: []leaves.Button{again(longDial, wideDial, deepDial, rowsDial, columnsDial, slabDial)},
	})
}

// twoBars are a mass before and one after on one scale, with what is lost in white.
func twoBars(before, after float64) leaves.Drawing {
	const head, name, most, deepest, edge, px, room, down = 64, 46, .28, 190, 5, 44, 190, 14
	return func(r leaves.Room) (out []leaves.Mark) {
		top, deep := max(before, after, 1), min(r.H*most, deepest)
		for i, m := range []struct {
			name string
			of   float64
		}{{"Went in", before}, {"Came out", after}} {
			y := r.H / 2 * float64(i)
			out = append(out, leaves.Text{Words: m.name, Y: y + name, Px: px, Looks: leaves.Bold}, leaves.Text{Words: compendium.Grams(m.of), X: r.W, Y: y + name, Px: px, Looks: leaves.Bold, Anchor: leaves.End})
			wide := r.W * m.of / top
			if wide > 0 {
				out = append(out, leaves.Box(0, y+head, wide, deep, fudgeFill, edge))
			}
			if lost := before - after; i > 0 && lost > 0 {
				gone := r.W * lost / top
				out = append(out, leaves.Box(wide, y+head, gone, deep, white, edge))
				if gone > room {
					out = append(out, leaves.Text{Words: compendium.Grams(lost), X: wide + gone/2, Y: y + head + deep/2 + down, Px: px, Looks: leaves.Bold, Anchor: leaves.Middle, Room: gone - 10, Least: 30})
				}
			}
		}
		return out
	}
}

// slab is a tray from above with its cuts, one piece in yellow.
func slab(s trays.Slab) leaves.Drawing {
	const side, foot, knife, edge, inner, px = 150, 80, 12, 10, 6, 44
	return func(r leaves.Room) []leaves.Mark {
		scale := min((r.W-2*side)/s.Long, (r.H-foot-inner)/s.Wide)
		w, h := s.Long*scale, s.Wide*scale
		left, top := (r.W-w)/2, float64(inner)
		x, y := w/float64(s.Columns), h/float64(s.Rows)
		cut := min(knife, x/4, y/4)
		out := []leaves.Mark{leaves.Box(left, top, w, h, fudgeFill, edge)}
		for i := 1; i < s.Columns; i++ {
			out = append(out, leaves.Line(left+x*float64(i), top, left+x*float64(i), top+h, cut, leaves.White))
		}
		for i := 1; i < s.Rows; i++ {
			out = append(out, leaves.Line(left, top+y*float64(i), left+w, top+y*float64(i), cut, leaves.White))
		}
		return append(out, leaves.Box(left+cut, top+cut, x-2*cut, y-2*cut, ballFill, min(inner, cut)), leaves.Poly{At: [][2]float64{{left, top}, {left + w, top}, {left + w, top + h}, {left, top + h}, {left, top}}, Edge: edge},
			leaves.Text{Words: leaves.Num(s.Long) + " cm", X: r.W / 2, Y: top + h + 58, Px: px, Looks: leaves.Bold, Anchor: leaves.Middle},
			leaves.Text{Words: leaves.Num(s.Wide) + " cm", X: left - 16, Y: top + h/2 + 14, Px: px, Looks: leaves.Bold, Anchor: leaves.End, Room: side - 20, Least: 30})
	}
}
