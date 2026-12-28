package trays

import "testing"

// FR-089: 20 cm by 20 cm in 8 by 8 and 800 g.
func TestCut(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		of   Slab
		want Piece
	}{
		{Slab{Long: 20, Wide: 20, Deep: 2, Mass: 800, Rows: 8, Columns: 8}, Piece{Count: 64, Long: 2.5, Wide: 2.5, Deep: 2, Mass: 12.5, Volume: 12.5}},
		{Slab{Long: 30, Wide: 20, Deep: 1.5, Mass: 900, Rows: 4, Columns: 5}, Piece{Count: 20, Long: 6, Wide: 5, Deep: 1.5, Mass: 45, Volume: 45}},
		{Slab{Long: 10, Wide: 10, Deep: 1, Mass: 50}, Piece{Count: 1, Long: 10, Wide: 10, Deep: 1, Mass: 50, Volume: 100}},
	} {
		if got := c.of.Cut(); got != c.want {
			t.Errorf("%+v is cut into %+v", c.of, got)
		}
	}
}
