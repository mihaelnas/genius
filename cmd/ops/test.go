package ops

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/mihaelnas/genius/internal/docker"
	"github.com/mihaelnas/genius/internal/global"
	"github.com/mihaelnas/genius/internal/utils"
)

var customTestCmd string

var TestCmd = &cobra.Command{
	Use:   "test [nom-du-service]",
	Short: "Lance les tests via Docker Compose",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		serviceName := args[0]

		// 1. Chargement Projet
		reg, _ := global.LoadRegistry()
		if reg.CurrentProject == "" { return }
		projectPath := reg.Projects[reg.CurrentProject]
		servicesDir := filepath.Join(projectPath, ".genius", "services")

		// 2. Lire Config pour la commande de test
		cfg, err := utils.ReadServiceConfig(servicesDir, serviceName)
		if err != nil {
			fmt.Printf("❌ Service '%s' inconnu.\n", serviceName)
			return
		}

		// 3. Déterminer la commande
		commandToRun := customTestCmd
		if commandToRun == "" {
			if cfg.TestCmd != "" {
				commandToRun = cfg.TestCmd
			} else {
				commandToRun = getCommandFromFramework(cfg.Language, cfg.Framework)
			}
		}

		// 4. Générer le Docker Compose (Frais et à jour)
		// C'est lui qui contient les liens depends_on
		fmt.Println("⚙️  Génération de la configuration de test...")
		composePath, err := docker.GenerateComposeFile(projectPath)
		if err != nil {
			fmt.Printf("❌ Erreur génération : %v\n", err)
			return
		}

		// 5. Lancer le test
		fmt.Println("------------------------------------------------")
		err = docker.RunTestViaCompose(composePath, serviceName, commandToRun)
		
		if err != nil {
			fmt.Println("\n❌ TEST FAILED.")
			os.Exit(1)
		} else {
			fmt.Println("\n✅ TEST PASSED !")
		}
	},
}

// Logique pure (pas d'IO disque)
func getCommandFromFramework(lang, framework string) string {
	switch lang {
	case "Python":
		if framework == "Django" {
			return "python manage.py test"
		}
		// Par défaut Python (FastAPI, Flask...)
		return "pytest || python -m unittest discover"
	
	case "Node.js":
		return "npm test" // Standard universel node
	
	case "Go":
		return "go test ./..."
	
	case "Java":
		if framework == "Spring" || framework == "Maven" {
			return "./mvnw test"
		}
		return "./gradlew test"

	default:
		return "echo '⚠️ Aucun commande de test connue pour ce langage'"
	}
}

func init() {
	TestCmd.Flags().StringVarP(&customTestCmd, "cmd", "c", "", "Surcharge commande test")
}