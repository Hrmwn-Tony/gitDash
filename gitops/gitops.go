package gitops

import (
	"fmt"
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
	cmd := exec.Command("cd", filepath)
	err := cmd.Run()

	if err != nil {
		fmt.Println(err)
		return _, err
	}

	cmd := exec.Command("git", "status", filepath)
	gitStatus, err := cmd.Output()

	if err != nil {
		return err
	}

	return ParseStatus(gitStatus), nil

}
func ParseStatus(raw_input string) []GitObject { //Process log message from git status
	var files []GitObject //this is a slice with GitObject struct type

	sliced_input := strings.Split(raw_input, "\n")

	for _, input := range sliced_input {
		fmt.Printf("Data Type: %s \nFilename: %s \n", input[0:2], input[3:])
		currentFile := GitObject{
			Filename: input[0:2],
			Status:   input[3:],
		}

		files = append(files, currentFile)
	}

	return files
}
