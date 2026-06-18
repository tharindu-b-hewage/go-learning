package main

import (
	"fmt"
	"time"
)

func main() {
	t := time.Now()
	fData := t.Format("2006 ___ Jan ~~~~ 02")
	fmt.Println(fData)
}
