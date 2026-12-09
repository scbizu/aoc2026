package main

import (
	"context"
	"fmt"
	"os"

	"github.com/magejiCoder/magejiAoc/grid"
	"github.com/magejiCoder/magejiAoc/input"
)

func main() {
	// p1()
	p2()
}

type rel struct {
	fl string
	dv grid.Vec
}

func (r rel) toReal() func(grid.Vec) grid.Vec {
	return func(v grid.Vec) grid.Vec {
		return v.Add(r.dv)
	}
}

type middle struct {
	l1, l2 string
}

func (m middle) toReal() func(grid.Vec, grid.Vec) grid.Vec {
	return func(v1, v2 grid.Vec) grid.Vec {
		return grid.Vec{
			X: (v1.X + v2.X) / 2,
			Y: (v1.Y + v2.Y) / 2,
		}
	}
}

type location struct {
	relatives map[string][]rel
	reals     map[string]grid.Vec
	middles   map[string]middle
}

func newLoc() *location {
	return &location{
		relatives: make(map[string][]rel),
		reals:     make(map[string]grid.Vec),
		middles:   make(map[string]middle),
	}
}

func (l *location) parse(s string) {
	var loc string
	var x, y int
	_, err := fmt.Sscanf(s, "%s is at %d,%d", &loc, &x, &y)
	if err == nil {
		l.reals[loc] = grid.Vec{
			X: x,
			Y: y,
		}
		return
	}

	var fl, tl string
	var dx, dy int
	_, err = fmt.Sscanf(s, "%s is %d,%d from %s", &tl, &dx, &dy, &fl)
	if err == nil {
		l.relatives[tl] = append(l.relatives[tl], rel{
			fl: fl,
			dv: grid.Vec{
				X: dx,
				Y: dy,
			},
		})
		return
	}
	var l1, l2, l3 string
	_, err = fmt.Sscanf(s, "%s is between %s and %s", &l1, &l2, &l3)
	if err == nil {
		l.middles[l1] = middle{
			l1: l2,
			l2: l3,
		}
		return
	}
}

func (l *location) dfs(sl string) grid.Vec {
	fmt.Printf("start: %s\n", sl)
	if _, ok := l.reals[sl]; !ok {
		if rl, ok := l.relatives[sl]; ok {
			if len(rl) == 1 {
				fmt.Printf("relative: %s\n", rl[0].fl)
				return rl[0].toReal()(l.dfs(rl[0].fl))
			}
		}

		if md, ok := l.middles[sl]; ok {
			fmt.Printf("middle: %s,%s\n", md.l1, md.l2)
			return md.toReal()(l.dfs(md.l1), l.dfs(md.l2))
		}
		panic("others")
	}
	return l.reals[sl]
}

func (l *location) shovel() grid.Vec {
	const sv = "SHOVEL"
	return l.dfs(sv)
}

func (l *location) x() grid.Vec {
	const sv = "X"
	return l.dfs(sv)
}

func p1() {
	txt := input.NewTXTFile("input.txt")
	lcs := newLoc()
	txt.ReadByLine(context.TODO(), func(line string) error {
		lcs.parse(line)
		return nil
	})
	// fmt.Printf("lc: %v\n", lcs)
	sv := lcs.shovel()
	fmt.Fprintf(os.Stdout, "p1: %d,%d\n", sv.X, sv.Y)
}

func p2() {
	txt := input.NewTXTFile("input.txt")
	lcs := newLoc()
	txt.ReadByLine(context.TODO(), func(line string) error {
		lcs.parse(line)
		return nil
	})
	sv := lcs.x()
	// fmt.Printf("%v\n",)
	fmt.Fprintf(os.Stdout, "p2: %d,%d\n", sv.X, sv.Y)
}
