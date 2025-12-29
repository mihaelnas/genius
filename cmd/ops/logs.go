package ops

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/mihaelnas/genius/internal/docker"
	"github.com/mihaelnas/genius/internal/global"
)

var (
	followLogs bool
	tailLines  int
)

var LogsCmd = &cobra.Command{
	Use:   "logs [nom-du-service...]",
	Short: "Affiche les logs des services en cours d'exécution",
	Example: `  genius logs
  genius logs -f
  genius logs mon-api main-db`,
	Run: func(cmd *cobra.Command, args []string) {
		// 1. Chargement Projet
		reg, err := global.LoadRegistry()
		if err != nil || reg.CurrentProject == "" {
			fmt.Println("❌ Aucun projet actif.")
			return
		}
		projectPath := reg.Projects[reg.CurrentProject]

		// 2. Lancer le stream
		// 'args' contient la liste des services demandés (peut être vide)
		err = docker.StreamLogs(projectPath, args, followLogs, tailLines)
		
		if err != nil {
			// Si c'est une erreur de commande (ex: Ctrl+C), on ne l'affiche pas forcément comme une erreur critique
			fmt.Printf("Arrêt des logs : %v\n", err)
		}
	},
}

func init() {
	LogsCmd.Flags().BoolVarP(&followLogs, "follow", "f", false, "Suivre les logs en temps réel")
	LogsCmd.Flags().IntVarP(&tailLines, "tail", "n", 100, "Nombre de lignes à afficher (défaut 100)")
}