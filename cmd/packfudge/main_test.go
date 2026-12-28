package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"remarkablepro-common/infrastructure/compendium"
	"remarkablepro-common/infrastructure/pinned"
	"remarkablepro-common/infrastructure/sources"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/testkit/sourcekit"

	"inkfudge/internal/infrastructure/packed"
)

const (
	aBook    = "https://www.gutenberg.org/ebooks/12"
	itsPage  = "https://www.gutenberg.org/cache/epub/12/pg12-images.html"
	aPicture = "https://example.com/pan.jpg"
)

// bench is the parts of two tools and a photograph, written as the files of the data are. Each plant is a pair
// of words, the first replaced by the second.
func bench(t *testing.T, plant ...string) (sources.Holding, []sources.Part) {
	t.Helper()
	shot := sourcekit.Photograph(t)
	has := sourcekit.Site{Article: sources.Page{Title: "Pan", Plain: "Apanholdssugar."}, At: map[string]string{itsPage: "<p>Beat it till <i>stiff</i>.</p>", aPicture: shot}}
	written := strings.NewReplacer(append(plant, "SHOT", pinned.Sum([]byte(shot)))...)
	files := map[string]string{packed.LandsFile: `[{"Code": "World", "Name": "World"}]`, packed.MeasuredFile: "{}", packed.MakeupFile: `{"Danger": {"Sentences": ["Beat it till stiff."], "From": {"Name": "A book", "Address": "` + aBook + `", "Licence": "Public domain"}}}`}
	for _, name := range append([]string{packed.StagesFile, packed.MoleculesFile, packed.StudiesFile}, compendium.Lists...) {
		files[name] = "[]"
	}
	files[compendium.ThingsFile] = written.Replace(`[{"ID": "pan", "Name": "Pan", "Sort": "tool", "Photographs": ["pan"],
"Words": [{"Sentences": ["A pan holds sugar."], "From": {"Name": "Wikipedia: Pan", "Address": "https://en.wikipedia.org/w/index.php?oldid=7", "Licence": "CC BY-SA 4.0", "Revision": 7}}]},
{"ID": "spoon", "Name": "Spoon", "Sort": "tool", "Words": [{"Sentences": ["Beat it till stiff."], "From": {"Name": "A book", "Address": "` + aBook + `", "Licence": "Public domain"}}]}]`)
	files[compendium.PhotographsFile] = written.Replace(`[{"ID": "pan", "Shows": "A pan", "Picture": {"File": "Pan.jpg", "Maker": "Somebody", "Licence": "Public domain", "Copy": "` + aPicture + `", "Sum": "SHOT"}}]`)
	held, err := packed.Read(os.DirFS(sourcekit.Files(t, files)))
	if err != nil {
		t.Fatal(err)
	}
	h := sourcekit.Holding(t, has)
	return h, parts(held, h)
}

// FR-011: a good list passes each part, makes its photographs alone and writes its credits.
func TestAGoodListPasses(t *testing.T) {
	t.Parallel()
	h, of := bench(t)
	sourcekit.Good{In: compendium.Photographs, Key: "pan", Credit: "| A pan | "}.Passes(t, h, of)
}

// FR-011: whatever its source does not have stops the part that checks it, with the name of what it is of.
func TestEachPartFindsItsFault(t *testing.T) {
	t.Parallel()
	sourcekit.Found(t, func(plant ...string) []sources.Part { _, of := bench(t, plant...); return of }, map[string]sourcekit.Fault{
		"a sentence":          {Part: "articles", Of: "pan", Plant: []string{"A pan holds sugar.", "A pan holds salt."}},
		"a revision":          {Part: "articles", Of: "pan", Plant: []string{`"Revision": 7`, `"Revision": 8`}},
		"a book's sentence":   {Part: "pages", Of: "spoon", Plant: []string{"till stiff.", "till soft."}},
		"a picture's sum":     {Part: "photographs", Of: "pan", Plant: []string{"SHOT", pinned.Sum([]byte("another"))}},
		"a picture's licence": {Part: "photographs", Of: "pan", Plant: []string{"Public domain", "CC BY-NC 4.0"}},
	})
}

// A scan is looked up in the text read from it and any other page where it is; only a scan is misread.
func TestWhereWordsAre(t *testing.T) {
	t.Parallel()
	const scanned, plain = "https://archive.org/details/abook/page/n83", "https://example.com/a"
	for address, want := range map[string]string{aBook: itsPage, scanned: "https://archive.org/download/abook/abook_djvu.txt", plain: plain} {
		if got, err := at(address); got != want || err != nil {
			t.Errorf("%s is looked up at %s, %v", address, got, err)
		}
	}
	if !misread(scanned) || misread(plain) {
		t.Error("a scan is not known from a page")
	}
}

// FR-018: the fonts have every letter of what is built in, so none is drawn as a box: each string of each list
// is held to them.
func TestTheFontsHaveEveryLetter(t *testing.T) {
	t.Parallel()
	held := atlaskit.Letters(t, "a pan (壺)")
	lists, err := filepath.Glob("../../internal/infrastructure/packed/data/*.json")
	if err != nil || len(lists) == 0 {
		t.Fatalf("%d lists, %v", len(lists), err)
	}
	for _, name := range lists {
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		var of any
		if err := json.Unmarshal(raw, &of); err != nil {
			t.Fatal(err)
		}
		words := spoken(of, nil)
		if len(words) == 0 {
			t.Errorf("%s has no words", name)
		}
		held(name, words...)
	}
}

// unseen are the fields that no page writes: the addresses and the names of files.
var unseen = map[string]bool{"Address": true, "File": true, "Copy": true, "LicenceAddress": true, "Whole": true}

// spoken is every string in some data that a page may write.
func spoken(of any, words []string) []string {
	switch v := of.(type) {
	case string:
		return append(words, v)
	case []any:
		for _, x := range v {
			words = spoken(x, words)
		}
	case map[string]any:
		for name, x := range v {
			if !unseen[name] {
				words = spoken(x, words)
			}
		}
	}
	return words
}
