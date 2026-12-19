// Run with go run commands.go welcome.txt beside the downloaded files.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/tedla-brandsema/yoink"
)

type counter struct{ calls atomic.Int64 }

func (c *counter) Parse(_ string, line int, _ string) (string, error) {
	c.calls.Add(1)
	return "Source line " + strconv.Itoa(line), nil
}

func main() {
	yoink.RegisterParserFunc("hello", func(_ string, _ int, input string) (string, error) {
		return "Hello, " + strings.TrimSpace(strings.TrimPrefix(input, ".hello")) + "!", nil
	})
	c := new(counter)
	yoink.RegisterParser("count", c)
	name := "examples/commands/welcome.txt"
	if len(os.Args) > 1 {
		name = os.Args[1]
	}
	input, err := os.Open(name)
	if err != nil {
		log.Fatal(err)
	}
	defer input.Close()
	result, err := yoink.Parse(context.Background(), input, name)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
	fmt.Println("Calls:", c.calls.Load())
}
