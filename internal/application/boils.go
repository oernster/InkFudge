package application

import (
	"math"
	"slices"
	"strings"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/record"

	"inkfudge/internal/domain/measured"
)

// besideLogs are the stages a log is shown with, by the IDs of their pages.
var besideLogs = []struct {
	id   string
	fill leaves.Fill
}{{"thread", leaves.Fill{Hue: leaves.White, Pattern: "dots"}}, {"soft-ball", leaves.Fill{Hue: leaves.Yellow}}, {"hard-ball", leaves.Fill{Hue: leaves.Orange, Pattern: "up"}}}

// theStage is one of the stages with a page of its own.
func theStage(id string) named {
	return namedStages[slices.IndexFunc(namedStages, func(n named) bool { return n.id == id })]
}

// band is a stage of a book on a chart, in °C.
type band struct {
	name      string
	low, high float64
	fill      leaves.Fill
}

func bandsOf(of *measured.Book) (out []band) {
	for _, s := range besideLogs {
		n := theStage(s.id)
		if stage, has := n.inBook(of); has {
			low, high := of.Celsius(stage)
			out = append(out, band{strings.ToLower(n.name), low, high, s.fill})
		}
	}
	return out
}

// series is a log with its marks.
type series struct {
	log   []record.Reading
	shape leaves.Shape
	hue   string
}

// span is an axis of a chart from one end to the other, with a figure at each step.
type span struct{ from, to, step float64 }

func (s span) ticks() (out []float64) {
	for v := s.from; v <= s.to; v += s.step {
		out = append(out, v)
	}
	return out
}

// upTo is an axis from nothing to a round value past the most there is, in few steps.
func upTo(most float64) span {
	const parts, tens = 7, 10
	for by := 1.0; ; by *= tens {
		for _, m := range []float64{1, 2, 5} {
			if step := m * by; math.Ceil(most/step) <= parts {
				return span{0, max(1, math.Ceil(most/step)) * step, step}
			}
		}
	}
}

// dotsMost is how many temperatures have a mark each; more would run together.
const dotsMost = 60

// boiled is logs on a chart of minutes and °C over the bands of a book: those of its points that are on it.
func boiled(logs []series, bands []band, x, y span) leaves.Drawing {
	const margin, line, edge, dot, thin = .3, 6, 2, 13, 5
	left := x.from - margin*x.step
	axes := leaves.Axes{X: [2]float64{left, x.to}, Y: [2]float64{y.from, y.to}, XTicks: x.ticks(), YTicks: y.ticks(), XName: "minutes from the start", YName: "°C"}
	return leaves.Charted(axes, func(c leaves.Chart, _ leaves.Room) (out []leaves.Mark) {
		for _, s := range bands {
			low, high := max(s.low, y.from), min(s.high, y.to)
			if low > high {
				continue
			}
			from, to := c.At(left, high), c.At(x.to, low)
			tall := max(thin, to[1]-from[1]) // a book that gives one figure has a thin one
			out = append(out, leaves.Box(from[0], (from[1]+to[1]-tall)/2, to[0]-from[0], tall, s.fill, edge))
		}
		for _, s := range logs {
			var at [][2]float64
			for _, r := range s.log {
				if r.Minute >= left && r.Minute <= x.to && r.Celsius >= y.from && r.Celsius <= y.to {
					at = append(at, c.At(r.Minute, r.Celsius))
				}
			}
			out = append(out, leaves.Poly{At: at, Edge: line})
			for i := 0; i < len(at) && len(at) <= dotsMost; i++ {
				out = append(out, leaves.Dot(at[i][0], at[i][1], s.shape, s.hue, dot)...)
			}
		}
		return out
	})
}

// whole is all of some logs on one chart.
func whole(logs []series, bands []band) leaves.Drawing {
	const usual = 140 // °C, past hard ball
	last, most := 0.0, float64(usual)
	for _, s := range logs {
		for _, r := range s.log {
			last, most = max(last, r.Minute), max(most, r.Celsius)
		}
	}
	return boiled(logs, bands, upTo(last), upTo(most))
}

// alone is a log with nothing beside it.
func alone(log []record.Reading) []series {
	return []series{{log, leaves.Round, leaves.Red}}
}

// hottest is the reading at the end of the boil.
func hottest(log []record.Reading) record.Reading {
	out := log[0]
	for _, r := range log {
		if r.Celsius > out.Celsius {
			out = r
		}
	}
	return out
}

// ending is the end of the boil on a chart of its own.
func ending(log []record.Reading, bands []band) leaves.Drawing {
	const run, step, tall, over, tens = 15, 5, 40, 10, 10
	peak := hottest(log)
	at := math.Floor(peak.Minute/step) * step
	top := max(tall, math.Ceil(peak.Celsius/tens)*tens+over)
	return boiled(alone(log), bands, span{max(0, at-run), at + step, step}, span{top - tall, top, step})
}

// within says where among a book's stages a temperature is, with the ID of the one it is in.
func within(of *measured.Book, c float64) (says, id string) {
	const near = .05 // °C, less than a page shows
	var under, over string
	most, least := math.Inf(-1), math.Inf(1)
	for _, n := range namedStages {
		stage, has := n.inBook(of)
		if !has {
			continue
		}
		low, high := of.Celsius(stage)
		switch name := strings.ToLower(n.name); {
		case c >= low-near && c <= high+near:
			return "within " + name + " as this book has it", n.id
		case high < c && high > most:
			under, most = name, high
		case low > c && low < least:
			over, least = name, low
		}
	}
	switch {
	case under == "":
		return "below " + over + " as this book has it", ""
	case over == "":
		return "above " + under + " as this book has it", ""
	}
	return "between " + under + " and " + over + " as this book has them", ""
}
