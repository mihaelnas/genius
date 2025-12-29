package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func init() {
	// On ajoute la commande version au root
	rootCmd.AddCommand(versionCmd)
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Affiche la version de Genius",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Genius v0.0.1-alpha")
	},
}