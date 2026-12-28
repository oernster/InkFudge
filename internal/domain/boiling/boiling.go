// Package boiling is where water and a syrup boil: by the sugar in it, by the pressure of the air and by the
// height above the sea (REQUIREMENTS.md FR-041, FR-051, FR-084 to FR-086).
package boiling

import "math"

// The units.
const (
	kelvin       = 273.15
	hundred      = 100
	hectopascals = 1e4 // in a megapascal, the unit of the formulation for water
	ten          = 10
)

// SeaLevel is the pressure of a standard day at the sea, in hectopascals.
const SeaLevel = 1013.25

// MostSugar is the greatest share of sugar that was measured, in percent by weight; LeastSugar the smallest
// that the table begins with.
const (
	MostSugar  = 90
	LeastSugar = 15
)

// Share is how much of a syrup is sugar, in percent by weight; 0 where there is nothing. It never goes
// beyond MostSugar: past says that it would (FR-085).
func Share(sugar, water float64) (percent float64, past bool) {
	if sugar <= 0 {
		return 0, false
	}
	percent = hundred * sugar / (sugar + water)
	return min(percent, MostSugar), percent > MostSugar
}

// rise is the equation of National Bureau of Standards, Circular C440, for the logarithm of the rise, from
// the third power down.
var rise = [...]float64{2.6157e-6, -4.0185e-4, 4.2567e-2, -1.1979}

// Rise is how far above water a syrup boils at sea level, in °C, by its share of sugar. Below the least of
// the table it goes evenly down to none at none.
func Rise(percent float64) float64 {
	if percent < LeastSugar {
		return Rise(LeastSugar) * max(percent, 0) / LeastSugar
	}
	percent = min(percent, MostSugar)
	var power float64
	for _, c := range rise {
		power = power*percent + c
	}
	return math.Pow(ten, power)
}

// saturated are the coefficients of the line between water and steam in the Industrial Formulation 1997 of
// the International Association for the Properties of Water and Steam, region 4.
var saturated = [...]float64{
	1167.0521452767, -724213.16703206, -17.073846940092, 12020.82470247, -3232555.0322333,
	14.91510861353, -4823.2657361591, 405113.40542057, -0.23855557567849, 650.17534844798,
}

// Sweet is the share of sugar of a syrup that boils so far above water at sea level: Rise the other way round,
// from none up to MostSugar.
func Sweet(above float64) float64 {
	low, high := 0.0, float64(MostSugar)
	for range halvings {
		if middle := (low + high) / 2; Rise(middle) < above {
			low = middle
		} else {
			high = middle
		}
	}
	return (low + high) / 2
}

// halvings bring a share as near as a float64 can.
const halvings = 60

// Point is where water boils under a pressure in hectopascals, in °C.
func Point(pressure float64) float64 {
	n := saturated
	b := math.Sqrt(math.Sqrt(pressure / hectopascals))
	e := b*b + n[2]*b + n[5]
	f := n[0]*b*b + n[3]*b + n[6]
	g := n[1]*b*b + n[4]*b + n[7]
	d := 2 * g / (-f - math.Sqrt(f*f-4*e*g))
	return (n[9]+d-math.Sqrt((n[9]+d)*(n[9]+d)-4*(n[8]+n[9]*d)))/2 - kelvin
}

// Pressure is that under which water boils at a temperature in °C, in hectopascals.
func Pressure(celsius float64) float64 {
	n := saturated
	t := celsius + kelvin
	t += n[8] / (t - n[9])
	a := t*t + n[0]*t + n[1]
	b := n[2]*t*t + n[3]*t + n[4]
	c := n[5]*t*t + n[6]*t + n[7]
	p := 2 * c / (-b + math.Sqrt(b*b-4*a*c))
	return hectopascals * p * p * p * p
}

// The U.S. Standard Atmosphere, 1976, in its lowest layer.
const (
	earth     = 6_356_766.0 // metres, the radius it takes
	warmth    = 288.15      // kelvin at the sea
	lapse     = 0.0065      // kelvin a metre
	gravity   = 9.80665
	airWeighs = 0.0289644 // kilograms a mole
	gas       = 8.31432
)

const airPower = gravity * airWeighs / (gas * lapse)

// Air is the pressure at a height above the sea in metres on a standard day, in hectopascals.
func Air(height float64) float64 {
	raised := earth * height / (earth + height)
	return SeaLevel * math.Pow(1-lapse*raised/warmth, airPower)
}

// Height is where the air of a standard day has a pressure, in metres.
func Height(pressure float64) float64 {
	raised := warmth / lapse * (1 - math.Pow(pressure/SeaLevel, 1/airPower))
	return earth * raised / (earth - raised)
}

// End is the end point of a syrup under a pressure where a recipe names one at sea level, both in °C. The
// rise above water shrinks with the pressure as equation 110 of the Circular gives it.
func End(atSea, pressure float64) float64 {
	from, to := Point(SeaLevel), Point(pressure)
	return to + (atSea-from)*Shrunk(from, to)
}

// Shrunk is how much of a rise is left where water boils at to rather than at from, in °C.
func Shrunk(from, to float64) float64 {
	t := (to + kelvin) / (from + kelvin)
	return t * t * latent(from) / latent(to)
}
