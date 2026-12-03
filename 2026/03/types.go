package _03

import (
	"strings"

	"github.com/maxcleme/adventofcode/grid"
)

type forest struct {
	g *grid.Grid[string]
}

func newForest(input string) forest {
	return forest{g: grid.New(strings.TrimSpace(input), func(r rune) string {
		return string(r)
	})}
}

func (f forest) squares() int {
	trees := f.g.Find(func(t *grid.Tile[string]) bool {
		return t.Value == "#"
	})
	c := 0
	for _, tree := range trees {
		c += topLeftNSquares(f, tree)
	}
	return c
}

func topLeftNSquares(f forest, tree *grid.Tile[string]) int {
	c := 0
	// Look for potential top right corner
	for x := tree.X + 1; x < f.g.Width(); x++ {
		p, ok := f.g.Get(x, tree.Y)
		if !ok || p.Value != "#" {
			continue
		}
		dist := x - tree.X
		// Check bottom left corner
		p, ok = f.g.Get(tree.X, tree.Y+dist)
		if !ok || p.Value != "#" {
			continue
		}
		// Check bottom right corner
		p, ok = f.g.Get(x, tree.Y+dist)
		if !ok || p.Value != "#" {
			continue
		}
		c++
	}
	return c
}

func (f forest) potentiallyRotatedSquares() int {
	trees := f.g.Find(func(t *grid.Tile[string]) bool {
		return t.Value == "#"
	})
	c := 0
	for _, tree := range trees {
		c += topLeftNSquares(f, tree)
		c += rotatedTopLeftNSquares(f, tree)
	}
	return c
}

func rotatedTopLeftNSquares(f forest, tree *grid.Tile[string]) int {
	c := 0
	// Look for potential rotated top right corner
	for y := tree.Y + 1; y < f.g.Height(); y++ {
		for x := tree.X + 1; x < f.g.Width(); x++ {
			p, ok := f.g.Get(x, y)
			if !ok || p.Value != "#" {
				continue
			}
			distX := x - tree.X
			distY := y - tree.Y

			// Check rotated bottom left corner
			bl, ok := f.g.Get(tree.X+-distY, tree.Y+distX)
			if !ok || bl.Value != "#" {
				continue
			}
			// Check rotated bottom right corner
			p, ok = f.g.Get(bl.X+distX, bl.Y+distY)
			if !ok || p.Value != "#" {
				continue
			}
			c++
		}
	}
	return c
}
