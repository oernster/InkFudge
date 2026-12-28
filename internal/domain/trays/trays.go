// Package trays is a slab cut into even pieces (REQUIREMENTS.md FR-089).
package trays

// Slab is what stands in a tray: its sides and its depth in centimetres, its mass in grams and how many
// rows and columns it is cut into.
type Slab struct {
	Long, Wide, Deep, Mass float64
	Rows, Columns          int
}

// Piece is one of the even pieces, with how many there are.
type Piece struct {
	Count            int
	Long, Wide, Deep float64
	Mass, Volume     float64
}

// Cut is the slab cut: each piece as large as the next, the width of the knife left out.
func (s Slab) Cut() Piece {
	rows, columns := max(s.Rows, 1), max(s.Columns, 1)
	p := Piece{Count: rows * columns, Long: s.Long / float64(columns), Wide: s.Wide / float64(rows), Deep: s.Deep}
	p.Mass, p.Volume = s.Mass/float64(p.Count), p.Long*p.Wide*p.Deep
	return p
}
