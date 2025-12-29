package project

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/mihaelnas/genius/internal/global"
)

var UseCmd = &cobra.Command{
	Use:   "use [nom-du-projet]",
	Short: "Change le projet actif",
	Args:  cobra.ExactArgs(1), // Oblige l'utilisateur à mettre un argument
	Run: func(cmd *cobra.Command, args []string) {
		targetProject := args[0]

		reg, err := global.LoadRegistry()
		if err != nil {
			fmt.Println("❌ Erreur registre.")
			return
		}

		// 1. Vérifier si le projet existe dans le registre
		path, exists := reg.Projects[targetProject]
		if !exists {
			fmt.Printf("❌ Le projet '%s' est introuvable.\n", targetProject)
			fmt.Println("👉 Utilisez 'genius list' pour voir les projets disponibles.")
			return
		}

		// 2. Vérifier si le dossier existe toujours sur le disque
		if _, err := os.Stat(path); os.IsNotExist(err) {
			fmt.Printf("⚠️  Attention: Le dossier '%s' n'existe plus sur le disque.\n", path)
			fmt.Println("Voulez-vous le retirer du registre ? (Utilisez 'genius remove')")
			// On continue quand même pour changer le contexte, au cas où c'est un disque réseau
		}

		// 3. Mise à jour
		err = reg.SetCurrent(targetProject)
		if err != nil {
			fmt.Printf("❌ Erreur lors de la sauvegarde : %v\n", err)
			return
		}

		fmt.Printf("✅ Contexte basculé sur : %s\n", targetProject)
		fmt.Printf("📂 Chemin : %s\n", path)
		fmt.Println("💡 Note : Genius ne peut pas changer votre dossier shell actuel (cd).")
	},
}