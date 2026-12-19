// Run from the repository root with go run ./examples/commands.
package main

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync/atomic"

	"github.com/tedla-brandsema/yoink"
)

type counter struct{ calls atomic.Int64 }

func (c *counter) Parse(_ string, line int, _ string) (string, error) {
	c.calls.Add(1)
	return fmt.Sprintf("Source line %d", line), nil
}

func main() {
	yoink.RegisterParserFunc("hello", func(_ string, _ int, input string) (string, error) {
		return "Hello, " + strings.TrimSpace(strings.TrimPrefix(input, ".hello")) + "!", nil
	})
	c := new(counter)
	yoink.RegisterParser("count", c)
	input := strings.NewReader(".hello Ada\n.count\n.count")
	result, err := yoink.Parse(context.Background(), input, "welcome.txt")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
	fmt.Println("Calls:", c.calls.Load())
}
