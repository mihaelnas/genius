package ops

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/mihaelnas/genius/internal/docker"
	"github.com/mihaelnas/genius/internal/global"
	"github.com/mihaelnas/genius/internal/system"
)

var detached bool

var RunCmd = &cobra.Command{
	Use:   "run",
	Short: "Lance toute la stack applicative en local",
	Run: func(cmd *cobra.Command, args []string) {
		// --- ÉTAPE 0 : Vérification Docker ---
		if !system.IsDockerInstalled() {
			fmt.Println("❌ Docker n'est pas installé sur cette machine.")
			return
		}

		if !system.IsDockerRunning() {
			fmt.Println("⚠️  Docker semble être éteint.")
			if confirm("Voulez-vous que Genius tente de le démarrer ? [y/N]") {
				err := system.StartDocker()
				if err != nil {
					fmt.Printf("❌ Échec du démarrage auto : %v\n", err)
					fmt.Println("👉 Veuillez lancer Docker manuellement.")
					return
				}
				fmt.Println("✅ Docker est prêt !")
			} else {
				fmt.Println("❌ Impossible de lancer 'run' sans Docker.")
				return
			}
		}
		// ------------------------------------

		// 1. Récupérer projet courant (Identique avant)
		reg, err := global.LoadRegistry()
		if err != nil || reg.CurrentProject == "" {
			fmt.Println("❌ Aucun projet actif.")
			return
		}
		projectPath := reg.Projects[reg.CurrentProject]

		// 2. Générer le docker-compose dynamique
		fmt.Println("⚙️  Génération de la configuration Docker...")
		composePath, err := docker.GenerateComposeFile(projectPath)
		if err != nil {
			fmt.Printf("❌ Erreur génération compose: %v\n", err)
			return
		}

		// 3. Lancer Docker
		err = docker.RunCompose(composePath, detached)
		if err != nil {
			fmt.Printf("❌ Erreur lors de l'exécution Docker: %v\n", err)
		}
	},
}

// Petite fonction utilitaire pour demander confirmation
func confirm(prompt string) bool {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print(prompt + " ")
	text, _ := reader.ReadString('\n')
	text = strings.TrimSpace(strings.ToLower(text))
	return text == "y" || text == "yes"
}

func init() {
	RunCmd.Flags().BoolVarP(&detached, "detach", "d", false, "Lancer en arrière-plan")
}