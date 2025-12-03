package gitops

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type GitObject struct {
	Filename string
	Status   string
}

func GetStatus(filepath string) ([]GitObject, error) {
	/*
		1. Check filepath
		2. Check Git repo?
		3. ParseStatus
	*/
	if _, e := os.Stat(filepath); os.IsNotExist(e) {
		fmt.Println("File not found")
		return nil, e
	}

	if _, e := os.Stat(filepath + "/.git"); os.IsNotExist(e) {
		fmt.Println("File not found")
		return nil, e
	}

	cmd := exec.Command("git", "status", "--porcelain", filepath)
	gitStatus, err := cmd.Output()

	if err != nil {
		return nil, err
	}

	fmt.Println(string(gitStatus))

	return ParseStatus(string(gitStatus)), nil

}
func ParseStatus(raw_input string) []GitObject { //Process log message from git status
	var files []GitObject //this is a slice with GitObject struct type

	sliced_input := strings.Split(raw_input, "\n")

	for _, input := range sliced_input {
		input = strings.TrimSpace(input)

		if len(input) < 2 {
			continue
		}

		fmt.Printf("Data Type: %s \nFilename: %s \n", input[0:2], input[3:])
		currentFile := GitObject{
			Filename: input[0:2],
			Status:   input[3:],
		}

		files = append(files, currentFile)
	}

	return files
}
