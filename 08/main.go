package main

import (
	"context"
	"fmt"
	"math"
	"os"
	"strings"

	"github.com/magejiCoder/magejiAoc/input"
)

func main() {
	p1()
	p2()
}

type word struct {
	seed   string
	start  int
	length int
}

func parse(lines []string) word {
	w := word{}
	for i, line := range lines {
		switch i {
		case 0:
			w.seed = strings.TrimPrefix(line, "Seed: ")
		case 1:
			w.start = input.Atoi(strings.TrimPrefix(line, "Password start: "))
		case 2:
			w.length = input.Atoi(strings.TrimPrefix(line, "Password length: "))
		default:
			panic("bad index")
		}
	}
	return w
}

func reverse(s string) string {
	rs := strings.Builder{}
	for i := len(s) - 1; i >= 0; i-- {
		rs.WriteByte(s[i])
	}
	return rs.String()
}

func (w word) growCut() string {
	s := w.seed
	var step int
	var cursor int
	for len(s) < w.start+w.length {
		step++
		s += reverse(s[cursor : cursor+step])
		cursor++
		// fmt.Printf("step: %d, ns: %s\n", step, s)
	}
	return s[w.start-1 : w.start+w.length-1]
}

func (w word) round(i int) int {
	m := len(w.seed)
	if i < m {
		return 0
	}

	x := i - m
	// 三角数 Ln = L0 + n*(n+1)/2 ;
	// 代入 N-1 轮 和 N 轮
	// Refers: https://zh.wikipedia.org/zh-sg/%E4%B8%89%E8%A7%92%E5%BD%A2%E6%95%B8
	return int((math.Sqrt(8*float64(x)+1) + 1) / 2)
}

func (w word) at(i int) byte {
	m := len(w.seed)

	for i >= m {
		n := w.round(i)
		// 镜像反转，因为是倒序追加，所以可以得到 i + i' = 当前轮两边的区间索引(a+b)
		// 再根据三角数代入 a = m + n*(n-1) /2 ; b = 2n - 2
		// 所以可以直接算出 i'
		i = m + n*(n+3)/2 - 2 - i
	}

	return w.seed[i]
}

func p1() {
	txt := input.NewTXTFile("input.txt")
	var lines []string
	txt.ReadByLine(context.TODO(), func(line string) error {
		lines = append(lines, line)
		return nil
	})
	w := parse(lines)
	cs := w.growCut()
	fmt.Fprintf(os.Stdout, "p1: %s\n", cs)
}

func p2() {
	txt := input.NewTXTFile("input.txt")
	var lines []string
	txt.ReadByLine(context.TODO(), func(line string) error {
		lines = append(lines, line)
		return nil
	})
	w := parse(lines)
	start := 100000000000000 + w.start - 1
	ns := strings.Builder{}
	for i := 0; i < w.length; i++ {
		ns.WriteByte(w.at(start + i))
	}
	fmt.Fprintf(os.Stdout, "p2: %s\n", ns.String())
}
