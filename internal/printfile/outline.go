package printfile

import "math"

// maxOutlinePoints is the most points one object's outline keeps. PrusaSlicer
// writes the outline of a detailed part in hundreds of points, and a map of
// the bed a few centimetres across draws no more than this.
const maxOutlinePoints = 64

// simplifyTolerance is how far, as a share of the outline's own size, a point
// may lie off the line between its neighbours and still be dropped.
const simplifyTolerance = 0.005

// simplifyOutline keeps the shape of an outline in at most maxOutlinePoints
// points. It drops the points that lie closest to the line between their
// neighbours first (Ramer, Douglas and Peucker), and if the outline still has
// too many, it keeps an even spread of what is left.
func simplifyOutline(outline []Point) []Point {
	if len(outline) <= maxOutlinePoints {
		return outline
	}

	minX, minY, maxX, maxY := outline[0].X, outline[0].Y, outline[0].X, outline[0].Y
	for _, point := range outline[1:] {
		minX, maxX = math.Min(minX, point.X), math.Max(maxX, point.X)
		minY, maxY = math.Min(minY, point.Y), math.Max(maxY, point.Y)
	}

	tolerance := math.Hypot(maxX-minX, maxY-minY) * simplifyTolerance

	kept := make([]bool, len(outline))
	kept[0], kept[len(outline)-1] = true, true

	// An explicit stack, so an outline of any length costs no recursion.
	type span struct{ from, to int }

	stack := []span{{0, len(outline) - 1}}
	for len(stack) > 0 {
		next := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		far, farthest := -1, tolerance

		for at := next.from + 1; at < next.to; at++ {
			if gap := distanceToLine(outline[at], outline[next.from], outline[next.to]); gap > farthest {
				far, farthest = at, gap
			}
		}

		if far >= 0 {
			kept[far] = true
			stack = append(stack, span{next.from, far}, span{far, next.to})
		}
	}

	out := make([]Point, 0, maxOutlinePoints)
	for at, point := range outline {
		if kept[at] {
			out = append(out, point)
		}
	}

	if len(out) <= maxOutlinePoints {
		return out
	}

	spread := make([]Point, maxOutlinePoints)
	for at := range spread {
		spread[at] = out[at*len(out)/maxOutlinePoints]
	}

	return spread
}

// distanceToLine is how far point lies from the line through a and b, or from
// a when the two are one point.
func distanceToLine(point, a, b Point) float64 {
	dx, dy := b.X-a.X, b.Y-a.Y

	length := math.Hypot(dx, dy)
	if length == 0 {
		return math.Hypot(point.X-a.X, point.Y-a.Y)
	}

	return math.Abs(dy*point.X-dx*point.Y+b.X*a.Y-b.Y*a.X) / length
}
