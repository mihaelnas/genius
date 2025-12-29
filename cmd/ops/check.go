package ops

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/mihaelnas/genius/internal/global"
	"github.com/mihaelnas/genius/internal/system"
)

var CheckCmd = &cobra.Command{
	Use:   "check",
	Short: "Vérifie l'état du système et du projet",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("🔍 Inspection du système...")

		// 1. Vérification Système
		sys := system.CheckSystem()
		
		// Affichage OS
		iconOS := "🖥️"
		if sys.OS == "darwin" { iconOS = "🍎" }
		if sys.OS == "linux" { iconOS = "🐧" }
		fmt.Printf("   %s OS : %s (%s)\n", iconOS, sys.OS, sys.Arch)

		// Affichage Docker
		if sys.DockerStatus {
			fmt.Printf("   🐳 Docker : ✅ Actif (%s)\n", sys.DockerVersion)
		} else {
			fmt.Printf("   🐳 Docker : ❌ INACTIF ou non installé !\n", )
			fmt.Println("      👉 Veuillez installer Docker Desktop ou lancer le service.")
			os.Exit(1) // On arrête tout si pas de Docker
		}

		// 2. Vérification Projet
		reg, err := global.LoadRegistry()
		if err != nil || reg.CurrentProject == "" {
			fmt.Println("\n⚠️  Aucun projet Genius actif.")
			return
		}

		fmt.Printf("\n📂 Projet Actif : %s\n", reg.CurrentProject)
		projectPath := reg.Projects[reg.CurrentProject]
		
		// Lister les services configurés
		servicesDir := projectPath + "/.genius/services"
		files, _ := os.ReadDir(servicesDir)
		if len(files) == 0 {
			fmt.Println("   ⚪ Aucun service configuré.")
		} else {
			fmt.Printf("   🔌 Services détectés (%d) :\n", len(files))
			for _, f := range files {
				fmt.Printf("      - %s\n", f.Name())
			}
		}

		fmt.Println("\n✅ Tout semble prêt pour 'genius run' ou 'genius build'.")
	},
}