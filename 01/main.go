package main

import (
	"context"
	"fmt"
	"os"
	"slices"

	"github.com/magejiCoder/magejiAoc/input"
)

func main() {
	p1()
	p2()
}

func p1() {
	txt := input.NewTXTFile("input.txt")
	sc := make(map[int]int)
	txt.ReadByLine(context.Background(), func(line string) error {
		i := input.Atoi(line)
		if _, ok := sc[i]; ok {
			sc[i]++
		} else {
			sc[i] = 1
		}
		return nil
	})
	var s []int
	for k := range sc {
		s = append(s, k)
	}
	// DESC
	slices.SortFunc(s, func(a, b int) int {
		return sc[b] - sc[a]
	})
	fmt.Fprintf(os.Stdout, "p1: [%v]:%d\n", s[:3], s[0]*s[1]*s[2])
}

func p2() {
	txt := input.NewTXTFile("input.txt")
	sc := make(map[int]int)
	txt.ReadByLine(context.Background(), func(line string) error {
		i := input.Atoi(line)
		if _, ok := sc[i]; ok {
			sc[i]++
		} else {
			sc[i] = 1
		}
		return nil
	})
	var s []int
	for k := range sc {
		s = append(s, k)
	}
	// ASC
	slices.SortFunc(s, func(a, b int) int {
		return sc[a] - sc[b]
	})
	fmt.Fprintf(os.Stdout, "p2: [%v]:%d\n", s[:3], s[0]*s[1]*s[2])
}
