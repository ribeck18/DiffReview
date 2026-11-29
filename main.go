package main

import (
	"bufio"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

func main() {
	diffs, err := GetDiffs()
	if err != nil {
		panic(err)
	}

	for _, dif := range diffs {
		fmt.Printf("File: %s\nStatus: %s\nAdded: %v\nDeleted: %v\n\n", dif.Name, dif.Status, dif.NewLines, dif.DeletedLines)
	}
}

type DiffStatus string

const (
	Mod DiffStatus = "M"
	Add DiffStatus = "A"
	Del DiffStatus = "D"
)

type DiffFile struct {
	Name         string
	NewLines     int
	DeletedLines int
	Status       DiffStatus
	NewHash      string
	OldHash      string
}

// TODO: Add functionality here to get the full content of the old and new versions of the file so that i can later show them side by side.
func GetDiffs() ([]*DiffFile, error) {
	resp, err := exec.Command("git", "diff", "--numstat").Output()
	if err != nil {
		return nil, err
	}

	var diffs []*DiffFile

	numstats := strings.Split(string(resp), "\n")
	for _, numStat := range numstats {
		if numStat == "" {
			continue
		}
		if len(numStat) < 3 {
			continue
		}

		stats := strings.Split(numStat, "\t")

		newLine, err := strconv.Atoi(stats[0])
		if err != nil {
			return nil, err
		}
		oldLine, err := strconv.Atoi(stats[1])
		if err != nil {
			return nil, err
		}
		df := &DiffFile{
			Name:         stats[2],
			NewLines:     newLine,
			DeletedLines: oldLine,
		}

		diffs = append(diffs, df)
	}

	resp, err = exec.Command("git", "diff", "--name-status").Output()
	if err != nil {
		return nil, err
	}

	nameStats := strings.Split(string(resp), "\n")
	for _, nameStat := range nameStats {
		if nameStat == "" {
			continue
		}
		if len(nameStat) < 2 {
			continue
		}

		stats := strings.Split(nameStat, "\t")

		for _, diff := range diffs {
			if diff.Name == stats[1] {
				diff.Status = DiffStatus(strings.TrimSpace(stats[0]))
			}
		}
	}

	for _, diff := range diffs {
		if err := diff.FindFileHashes(); err != nil {
			return nil, fmt.Errorf("failed to find diff file hashes: %w", err)
		}
	}

	return diffs, nil
}

func (d *DiffFile) FindFileHashes() error {
	name := d.Name
	resp, err := exec.Command("git", "diff", name).Output()
	if err != nil {
		return err
	}

	line, foundLine := ExtractLine(string(resp), "index")
	if !foundLine {
		return fmt.Errorf("index line not found")
	}

	values := strings.Fields(line)
	oldHash, newHash, hasSep := strings.Cut(values[1], "..")
	if !hasSep {
		return fmt.Errorf("'..' seperator could not be found in index line")
	}

	d.NewHash = newHash
	d.OldHash = oldHash

	return nil
}

func ExtractLine(text, lineStart string) (string, bool) {
	scanner := bufio.NewScanner(strings.NewReader(text))
	for scanner.Scan() {
		currentLine := scanner.Text()
		if strings.HasSuffix(currentLine, lineStart) {
			return currentLine, true
		}
	}

	return "", false
}
