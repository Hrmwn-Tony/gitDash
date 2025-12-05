package gitops

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"strings"
)

type GitObject struct {
	Filename string
	Status   string
}

type GitLog struct {
	CommitLong  string
	CommitShort string
	User        string
	Email       string
	Message     string
	Date        string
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

//func GitAnatomy()

func GetLog(filepath string, branch string) ([]GitLog, error) {
	logs_file := filepath + ".git/logs/refs/heads/" + branch
	fmt.Println(logs_file)
	var logs []GitLog

	file, err := os.Open(logs_file)
	if err != nil {
		log.Fatalf("failed to open")
		return nil, err
	}

	defer file.Close()
	reader := bufio.NewReader(file)

	for {
		line, err := reader.ReadString('\n') //this will lead to problem if commit has multiple file, but no git save the commit message somewhere.

		if err != nil {
			if err == io.EOF {
				break
			}
			log.Fatalf("error reading file: ")
			return nil, err
		}

		logs = append(logs, gitParseLog(line))
	}

	return logs, nil
}

func gitParseLog(loginput string) GitLog {
	logs := strings.Fields(loginput)
	currentLog := GitLog{
		CommitLong:  logs[1],
		CommitShort: logs[1][(len(logs[1]) - 6):],
		User:        logs[2],
		Email:       logs[3],
		Date:        logs[4], // May finish later
	}
	return currentLog
}
