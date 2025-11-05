package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "server-setup",
	Short: "Server Setup CLI automates Ubuntu server configuration",
	Long:  `A command-line tool to configure new Ubuntu servers (users, SSH keys, Docker, Nginx, and UFW).`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Use --help to see available commands.")
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
