package main

import (
	"fmt"
	"os/exec"
	"strings"
)

func main() {
	files, err := DiffFiles()
	if err != nil {
		panic(err)
	}
	fmt.Println("Files modified:")
	for _, f := range files {
		fmt.Println(f)
	}

	diffs, err := SplitDiffs()
	if err != nil {
		panic(err)
	}
	for _, d := range diffs {
		fmt.Println("\nDIFF\n")
		fmt.Printf("\n%s", d)
	}
}

//TODO: run git diff and print a list of file names

func DiffFiles() ([]string, error) {
	resp, err := exec.Command("git", "diff", "--name-only").Output()
	if err != nil {
		return nil, err
	}

	files := strings.Split(string(resp), "\n")

	return files, nil
}

func SplitDiffs() ([]string, error) {
	resp, err := exec.Command("git", "diff").Output()
	if err != nil {
		return nil, err
	}

	diffs := strings.Split(string(resp), "\ndiff")

	return diffs, nil
}
