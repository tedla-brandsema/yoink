// Run with go run sonnet.go sonnet.txt beside the downloaded files.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/tedla-brandsema/yoink"
)

func main() {
	name := "examples/sonnet/sonnet.txt"
	if len(os.Args) > 1 {
		name = os.Args[1]
	}
	file, err := os.Open(name)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	text, err := yoink.Parse(ctx, file, name)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(text)
}
