package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/term"
)

const (
	RESET     = "\033[0m"
	RED       = "\033[31m"
	GREEN     = "\033[32m"
	RED_BG    = "\033[41m"
	GREEN_BG  = "\033[42m"
	CLEAR_EOL = "\033[K"
)

func main() {
	diffs, err := GetDiffs()
	if err != nil {
		panic(err)
	}

	for _, diff := range diffs {
		// content, err := diff.HighlightedFiles()
		// if err != nil {
		// 	panic(err)
		// }
		//
		// fmt.Printf("%s New File:\n", diff.Name)
		// for _, newFileLine := range content.newContent {
		// 	fmt.Println(newFileLine)
		// }

		if err := diff.DisplayComparedFiles(); err != nil {
			panic(err)
		}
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

	line, foundLine := extractLine(string(resp), "index")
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

func extractLine(text, lineStart string) (string, bool) {
	scanner := bufio.NewScanner(strings.NewReader(text))
	for scanner.Scan() {
		currentLine := scanner.Text()
		if strings.HasPrefix(currentLine, lineStart) {
			return currentLine, true
		}
	}

	return "", false
}

// I want the old file hunk and the new file hunk
type FileContent struct {
	oldContent []string
	newContent []string
}

func (d *DiffFile) HighlightedFiles() (*FileContent, error) {
	resp, err := exec.Command("git", "diff", d.Name).Output()
	if err != nil {
		return nil, err
	}

	type changeCoords struct {
		NewStart int
		OldStart int
		NewLen   int
		OldLen   int
	}

	var changes []*changeCoords
	for _, line := range strings.Split(string(resp), "\n") {
		if strings.HasPrefix(line, "@@") {
			cutLine, hasPrefix := strings.CutPrefix(line, "@@")
			if hasPrefix {
				coord, _, _ := strings.Cut(cutLine, "@@")
				//coord is "-10,6 +10,7"

				var hunkRe = regexp.MustCompile(`-(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))?`)

				m := hunkRe.FindStringSubmatch(coord)
				// m[1] = oldStart, m[2] = oldCount ("" means 1)
				// m[3] = newStart, m[4] = newCount ("" means 1)

				newStart, _ := strconv.Atoi(m[3])
				oldStart, _ := strconv.Atoi(m[1])
				newCount := 1
				if m[4] != "" {
					newCount, _ = strconv.Atoi(m[4])
				}
				oldCount := 1
				if m[2] != "" {
					oldCount, _ = strconv.Atoi(m[4])
				}

				change := &changeCoords{
					NewStart: newStart,
					OldStart: oldStart,
					NewLen:   newCount,
					OldLen:   oldCount,
				}

				changes = append(changes, change)
			}
		}
	}

	oldContent, err := exec.Command("git", "show", d.OldHash).Output()
	if err != nil {
		return nil, err
	}

	oldLines := strings.Split(string(oldContent), "\n")
	for _, change := range changes {
		for i := change.OldStart; i < change.OldStart+change.OldLen; i++ {
			idx := i - 1
			if idx >= 0 && idx < len(oldLines) {
				oldLines[idx] = RED_BG + oldLines[idx] + RESET
			}
		}
	}

	// newContent, err := exec.Command("git", "show", d.NewHash).Output()
	// if err != nil {
	// 	return nil, err
	// }

	newContent, err := os.ReadFile(d.Name)
	if err != nil {
		return nil, err
	}

	newLines := strings.Split(string(newContent), "\n")
	for _, change := range changes {
		for i := change.NewStart; i < change.NewStart+change.NewLen; i++ {
			idx := i - 1
			if idx >= 0 && idx < len(newLines) {
				newLines[idx] = GREEN_BG + newLines[idx] + RESET
			}
		}
	}

	fileContent := &FileContent{
		oldContent: oldLines,
		newContent: newLines,
	}

	return fileContent, nil
}

func (d *DiffFile) DisplayComparedFiles() error {
	content, err := d.HighlightedFiles()
	if err != nil {
		return err
	}

	tWidth, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return err
	}

	//Make sure that the column will be in the middle
	if tWidth%2 == 0 {
		tWidth = tWidth - 1
	}

	content.oldContent = sliceLinesToMaxLen(content.oldContent, tWidth/2)
	content.newContent = sliceLinesToMaxLen(content.newContent, tWidth/2)

	longest := max(len(content.oldContent), len(content.newContent))

	fmt.Printf("Longest: %v", longest)

	for i := range longest {
		oldLine := ""
		newLine := ""
		if len(content.oldContent) > i {
			oldLine = content.oldContent[i]
		}
		if len(content.newContent) > i {
			newLine = content.newContent[i]
		}

		fmt.Println(oldLine + "|" + newLine)
	}

	return nil
}

func sliceLinesToMaxLen(lines []string, maxLen int) []string {
	var newLines []string

	for i, line := range lines {
		line = strings.ReplaceAll(line, "\t", "    ")
		newLine := strconv.Itoa(i+1) + ": " + line
		length := utf8.RuneCountInString(line)

		if length > maxLen {
			lineBytes := []byte(line)
			splitLine := slices.Insert(lineBytes, maxLen-1, '\n')
			newLine = string(splitLine)
			if length > (maxLen)*2 {
				splitPoint := (maxLen - 1) + (maxLen - 1)
				splitLine = slices.Insert(lineBytes, splitPoint, '\n')
				newLine = string(splitLine)
			}
		}

		newLines = append(newLines, newLine)

	}

	return newLines
}
