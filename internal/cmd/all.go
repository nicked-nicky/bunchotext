package cmd

import (
	"fmt"

	"github.com/nicked-nicky/bunchotext/internal/core"
	"github.com/spf13/cobra"
)

// Flag variables specific to the 'all' subcommand.
var (
	respectGitignore  bool // Enable .gitignore pattern matching
	noIgnoreGenerated bool // Include generated/lock files (disable IgnoreFiles filter)
)

// allCmd implements the "all" subcommand which bundles every text file
// regardless of extension, with optional filtering controls.
var allCmd = &cobra.Command{
	Use:   "all [-d dir] [-o outputFile] [--no-ignore-dirs] [--no-ignore-generated] [--gitignore]",
	Short: "Bundle all files regardless of type",
	Long: `Bundles all text files in the directory with clear separators.

By default, excludes directories in the global IgnoreDirs list (.git, node_modules, vendor, etc.)
and skips generated/lock files (package-lock.json, go.sum, *.min.js, source maps, etc.).
Use --no-ignore-dirs to include ignored directories.
Use --no-ignore-generated to include generated and lock files.
Use --gitignore to also respect .gitignore rules from the root directory.

Ideal for complete codebase backups or comprehensive AI context preparation.`,
	Args: cobra.NoArgs,

	// RunE executes the all-files bundling with user-selected filters.
	RunE: func(cmd *cobra.Command, args []string) error {
		// Set mode-specific default output filename
		if !cmd.Flags().Changed("output") {
			outputFile = "codebase_all.txt"
		}

		// Provide clear feedback about active filtering options
		fmt.Printf("Scanning directory: %s\n", directory)
		if noIgnoreDirs {
			fmt.Printf("Including ALL directories (no IgnoreDirs filter)\n")
		} else {
			fmt.Printf("Excluding standard dirs: .git, node_modules, vendor, etc.\n")
		}
		if noIgnoreGenerated {
			fmt.Printf("Including generated and lock files\n")
		} else {
			fmt.Printf("Excluding generated and lock files\n")
		}
		if respectGitignore {
			fmt.Printf("Also respecting .gitignore rules\n")
		}
		fmt.Printf("Including all file types\n")
		fmt.Printf("Writing to: %s\n", outputFile)

		opts := core.Options{
			UseIgnoreDirs:    !noIgnoreDirs,
			RespectGitignore: respectGitignore,
			IgnoreGenerated:  !noIgnoreGenerated,
		}
		if err := core.ProcessDirectoryAll(directory, outputFile, opts); err != nil {
			return fmt.Errorf("processing failed: %w", err)
		}
		fmt.Println("Done!")
		return nil
	},
}

// init registers the all subcommand and its local flags.
func init() {
	rootCmd.AddCommand(allCmd)

	// Local flags for 'all' mode only.
	// --no-ignore-dirs is inherited from the persistent root flags.
	allCmd.Flags().BoolVar(&respectGitignore, "gitignore", false, "Respect .gitignore rules when scanning")
	allCmd.Flags().BoolVar(&noIgnoreGenerated, "no-ignore-generated", false, "Include generated and lock files like go.sum, package-lock.json, *.min.js")
}
