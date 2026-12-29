package application

import (
	"math"
	"slices"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/geography"
)

// The years of the tile of History, the first and the last.
const firstTick, lastTick = 1400, 2000

// Front is the sweet of the day over the twelve subjects (FR-001, FR-019).
func (b *Book) Front() leaves.Front {
	ref, of := b.pages.Daily(b.keeps.Today(), sweet, ingredient, tool, tradition)
	face := func(sort, id string) leaves.Drawing { return b.pages.Beside(b.one(sort, id).Photographs[0]) }
	number := func(sort string) int { return len(b.all(sort)) }
	fills, _ := b.filled()
	for code := range fills {
		fills[code] = leaves.Fill{Hue: leaves.Orange}
	}
	mini := func(r leaves.Room) []leaves.Mark {
		return []leaves.Mark{leaves.Lands{W: r.W, H: r.H, Extent: worldOf, View: geography.View{}, Of: b.Outlines, Fills: fills, Edge: 1}}
	}
	drawings := []struct {
		count string
		draw  leaves.Drawing
	}{
		{count(number(tradition), "traditions"), mini}, {count(number(sweet), "sweets"), face(sweet, "chocolate-fudge")}, {count(number(ingredient), "of them"), face(ingredient, "butter")}, {"from bowl to syrup", face(ingredient, "white-sugar")},
		{"small or large", cubes}, {count(len(b.Stages), "books of stages"), flame}, {"six groups", compendium.Flask}, {count(number(tool), "tools"), face(tool, "copper-pan")}, {count(len(b.held()), "recipes"), face(sweet, "vanilla-fudge")},
		{count(len(b.Almanac.Moments.All()), "moments"), b.history.Ticks(firstTick, lastTick)}, {"seven experiments", squares}, {"yours to write", leaves.Slip("third go", "fine grain", "beat it cooler")},
	}
	f := leaves.Front{Heading: "Sweet of the day", Note: "Orange: countries with a tradition held. " + eachOwn}
	if of != nil {
		room, _ := b.pages.Link(ref)
		f.Name, f.Under, f.Words, f.Picture, f.Link = of.Name, of.Under, of.Says(), b.pages.Face(of), room.Link
	}
	for i, d := range drawings {
		f.Tiles = append(f.Tiles, leaves.Tile{Name: subjects[i], Count: d.count, Draw: d.draw})
	}
	return f
}

// cubes are crystals of sugar, small beside large.
func cubes(r leaves.Room) (out []leaves.Mark) {
	const across, small, each, large = 5, .065, .085, .42
	s := min(r.W, r.H)
	left, top := (r.W-s*1.02)/2, (r.H-s*large)/2
	cyan := leaves.Fill{Hue: leaves.Cyan}
	for i := range across * across {
		out = append(out, leaves.Box(left+s*each*float64(i/across), top+s*each*float64(i%across), s*small, s*small, cyan, 3))
	}
	return append(out, leaves.Box(left+s*.6, top, s*large, s*large, cyan, 6))
}

// curved is a line through curves, each of a start and three points that pull it, sampled.
func curved(at [][2]float64) (out [][2]float64) {
	const steps = 12
	for i := 0; i+3 < len(at); i += 3 {
		for k := range steps {
			t := float64(k) / steps
			u := 1 - t
			var p [2]float64
			for axis := range p {
				p[axis] = u*u*u*at[i][axis] + 3*u*u*t*at[i+1][axis] + 3*u*t*t*at[i+2][axis] + t*t*t*at[i+3][axis]
			}
			out = append(out, p)
		}
	}
	return append(out, at[len(at)-1])
}

// placed are points of a drawing as parts of its size, from the middle of its foot.
func placed(x, y, s float64, at ...[2]float64) [][2]float64 {
	out := make([][2]float64, len(at))
	for i, p := range at {
		out[i] = [2]float64{x + s*p[0], y - s*p[1]}
	}
	return out
}

func flame(r leaves.Room) []leaves.Mark {
	s, x, y := min(r.W, r.H), r.W/2, r.H*.98
	outer := curved(placed(x, y, s, [2]float64{0, .95}, [2]float64{.1, .6}, [2]float64{.42, .5}, [2]float64{.3, .16}, [2]float64{.23, .05}, [2]float64{.13, 0}, [2]float64{0, 0}, [2]float64{-.16, 0}, [2]float64{-.26, .07}, [2]float64{-.3, .2}, [2]float64{-.4, .5}, [2]float64{-.08, .55}, [2]float64{0, .95}))
	inner := curved(placed(x, y, s, [2]float64{0, .5}, [2]float64{.13, .3}, [2]float64{.13, .14}, [2]float64{0, .02}, [2]float64{-.13, .14}, [2]float64{-.13, .3}, [2]float64{0, .5}))
	return []leaves.Mark{leaves.Poly{At: outer, Fill: &leaves.Fill{Hue: leaves.Orange}, Edge: 7}, leaves.Poly{At: inner, Fill: &leaves.Fill{Hue: leaves.Yellow}, Edge: 5}}
}

// squares are the pieces of a slab.
func squares(r leaves.Room) (out []leaves.Mark) {
	const across, down, gap, edge = 8, 4, 4, 4
	s := min(r.W/across, r.H/down)
	left, top := (r.W-across*s)/2, (r.H-down*s)/2
	for i := range across * down {
		out = append(out, leaves.Box(left+s*float64(i%across)+gap, top+s*float64(i/across)+gap, s-2*gap, s-2*gap, fudgeFill, edge))
	}
	return out
}

// kettle is a pan that boils.
func kettle(r leaves.Room) []leaves.Mark {
	const wide, handle, steps = 1.5, 14, 16
	s := min(r.W/wide, r.H)
	x, top := r.W/2, (r.H-s)/2
	out := []leaves.Mark{leaves.Line(x+s*.4, top+s*.5, x+s*.7, top+s*.42, handle, ""), leaves.Box(x-s*.4, top+s*.4, s*.8, s*.5, leaves.Fill{Hue: leaves.Orange, Pattern: "waves"}, 7)}
	for _, k := range []float64{-1, 0, 1} {
		var at [][2]float64
		for i := range steps + 1 {
			t := float64(i) / steps
			at = append(at, [2]float64{x + k*s*.22 + s*.03*math.Sin(2*math.Pi*t), top + s*(.32-.26*t)})
		}
		out = append(out, leaves.Poly{At: at, Edge: 5})
	}
	return out
}

func hills(r leaves.Room) []leaves.Mark {
	at := [][2]float64{{.08, .92}, {.34, .4}, {.46, .6}, {.66, .1}, {.92, .92}}
	for i := range at {
		at[i] = [2]float64{at[i][0] * r.W, at[i][1] * r.H}
	}
	return []leaves.Mark{leaves.Poly{At: append(slices.Clone(at), at[0]), Fill: &leaves.Fill{Hue: leaves.Green, Pattern: "up"}, Edge: 6}}
}
