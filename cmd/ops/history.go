package ops

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/mihaelnas/genius/internal/docker"
	"github.com/mihaelnas/genius/internal/global"
	"github.com/mihaelnas/genius/internal/utils"
)

var HistoryCmd = &cobra.Command{
	Use:   "history [service]",
	Short: "Liste les versions (tags) disponibles pour un service",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		serviceName := args[0]

		reg, err := global.LoadRegistry()
		if err != nil || reg.CurrentProject == "" { return }
		projectPath := reg.Projects[reg.CurrentProject]

		// 1. Récupérer le Registry Configuré
		_, registry, _, _ := utils.GetGlobalConfig(projectPath)
		if registry == "" {
			fmt.Println("❌ Pas de registry configuré.")
			return
		}

		// 2. Construire le nom de l'image (sans le tag)
		// ex: gcr.io/mon-projet/backend
		imageName := fmt.Sprintf("%s/%s", registry, serviceName)
		if strings.Contains(registry, "gcr.io") && !strings.Contains(imageName, "gcr.io/") {
			imageName = registry // Fix GCR si le registry contient déjà le nom du repo
		}

		fmt.Printf("🔍 Recherche des versions pour : %s\n", imageName)

		// 3. Lister les tags
		tags, err := docker.ListTags(imageName)
		if err != nil {
			fmt.Printf("❌ Erreur lors de la récupération : %v\n", err)
			return
		}

		fmt.Println("\nVERSIONS DISPONIBLES (Du plus récent au plus ancien) :")
		fmt.Println("----------------------------------------------------")
		for _, t := range tags {
			fmt.Printf("📦 %s\n", t)
		}
		
		if len(tags) > 0 {
			fmt.Printf("\n👉 Pour revenir à une version : genius rollback %s --version %s\n", serviceName, tags[0])
		}
	},
}