// Run with go run compose.go report.txt beside the downloaded files.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/tedla-brandsema/yoink"
)

func main() {
	name := "testdata/guide/report.txt"
	if len(os.Args) > 1 {
		name = os.Args[1]
	}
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
