package main

import (
	"fmt"
	"strings"
)

func Slug(title string) string {
	return strings.Join(strings.Fields(title), "-")
}

func main() {
	fmt.Println(Slug("Go  Tips"))
}
