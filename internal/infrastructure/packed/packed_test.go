package packed

import (
	"errors"
	"testing"
	"testing/fstest"

	"remarkablepro-common/infrastructure/compendium"
)

// What is built in reads and holds together, as many of each as the research has; every photograph is there in
// both sizes and every source of a figure has its terms.
func TestWhatIsBuiltIn(t *testing.T) {
	t.Parallel()
	h, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	a := h.Almanac
	sorts := map[string]int{}
	for _, one := range a.Things {
		sorts[one.Sort]++
	}
	for what, want := range map[string]int{"sweet": 72, "ingredient": 59, "tradition": 33, "tool": 23, "molecule": 18, "technique": 16, "fault": 12, "principle": 12} {
		if sorts[what] != want {
			t.Errorf("%d of the sort %s, not %d", sorts[what], what, want)
		}
	}
	for what, c := range map[string]struct{ got, want int }{
		"moments": {len(a.Moments.All()), 96}, "people": {len(a.People.All()), 30}, "recipes": {len(a.Recipes.All()), 159}, "patents": {len(a.Patents.All()), 7}, "photographs": {len(a.Gallery.All()), 166},
		"books of stages": {len(h.Stages), 8}, "molecules": {len(h.Molecules), 18},
	} {
		if c.got != c.want {
			t.Errorf("%d %s, not %d", c.got, what, c.want)
		}
	}
	for _, p := range a.Gallery.All() {
		for _, small := range []bool{true, false} {
			if _, err := Picture(p.ID, small); err != nil {
				t.Errorf("%s: %v", p.ID, err)
			}
		}
	}
	if _, err := Picture("none", true); err == nil {
		t.Error("a photograph of nothing")
	}
	for _, s := range Figures(h) {
		if s.Name == "" || s.Address == "" || s.Licence == "" {
			t.Errorf("a source of a figure is %+v", s)
		}
	}
}

const world = `{"Code": "World", "Name": "World"}`

// folder is a whole set of lists, with only the world in them and some files in the place of their own.
func folder(files map[string]string) fstest.MapFS {
	in := fstest.MapFS{}
	put := func(name, body string) { in[name] = &fstest.MapFile{Data: []byte(body)} }
	for _, f := range append([]string{StagesFile, MoleculesFile, StudiesFile}, compendium.Lists...) {
		put(f, "[]")
	}
	put(LandsFile, "["+world+"]")
	put(MeasuredFile, "{}")
	put(MakeupFile, "{}")
	for name, body := range files {
		put(name, body)
	}
	return in
}

// land is a list of the world and of one land with some fields.
func land(fields string) map[string]string {
	return map[string]string{LandsFile: "[" + world + `, {"Name": "A land", ` + fields + `}]`}
}

// Files that are missing, are no data or name what is not there are refused.
func TestBadDataIsRefused(t *testing.T) {
	t.Parallel()
	if _, err := Read(folder(nil)); err != nil {
		t.Errorf("good data: %v", err)
	}
	for what, files := range map[string]map[string]string{
		"no data":                    {StagesFile: "{"},
		"a misspelt field":           {StudiesFile: `[{"Nmae": "a"}]`},
		"a thing with no name":       {compendium.ThingsFile: `[{"ID": "a", "Sort": "sweet"}]`},
		"no world":                   {LandsFile: "[]"},
		"a land with no outline":     land(`"Code": "QQ", "Places": [{}]`),
		"a part with no outline":     land(`"Within": "QQ", "Traditions": ["a"]`),
		"a tradition there is not":   land(`"Code": "BR", "Traditions": ["a"]`),
		"a moment there is not":      land(`"Code": "BR", "Moments": ["a"]`),
		"a year without its flag":    land(`"Code": "BR", "Cane": {"Years": [2000], "Values": [1]}`),
		"an ingredient there is not": {MakeupFile: `{"Makeup": {"a": "b"}}`},
		"a food there is not":        {MakeupFile: `{"Groups": [{"Name": "a", "Foods": ["b"]}]}`},
		"a sweet there is not":       {MakeupFile: `{"Used": {"a": ["b"]}}`},
		"a molecule not drawn":       {compendium.ThingsFile: `[{"ID": "a", "Name": "A", "Sort": "molecule"}]`},
	} {
		_, err := Read(folder(files))
		if !errors.Is(err, compendium.ErrData) {
			t.Errorf("%s: answered %v", what, err)
		}
		t.Logf("%s: %v", what, err)
	}
	if _, err := Read(fstest.MapFS{}); err == nil {
		t.Error("nothing at all is read")
	}
}
