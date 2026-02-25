package git

import (
	"fmt"
	"os/exec"
	"strings"
)

// return list local branches
func GetLocalBranches() ([]string, error) {
	out, err := exec.Command("git", "for-each-ref", "--format=%(refname:short)", "refs/heads/").Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list branches: %w", err)
	}

	branches := strings.Split(strings.TrimSpace(string(out)), "\n")
	var result []string
	current, _ := GetCurrentBranch()

	for _, b := range branches {
		b = strings.TrimSpace(b)
		if b != "" && b != current {
			result = append(result, b)
		}
	}
	return result, nil
}

// return current branch
func GetCurrentBranch() (string, error) {
	out, err := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD").Output()
	if err != nil {
		return "", fmt.Errorf("failed to get current branch: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

// check branch is merged into base branch
func IsMerged(branch, base string) (bool, error) {
	err := exec.Command("git", "merge-base", "--is-ancestor", branch, base).Run()
	if err != nil {
		return false, nil
	}
	return true, nil
}

// delete local branch
func DeleteBranch(branch string, force bool) error {
	arg := "-d"
	if force {
		arg = "-D"
	}
	out, err := exec.Command("git", "branch", arg, branch).CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to delete branch %s: %s", branch, string(out))
	}
	return nil
}
