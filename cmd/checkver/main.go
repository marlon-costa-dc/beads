package main

import (
	"fmt"
	"github.com/steveyegge/beads/internal/storage/schema"
)

func main() {
	fmt.Println("main latest:", schema.LatestVersion())
	fmt.Println("ignored latest:", schema.LatestIgnoredVersion())
}
