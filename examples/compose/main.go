// Run from the repository root with go run ./examples/compose.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/tedla-brandsema/yoink"
)

func main() {
	const name = "testdata/guide/report.txt"
	file, err := os.Open(name)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	opts := yoink.Options{MaxDepth: 2}
	result, err := yoink.ParseWithOptions(context.Background(), file, name, opts)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}
