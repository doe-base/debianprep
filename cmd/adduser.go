package cmd

import (
	"fmt"
	"os/exec"

	"github.com/spf13/cobra"
)

var username string
var sshKey string

var addUserCmd = &cobra.Command{
	Use:   "add-user",
	Short: "Add a new user and configure SSH access",
	Run: func(cmd *cobra.Command, args []string) {
		if username == "" || sshKey == "" {
			fmt.Println("Error: both --name and --ssh-key are required")
			return
		}

		fmt.Println("Creating user:", username)
		exec.Command("adduser", "--disabled-password", "--gecos", "", username).Run()

		fmt.Println("Setting up SSH access...")
		exec.Command("mkdir", "-p", fmt.Sprintf("/home/%s/.ssh", username)).Run()
		exec.Command("cp", sshKey, fmt.Sprintf("/home/%s/.ssh/authorized_keys", username)).Run()
		exec.Command("chown", "-R", fmt.Sprintf("%s:%s", username, username), fmt.Sprintf("/home/%s/.ssh", username)).Run()

		fmt.Println("User setup complete ✅")
	},
}

func init() {
	addUserCmd.Flags().StringVar(&username, "name", "", "Username to create")
	addUserCmd.Flags().StringVar(&sshKey, "ssh-key", "", "Path to SSH public key")
	rootCmd.AddCommand(addUserCmd)
}
