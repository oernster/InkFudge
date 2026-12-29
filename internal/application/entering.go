package application

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/kitchen"
	"remarkablepro-common/domain/letters"
	"remarkablepro-common/domain/record"
)

// The boxes of a temperature that is written down, by their places on a sheet.
const (
	minuteBox = iota
	degreesBox
)

// The letters and the figures one box takes.
const (
	mostLetters = 60
	mostFigures = 8
)

// sheet is what the keys entered on a page of the app's own, a box or two of it, with the box they enter into.
type sheet struct {
	at   leaves.Link
	text [degreesBox + 1]string
	on   int
}

// sheetAt is what was entered on a page so far, else what stood there from the start.
func (b *Book) sheetAt(first sheet) sheet {
	if b.sheet.at == first.at {
		return b.sheet
	}
	return first
}

// press is a key of a page: types is what it enters, nothing where it deletes.
func (b *Book) press(first sheet, types string, most int) leaves.Act {
	return leaves.Write(func() leaves.Link {
		s := b.sheetAt(first)
		key := types
		if s.text[s.on] == "" {
			key = strings.ToUpper(key)
		}
		s.text[s.on] = letters.Entered(s.text[s.on], key, key == "", most)
		b.sheet = s
		return s.at
	})
}

// pad is the board of figures of a page.
func (b *Book) pad(first sheet) leaves.Pad {
	return leaves.Pad{Types: func(s string) leaves.Act { return b.press(first, s, mostFigures) }, Deletes: b.press(first, "", mostFigures)}
}

// leaving lets go of what was being entered and goes to a page.
func (b *Book) leaving(label string, to leaves.Link) leaves.Button {
	return leaves.Button{Label: label, Act: leaves.Write(func() leaves.Link {
		b.sheet = sheet{}
		return to
	})}
}

// syrupBurns is what every page says that has temperatures written down on it.
const syrupBurns = "Hot syrup burns badly. Write once the pan is safe; the minute may be put right afterwards."

// The figures of a log.
var (
	minuteOf  = figureOf("minute", "Minute", "", mostMinutes)
	degreesOf = figureOf("celsius", "°C", celsius, mostCelsius)
)

// Taken is a temperature with its minute, each within what may be written down; false for one that is not.
func Taken(minute, degrees float64, fahrenheit bool) (record.Reading, bool) {
	const hundredths = 100
	if fahrenheit {
		degrees = math.Round(kitchen.Celsius(degrees)*hundredths) / hundredths
	}
	return record.Reading{Minute: minute, Celsius: degrees}, minute >= minuteOf.Least && minute <= minuteOf.Most && degrees >= degreesOf.Least && degrees <= degreesOf.Most
}

// entered is the temperature on a sheet; false while a box has no figure or one past the limits.
func (s sheet) entered(fahrenheit bool) (record.Reading, bool) {
	minute, has := record.Known(s.text[minuteBox])
	degrees, is := record.Known(s.text[degreesBox])
	r, may := Taken(minute, degrees, fahrenheit)
	return r, has && is && may
}

// without is a log with one of its temperatures left out; all of it where there is none in that place.
func without(e record.Entry, at int) record.Entry {
	if at >= 0 {
		e.Log = slices.Delete(slices.Clone(e.Log), at, at+1)
	}
	return e
}

// reading is the page a temperature is written down on or put right where the place names one (FR-093).
func (b *Book) reading(e record.Entry, at leaves.Link, d leaves.Reckoner) leaves.Leaf {
	const low, three = 64, 3
	fahrenheit := d.At(degreesDial) == 1
	unit, other := "°C", leaves.Button{Label: "In Fahrenheit", Act: leaves.Put(leaves.Preset{Dial: degreesDial, To: 1})}
	if fahrenheit {
		unit, other = "°F", leaves.Button{Label: "In Celsius", Act: leaves.Put(leaves.Preset{Dial: degreesDial, To: 0})}
	}
	first, log := sheet{at: at}, b.diary.Link(logView, e.No, "")
	no, err := strconv.Atoi(at.With)
	old := err == nil && no >= 0 && no < len(e.Log)
	if !old {
		no = -1
	} else {
		first.text = [...]string{leaves.Exact(e.Log[no].Minute), leaves.Num(e.Log[no].Celsius)}
		if fahrenheit {
			first.text[degreesBox] = leaves.Num(kitchen.Fahrenheit(e.Log[no].Celsius))
		}
	}
	now := b.sheetAt(first)
	box := func(name string, i int) leaves.Column {
		return leaves.Column{Share: 1, Blocks: []leaves.Block{diary.Loud(name), leaves.Typed{Words: now.text[i], On: now.on == i, Act: leaves.Write(func() leaves.Link {
			s := b.sheetAt(first)
			s.on = i
			b.sheet = s
			return at
		})}}}
	}
	foot := []leaves.Button{b.leaving("Leave it", log), other}
	if old {
		foot = append(foot, leaves.Button{Label: "Take it out", Act: leaves.Write(func() leaves.Link {
			b.sheet = sheet{}
			return b.diary.Change(without(e, no), log)
		})})
	}
	if r, is := now.entered(fahrenheit); is {
		foot = append(foot, leaves.Button{Label: "Write it down", Act: leaves.Write(func() leaves.Link {
			b.sheet = sheet{}
			if old {
				return b.diary.Change(without(e, no).Logged(r), log)
			}
			return b.diary.Change(e.Logged(r), at) // the next one follows
		})})
	}
	boxes := leaves.Split{Parts: []leaves.Column{box("Minute", minuteBox), box(unit, degreesBox)}}
	told := []leaves.Block{says("Tap a box, then the figures."), diary.Loud(syrupBurns)}
	if n := len(e.Log); n > 0 && !old {
		last := leaves.Table{Heads: []string{"Minute", "°C"}, Shares: []float64{1, 1}, Low: low}
		for _, r := range e.Log[max(0, n-three):] {
			last.Rows = append(last.Rows, []string{leaves.Num(r.Minute), leaves.Num(r.Celsius)})
		}
		told = append(told, bar("The last "+lower(spelled(len(last.Rows))), ""), last)
	}
	out := b.diary.Leaf(oneDown, "", leaves.Button{}, foot...)
	out.Wide = []leaves.Column{{Share: 1, Blocks: append([]leaves.Block{boxes}, told...)}, {Share: 1, Blocks: []leaves.Block{b.pad(first)}}}
	out.Tall = append([]leaves.Block{boxes, b.pad(first)}, told...)
	return out
}
