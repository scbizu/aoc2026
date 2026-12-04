package main

import (
	"context"
	"fmt"
	"os"

	"github.com/magejiCoder/magejiAoc/grid"
	"github.com/magejiCoder/magejiAoc/input"
	"github.com/magejiCoder/magejiAoc/set"
)

func main() {
	p1()
	p2()
}

type sqr struct {
	anchor grid.Vec
	l      int
}

// countSquares always iterate af with the right-down direction
func countSquares(trees []grid.Vec) int {
	s := set.New(trees...)
	var total int
	for i := 0; i < len(trees); i++ {
		for j := i + 1; j < len(trees); j++ {
			sub := trees[j].Sub(trees[i])
			if sub.Y == 0 {
				ok1 := s.Has(trees[i].Add(grid.Vec{
					X: 0,
					Y: sub.X,
				}))
				ok2 := s.Has(trees[i].Add(grid.Vec{
					X: sub.X,
					Y: sub.X,
				}))
				if ok1 && ok2 {
					total += 1
				}
			}
		}
		// fmt.Printf("on (%d,%d): total: %d\n", trees[i].X, trees[i].Y, total)
	}
	return total
}

func countSquare2(trees []grid.Vec) int {
	s := set.New(trees...)
	var total int
	for i := 0; i < len(trees); i++ {
		for j := i + 1; j < len(trees); j++ {
			sub := trees[j].Sub(trees[i])
			if sub.X >= 0 && sub.Y > 0 {
				v := grid.Vec{
					X: -sub.Y,
					Y: sub.X,
				}
				r := sub.Add(v)
				if s.Has(trees[i].Add(v), trees[i].Add(r)) {
					total += 1
				}
			}
			// fmt.Printf("on (%d,%d): total: %d\n", trees[i].X, trees[i].Y, total)
		}
	}
	return total
}

func p1() {
	txt := input.NewTXTFile("input.txt")
	var trees []grid.Vec
	txt.ReadByLineEx(context.Background(), func(y int, line string) error {
		for x, c := range line {
			v := grid.Vec{
				X: x,
				Y: y,
			}
			if c == '#' {
				trees = append(trees, v)
			}
		}
		return nil
	})
	total := countSquares(trees)
	fmt.Fprintf(os.Stdout, "p1: %d\n", total)
}

func p2() {
	txt := input.NewTXTFile("input.txt")
	var trees []grid.Vec
	txt.ReadByLineEx(context.Background(), func(y int, line string) error {
		for x, c := range line {
			v := grid.Vec{
				X: x,
				Y: y,
			}
			if c == '#' {
				trees = append(trees, v)
			}
		}
		return nil
	})
	total := countSquare2(trees)
	fmt.Fprintf(os.Stdout, "p2: %d\n", total)
}
