// Package logfiles reads the temperatures that the reader put on the tablet as CSV files (REQUIREMENTS.md FR-093,
// FR-098). A file is taken whole or not at all: whatever is wrong with it is named by its line.
package logfiles

import (
	"cmp"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/infrastructure/records"

	"inkfudge/internal/application"
)

// ending is how the name of a log ends.
const ending = ".csv"

// Folder is where they are.
type Folder struct {
	path string
	log  logging.Logger
}

// In are the logs in a folder.
func In(path string, log logging.Logger) Folder { return Folder{path: path, log: log} }

// Where is the folder.
func (f Folder) Where() string { return filepath.ToSlash(f.path) }

// Names are the files there are, the latest first; none where there is no folder at all.
func (f Folder) Names() (out []string, err error) {
	in, err := os.ReadDir(f.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	at := map[string]time.Time{}
	for _, of := range in {
		if of.IsDir() || !strings.EqualFold(filepath.Ext(of.Name()), ending) {
			continue
		}
		if info, not := of.Info(); not == nil {
			at[of.Name()], out = info.ModTime(), append(out, of.Name())
		}
	}
	slices.SortFunc(out, func(a, b string) int { return cmp.Or(at[b].Compare(at[a]), strings.Compare(a, b)) })
	return out, err
}

const (
	bom    = "\ufeff"
	begins = 3 // how many of its first lines the page of a file shows
	wanted = "a minute and a temperature"
	second = 60 // of them to a minute
)

// Read is what a file holds; a fault says why it is not taken in.
func (f Folder) Read(name string) (out application.FileLog, _ *application.FileFault) {
	raw, broken := records.Open(filepath.Join(f.path, filepath.Base(name)), f.log)
	if broken != nil {
		return out, &application.FileFault{Broken: *broken}
	}
	lines := strings.Split(strings.ReplaceAll(strings.TrimPrefix(string(raw), bom), "\r\n", "\n"), "\n")
	fault := func(line int, found, wants string) *application.FileFault {
		return &application.FileFault{Broken: diary.Broken{File: name, Where: "line " + strconv.Itoa(line), Found: found, Wanted: wants}}
	}
	first, by, fahrenheit, named := units(lines[0])
	if !named {
		no := fault(1, shown(lines[0]), application.FirstLine)
		no.Unitless = true
		return out, no
	}
	out.Units, out.Begins = first, []string{shown(lines[0])}
	seen := map[float64]bool{}
	for i, line := range lines[1:] {
		at := i + 2 // as an editor counts them
		if strings.TrimSpace(line) == "" {
			continue
		}
		r, says := reading(line, by, fahrenheit)
		switch {
		case says != "":
			return out, fault(at, shown(line), says)
		case seen[r.Minute]:
			return out, fault(at, shown(line), "a time that no line before it has")
		case len(out.All) == application.MostRows:
			return out, fault(at, "one temperature too many", strconv.Itoa(application.MostRows)+" at the most")
		}
		seen[r.Minute] = true
		out.All = append(out.All, r)
		if len(out.Begins) < begins {
			out.Begins = append(out.Begins, shown(line))
		}
	}
	if len(out.All) == 0 {
		return out, fault(2, "nothing", wanted)
	}
	slices.SortFunc(out.All, func(a, b record.Reading) int { return cmp.Compare(a.Minute, b.Minute) })
	return out, nil
}

// cells are the two of a line; false where it has any other number of them.
func cells(line string) (a, b string, two bool) {
	a, b, has := strings.Cut(line, ",")
	clean := func(s string) string { return strings.Trim(strings.TrimSpace(s), `"`) }
	return clean(a), clean(b), has && !strings.Contains(b, ",")
}

// units are those the first line names: by is how many of its times are a minute.
func units(line string) (says string, by float64, fahrenheit, named bool) {
	time, degrees, two := cells(strings.ToLower(line))
	switch time {
	case application.Minutes:
		by = 1
	case application.Seconds:
		by = second
	}
	fahrenheit = degrees == application.Fahrenheit
	return time + ", " + degrees, by, fahrenheit, two && by > 0 && (fahrenheit || degrees == application.Celsius)
}

// reading is that of a line; wants says what is wanted in its place where it is none that could be written down.
func reading(line string, by float64, fahrenheit bool) (r record.Reading, wants string) {
	time, degrees, two := cells(line)
	t, known := record.Known(time)
	c, warm := record.Known(degrees)
	if !two || !known || !warm {
		return r, wanted
	}
	r, may := application.Taken(t/by, c, fahrenheit)
	if !may {
		return r, "a time and a temperature that a boil may have"
	}
	return r, ""
}

// shown is a line as a page has room for it.
func shown(line string) string {
	const most, more = 30, "..."
	switch of := []rune(strings.ToValidUTF8(strings.TrimSpace(line), "?")); {
	case len(of) == 0:
		return "an empty line"
	case len(of) > most:
		return string(of[:most]) + more
	default:
		return string(of)
	}
}
