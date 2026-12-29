package logfiles_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/domain/record"
	commonkit "remarkablepro-common/testkit"

	"inkfudge/internal/application"
	"inkfudge/internal/infrastructure/logfiles"
)

// file is a folder with one file in it.
func file(t *testing.T, name, holds string) logfiles.Folder {
	t.Helper()
	at := t.TempDir()
	if err := os.WriteFile(filepath.Join(at, name), []byte(holds), 0o600); err != nil {
		t.Fatal(err)
	}
	return logfiles.In(at, &commonkit.Log{})
}

// FR-093: a file that names its units is read, in whichever of them, however its lines end and stand.
func TestAFileIsRead(t *testing.T) {
	t.Parallel()
	boil := []record.Reading{{Minute: 0, Celsius: 20}, {Minute: 1.5, Celsius: 100}}
	for name, holds := range map[string]string{
		"plain":      "minutes,celsius\n0,20\n1.5,100\n",
		"windows":    "\ufeffMinutes, Celsius\r\n0, 20\r\n\r\n1.5, 100\r\n",
		"seconds":    "seconds,celsius\n0,20\n90,100",
		"fahrenheit": "minutes,fahrenheit\n0,68\n1.5,212\n",
		"quoted":     "\"minutes\",\"celsius\"\n\"0\",\"20\"\n\"1.5\",\"100\"\n",
		"unsorted":   "minutes,celsius\n1.5,100\n0,20\n",
	} {
		got, fault := file(t, "boil.csv", holds).Read("boil.csv")
		if fault != nil || !slices.Equal(got.All, boil) || len(got.Begins) != 3 || got.Units == "" {
			t.Errorf("%s: %+v, %+v", name, got, fault)
		}
	}
}

// FR-098: a file that is not whole or not of the form asked for is named by its line and what stands there.
func TestAFaultIsNamedByItsLine(t *testing.T) {
	t.Parallel()
	var many strings.Builder
	many.WriteString(application.FirstLine)
	for i := range application.MostRows + 1 {
		fmt.Fprintf(&many, "\n%d,20", i)
	}
	for _, c := range []struct {
		holds, where, found string
		unitless            bool
	}{
		{"", "line 1", "an empty line", true},
		{"time,temp\n0,20", "line 1", "time,temp", true},
		{"0,20\n1,30", "line 1", "0,20", true},
		{"minutes,kelvin\n0,300", "line 1", "minutes,kelvin", true},
		{"minutes,celsius,pan\n0,20,1", "line 1", "minutes,celsius,pan", true},
		{"minutes,celsius\n0,20\n3,sixty", "line 3", "3,sixty", false},
		{"minutes,celsius\n0,20\n3", "line 3", "3", false},
		{"minutes,celsius\n0,20\n3,", "line 3", "3,", false},
		{"minutes,celsius\n0,20,5", "line 2", "0,20,5", false},
		{"minutes,celsius\n\n0;20", "line 3", "0;20", false},
		{"minutes,celsius\n0,20\n0,30", "line 3", "0,30", false},
		{"minutes,celsius\n0,900", "line 2", "0,900", false},
		{"minutes,celsius\n-1,20", "line 2", "-1,20", false},
		{"minutes,celsius\n0,NaN", "line 2", "0,NaN", false},
		{"minutes,celsius\n", "line 2", "nothing", false},
		{"minutes,celsius\n" + strings.Repeat("9", 99), "line 2", strings.Repeat("9", 30) + "...", false},
		{"minutes,celsius\n\xff,1", "line 2", "?,1", false},
		{many.String(), fmt.Sprintf("line %d", application.MostRows+2), "one temperature too many", false},
	} {
		_, fault := file(t, "boil.csv", c.holds).Read("boil.csv")
		if fault == nil || fault.Where != c.where || fault.Found != c.found || fault.Unitless != c.unitless || fault.Wanted == "" || fault.File != "boil.csv" {
			t.Errorf("%.40q: %+v", c.holds, fault)
		}
	}
}

// FR-098: a file that is gone or larger than any log is refused before it is read; none outside the folder is.
func TestAFileThatCannotBeOpened(t *testing.T) {
	t.Parallel()
	if _, fault := file(t, "boil.csv", "").Read("gone.csv"); fault == nil || fault.Unitless {
		t.Errorf("a file that is gone: %+v", fault)
	}
	const tooLarge = 64<<20 + 1
	of := file(t, "boil.csv", application.FirstLine)
	if err := os.Truncate(filepath.Join(filepath.FromSlash(of.Where()), "boil.csv"), tooLarge); err != nil {
		t.Fatal(err)
	}
	if _, fault := of.Read("boil.csv"); fault == nil || fault.Unitless {
		t.Errorf("a file that is too large: %+v", fault)
	}
	if _, fault := of.Read("../" + filepath.Base(of.Where()) + "/none.csv"); fault == nil {
		t.Error("a file is read by a way out of the folder")
	}
}

// FR-093: the files there are, the latest first; no folder is no files.
func TestTheFilesThereAre(t *testing.T) {
	t.Parallel()
	of := file(t, "old.csv", "")
	at := filepath.FromSlash(of.Where())
	now := time.Now()
	for i, name := range []string{"old.csv", "B.CSV", "a.csv", "notes.txt"} {
		path := filepath.Join(at, name)
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, now, now.Add(time.Duration(min(i, 1))*time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(at, "folder.csv"), 0o700); err != nil {
		t.Fatal(err)
	}
	if got, err := of.Names(); err != nil || !slices.Equal(got, []string{"B.CSV", "a.csv", "old.csv"}) {
		t.Errorf("%q, %v", got, err)
	}
	if got, err := logfiles.In(filepath.Join(at, "none"), &commonkit.Log{}).Names(); got != nil || err != nil {
		t.Errorf("no folder has %q, %v", got, err)
	}
}
