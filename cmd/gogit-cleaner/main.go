package main

// import package
import (
	"flag"
	"fmt"
	"go-pertama/internal/cleaner"
	"os"
)

// main function
func main() {
	var opts cleaner.Options

	flag.StringVar(&opts.BaseBranch, "base", "main", "The base branch to check for merged branches")
	flag.BoolVar(&opts.DryRun, "dry-run", false, "Preview branches to be deleted without actual deletion")
	flag.BoolVar(&opts.Force, "force", false, "Force delete branches even if not fully merged (git branch -D)")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: gogit-cleaner [options]\n\n")
		fmt.Fprintf(os.Stderr, "gogit-cleaner help you cleanup local merged branches.\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	if err := cleaner.Run(opts); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
