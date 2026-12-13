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
}

type board struct {
	m grid.VecMatrix[byte]
}

func (b board) invalid(v grid.Vec) bool {
	return v.X < 0 || v.Y < 0 || v.X >= b.m.Cols() || v.Y >= b.m.Rows()
}

func (b board) getValue(vc grid.Vec) byte {
	if b.invalid(vc) {
		return '#'
	}
	return b.m[vc]
}

func fill(l, r, u, d byte) byte {
	// -
	// L: -,L,F ; R: -,7,J
	lst := set.New[byte]('-', 'L', 'F')
	rlst := set.New[byte]('|', '7', 'J', '#')
	rst := set.New[byte]('-', '7', 'J')
	rrst := set.New[byte]('|', 'F', 'L', '#')
	ust := set.New[byte]('|', 'F', '7')
	rust := set.New[byte]('-', 'J', 'L', '#')
	dst := set.New[byte]('|', 'L', 'J')
	rdst := set.New[byte]('-', 'F', '7', '#')
	// -
	if lst.Has(l) && rst.Has(r) {
		return '-'
	}
	if rust.Has(u) && rdst.Has(d) {
		return '-'
	}
	// |
	if ust.Has(u) && dst.Has(d) {
		return '|'
	}
	if rlst.Has(l) && rrst.Has(r) {
		return '|'
	}
	// L
	if ust.Has(u) && rst.Has(r) {
		return 'L'
	}
	if rdst.Has(d) && rlst.Has(l) {
		return 'L'
	}
	// F
	if dst.Has(d) && rst.Has(r) {
		return 'F'
	}
	if rust.Has(u) && rlst.Has(l) {
		return 'F'
	}
	// J
	if ust.Has(u) && lst.Has(l) {
		return 'J'
	}
	if rdst.Has(d) && rrst.Has(r) {
		return 'J'
	}
	// 7
	if lst.Has(l) && dst.Has(d) {
		return '7'
	}
	if rust.Has(u) && rrst.Has(r) {
		return '7'
	}
	return '.'
}

func (b *board) fill() []grid.Vec {
	var res []grid.Vec
	b.m.ForEach(func(v grid.Vec, c0 byte) {
		if c0 != '.' {
			return
		}
		left := v.Add(grid.Vec{
			X: -1,
			Y: 0,
		})
		right := v.Add(grid.Vec{
			X: 1,
			Y: 0,
		})
		up := v.Add(
			grid.Vec{
				X: 0,
				Y: -1,
			},
		)
		down := v.Add(grid.Vec{
			X: 0,
			Y: 1,
		})
		// fmt.Printf("v: %v, c0: %c\n", v, c0)
		// fmt.Printf("l,r,u,d: %c,%c,%c,%c\n", b.getValue(left), b.getValue(right), b.getValue(up), b.getValue(down))
		c := fill(b.getValue(left), b.getValue(right), b.getValue(up), b.getValue(down))
		if c != '.' {
			// fmt.Printf("v: %v, c: %c\n", v, c)
			res = append(res, v)
			b.m.Add(v, c)
		}
	})
	return res
}

func (b *board) print() int {
	cost := map[byte]int{'|': 2, '-': 3, 'F': 5, '7': 7, 'L': 11, 'J': 13}
	total := 0
	b.m.ForEach(func(v grid.Vec, c byte) {
		if base, ok := cost[c]; ok {
			total += base * (1 + v.Y + v.X*1000)
		}
	})
	return total
}

func p1() {
	txt := input.NewTXTFile("input.txt")
	m := grid.NewVecMatrix[byte]()
	txt.ReadByLineEx(context.TODO(), func(y int, line string) error {
		for x, c := range line {
			m.Add(grid.Vec{
				X: x,
				Y: y,
			}, byte(c))
		}
		return nil
	})
	bd := &board{
		m: m,
	}
	for len(bd.fill()) > 0 {
		bd.fill()
	}
	// bd.m.Print(os.Stdout, "%c")
	fmt.Fprintf(os.Stdout, "p1: %d\n", bd.print())
}
