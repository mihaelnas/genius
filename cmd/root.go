package cmd

import (
	"fmt"
	"os"

	"github.com/mihaelnas/genius/cmd/project" // Import de nos sous-commandes
	"github.com/mihaelnas/genius/cmd/service"
	"github.com/mihaelnas/genius/cmd/ops"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "genius",
	Short: "Genius CLI",
	Long:  "Votre assistant DevOps Multi-Cloud propulsé par IA.",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	// Enregistrement des commandes
	rootCmd.AddCommand(project.InitCmd)
	rootCmd.AddCommand(project.ListCmd)
	rootCmd.AddCommand(project.CurrentCmd)
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(project.UseCmd)
	rootCmd.AddCommand(service.AddCmd)
	rootCmd.AddCommand(ops.RunCmd)
	rootCmd.AddCommand(ops.CheckCmd)
	rootCmd.AddCommand(ops.TestCmd)
	rootCmd.AddCommand(ops.LinkCmd)
	rootCmd.AddCommand(ops.LogsCmd)
	rootCmd.AddCommand(ops.StopCmd)
	rootCmd.AddCommand(ops.DeployCmd)
	rootCmd.AddCommand(ops.DashboardCmd)
	rootCmd.AddCommand(ops.TargetCmd)
	rootCmd.AddCommand(ops.ScaleCmd)
	rootCmd.AddCommand(ops.RollbackCmd)
	rootCmd.AddCommand(ops.ExposeCmd)
	rootCmd.AddCommand(ops.SecretsCmd)
	rootCmd.AddCommand(ops.CheckConnCmd)
	rootCmd.AddCommand(ops.InfraCmd)
	rootCmd.AddCommand(ops.DbCmd)
	rootCmd.AddCommand(ops.HistoryCmd)
}