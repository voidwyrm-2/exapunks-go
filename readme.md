# exapunks-go

A library for parsing saves from the game EXAPUNKS by Zachtronics.

```go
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
```
