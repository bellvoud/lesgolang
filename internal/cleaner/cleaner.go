package cleaner

// import package
import (
	"fmt"
	"go-pertama/internal/git"
)

// struct options
type Options struct {
	BaseBranch string
	DryRun     bool
	Force      bool
}

// execute cleaning process
func Run(opts Options) error {
	branches, err := git.GetLocalBranches()
	if err != nil {
		return err
	}

	if len(branches) == 0 {
		fmt.Println("No other local branches found.")
		return nil
	}

	current, _ := git.GetCurrentBranch()
	fmt.Printf("Cleaning branches merged into: %s (Current branch: %s)\n", opts.BaseBranch, current)
	if opts.DryRun {
		fmt.Println("[DRY RUN] No branches will be actually deleted.")
	}

	deletedCount := 0
	for _, branch := range branches {
		merged, err := git.IsMerged(branch, opts.BaseBranch)
		if err != nil {
			fmt.Printf("Error checking branch %s: %v\n", branch, err)
			continue
		}

		if merged {
			if opts.DryRun {
				fmt.Printf("Would delete: %s\n", branch)
			} else {
				fmt.Printf("Deleting branch: %s... ", branch)
				err := git.DeleteBranch(branch, opts.Force)
				if err != nil {
					fmt.Printf("Error: %v\n", err)
				} else {
					fmt.Println("Done.")
					deletedCount++
				}
			}
		}
	}

	// print result
	if !opts.DryRun {
		fmt.Printf("\nCleanup finished. Deleted %d branches.\n", deletedCount)
	} else {
		fmt.Println("\nDry run finished.")
	}

	return nil
}
