package version

import (
	"fmt"
	"runtime"

	"github.com/spf13/cobra"
)

var (
	// Version is the current version of Claude Code
	Version = "1.0.0"
	// GitCommit is the git commit hash
	GitCommit = "unknown"
	// BuildDate is the build date
	BuildDate = "unknown"
)

var VersionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version number",
	Run: func(cmd *cobra.Command, args []string) {
		short, _ := cmd.Flags().GetBool("short")
		
		if short {
			fmt.Println(Version)
			return
		}
		
		fmt.Printf("Claude Code %s\n", Version)
		fmt.Printf("  Git Commit: %s\n", GitCommit)
		fmt.Printf("  Build Date: %s\n", BuildDate)
		fmt.Printf("  Go Version: %s\n", runtime.Version())
		fmt.Printf("  OS/Arch: %s/%s\n", runtime.GOOS, runtime.GOARCH)
	},
}

func init() {
	VersionCmd.Flags().BoolP("short", "s", false, "Print only the version number")
}
