package main

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/magejiCoder/magejiAoc/input"
	"github.com/magejiCoder/magejiAoc/set"
)

func main() {
	p1()
	p2()
}

func multiplex(st *set.Set[byte], codes *set.Set[string], barCode string) {
	if !strings.ContainsAny(barCode, "?") {
		codes.Add(barCode)
		return
	}
	st.Each(func(item byte) bool {
		multiplex(st, codes, strings.Replace(barCode, "?", string(item), 1))
		return true
	})
}

type fuzzCode struct {
	s string
}

func hasPrefix(s, prefix string) bool {
	if len(s) <= len(prefix) {
		s, prefix = prefix, s
	}
	for i, c := range prefix {
		if s[i] == '?' || c == '?' {
			continue
		} else {
			if s[i] != byte(c) {
				return false
			}
		}
	}
	return true
}

func cut2Seq(barCode string) string {
	for i := 1; i < len(barCode); i++ {
		// fmt.Printf("barCode: %s,prefix: %s\n", barCode, barCode[i:])
		if hasPrefix(barCode, barCode[i:]) {
			// fmt.Printf("match")
			return barCode[:i]
		}
	}
	return barCode
}

func p1() {
	txt := input.NewTXTFile("input.txt")
	var total int
	txt.ReadByLine(context.Background(), func(line string) error {
		st := set.New[byte]()
		for _, c := range line {
			if c != '?' {
				st.Add(byte(c))
			}
		}
		if st.Size() <= 1 {
			total += 1
			return nil
		}
		all := set.New[string]()
		multiplex(st, all, line)
		var allSize []int
		all.Each(func(item string) bool {
			allSize = append(allSize, len(cut2Seq(item)))
			return true
		})
		slices.Sort(allSize)
		// fmt.Printf("%v,min:%d\n", all, allSize[0])
		total += allSize[0]
		return nil
	})
	fmt.Fprintf(os.Stdout, "p1: %d\n", total)
}

func p2() {
	txt := input.NewTXTFile("input.txt")
	var long string
	txt.ReadByLine(context.Background(), func(line string) error {
		long += line
		return nil
	})
	min := cut2Seq(long)
	fmt.Fprintf(os.Stdout, "p2: %d\n", len(min))
}
