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

type board struct {
	cells grid.VecMatrix[*cell]
	m     grid.VecMatrix[byte]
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

func readBoard() board {
	m := grid.NewVecMatrix[byte]()
	err := input.NewTXTFile("input.txt").ReadByLineEx(context.TODO(), func(y int, line string) error {
		for x := range len(line) {
			m.Add(grid.Vec{X: x, Y: y}, line[x])
		}
		return nil
	})
	if err != nil {
		panic(err)
	}
	return board{m: m}
}

func p1() {
	bd := readBoard()
	for len(bd.fill()) > 0 {
		bd.fill()
	}
	// bd.m.Print(os.Stdout, "%c")
	fmt.Fprintf(os.Stdout, "p1: %d\n", bd.print())
}

// 边按上、右、下、左排列，0 表示未知，1 表示连接，-1 表示禁止。
var directions = [4]grid.Vec{{Y: -1}, {X: 1}, {Y: 1}, {X: -1}}

var tiles = map[byte][4]int8{
	'F': {-1, 1, 1, -1},
	'7': {-1, -1, 1, 1},
	'L': {1, 1, -1, -1},
	'J': {1, -1, -1, 1},
	'-': {-1, 1, -1, 1},
	'|': {1, -1, 1, -1},
}

type cell struct {
	edge [4]int8
	end  grid.Vec // 路径另一端
	size int      // 路径长度，仅在端点维护
}

func (c *cell) counts() (linked, unknown int) {
	for _, e := range c.edge {
		switch e {
		case 1:
			linked++
		case 0:
			unknown++
		}
	}
	return
}

func (b *board) fillEdge(v grid.Vec, d int, value int8) {
	a := b.cells[v]
	if a.edge[d] != 0 {
		return
	}
	w := v.Add(directions[d])
	neighbor := b.cells[w]
	a.edge[d], neighbor.edge[(d+2)%4] = value, value
	if value == -1 {
		return
	}

	p, q := a.end, neighbor.end
	if p == w {
		return // 已闭环，无需合并路径
	}
	size := a.size + neighbor.size
	b.cells[p].end, b.cells[q].end = q, p
	b.cells[p].size, b.cells[q].size = size, size

	// 未覆盖全盘时，禁止两端通过未决边提前闭环。
	if size < len(b.cells) {
		for k, step := range directions {
			if p.Add(step) == q && b.cells[p].edge[k] == 0 {
				b.cells[p].edge[k], b.cells[q].edge[(k+2)%4] = -1, -1
			}
		}
	}
}

func (b *board) propagate() error {
	// 只存能经过的格子，障碍和越界都查不到邻居。
	b.cells = grid.NewVecMatrix[*cell]()
	var prefilled []grid.Vec
	b.m.ForEach(func(v grid.Vec, ch byte) {
		if ch == '#' {
			return
		}
		b.cells.Add(v, &cell{end: v, size: 1})
		if ch != '.' {
			prefilled = append(prefilled, v)
		}
	})
	b.cells.ForEach(func(v grid.Vec, c *cell) {
		for d, step := range directions {
			if b.cells[v.Add(step)] == nil {
				c.edge[d] = -1
			}
		}
	})

	for _, v := range prefilled {
		pattern := tiles[b.m[v]]
		for d, value := range pattern {
			b.fillEdge(v, d, value)
		}
		if b.cells[v].edge != pattern {
			return fmt.Errorf("conflicting tile at %v", v)
		}
	}

	// 每格恰好连两条边，反复推到没有变化。
	for changed := true; changed; {
		changed = false
		for v, c := range b.cells {
			linked, unknown := c.counts()
			var fill int8
			switch {
			case linked > 2 || linked+unknown < 2:
				return fmt.Errorf("no solution at %v", v)
			case unknown == 0:
				continue
			case linked == 2:
				fill = -1
			case linked+unknown == 2:
				fill = 1
			default:
				continue
			}
			for d := range c.edge {
				if c.edge[d] == 0 {
					b.fillEdge(v, d, fill)
					changed = true
				}
			}
		}
	}

	for v, c := range b.cells {
		if _, unknown := c.counts(); unknown > 0 {
			return fmt.Errorf("undetermined cell at %v", v)
		}
		for ch, pattern := range tiles {
			if c.edge == pattern {
				b.m.Add(v, ch)
				break
			}
		}
	}
	return nil
}

func p2() {
	bd := readBoard()
	if err := bd.propagate(); err != nil {
		panic(err)
	}
	fmt.Fprintf(os.Stdout, "p2: %d\n", bd.print())
}
