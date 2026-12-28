// Package packed holds the data built into the app. The files in data are lists written once from the research;
// cmd/packfudge holds each to the published sources and makes the photographs (REQUIREMENTS.md 6).
package packed

import (
	"embed"
	"errors"
	"fmt"
	"image"
	"io/fs"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/infrastructure/compendium"
	"remarkablepro-common/infrastructure/countries"

	"inkfudge/internal/application"
	"inkfudge/internal/domain/lands"
	"inkfudge/internal/domain/measured"
)

// The lists that are this app's own.
const (
	LandsFile     = "lands.json"
	MeasuredFile  = "measured.json"
	StagesFile    = "stages.json"
	MoleculesFile = "molecules.json"
	StudiesFile   = "studies.json"
	MakeupFile    = "makeup.json"
)

//go:embed data
var built embed.FS

// Folder is the data's folder within this one.
const Folder = "data"

func files() fs.FS {
	in, err := fs.Sub(built, Folder)
	if err != nil {
		panic(err) // the folder's name is written here and is a valid one
	}
	return in
}

// Load is everything built in, with the outlines of the countries.
func Load() (application.Held, error) { return Read(files()) }

// Read is everything in some files, held to itself: whatever a page leads to is there.
func Read(in fs.FS) (application.Held, error) {
	var h application.Held
	var of []*lands.Land
	h.Sets = &measured.Sets{}
	for name, into := range map[string]any{LandsFile: &of, MeasuredFile: h.Sets, StagesFile: &h.Stages, MoleculesFile: &h.Molecules, StudiesFile: &h.Studies, MakeupFile: &h.Made} {
		if err := compendium.File(in, name, into); err != nil {
			return h, err
		}
	}
	var err error
	if h.Almanac, err = compendium.Read(in, application.Pages()...); err != nil {
		return h, err
	}
	outlines, err := countries.Load()
	if err != nil {
		return h, err
	}
	h.Outlines, h.Lands = outlines.Apart(), lands.New(of)
	return h, faults(h, of)
}

// faults are what the app's own lists name that is nowhere.
func faults(h application.Held, of []*lands.Land) error {
	var wrong []error
	unless := func(right bool, words string, args ...any) {
		if !right {
			wrong = append(wrong, fmt.Errorf("%w: %s", compendium.ErrData, fmt.Sprintf(words, args...)))
		}
	}
	unless(h.Lands.World() != nil, "no row of the whole world")
	for _, l := range of {
		on := l.Code
		if l.Within != "" {
			on = l.Within
		}
		shown := len(l.Traditions) > 0 || len(l.Places) > 0
		unless(!shown || h.Outlines.Land(on) != nil, "%s has no outline", l.Name)
		for _, id := range l.Traditions {
			unless(h.Almanac.Of("tradition").One(id) != nil, "%s: no tradition %q", l.Name, id)
		}
		for _, id := range l.Moments {
			unless(h.Almanac.Moments.One(id) != nil, "%s: no moment %q", l.Name, id)
		}
		for _, s := range []lands.Crop{lands.Cane, lands.Beet} {
			if series := l.Of(s); series != nil {
				unless(len(series.Years) == len(series.Values) && len(series.Years) == len(series.Flags), "%s: a harvest of %d years has %d figures and %d letters", l.Name, len(series.Years), len(series.Values), len(series.Flags))
			}
		}
	}
	for id, food := range h.Made.Makeup {
		unless(h.Almanac.Of("ingredient").One(id) != nil && h.Almanac.Foods.One(food) != nil, "no ingredient %q or no food %q", id, food)
	}
	for _, g := range h.Made.Groups {
		for _, food := range g.Foods {
			f := h.Almanac.Foods.One(food)
			unless(f != nil && f.Table == g.Table, "%s: %q is not of %s", g.Name, food, g.Table)
		}
	}
	for id, sweets := range h.Made.Used {
		for _, s := range sweets {
			unless(h.Almanac.Of("sweet").One(s) != nil, "%s: no sweet %q", id, s)
		}
	}
	drawn := map[string]bool{}
	for _, m := range h.Molecules {
		drawn[m.ID] = true
	}
	for _, t := range h.Almanac.Things {
		unless(t.Sort != "molecule" || drawn[t.ID], "the molecule %q is not drawn", t.ID)
	}
	return errors.Join(wrong...)
}

// Picture is a photograph by its ID, whole for its page or small for a list.
func Picture(id string, small bool) (image.Image, error) {
	return compendium.Picture(files(), id, small)
}

// Figures are the sources of the figures and drawings that stand outside the almanac.
func Figures(h application.Held) (out []cited.Source) {
	for _, s := range h.Studies {
		out = append(out, s.From)
	}
	for _, m := range h.Molecules {
		out = append(out, m.From)
	}
	for _, b := range h.Stages {
		out = append(out, cited.Source{Name: b.Book, Address: b.Address, Licence: stagesTerms(b.Fahrenheit)})
	}
	return out
}

// stagesTerms are the terms of a table of stages: every book that prints °F is out of copyright, the one in °C
// is Wikipedia's.
func stagesTerms(old bool) string {
	if old {
		return "Public domain"
	}
	return "CC BY-SA 4.0"
}
