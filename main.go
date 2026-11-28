package main

import (
	"os/exec"
)

func main() {

}

//TODO: run git diff and print a list of file names

func GitDiff() error {
	cmand := exec.Command("git diff")
	resp, err := cmand.Output()
	if err != nil {
		return err
	}

}
