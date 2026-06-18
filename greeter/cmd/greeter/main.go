package main

import (
	"fmt"
	"os"

	"github.com/tharindu-b-hewage/greeter/internal/greet"
)

func main() {
	name := ""
	if len(os.Args) > 1 {
		name = os.Args[1]
	}
	fmt.Println(greet.Greeting(name))
}
