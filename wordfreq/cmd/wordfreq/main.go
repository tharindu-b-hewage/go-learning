package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"

	"github.com/tharindu-b-hewage/wordfreq/internal/freq"
)

func main() {
	var minChars int
	flag.IntVar(&minChars, "min", 0, "Drop words shorter than `min` characters")
	flag.Parse()

	c := freq.New()
	sc := bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		c.Add(sc.Text(), minChars)
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "read error:", err)
		os.Exit(1)
	}
	for _, p := range c.Top(10) {
		fmt.Printf("%5d %s\n", p.Count, p.Word)
	}
}
