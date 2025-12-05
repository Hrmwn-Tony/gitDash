package main

import (
	"fmt"

	"github.com/Hrmwn-Tony/gitdash/gitops"
)

func main() {
	logs, _ := gitops.GetLog("/home/cubi/Project/gitdash/", "master")
	fmt.Println(len(logs))
}
