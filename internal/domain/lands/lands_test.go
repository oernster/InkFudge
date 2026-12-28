package lands

import (
	"testing"

	"remarkablepro-common/domain/harvests"
)

func series(flag string, values ...float64) *harvests.Series {
	s := &harvests.Series{Values: values}
	for i := range values {
		s.Years = append(s.Years, 2000+i)
		s.Flags += flag
	}
	return s
}

func some() *List {
	return New([]*Land{
		{Code: World, Name: World, Cane: series("I", 9, 1e8+20)},
		{Code: "BR", Name: "Brazil", Cane: series("A", 5, 1e8), Traditions: []string{"brigadeiro"}},
		{Code: "RU", Name: "Russia", Beet: series("I", 7)},
		{Name: "USSR", Beet: series("A", 8), Cane: series("A", 0, 0)},
		{Name: "Bahia", Within: "BR", Traditions: []string{"brigadeiro"}},
		{Code: "MX", Name: "Mexico", Cane: series("A", 4, 20), Traditions: []string{"cajeta", "brigadeiro"}},
	})
}

func TestList(t *testing.T) {
	t.Parallel()
	l := some()
	if l.First != 2000 || l.Last != 2001 || l.World() == nil || len(l.All()) != 5 {
		t.Errorf("the list is %+v", l)
	}
	if l.One("USSR") == nil || l.One("BR").ID() != "BR" || l.One("none") != nil || l.One(World) != nil {
		t.Error("a country is not known by its ID")
	}
	if n := len(l.With()); n != 2 {
		t.Errorf("%d hold a tradition", n)
	}
	if n := len(l.Holding("brigadeiro")); n != 2 {
		t.Errorf("%d hold it", n)
	}
	if got := l.Parts("BR"); len(got) != 1 || got[0].ID() != "Bahia" || len(l.Parts("")) != 0 {
		t.Errorf("the parts are %+v", got)
	}
	if New(nil).World() != nil {
		t.Error("nothing has a world")
	}
}

func TestHarvests(t *testing.T) {
	t.Parallel()
	l := some()
	got := l.Harvests(Cane, 2001)
	if len(got) != 2 || got[0].Land.Code != "BR" || got[1].Value != 20 {
		t.Errorf("the cane of 2001 is %+v", got)
	}
	if got := l.Harvests(Beet, 2000); len(got) != 2 || got[0].Land.Name != "USSR" || got[1].Flag != harvests.WorkedOut {
		t.Errorf("the beet of 2000 is %+v", got)
	}
	if _, known := l.One("BR").In(Beet, 2000); known {
		t.Error("a harvest that is not held is known")
	}
}

func TestStep(t *testing.T) {
	t.Parallel()
	for tonnes, want := range map[float64]int{0: 0, 99_999: 0, 1e5: 1, 1e7 - 1: 2, 1e7: 3, 1e8: 4, 7e8: 4} {
		if got := Step(tonnes); got != want {
			t.Errorf("%v tonnes is of step %d", tonnes, got)
		}
	}
}
