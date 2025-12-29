package project

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/mihaelnas/genius/internal/global"
)

var CurrentCmd = &cobra.Command{
	Use:   "current",
	Short: "Affiche le projet actuellement sélectionné",
	Run: func(cmd *cobra.Command, args []string) {
		reg, err := global.LoadRegistry()
		if err != nil {
			fmt.Println("❌ Erreur registre.")
			return
		}

		if reg.CurrentProject == "" {
			fmt.Println("⚪ Aucun projet sélectionné.")
			return
		}

		fmt.Printf("⭐ Projet Actuel : %s\n", reg.CurrentProject)
		fmt.Printf("📂 Chemin : %s\n", reg.Projects[reg.CurrentProject])
	},
}