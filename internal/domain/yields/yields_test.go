package yields

import "testing"

// FR-087 and FR-088, on both sides of as much as went in.
func TestOf(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		before, after float64
		want          Yield
		has           bool
	}{
		{1000, 780, Yield{Share: 78, Lost: 220}, true}, {1000, 1000, Yield{Share: 100}, true}, {1000, 1001, Yield{}, false}, {0, 0, Yield{}, false}, {500, 0, Yield{Lost: 500}, true},
	} {
		if got, has := Of(c.before, c.after); got != c.want || has != c.has {
			t.Errorf("%v to %v is %+v, %v", c.before, c.after, got, has)
		}
	}
}
