package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/magejiCoder/magejiAoc/input"
)

func main() {
	p1()
	p2()
}

func calc(origin int, btn string) int {
	switch {
	case strings.Contains(btn, "*"):
		s := bytes.NewBufferString(btn)
		var mt int
		if _, err := fmt.Fscanf(s, "[*%d]", &mt); err != nil && err != io.EOF {
			panic(err)
		}
		return origin * mt
	case strings.Contains(btn, "/"):
		s := bytes.NewBufferString(btn)
		var mt int
		if _, err := fmt.Fscanf(s, "[/%d]", &mt); err != nil && err != io.EOF {
			panic(err)
		}
		return origin / mt
	case strings.Contains(btn, "->"):
		s := bytes.NewBufferString(btn)
		var f, t int
		if _, err := fmt.Fscanf(s, "[%d->%d]", &f, &t); err != nil && err != io.EOF {
			panic(err)
		}
		fs, ts := strconv.Itoa(f), strconv.Itoa(t)
		ost := strconv.FormatInt(int64(origin), 10)
		nst := strings.ReplaceAll(ost, fs, ts)
		out, err := strconv.ParseInt(nst, 10, 64)
		if err != nil {
			panic(err)
		}
		return int(out)
	case btn == "[oct]":
		s := strconv.FormatInt(int64(origin), 8)
		out, _ := strconv.ParseInt(s, 10, 64)
		return int(out)
	case btn == "[bksp]":
		return origin / 10
	default:
		s := bytes.NewBufferString(btn)
		var mt int
		if _, err := fmt.Fscanf(s, "[%d]", &mt); err != nil && err != io.EOF {
			panic(btn)
		}
		ost := strconv.FormatInt(int64(origin), 10)
		out, err := strconv.ParseInt(ost+strconv.Itoa(mt), 10, 64)
		if err != nil {
			panic(err)
		}
		return int(out)
	}
}

func push(all []string, times int) map[int]string {
	m := make(map[int]string)
	m[0] = ""
	for i := 0; i < times; i++ {
		next := make(map[int]string)
		for origin, item := range m {
			for _, btn := range all {
				next[calc(origin, btn)] = item + " " + btn
			}
		}
		m = next
	}
	return m
}

func push2(all []string, times int) map[int]string {
	m := make(map[int]string)
	m[0] = ""
	for i := 0; i < times; i++ {
		next := make(map[int]string)
		for origin, item := range m {
			for _, btn := range all {
				v := calc(origin, btn)
				if v >= 10000 {
					v = origin
				}
				next[v] = item + " " + btn
			}
		}
		m = next
	}
	return m
}

func p1() {
	txt := input.NewTXTFile("input.txt")
	var btns []string
	txt.ReadByLine(context.Background(), func(line string) error {
		btns = strings.Split(line, " ")
		return nil
	})
	var total int

	alls := push(btns, 3)

	for k := range alls {
		// fmt.Printf("%d: %v\n", k, v)
		total += k
	}
	fmt.Fprintf(os.Stdout, "p1: %d\n", total)
}

func p2() {
	txt := input.NewTXTFile("input.txt")
	var btns []string
	txt.ReadByLine(context.Background(), func(line string) error {
		btns = strings.Split(line, " ")
		return nil
	})
	var total int

	var times int
	var last int
	for {
		times += 1
		alls := push2(btns, times)
		if len(alls) == last {
			for k := range alls {
				// fmt.Printf("%d: %v\n", k, v)
				total += k
			}
			fmt.Fprintf(os.Stdout, "p2: %d\n", total)
			return
		}
		last = len(alls)
	}
}
