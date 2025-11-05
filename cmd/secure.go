package cmd

import (
	"fmt"
	"os/exec"

	"github.com/spf13/cobra"
)

var secureCmd = &cobra.Command{
	Use:   "secure",
	Short: "Secure the server (UFW, SSH hardening, auto updates)",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Securing server...")

		// Configure UFW firewall
		exec.Command("ufw", "allow", "OpenSSH").Run()
		exec.Command("ufw", "allow", "http").Run()
		exec.Command("ufw", "allow", "https").Run()
		exec.Command("ufw", "--force", "enable").Run()

		// Disable root login
		exec.Command("sed", "-i", "s/^PermitRootLogin yes/PermitRootLogin no/", "/etc/ssh/sshd_config").Run()
		exec.Command("systemctl", "restart", "ssh").Run()

		// Install automatic security updates
		exec.Command("apt", "install", "-y", "unattended-upgrades").Run()
		exec.Command("dpkg-reconfigure", "--priority=low", "unattended-upgrades").Run()

		fmt.Println("Server secured ✅")
	},
}

func init() {
	rootCmd.AddCommand(secureCmd)
}
