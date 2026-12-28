package boiling

import "math"

// critical is the temperature above which water has no boiling point, in kelvin.
const critical = 647.096

// term is one of a sum: a number times the distance from the critical point to a power.
type term struct{ times, power float64 }

// The sums of the Supplementary Release on saturation properties of the International Association for the
// Properties of Water and Steam, SR1-86: the pressure, then the density of water and that of steam.
var (
	pressing = []term{{-7.85951783, 1}, {1.84408259, 1.5}, {-11.7866497, 3}, {22.6807411, 3.5}, {-15.9618719, 4}, {1.80122502, 7.5}}
	wet      = []term{{1.99274064, 1. / 3}, {1.09965342, 2. / 3}, {-0.510839303, 5. / 3}, {-1.75493479, 16. / 3}, {-45.5170352, 43. / 3}, {-6.74694450e5, 110. / 3}}
	steaming = []term{{-2.03150240, 2. / 6}, {-2.68302940, 4. / 6}, {-5.38626492, 8. / 6}, {-17.2991605, 18. / 6}, {-44.7586581, 37. / 6}, {-63.9201063, 71. / 6}}
)

func sum(of []term, x float64) (all float64) {
	for _, t := range of {
		all += t.times * math.Pow(x, t.power)
	}
	return all
}

// slope is the sum of the same terms, each worked out for its slope.
func slope(of []term, x float64) (all float64) {
	for _, t := range of {
		all += t.times * t.power * math.Pow(x, t.power-1)
	}
	return all
}

// latent is the heat it takes to turn water into steam at a temperature in °C, by the equation of Clapeyron.
// It is in units of the critical pressure and density, since only the ratio of two is ever used.
func latent(celsius float64) float64 {
	t := celsius + kelvin
	x := 1 - t/critical
	power := critical / t * sum(pressing, x)
	// The pressure's own slope by temperature, times the temperature.
	steep := -math.Exp(power) * (power + slope(pressing, x))
	return steep * (1/math.Exp(sum(steaming, x)) - 1/(1+sum(wet, x)))
}
