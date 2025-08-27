package main

import (
	"fmt"

	epg "github.com/voidwyrm-2/exapunks-go"
)

func main() {
	s, err := epg.Parse("trash-world-news-1.solution")
	if err != nil {
		panic(err)
	}

	fmt.Println(s)
}
