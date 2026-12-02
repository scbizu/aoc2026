package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/magejiCoder/magejiAoc/input"
)

func main() {
	p1()
	p2()
}

const template string = "roygbv"

func resort(prog string) string {
	start := byte('r')
	s := strings.Builder{}
	for i := 6; i > 0; i-- {
		next := t(start, i)
		for _, c := range prog {
			if byte(c) == next {
				s.WriteByte(next)
			}
		}
	}
	return s.String()
}

func t(f byte, d int) byte {
	if d == 6 {
		return f
	}
	return byte(template[(strings.Index(template, string(f))+d)%6])
}

func d(f, t byte) int {
	if f == t {
		return 6
	}
	dt := strings.Index(template, string(t)) - strings.Index(template, string(f))
	if dt > 0 {
		return dt
	}
	return 6 + dt
}

type waypoint struct {
	current byte
	total   int
}

func run(w waypoint, prog string) int {
	for _, c := range prog {
		w = w.run(byte(c))
	}
	return w.total
}

func (w waypoint) run(next byte) waypoint {
	total := w.total
	// fmt.Printf("%c -> %c: %d\n", w.current, next, d(w.current, next))
	total += d(w.current, next)
	return waypoint{
		current: next,
		total:   total,
	}
}

func p1() {
	txt := input.NewTXTFile("input.txt")
	var total int
	txt.ReadByLine(context.Background(), func(line string) error {
		if line == "" {
			return nil
		}
		total += run(waypoint{
			current: 'r',
			total:   0,
		}, line)
		return nil
	})
	fmt.Fprintf(os.Stdout, "p1: %d\n", total)
}

func p2() {
	txt := input.NewTXTFile("input.txt")
	var total int
	txt.ReadByLine(context.Background(), func(line string) error {
		if line == "" {
			return nil
		}
		line = resort(line)
		// fmt.Printf("resorted: %s\n", line)
		total += run(waypoint{
			current: 'r',
			total:   0,
		}, line)
		return nil
	})
	fmt.Fprintf(os.Stdout, "p2: %d\n", total)
}
