package main

import (
	"context"
	"fmt"
	"os"

	"github.com/magejiCoder/magejiAoc/grid"
	"github.com/magejiCoder/magejiAoc/input"
)

func main() {
	p1()
	p2()
}

type ruleKind int

const (
	ruleRel     ruleKind = iota // sl = a + dv
	ruleMid                     // sl = (a + b) / 2
	ruleReflect                 // sl = 2*a - b
)

type rule struct {
	kind ruleKind
	a, b string
	dv   grid.Vec
}

type middle struct {
	mid, l1, l2 string
}

type location struct {
	reals   map[string]grid.Vec
	rules   map[string][]rule
	middles []middle
	parent  map[string]string
	offset  map[string]grid.Vec
}

func newLoc() *location {
	return &location{
		reals:  make(map[string]grid.Vec),
		rules:  make(map[string][]rule),
		parent: make(map[string]string),
		offset: make(map[string]grid.Vec),
	}
}

func (l *location) addRel(tl, fl string, dv grid.Vec) {
	l.rules[tl] = append(l.rules[tl], rule{kind: ruleRel, a: fl, dv: dv})
	l.rules[fl] = append(l.rules[fl], rule{kind: ruleRel, a: tl, dv: grid.Vec{X: -dv.X, Y: -dv.Y}})
}

func (l *location) find(v string) (string, grid.Vec) {
	p, ok := l.parent[v]
	if !ok {
		l.parent[v] = v
		return v, grid.Vec{}
	}
	if p == v {
		return v, grid.Vec{}
	}
	r, po := l.find(p)
	o := l.offset[v]
	l.parent[v] = r
	l.offset[v] = po.Add(o)
	return r, l.offset[v]
}

// union 记录 a = b + dv
func (l *location) union(a, b string, dv grid.Vec) bool {
	ra, oa := l.find(a)
	rb, ob := l.find(b)
	if ra == rb {
		return false
	}
	l.parent[ra] = rb
	l.offset[ra] = grid.Vec{X: ob.X + dv.X - oa.X, Y: ob.Y + dv.Y - oa.Y}
	return true
}

func (l *location) parse(s string) {
	var loc string
	var x, y int
	if _, err := fmt.Sscanf(s, "%s is at %d,%d", &loc, &x, &y); err == nil {
		l.reals[loc] = grid.Vec{X: x, Y: y}
		return
	}

	var fl, tl string
	var dx, dy int
	if _, err := fmt.Sscanf(s, "%s is %d,%d from %s", &tl, &dx, &dy, &fl); err == nil {
		dv := grid.Vec{X: dx, Y: dy}
		l.addRel(tl, fl, dv)
		l.union(tl, fl, dv)
		return
	}

	var mid, l1, l2 string
	if _, err := fmt.Sscanf(s, "%s is between %s and %s", &mid, &l1, &l2); err == nil {
		l.middles = append(l.middles, middle{mid: mid, l1: l1, l2: l2})
		l.rules[mid] = append(l.rules[mid], rule{kind: ruleMid, a: l1, b: l2})
		l.rules[l1] = append(l.rules[l1], rule{kind: ruleReflect, a: mid, b: l2})
		l.rules[l2] = append(l.rules[l2], rule{kind: ruleReflect, a: mid, b: l1})
		return
	}
}

// simplify 从重叠的 between 约束中推导出隐含的相对偏移边，供单点 dfs 使用
func (l *location) simplify() {
	type pair struct{ u, v string }
	type rec struct {
		name string
		off  grid.Vec
	}
	for changed := true; changed; {
		changed = false
		byEnds := make(map[pair]rec)
		byMidEnd := make(map[pair]rec)

		for _, m := range l.middles {
			rm, om := l.find(m.mid)
			r1, o1 := l.find(m.l1)
			r2, o2 := l.find(m.l2)

			switch {
			case r1 == r2:
				sx, sy := o1.X+o2.X, o1.Y+o2.Y
				if sx%2 == 0 && sy%2 == 0 && l.union(m.mid, r1, grid.Vec{X: sx / 2, Y: sy / 2}) {
					l.addRel(m.mid, r1, grid.Vec{X: sx / 2, Y: sy / 2})
					changed = true
				}
			case rm == r1:
				dv := grid.Vec{X: 2*om.X - o1.X, Y: 2*om.Y - o1.Y}
				if l.union(m.l2, rm, dv) {
					l.addRel(m.l2, rm, dv)
					changed = true
				}
			case rm == r2:
				dv := grid.Vec{X: 2*om.X - o2.X, Y: 2*om.Y - o2.Y}
				if l.union(m.l1, rm, dv) {
					l.addRel(m.l1, rm, dv)
					changed = true
				}
			default:
				ek := pair{r1, r2}
				if r1 > r2 {
					ek = pair{r2, r1}
				}
				sum := o1.Add(o2)
				if prev, ok := byEnds[ek]; ok {
					dx, dy := sum.X-prev.off.X, sum.Y-prev.off.Y
					if dx%2 == 0 && dy%2 == 0 && l.union(m.mid, prev.name, grid.Vec{X: dx / 2, Y: dy / 2}) {
						l.addRel(m.mid, prev.name, grid.Vec{X: dx / 2, Y: dy / 2})
						changed = true
					}
				} else {
					byEnds[ek] = rec{m.mid, sum}
				}

				for _, side := range []struct {
					er    string
					eo    grid.Vec
					other string
				}{{r1, o1, m.l2}, {r2, o2, m.l1}} {
					mk := pair{rm, side.er}
					ref := grid.Vec{X: 2*om.X - side.eo.X, Y: 2*om.Y - side.eo.Y}
					if prev, ok := byMidEnd[mk]; ok {
						dv := grid.Vec{X: ref.X - prev.off.X, Y: ref.Y - prev.off.Y}
						if l.union(side.other, prev.name, dv) {
							l.addRel(side.other, prev.name, dv)
							changed = true
						}
					} else {
						byMidEnd[mk] = rec{side.other, ref}
					}
				}
			}
		}
	}
}

func (l *location) dfs(sl string) grid.Vec {
	v, ok := l.solve(sl, make(map[string]bool))
	if !ok {
		panic("cannot solve: " + sl)
	}
	return v
}

func (l *location) solve(sl string, visiting map[string]bool) (grid.Vec, bool) {
	if v, ok := l.reals[sl]; ok {
		return v, true
	}
	if visiting[sl] {
		return grid.Vec{}, false
	}
	visiting[sl] = true
	defer delete(visiting, sl)

	for _, r := range l.rules[sl] {
		switch r.kind {
		case ruleRel:
			if v, ok := l.solve(r.a, visiting); ok {
				res := v.Add(r.dv)
				l.reals[sl] = res
				return res, true
			}
		case ruleMid:
			v1, ok1 := l.solve(r.a, visiting)
			if !ok1 {
				continue
			}
			v2, ok2 := l.solve(r.b, visiting)
			if !ok2 || (v1.X+v2.X)%2 != 0 || (v1.Y+v2.Y)%2 != 0 {
				continue
			}
			res := grid.Vec{X: (v1.X + v2.X) / 2, Y: (v1.Y + v2.Y) / 2}
			l.reals[sl] = res
			return res, true
		case ruleReflect:
			va, ok1 := l.solve(r.a, visiting)
			if !ok1 {
				continue
			}
			vb, ok2 := l.solve(r.b, visiting)
			if !ok2 {
				continue
			}
			res := grid.Vec{X: 2*va.X - vb.X, Y: 2*va.Y - vb.Y}
			l.reals[sl] = res
			return res, true
		}
	}
	return grid.Vec{}, false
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
	lcs.simplify()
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
	lcs.simplify()
	x := lcs.x()
	fmt.Fprintf(os.Stdout, "p2: %d,%d\n", x.X, x.Y)
}
