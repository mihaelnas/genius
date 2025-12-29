package ops

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/mihaelnas/genius/internal/docker"
	"github.com/mihaelnas/genius/internal/global"
)

var StopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Arrête et nettoie les conteneurs du projet",
	Run: func(cmd *cobra.Command, args []string) {
		// 1. Charger le projet courant
		reg, err := global.LoadRegistry()
		if err != nil || reg.CurrentProject == "" {
			fmt.Println("❌ Aucun projet actif.")
			return
		}
		projectPath := reg.Projects[reg.CurrentProject]

		// 2. Localiser le fichier compose
		// On doit cibler le même fichier que celui utilisé par 'genius run'
		composePath := filepath.Join(projectPath, ".genius", "tmp", "docker-compose.gen.yml")

		if _, err := os.Stat(composePath); os.IsNotExist(err) {
			fmt.Println("⚠️  Aucune configuration active trouvée (ficher docker-compose.gen.yml absent).")
			fmt.Println("   Rien à arrêter.")
			return
		}

		// 3. Exécuter l'arrêt
		err = docker.StopCompose(composePath)
		if err != nil {
			fmt.Printf("❌ Erreur lors de l'arrêt : %v\n", err)
		} else {
			fmt.Println("✅ Projet arrêté avec succès. (Les données des volumes sont conservées)")
		}
	},
}
