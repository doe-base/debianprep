package cmd

import (
	"fmt"
	"os/exec"

	"github.com/spf13/cobra"
)

var installCmd = &cobra.Command{
	Use:   "install",
	Short: "Install essential software like Docker and Nginx",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Installing Docker and Nginx...")

		exec.Command("apt", "install", "-y", "docker.io", "nginx").Run()
		exec.Command("systemctl", "enable", "--now", "docker").Run()
		exec.Command("systemctl", "enable", "--now", "nginx").Run()

		fmt.Println("Docker and Nginx installed ✅")
	},
}

func init() {
	rootCmd.AddCommand(installCmd)
}
