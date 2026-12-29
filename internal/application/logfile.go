package application

import (
	"slices"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/record"
)

// FileLog is a log as a file has it: how its first line names the units, its first lines as they stand and
// every temperature in the order of time.
type FileLog struct {
	Units  string
	Begins []string
	All    []record.Reading
}

// FileFault is why a file is not taken in. Unitless says that its first line does not name the units.
type FileFault struct {
	diary.Broken
	Unitless bool
}

// LogFiles are the logs the reader put on the tablet as files.
type LogFiles interface {
	// Where is the folder they are in.
	Where() string
	// Names are the files there are, the latest first.
	Names() ([]string, error)
	Read(name string) (FileLog, *FileFault)
}

// The units that the first line of a file may name, as it has to name them.
const (
	Minutes    = "minutes"
	Seconds    = "seconds"
	Celsius    = "celsius"
	Fahrenheit = "fahrenheit"
	// FirstLine is the one most files begin with.
	FirstLine = Minutes + "," + Celsius
)

// MostRows is how many temperatures a file may have.
const MostRows = 1000

const unitsWanted = "The first line has to name the units: minutes or seconds, then celsius or fahrenheit."

// looked is a file that was read for a batch.
type looked struct {
	of    int // the number of the batch
	name  string
	files int
	log   FileLog
	fault *FileFault
}

// looks reads a file for a batch: the one after another, the latest where that is the last or none is given.
func (b *Book) looks(e record.Entry, after string) leaves.Act {
	return leaves.Write(func() leaves.Link {
		names, err := b.logs.Names()
		if err != nil {
			b.keeps.Log.Printf("the logs: %v", err)
		}
		b.looked = looked{of: e.No, files: len(names)}
		if len(names) > 0 {
			b.looked.name = names[(slices.Index(names, after)+1)%len(names)]
			b.looked.log, b.looked.fault = b.logs.Read(b.looked.name)
		}
		return b.diary.Link(fileView, e.No, "")
	})
}

const fromAFile = "A log from a file"

// failed is the page of what went wrong with a file.
func (b *Book) failed(what string, facts [][2]string, told []string, foot ...leaves.Button) leaves.Leaf {
	blocks := []leaves.Block{leaves.Name{Name: what}, leaves.Facts{Rows: facts}}
	for _, s := range told {
		blocks = append(blocks, says(s))
	}
	return diary.Both(b.diary.Leaf(fromAFile, "", leaves.Button{}, foot...), blocks...)
}

// fromFile is the page of the file that was read last for a batch, before any of it is taken in (FR-093, FR-098).
func (b *Book) fromFile(e record.Entry) (leaves.Leaf, bool) {
	const low, tall = 600, 560
	of := b.looked
	log := b.diary.Link(logView, e.No, "")
	foot := []leaves.Button{{Label: "Leave it", Act: leaves.To(log)}}
	switch {
	case of.of != e.No:
		return leaves.Leaf{}, false
	case of.files == 0:
		return b.failed("There is no file here", [][2]string{{"Where", b.logs.Where()}, {"What is wanted", "a file whose name ends in .csv"}},
			[]string{"Put the log there over the cable, then try again. " + unitsWanted}, append(foot, leaves.Button{Label: "Try again", Act: b.looks(e, "")})...), true
	}
	if of.files > 1 {
		foot = append(foot, leaves.Button{Label: "Another file", Act: b.looks(e, of.name)})
	}
	if of.fault != nil {
		what, mend := "This file cannot be taken in", "Put that right, copy the file to the tablet again, then try once more."
		if of.fault.Unitless {
			what, mend = "This file does not say its units", "Put the units on the first line, copy the file to the tablet again, then try once more."
		}
		again := leaves.Button{Label: "Try again", Act: leaves.Write(func() leaves.Link {
			b.looked.log, b.looked.fault = b.logs.Read(of.name)
			return b.diary.Link(fileView, e.No, "")
		})}
		return b.failed(what, of.fault.Facts(), []string{"Nothing was taken in and the log is as it was.", mend}, append(foot, again)...), true
	}
	foot = append(foot, leaves.Button{Label: "Take it in", Act: leaves.Write(func() leaves.Link {
		b.looked, e.Log = looked{}, of.log.All
		return b.diary.Change(e, log)
	})})
	place := unitsWanted
	if len(e.Log) > 0 {
		place += " This batch has a log already; the file's rows would take its place."
	}
	left := []leaves.Block{leaves.Facts{Rows: [][2]string{{"Where", b.logs.Where()}, {"File", of.name}, {"Rows", figure(len(of.log.All))}, {"Units", of.log.Units}}}, bar("The file begins", "")}
	for _, line := range of.log.Begins {
		left = append(left, says(line))
	}
	chart := leaves.Draw{What: whole(alone(of.log.All), nil), Low: low, Weight: 1}
	out := b.diary.Leaf(fromAFile, "", leaves.Button{}, foot...)
	holds := bar("What it holds", "")
	out.Wide = []leaves.Column{{Share: 1, Blocks: left}, {Share: 1, Blocks: []leaves.Block{holds, chart, says(place)}}}
	chart.Low = tall
	out.Tall = flat(left, []leaves.Block{holds, chart, says(place)})
	return out, true
}
