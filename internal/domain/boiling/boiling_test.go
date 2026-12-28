package boiling

import (
	"math"
	"testing"
)

// near is how closely a result keeps to values worked out apart from the app (NFR-ACCURATE-002).
const near = 1e-9

func holds(t *testing.T, what string, got, want, within float64) {
	t.Helper()
	if math.Abs(got-want) > within*max(1, math.Abs(want)) {
		t.Errorf("%s is %.12g, want %.12g", what, got, want)
	}
}

// The values were worked out at 60 digits: the boiling point by halving on the equation for the pressure, the
// slope of the pressure by a difference.
func TestAgainstValuesWorkedOutApart(t *testing.T) {
	t.Parallel()
	for _, c := range [][2]float64{{500, 81.31673599664}, {540.19, 83.25452083605}, {701.08, 89.97208998164}, {795.01, 93.31704518848}, {898.76, 96.64919037112}, {1000, 99.60591861134}, {1013.25, 99.97430000048}, {1100, 102.2922739467}} {
		holds(t, "the boiling point", Point(c[0]), c[1], near)
		holds(t, "the pressure", Pressure(c[1]), c[0], near)
	}
	for _, c := range [][2]float64{{0, 1013.25}, {250, 983.5765137443}, {1000, 898.7628518727}, {2000, 795.0142464167}, {3275, 677.0587834464}, {5000, 540.4828614576}} {
		holds(t, "the air", Air(c[0]), c[1], near)
		holds(t, "the height", Height(c[1]), c[0], near)
	}
	for _, c := range [][2]float64{{15, 0.2285686890949}, {40, 1.069608387858}, {66.7, 4.263024125362}, {80, 9.437531191413}, {85, 13.28297980931}, {90, 19.27481862257}} {
		holds(t, "the rise", Rise(c[0]), c[1], near)
	}
	for _, c := range [][3]float64{{114, 795.01, 106.7431415790}, {114, 540.19, 95.81093764029}, {146, 898.76, 141.6839768014}, {118, 1100, 120.5923553862}, {180, 500, 152.0314278149}} {
		holds(t, "the end point", End(c[0], c[1]), c[2], near)
	}
}

// The values the formulation prints for checking a program.
func TestAgainstThePublishedChecks(t *testing.T) {
	t.Parallel()
	const printed = 1e-8
	for _, c := range [][2]float64{{1e3, 372.755919}, {1e4, 453.035632}, {1e5, 584.149488}} {
		holds(t, "the boiling point", Point(c[0])+kelvin, c[1], printed)
	}
	for _, c := range [][2]float64{{300, 0.353658941e-2}, {500, 2.63889776}, {600, 12.3443146}} {
		holds(t, "the pressure", Pressure(c[0]-kelvin)/hectopascals, c[1], printed)
	}
}

// FR-051, FR-084 and FR-086: the acceptance figures.
func TestTheFiguresOfTheRequirements(t *testing.T) {
	t.Parallel()
	const hundredth, tenth = 0.005, 0.05
	percent, past := Share(400, 100)
	if percent != 80 || past {
		t.Errorf("400 g in 100 g is %v, %v", percent, past)
	}
	for _, c := range []struct {
		what              string
		got, want, within float64
	}{
		{"the rise", Rise(percent), 9.44, hundredth}, {"water at sea level", Point(SeaLevel), 99.97, hundredth}, {"the air at 2000 m", Air(2000), 795.01, hundredth},
		{"the end point", End(114, Air(2000)), 106.7, tenth}, {"the end at sea level", End(114, SeaLevel), 114, near},
	} {
		if math.Abs(c.got-c.want) > c.within {
			t.Errorf("%s is %v, want %v", c.what, c.got, c.want)
		}
	}
}

// FR-041 and FR-085: nothing is given beyond 90%, on both sides of it.
func TestTheMostSugar(t *testing.T) {
	t.Parallel()
	const most, hundredth = 19.27, 0.005
	for _, c := range []struct {
		sugar, water, percent float64
		past                  bool
	}{{900, 100, 90, false}, {901, 100, 90, true}, {5, 0, 90, true}, {0, 100, 0, false}, {0, 0, 0, false}} {
		if percent, past := Share(c.sugar, c.water); percent != c.percent || past != c.past {
			t.Errorf("%v in %v is %v, %v", c.sugar, c.water, percent, past)
		}
	}
	if math.Abs(Rise(95)-most) > hundredth {
		t.Errorf("beyond the most the rise is %v", Rise(95))
	}
	if Rise(0) != 0 || Rise(-1) != 0 || Rise(LeastSugar/2.) != Rise(LeastSugar)/2 {
		t.Errorf("below the least: %v %v", Rise(0), Rise(LeastSugar/2.))
	}
}

// The share of sugar found from the rise is the one the rise is of, at both ends too.
func TestTheRiseTheOtherWayRound(t *testing.T) {
	for _, percent := range []float64{5, 15, 50, 80, 89.9} {
		if got := Sweet(Rise(percent)); math.Abs(got-percent) > 1e-9 {
			t.Errorf("%g%% comes back as %g", percent, got)
		}
	}
	if low, high := Sweet(-1), Sweet(99); low > 1e-9 || math.Abs(high-MostSugar) > 1e-9 {
		t.Errorf("beyond the ends: %g and %g", low, high)
	}
}
