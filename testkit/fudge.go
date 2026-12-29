// Package testkit holds what the app's tests share: what is built in, read once, with the day of every test.
// Only test files may import it; the structural guard refuses it anywhere else.
package testkit

import (
	"sync"
	"time"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/testkit/leafkit/ledger"

	"inkfudge/internal/application"
	"inkfudge/internal/infrastructure/packed"
	"inkfudge/internal/ui/shot"
)

// Held is what is built in, read once.
var Held = sync.OnceValue(Fresh)

// Fresh is what is built in, read again for a test that changes it.
func Fresh() application.Held {
	h, err := packed.Load()
	if err != nil {
		panic(err) // a build defect, which packed's own test names
	}
	return h
}

// Today is the day of every test.
var Today = dates.Date{Year: 2026, Month: time.December, Day: 26}

// Logs are files with temperatures, in memory: Names in the order they are answered, each with its log or its fault.
type Logs struct {
	All    []string
	Of     map[string]application.FileLog
	Faults map[string]*application.FileFault
	Err    error
}

// LogsAt is the folder they are said to be in.
const LogsAt = "/somewhere/logs"

func (*Logs) Where() string              { return LogsAt }
func (l *Logs) Names() ([]string, error) { return l.All, l.Err }
func (l *Logs) Read(name string) (application.FileLog, *application.FileFault) {
	return l.Of[name], l.Faults[name]
}

// Mine is the app with everything the reader may write in it at hand.
type Mine struct {
	*application.Book
	Store  *ledger.Store
	Copies *ledger.Copies
	Logs   *Logs
	Notes  *commonkit.Notebooks[string]
	Log    *commonkit.Log
}

// Over is the app over what the reader wrote before.
func Over(all ...record.Entry) *Mine { return Opened(&ledger.Store{All: all}) }

// Opened is the app over a store of its own.
func Opened(store *ledger.Store) *Mine {
	m := &Mine{Store: store, Copies: &ledger.Copies{}, Logs: &Logs{}, Notes: &commonkit.Notebooks[string]{}, Log: &commonkit.Log{}}
	m.Book = application.New(Held(), diary.Deps{Store: store, Books: m.Notes, Copies: m.Copies, Today: func() dates.Date { return Today }, Log: m.Log}, m.Logs)
	return m
}

// Batches are the entries of the pictures of My batches.
func Batches() []record.Entry { return shot.Entries() }

// Typed is words that were entered with the keys.
func Typed(s string) ink.Words { return ink.Words{Typed: s} }

// Book is the app over what is built in, with nothing written down yet.
var Book = sync.OnceValue(func() *application.Book { return Over().Book })

// Fronts are the front pages of as many days as there are things, so that each has had its turn.
func Fronts() (out []leaves.Front) {
	day := Today
	b := application.New(Held(), diary.Deps{Store: &ledger.Store{}, Books: &commonkit.Notebooks[string]{}, Copies: &ledger.Copies{}, Today: func() dates.Date { return day }, Log: &commonkit.Log{}}, &Logs{})
	for range Held().Almanac.Things {
		out = append(out, b.Front())
		day = day.AddDays(1)
	}
	return out
}
