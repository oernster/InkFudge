package application

import (
	"fmt"
	"strconv"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"

	"inkfudge/internal/domain/yields"
)

// afterBefore is what a batch has the number of the one it was made again from under.
const afterBefore = "before"

// repeated is a batch to be made once more: all of it but how it came out (FR-095).
func repeated(e record.Entry) record.Entry {
	const more = ", again"
	out := record.Again(e, batchFields.Fields).Linked(afterBefore, e.No)
	if w := out.Words[diary.Name]; w.Typed != "" && !strings.HasSuffix(w.Typed, more) {
		out = out.Writing(diary.Name, ink.Words{Typed: w.Typed + more})
	}
	return out
}

// againButton makes a batch once more, with what the pen wrote since the page was drawn.
func (b *Book) againButton(label string, e record.Entry) leaves.Button {
	return leaves.Button{Label: label, Act: leaves.Write(func() leaves.Link {
		now, _ := b.diary.Numbered(e.No)
		return b.diary.Page(b.diary.Add(repeated(now)))
	})}
}

// share is how much of a batch came out, in percent; empty where that is not known.
func share(e record.Entry) string {
	in, _ := record.Known(e.Facts[before])
	out, weighedOut := record.Known(e.Facts[after])
	if y, can := yields.Of(in, out); weighedOut && can {
		return strconv.FormatFloat(y.Share, 'f', 1, 64) + "%"
	}
	return ""
}

// cameOut is what is left of a batch, as its page has it (FR-092).
func cameOut(e record.Entry) []leaves.Block {
	in, out := e.Facts[before], e.Facts[after]
	switch of := share(e); {
	case in == "" || out == "":
		return nil
	case of == "":
		return []leaves.Block{diary.Loud("More came out than went in, so one of the two weights needs another look.")}
	default:
		return []leaves.Block{leaves.Big{Label: "Came out", Value: of, Fill: leaves.Yellow},
			says(fmt.Sprintf("%s g went in and %s g came out. Most of the rest boiled away; some stays on the pan.", in, out))}
	}
}

// batch is the page of one (FR-092).
func (b *Book) batch(e record.Entry) leaves.Leaf {
	const low, most, right = 190, 230, 1.1
	left := flat([]leaves.Block{b.diary.Pen(e, itsName, low, most)}, cameOut(e))
	if e.Refs[afterBefore] > 0 && e.Facts[after] == "" {
		left = append(left, says("The measures are those of the batch before. Put right what was not the same."))
	}
	see := leaves.See{Ways: []leaves.Button{b.goes("Its log", logView, e.No, "")}}
	if len(e.Lines) > 0 {
		left = append(left, bar("The recipe on that day", ""), says(diary.SaysLines(e)))
		see.Ways = append(see.Ways, b.goes("What it cost", diary.CostView, e.No, ""))
	}
	see.Ways = append(see.Ways, b.goes("What went in", diary.LinesView, e.No, ""))
	if _, is := b.triedIn(e); is {
		see.Ways = append(see.Ways, b.goes("What the change did", changedView, e.No, ""))
	}
	foot := []leaves.Button{b.goes("How it set", outcomeView, e.No, "")}
	if b.diary.IsKept(e) {
		foot = append(foot, b.againButton("Make it again", e))
	}
	asked := []leaves.Block{leaves.Lines{Title: "Tap a line to change it", Rows: b.diary.Asked(e, batchFields.Some(madeOn, pan, heatOf, roomOf, height, endPoint, leftFor, beatAt, beaten, before, after)...)}}
	out := b.diary.Of(e, batchFields.Title, append(foot, b.diary.Deleting(e)...)...)
	out.Wide = []leaves.Column{{Share: 1, Blocks: flat(left, []leaves.Block{see})}, {Share: right, Blocks: asked}}
	out.Tall = flat(left[:1], asked, left[1:], []leaves.Block{see})
	return out
}

// chooses are the buttons of a choice of a batch: a tap on the one chosen takes it back.
func (b *Book) chooses(e record.Entry, id string) leaves.Choices {
	f, _ := batchFields.Field(id)
	out := leaves.Choices{Title: f.Name, Across: len(f.Names)}
	for _, name := range f.Names {
		on := e.Facts[id] == name
		out.Of = append(out.Of, leaves.Button{Label: name, On: on, Act: leaves.Write(func() leaves.Link {
			now, _ := b.diary.Numbered(e.No)
			if on {
				now = now.With(id, "")
			} else {
				now = now.With(id, name)
			}
			return b.diary.Change(now, b.diary.Link(outcomeView, e.No, ""))
		})})
	}
	return out
}

// outcome is how a batch set (FR-092).
func (b *Book) outcome(e record.Entry) leaves.Leaf {
	const low, most = 250, 420
	pen := func(id string) leaves.Block {
		f, _ := batchFields.Field(id)
		return b.diary.Pen(e, f, low, most)
	}
	out := b.diary.Of(e, "How it set", append([]leaves.Button{b.goes("Its measures", batchView, e.No, ""), b.goes("Its log", logView, e.No, "")}, b.diary.Deleting(e)...)...)
	out.Credit = b.diary.Dated(e) + ". " + diary.Stays
	for _, to := range []*leaves.Act{&out.Before, &out.After} {
		if to.Does() {
			to.Link.View = outcomeView
		}
	}
	return diary.TwoAcross(out, 1, []leaves.Block{b.chooses(e, grain), b.chooses(e, firmness), b.diary.Rating(e), pen(saw)}, []leaves.Block{pen(taste), pen(nextTime)})
}

// common is what several batches are all called up to the last comma of their names, with what each is called
// beyond it; nothing with their whole names where they do not all begin alike.
func (b *Book) common(of []record.Entry) (all string, heads []ink.Words) {
	const comma = ", "
	var short, long []ink.Words
	alike := true
	for i, e := range of {
		head := b.diary.Head(e)
		first, last := "", ""
		if at := strings.LastIndex(head.Typed, comma); at > 0 {
			first, last = head.Typed[:at], head.Typed[at+len(comma):]
		}
		if i == 0 {
			all = first
		}
		if alike = alike && last != "" && first == all; alike {
			short = append(short, ink.Words{Typed: capital(last)})
		}
		long = append(long, head)
	}
	if !alike {
		return "", long
	}
	return all, short
}

// whose is the credit of some batches side by side.
func whose(all, how string) string {
	if all == "" {
		return capital(how) + " of yours. " + diary.Stays
	}
	return all + ", " + how + ". " + diary.Stays
}

// inWords are the numbers a sentence begins with.
var inWords = []string{"No", "One", "Two", "Three", "Four", "Five", "Six", "Seven", "Eight", "Nine", "Ten"}

func spelled(n int) string {
	if n < len(inWords) {
		return inWords[n]
	}
	return figure(n)
}

// marksOf are what tells the logs of batches side by side apart.
var marksOf = []struct {
	shape leaves.Shape
	hue   string
	says  string
}{{leaves.Round, leaves.Red, "round marks"}, {leaves.Square, leaves.Cyan, "square marks"}, {leaves.Up, leaves.Green, "pointed marks"}}

// besides are the fields that batches side by side show; how much came out stands before the last two.
var besides = batchFields.Some(endPoint, beatAt, beaten, grain, firmness)

// beside is two or three batches side by side (FR-094).
func (b *Book) beside(of []record.Entry) (leaves.Leaf, bool) {
	const low, most, ratio, two, outcomes = 560, 960, 1.5, 2, 2
	if len(of) < two {
		return leaves.Leaf{}, false
	}
	all, heads := b.common(of)
	table, left := b.diary.Compare(of, true, besides...), leaves.Compared{Label: "Came out"}
	few, key := spelled(len(of))+" batches prove little: the pan, the room and the hand change too.", leaves.Key{Across: 1}
	var logs []series
	var numbers []string
	for i, e := range of {
		left.Cells = append(left.Cells, leaves.Cell{Words: ink.Words{Typed: share(e)}})
		numbers = append(numbers, strconv.Itoa(e.No))
		called := b.diary.Called(e)
		if all != "" {
			called = "the " + lower(heads[i].Typed)
		}
		if len(e.Log) == 0 {
			few += " " + capital(called) + " has no log."
			continue
		}
		mark := marksOf[len(logs)]
		logs = append(logs, series{e.Log, mark.shape, mark.hue})
		key.Rows = append(key.Rows, leaves.Keyed{Fill: leaves.Fill{Hue: mark.hue}, Words: atlas.Shortened(strings.TrimPrefix(called, "the "), mostLabel) + ", " + mark.says})
	}
	at := len(table.Rows) - outcomes
	table.Heads, table.Rows = heads, append(table.Rows[:at:at], append([]leaves.Compared{left}, table.Rows[at:]...)...)
	page := b.diary.Leaf("Side by side", whose(all, lower(spelled(len(of)))+" batches"), leaves.Button{},
		leaves.Button{Label: "Choose others", Act: leaves.To(b.diary.Picking(batchSort, strings.Join(numbers, ",")))}, b.trying("Change one thing", trial{from: of[0].No}))
	if len(logs) == 0 {
		return diary.Both(page, table, says(few)), true
	}
	chart := []leaves.Block{bar("Their logs", ""), leaves.Draw{What: whole(logs, nil), Low: low, Most: most, Weight: 1}, key}
	page.Wide = []leaves.Column{{Share: ratio, Blocks: []leaves.Block{table, says(few)}}, {Share: 1, Blocks: chart}}
	page.Tall = flat([]leaves.Block{table}, chart, []leaves.Block{says(few)})
	return page, true
}
