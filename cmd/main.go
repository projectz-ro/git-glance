package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/mattn/go-runewidth"
)

var (
	ANSIred    = "\033[31m"
	ANSIgreen  = "\033[32m"
	ANSIyellow = "\033[33m"
	ANSIblue   = "\033[34m"

	home         string
	repos        []Repo
	maxDirLen    = 0
	maxStatusLen = 6
)

type Repo struct {
	Directory string
	Branch    string
	Unpushed  int
	Staged    int
	Unstaged  int
	Untracked int
}

// TODO: Flag to sort output by most to least: untracked, then unstaged, then unpushed
 
func main() {
	home = "/home"
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Println("Unable to get home directory:", err)
		return
	}

	err = filepath.WalkDir(home, walkFunc)
	if err != nil {
		fmt.Println("error walking directory:", err)
		return
	}

	for _, repo := range repos {
		directoryText := padRight(strings.Replace(repo.Directory, home, "~", 1), maxDirLen)

		branchText := " " + repo.Branch

		unpushedColor := ANSIgreen
		unpushedText := " "
		if repo.Unpushed > 0 {
			unpushedColor = ANSIred
			unpushedText = fmt.Sprintf(" [%d]", repo.Unpushed)
		}

		stagedText := ""
		if repo.Staged > 0 {
			stagedText = fmt.Sprintf(" [%d]", repo.Staged)
		}

		unstagedText := ""
		if repo.Unstaged > 0 {
			unstagedText = fmt.Sprintf(" [%d]", repo.Unstaged)
		}

		untrackedText := ""
		if repo.Untracked > 0 {
			untrackedText = fmt.Sprintf(" [%d]", repo.Untracked)
		}

		fmt.Printf("%s %s %s %s %s %s\n",
			directoryText,
			colorize(branchText, ANSIblue),
			colorize(unpushedText, unpushedColor),
			colorize(padRight(stagedText, maxStatusLen), ANSIgreen),
			colorize(padRight(unstagedText, maxStatusLen), ANSIyellow),
			colorize(padRight(untrackedText, maxStatusLen), ANSIred))
	}
}

func countLines(b []byte) int {
	s := strings.TrimSpace(string(b))
	if s == "" {
		return 0
	}
	return len(strings.Split(s, "\n"))
}

func walkFunc(path string, dir os.DirEntry, err error) error {
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error accessing %s: %v\n", path, err)
		return nil
	}

	if dir.IsDir() && strings.HasPrefix(dir.Name(), ".") &&
		dir.Name() != ".dots" && dir.Name() != ".dotfiles" {
		return filepath.SkipDir
	}

	if !dir.IsDir() {
		return nil
	}

	gitPath := filepath.Join(path, ".git")
	stat, _ := os.Stat(gitPath)
	if stat != nil && stat.IsDir() {
		var newRepo Repo

		newRepo.Directory = path
		if len(newRepo.Directory) > maxDirLen {
			maxDirLen = len(strings.Replace(newRepo.Directory, home, "~", 1))
		}

		branchBytes, _ := exec.Command("git", "-C", newRepo.Directory, "rev-parse", "--abbrev-ref", "HEAD").Output()
		upBytes, _ := exec.Command("git", "-C", newRepo.Directory, "log", "@{u}..HEAD", "--oneline").Output()
		stagedBytes, _ := exec.Command("git", "-C", newRepo.Directory, "diff", "--cached", "--name-only").Output()
		unstagedBytes, _ := exec.Command("git", "-C", newRepo.Directory, "diff", "--name-only").Output()
		untrackedBytes, _ := exec.Command("git", "-C", newRepo.Directory, "ls-files", "--others", "--exclude-standard").Output()

		newRepo.Branch = strings.TrimSpace(string(branchBytes))
		newRepo.Unpushed = countLines(upBytes)
		newRepo.Staged = countLines(stagedBytes)
		newRepo.Unstaged = countLines(unstagedBytes)
		newRepo.Untracked = countLines(untrackedBytes)

		repos = append(repos, newRepo)
		return filepath.SkipDir
	}
	return nil
}

func padRight(s string, max int) string {
	for runewidth.StringWidth(s) < max {
		s += " "
	}
	return s
}

func colorize(text, colorCode string) string {
	return fmt.Sprintf("%s%s\033[0m", colorCode, text)
}

