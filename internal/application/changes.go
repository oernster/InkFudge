package application

import (
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
)

// What a batch made with one thing changed has of it: the ID of the field or one of those below; also the name
// of the ingredient or what else it was.
const (
	changeFact  = "change"
	changedFact = "changed"
)

// The changes that are no field of a batch.
const (
	anIngredient  = "ingredient"
	somethingElse = "else"
)

// trial is a batch with one change that is being thought out: the batch to start from, what changes, the
// ingredient where it is one and what it will be.
type trial struct {
	from           int
	what, name, to string
}

// changeable are the fields that may be the one change.
var changeable = batchFields.Some(pan, heatOf, endPoint, beatAt, beaten, leftFor)

// trying is a button that begins thinking one out.
func (b *Book) trying(label string, of trial) leaves.Button {
	return leaves.Button{Label: label, Act: b.tries(of)}
}

func (b *Book) tries(of trial) leaves.Act {
	return leaves.Write(func() leaves.Link {
		b.trial = of
		return b.diary.Link(changeView, 0, "")
	})
}

// trialNow is the one being thought out with the batch it starts from, the latest where none was chosen; false
// where there is no batch at all.
func (b *Book) trialNow() (trial, record.Entry, bool) {
	if e, has := b.diary.Numbered(b.trial.from); has && e.Sort == batchSort {
		return b.trial, e, true
	}
	all := b.diary.All(batchSort)
	if len(all) == 0 {
		return trial{}, record.Entry{}, false
	}
	return trial{from: all[0].No}, all[0], true
}

// ingredientOf is an ingredient of a batch by its name; false for none.
func ingredientOf(e record.Entry, name string) (int, bool) {
	i := slices.IndexFunc(e.Lines, func(i record.Ingredient) bool { return i.Name == name })
	return i, i >= 0
}

// thingOf is what a change is called, how it was and what it will be, each in words; nothing for one that was
// not chosen yet.
func thingOf(of trial, e record.Entry) (called, was, will string) {
	switch of.what {
	case "":
		return "", "", ""
	case somethingElse:
		return "Something else", "", of.to
	case anIngredient:
		i, has := ingredientOf(e, of.name)
		if !has {
			return "", "", ""
		}
		if g := e.Lines[i].Grams; g != "" {
			return of.name, diary.Weighed(g), diary.Weighed(of.to)
		}
		return of.name, of.name, of.to
	}
	f, _ := batchFields.Field(of.what)
	return f.Name, f.Said(e.Facts[f.ID]), f.Said(of.to)
}

// change is the page a batch with one change is thought out on (FR-095).
func (b *Book) change() (leaves.Leaf, bool) {
	const across, low, most, share = 2, 84, 140, 1.1
	now, from, has := b.trialNow()
	if !has {
		return leaves.Leaf{}, false
	}
	called, was, will := thingOf(now, from)
	rows := []leaves.Asked{{Label: "Start from", Value: b.diary.Called(from), Act: leaves.To(b.diary.Link(startView, 0, ""))}, {Label: "The one change", Value: called}}
	foot := []leaves.Button{{Label: "Leave it", Act: leaves.Write(func() leaves.Link {
		b.trial = trial{}
		return b.diary.Home()
	})}}
	if called != "" {
		rows = append(rows, leaves.Asked{Label: "It was", Value: was}, leaves.Asked{Label: "It will be", Value: will, Act: leaves.To(b.diary.Link(willView, from.No, now.what))})
		if will != "" && will != was {
			foot = append(foot, leaves.Button{Label: "Begin the batch", Act: leaves.Write(func() leaves.Link {
				b.trial = trial{}
				from, _ := b.diary.Numbered(from.No)
				return b.diary.Page(b.diary.Add(changedBy(from, now)))
			})})
		}
	}
	things := leaves.Choices{Title: "What will you change?", Across: across, Low: low, Most: most}
	add := func(label, what string, act leaves.Act) {
		things.Of = append(things.Of, leaves.Button{Label: label, On: called != "" && now.what == what, Act: act})
	}
	if len(from.Lines) > 0 {
		add("An ingredient", anIngredient, leaves.To(b.diary.Link(whichView, 0, "")))
	}
	for _, f := range changeable {
		add(f.Name, f.ID, b.tries(trial{from: from.No, what: f.ID}))
	}
	add("Something else", somethingElse, b.tries(trial{from: from.No, what: somethingElse}))
	return diary.TwoAcross(b.diary.Leaf("One change at a time", "", leaves.Button{}, foot...), share, []leaves.Block{
		says("Everything of the batch you start from is copied. You change one thing; the rest is there to be kept the same."), leaves.Lines{Title: "Tap a line to change it", Rows: rows},
	}, []leaves.Block{things}), true
}

// changedBy is a batch made again with the one change (FR-095).
func changedBy(from record.Entry, of trial) record.Entry {
	out := repeated(from).With(changeFact, of.what)
	switch of.what {
	case somethingElse:
		return out.With(changedFact, of.to)
	case anIngredient:
		at, _ := ingredientOf(from, of.name)
		one := from.Lines[at]
		if one.Grams == "" {
			one.Name = of.to
		} else {
			one.Grams = of.to
		}
		return weighed(out.Holding(at, one)).With(changedFact, of.name)
	}
	return out.With(of.what, of.to)
}

// startFrom is the list of the batches one may start from.
func (b *Book) startFrom(from int) (leaves.Leaf, bool) {
	now, _, has := b.trialNow()
	var rows []leaves.Item
	for _, e := range b.diary.All(batchSort) {
		of := trial{from: e.No, what: now.what}
		if now.what == anIngredient {
			of.what = "" // another batch has ingredients of its own
		}
		rows = append(rows, leaves.Item{Name: b.diary.Called(e), Under: record.Said(e), Act: b.tries(of)})
	}
	return b.listed("Start from", rows, from), has
}

// whichOne is the list of the ingredients of the batch to start from.
func (b *Book) whichOne(from int) (leaves.Leaf, bool) {
	now, e, _ := b.trialNow()
	var rows []leaves.Item
	for _, i := range e.Lines {
		rows = append(rows, leaves.Item{Name: i.Name, End: diary.Weighed(i.Grams), Act: b.tries(trial{from: now.from, what: anIngredient, name: i.Name})})
	}
	return b.listed("Which ingredient?", rows, from), len(rows) > 0
}

// will is the page that says what the one change will be.
func (b *Book) will(at leaves.Link) (leaves.Leaf, bool) {
	now, e, has := b.trialNow()
	called, was, _ := thingOf(now, e)
	if !has || called == "" {
		return leaves.Leaf{}, false
	}
	first, back := sheet{at: at, text: [...]string{now.to, ""}}, b.diary.Link(changeView, 0, "")
	text := b.sheetAt(first).text[0]
	f, _ := batchFields.Field(now.what)
	if now.what == anIngredient && was != now.name {
		f = figureOf(anIngredient, called, grams, mostGrams)
	}
	set := func(to string) leaves.Button {
		return leaves.Button{Label: "Set it", Act: leaves.Write(func() leaves.Link {
			b.sheet, now.to = sheet{}, to
			b.trial = now
			return back
		})}
	}
	foot := []leaves.Button{b.leaving("Leave it as it was", back)}
	if f.Kind == record.Figure {
		if to, takes := f.Takes(text); takes {
			foot = append(foot, set(to))
		}
		return diary.TwoAcross(b.diary.Leaf("It will be", "", leaves.Button{}, foot...), 1, []leaves.Block{
			diary.Label(strings.TrimSpace(called + "," + f.Unit)), leaves.Typed{Words: text, On: true}, says("It was " + orNone(was) + "."), says("From " + leaves.Exact(f.Least) + " to " + leaves.Exact(f.Most) + "."),
		}, []leaves.Block{b.pad(first)}), true
	}
	if strings.TrimSpace(text) != "" {
		foot = append(foot, set(strings.TrimSpace(text)))
	}
	return diary.Both(b.diary.Leaf("It will be", "", leaves.Button{}, foot...), diary.Label(called), leaves.Typed{Words: text, On: true}, says("It was "+orNone(was)+"."), leaves.Keys{
		Types: func(s string) leaves.Act { return b.press(first, s, mostLetters) }, Deletes: b.press(first, "", mostLetters),
	}), true
}

func orNone(said string) string {
	if said == "" {
		return leaves.NotWritten
	}
	return said
}

// triedIn is the batch that one with a change was made from; false where it had none or that is gone.
func (b *Book) triedIn(e record.Entry) (record.Entry, bool) {
	from, has := b.diary.Numbered(e.Refs[afterBefore])
	return from, has && e.Facts[changeFact] != ""
}

// tried are the batches that were made with one change.
func (b *Book) tried() (out []record.Entry) {
	for _, e := range b.diary.All(batchSort) {
		if _, is := b.triedIn(e); is {
			out = append(out, e)
		}
	}
	return out
}

// changes is the list of them.
func (b *Book) changes(from int) (leaves.Leaf, bool) {
	var rows []leaves.Item
	for _, e := range b.tried() {
		was, _ := b.triedIn(e)
		one, _ := differing(was, e)
		rows = append(rows, leaves.Item{Name: b.diary.Called(e), Under: one.Label, Act: leaves.To(b.diary.Link(changedView, e.No, ""))})
	}
	return b.listed("One change at a time", rows, from, b.trying("Change one thing", trial{})), len(rows) > 0
}

// mostLabel is how many letters of a name the first column of a comparison and the key of a chart have room for.
const mostLabel = 24

// differing is the one change between two batches with whatever else is not the same.
func differing(was, now record.Entry) (one leaves.Compared, other []leaves.Compared) {
	cell := func(said string) leaves.Cell { return leaves.Cell{Words: ink.Words{Typed: said}} }
	what, name := now.Facts[changeFact], now.Facts[changedFact]
	add := func(row leaves.Compared, is bool) {
		if is {
			one = row
		} else {
			other = append(other, row)
		}
	}
	lines := ingredients(was, now)
	for _, f := range batchFields.Fields {
		same := f.Of(was).Same(f.Of(now)) || f.ID == before && len(lines) > 0 // it follows from what went in
		if f.Outcome || f.ID == diary.Name || f.Kind == record.Day || same && f.ID != what {
			continue
		}
		add(leaves.Compared{Label: f.Name, Cells: []leaves.Cell{{Words: f.Of(was)}, {Words: f.Of(now)}}}, f.ID == what)
	}
	for _, l := range lines {
		add(leaves.Compared{Label: l[0], Cells: []leaves.Cell{cell(l[1]), cell(l[2])}}, what == anIngredient && name == l[0])
	}
	switch {
	case what == somethingElse:
		one = leaves.Compared{Label: "Something else", Cells: []leaves.Cell{{}, cell(name)}}
	case one.Label == "": // it was put back since
		one = leaves.Compared{Label: name, Cells: []leaves.Cell{cell("as it was"), cell("as it was")}}
	}
	one.Label = atlas.Shortened(one.Label, mostLabel)
	for i := range other {
		other[i].Label = atlas.Shortened(other[i].Label, mostLabel)
	}
	return one, other
}

// ingredients are those that differ between two batches: what each is called with how much of it went in then and
// now. Those that only one of them has stand beside each other as they come.
func ingredients(was, now record.Entry) (out [][3]string) {
	amount := func(i record.Ingredient) string {
		if i.Grams == "" {
			return i.Name
		}
		return diary.Weighed(i.Grams)
	}
	var gone, come []record.Ingredient
	for _, i := range was.Lines {
		if at, has := ingredientOf(now, i.Name); !has {
			gone = append(gone, i)
		} else if to := now.Lines[at]; to.Grams != i.Grams {
			out = append(out, [3]string{i.Name, amount(i), amount(to)})
		}
	}
	for _, i := range now.Lines {
		if _, had := ingredientOf(was, i.Name); !had {
			come = append(come, i)
		}
	}
	whole := func(i record.Ingredient) string { return strings.TrimSpace(i.Name + " " + diary.Weighed(i.Grams)) }
	const none = "none"
	for i := range max(len(gone), len(come)) {
		row := [3]string{"", none, none}
		if i < len(come) {
			row[0], row[2] = come[i].Name, whole(come[i])
		}
		if i < len(gone) {
			row[0], row[1] = gone[i].Name, whole(gone[i])
		}
		out = append(out, row)
	}
	return out
}

// changed is what the change did (FR-095).
func (b *Book) changed(e record.Entry) (leaves.Leaf, bool) {
	const oneLow, oneMost, low, most, shown = 80, 110, 58, 100, 8
	was, is := b.triedIn(e)
	if !is {
		return leaves.Leaf{}, false
	}
	of := []record.Entry{was, e}
	all, heads := b.common(of)
	one, other := differing(was, e)
	left := []leaves.Block{bar("What you changed", ""), leaves.Side{Heads: heads, Rows: []leaves.Compared{one}, Low: oneLow, Most: oneMost}}
	if len(other) > 0 {
		left = append(left, bar("What else differs", diary.Count(len(other), "thing", "things")), leaves.Side{Heads: heads, Rows: other[:min(shown, len(other))], Low: low, Most: most})
	}
	if len(other) > shown {
		left = append(left, says(figure(len(other)-shown)+" more differ."))
	}
	came := b.diary.Compare(of, false, batchFields.Some(grain, firmness)...)
	came.Heads, came.Low, came.Most = heads, low, most
	came.Rows = append(came.Rows, b.diary.Compare(of, true).Rows...)
	right := []leaves.Block{bar("How it came out", ""), came}
	switch n := len(other); n {
	case 0:
		right = append(right, diary.Loud("Nothing else you wrote down differs. The room and the hand are never quite the same all the same."))
	case 1:
		right = append(right, diary.Loud("One other thing was not the same, so "+result(was, e)+" cannot be put down to the change alone."))
	default:
		right = append(right, diary.Loud(spelled(n)+" other things were not the same, so "+result(was, e)+" cannot be put down to the change alone."))
	}
	right = append(right, says("Make it again with these kept the same, more than once, before you believe it."))
	next := trial{from: was.No, what: e.Facts[changeFact], name: e.Facts[changedFact], to: e.Facts[e.Facts[changeFact]]}
	switch next.what {
	case somethingElse:
		next.name, next.to = "", next.name
	case anIngredient:
		if at, has := ingredientOf(e, next.name); has {
			next.to = e.Lines[at].Grams
		}
	}
	logs := "Side by side"
	if len(was.Log)+len(e.Log) > 0 {
		logs = "Their logs"
	}
	page := b.diary.Leaf("What the change did", whose(all, "two batches"), b.goes("Batch", batchView, e.No, ""),
		b.goes(logs, sideView, 0, strconv.Itoa(was.No)+","+strconv.Itoa(e.No)), b.trying("Try it again", next))
	return diary.TwoAcross(page, 1, left, right), true
}

// result is how the grain of a batch compares with that of another, where it does.
func result(was, now record.Entry) string {
	a, b := slices.Index(grainNames, was.Facts[grain]), slices.Index(grainNames, now.Facts[grain])
	switch {
	case a < 0 || b < 0 || a == b:
		return "how it came out"
	case b < a:
		return "the smoother grain"
	}
	return "the coarser grain"
}
