package ops

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/mihaelnas/genius/internal/global"
	"github.com/mihaelnas/genius/internal/utils"
)

var (
	scaleReplicas int
	scaleCPU      string
	scaleMemory   string
)

var ScaleCmd = &cobra.Command{
	Use:   "scale [nom-du-service]",
	Short: "Configure les ressources (CPU/RAM) et le scaling (Réplicas)",
	Example: `  genius scale backend --replicas 3
  genius scale backend --cpu 1 --memory 2Gi
  genius scale main-db --memory 4Gi`,
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		serviceName := args[0]

		// 1. Charger le Projet
		reg, err := global.LoadRegistry()
		if err != nil || reg.CurrentProject == "" {
			fmt.Println("❌ Aucun projet actif.")
			return
		}
		projectPath := reg.Projects[reg.CurrentProject]
		servicesDir := filepath.Join(projectPath, ".genius", "services")

		// 2. Lire la config actuelle
		cfg, err := utils.ReadServiceConfig(servicesDir, serviceName)
		if err != nil {
			fmt.Printf("❌ Service '%s' introuvable.\n", serviceName)
			return
		}

		fmt.Printf("⚖️  Mise à l'échelle de %s...\n", serviceName)
		changes := false

		// 3. Appliquer les changements

		// --- Replicas ---
		if scaleReplicas > 0 {
			cfg.Placement.Replicas = scaleReplicas
			fmt.Printf("   👉 Replicas : %d\n", scaleReplicas)
			changes = true
		}

		// --- Ressources (Requests) ---
		// On initialise la map si elle est vide
		if cfg.Resources.Requests == nil {
			cfg.Resources.Requests = make(map[string]string)
		}

		if scaleCPU != "" {
			cfg.Resources.Requests["cpu"] = scaleCPU
			fmt.Printf("   👉 CPU : %s\n", scaleCPU)
			changes = true
		}

		if scaleMemory != "" {
			cfg.Resources.Requests["memory"] = scaleMemory
			fmt.Printf("   👉 Memory : %s\n", scaleMemory)
			changes = true
		}

		// (Optionnel) On pourrait aussi setter les Limits = Requests pour la stabilité QoS
		// Pour l'instant on reste simple.

		if !changes {
			fmt.Println("⚠️  Aucun changement demandé. Utilisez --replicas, --cpu ou --memory.")
			return
		}

		// 4. Sauvegarder
		err = utils.WriteServiceConfig(servicesDir, serviceName, cfg)
		if err != nil {
			fmt.Printf("❌ Erreur sauvegarde : %v\n", err)
			return
		}

		fmt.Println("\n✅ Configuration sauvegardée ! Lancez 'genius deploy' pour appliquer.")
	},
}

func init() {
	ScaleCmd.Flags().IntVarP(&scaleReplicas, "replicas", "n", 0, "Nombre d'instances (Pods)")
	ScaleCmd.Flags().StringVar(&scaleCPU, "cpu", "", "CPU Request (ex: 250m, 1, 2)")
	ScaleCmd.Flags().StringVar(&scaleMemory, "memory", "", "Memory Request (ex: 512Mi, 1Gi, 4Gi)")
}