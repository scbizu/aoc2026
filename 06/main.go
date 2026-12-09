package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/magejiCoder/magejiAoc/grid"
	"github.com/magejiCoder/magejiAoc/input"
	"github.com/magejiCoder/magejiAoc/set"
)

func main() {
	p1()
	p2()
}

type light struct {
	bumbs map[string][]string
}

func (l light) link() map[string]*set.Set[string] {
	linked := make(map[string]*set.Set[string])
	for f, tos := range l.bumbs {
		for _, to := range tos {
			if _, ok := linked[f]; !ok {
				linked[f] = set.New(to)
			} else {
				linked[f].Add(to)
			}
			if _, ok := linked[to]; !ok {
				linked[to] = set.New(f)
			} else {
				linked[to].Add(f)
			}
		}
	}
	return linked
}

func peel(s map[string]*set.Set[string]) {
	if len(s) == 1 {
		return
	}
	var removed []string
	for origin, others := range s {
		if others.Size() < 4 {
			removed = append(removed, origin)
		}
	}
	for _, r := range removed {
		delete(s, r)
		for _, rm := range s {
			rm.Remove(r)
		}
	}
	peel(s)
}

func p1() {
	txt := input.NewTXTFile("input.txt")
	lt := light{
		bumbs: make(map[string][]string),
	}
	txt.ReadByLine(context.TODO(), func(line string) error {
		parts := strings.Split(line, "-")
		tos := strings.Split(parts[1], ",")
		lt.bumbs[parts[0]] = tos
		return nil
	})

	linked := lt.link()

	peel(linked)

	for bm := range linked {
		fmt.Fprintf(os.Stdout, "p1: %s\n", bm)
	}
}

func corners(m map[string]*set.Set[string]) []string {
	var cs []string
	for k, vs := range m {
		if vs.Size() == 2 {
			cs = append(cs, k)
		}
	}
	return cs
}

func bfs(m map[string]*set.Set[string], start string) map[string]int {
	cur := set.New(start)
	dist := make(map[string]int)
	for cur.Size() > 0 {
		n := set.New[string]()
		cur.Each(func(ci string) bool {
			next := m[ci]
			next.Each(func(ni string) bool {
				if _, ok := dist[ni]; !ok {
					dist[ni] = dist[ci] + 1
					n.Add(ni)
				}
				return true
			})
			return true
		})
		cur = n.Copy()
	}
	return dist
}

func locate(bumb string, d0, d1 map[string]int, w int) grid.Vec {
	return grid.Vec{
		X: (d0[bumb] - d1[bumb] + w) / 2,
		Y: (d0[bumb] + d1[bumb] - w) / 2,
	}
}

// calibrate 根据三个 已知的固定坐标 和 这些坐标的相对坐标 来确定坐标系和相应的变换，表达为一个变换函数 (Transformation)
// |- X = ax + by + e
// |-
// |- Y = cx + dy + f
// 代入 relatives 和 reals , 即可得到通用方程式
// Refers to [Affine Transformation](https://en.wikipedia.org/wiki/Affine_transformation) & [Cramer's Rule](https://en.wikipedia.org/wiki/Cramer%27s_rule)
func calibrate(
	relatives [3]grid.Vec,
	reals [3]grid.Vec,
) func(r grid.Vec) grid.Vec {
	u, v := relatives[1].Sub(relatives[0]), relatives[2].Sub(relatives[0])
	p, q := reals[1].Sub(reals[0]), reals[2].Sub(reals[0])
	a := p.X*v.Y - q.X*u.Y
	b := q.X*u.X - p.X*v.Y
	c := p.Y*v.Y - q.Y*u.Y
	d := q.Y*u.X - p.Y*v.X
	delta := u.X*v.Y - u.Y*v.X
	a, b, c, d = a/delta, b/delta, c/delta, d/delta
	e := reals[0].X - a*relatives[0].X - b*relatives[0].Y
	f := reals[0].Y - c*relatives[0].X - d*relatives[0].Y
	return func(r grid.Vec) grid.Vec {
		return grid.Vec{
			X: a*r.X + b*r.Y + e,
			Y: c*r.X + d*r.Y + f,
		}
	}
}

func p2() {
	txt := input.NewTXTFile("input.txt")
	lt := light{
		bumbs: make(map[string][]string),
	}
	txt.ReadByLine(context.TODO(), func(line string) error {
		parts := strings.Split(line, "-")
		tos := strings.Split(parts[1], ",")
		lt.bumbs[parts[0]] = tos
		return nil
	})
	linked := lt.link()
	corners := corners(linked)
	c0 := corners[0]
	c1 := corners[1]
	dist0 := bfs(linked, c0)
	for _, c := range corners[1:] {
		if dist0[c] < dist0[c1] {
			c1 = c
		}
	}
	w := dist0[c1]
	dist1 := bfs(linked, c1)

	a := locate("1", dist0, dist1, w)
	b := locate("2", dist0, dist1, w)
	c := locate("3", dist0, dist1, w)
	ra := grid.Vec{X: 47, Y: 30}
	rb := grid.Vec{X: 29, Y: 59}
	rc := grid.Vec{X: 56, Y: 35}

	r := calibrate([3]grid.Vec{
		a, b, c,
	}, [3]grid.Vec{
		ra, rb, rc,
	})

	y := r(locate("2026", dist0, dist1, w))

	fmt.Printf("p2: %d,%d\n", y.X, y.Y)
}
