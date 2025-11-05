package cmd

import (
	"fmt"
	"os/exec"

	"github.com/spf13/cobra"
)

var timezone = "Africa/Lagos"

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize a new Ubuntu server (updates, tools, timezone)",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Initializing server...")

		exec.Command("apt", "update", "-y").Run()
		exec.Command("apt", "upgrade", "-y").Run()
		exec.Command("apt", "install", "-y", "curl", "git", "ufw", "fail2ban").Run()
		exec.Command("timedatectl", "set-timezone", timezone).Run()

		fmt.Println("Server initialized ✅")
	},
}

func init() {
	initCmd.Flags().StringVar(&timezone, "timezone", "", "Your time zone location")
	rootCmd.AddCommand(initCmd)
}
