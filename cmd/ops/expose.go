package ops

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/mihaelnas/genius/internal/global"
	"github.com/mihaelnas/genius/internal/utils"
)

var ExposeCmd = &cobra.Command{
	Use:   "expose [service]",
	Short: "Configure l'accès internet pour un service (Public/Privé)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		serviceName := args[0]

		reg, err := global.LoadRegistry()
		if err != nil || reg.CurrentProject == "" {
			fmt.Println("❌ Aucun projet actif.")
			return
		}
		projectPath := reg.Projects[reg.CurrentProject]
		servicesDir := filepath.Join(projectPath, ".genius", "services")

		cfg, err := utils.ReadServiceConfig(servicesDir, serviceName)
		if err != nil {
			fmt.Printf("❌ Service '%s' introuvable.\n", serviceName)
			return
		}

		fmt.Printf("🌐 Configuration réseau pour %s\n", serviceName)
		fmt.Println("--------------------------------")
		fmt.Println("1. Privé (ClusterIP) - Accessible uniquement par les autres services")
		fmt.Println("2. Public Simple (LoadBalancer) - Obtient une IP publique dédiée (Payant)")
		fmt.Println("3. Public Domaine (Ingress) - Route un domaine vers ce service")

		choice := prompt("Votre choix [1] : ")
		
		if choice == "2" {
			cfg.Exposure.Type = "LoadBalancer"
			fmt.Println("✅ Configuré en LoadBalancer (IP Publique).")
		} else if choice == "3" {
			cfg.Exposure.Type = "Ingress"
			cfg.Exposure.Domain = prompt("Nom de domaine (ex: api.myapp.com) : ")
			cfg.Exposure.Path = prompt("Chemin (ex: /) [defaut /] : ")
			if cfg.Exposure.Path == "" { cfg.Exposure.Path = "/" }
			fmt.Println("✅ Configuré en Ingress.")
		} else {
			cfg.Exposure.Type = "ClusterIP"
			fmt.Println("🔒 Configuré en Privé (Interne).")
		}

		// Sauvegarde
		if err := utils.WriteServiceConfig(servicesDir, serviceName, cfg); err != nil {
			fmt.Printf("❌ Erreur sauvegarde: %v\n", err)
			return
		}
		fmt.Println("💾 Configuration sauvegardée. Lancez 'genius deploy' pour appliquer.")
	},
}

func init() {
    // Helper prompt doit être accessible (ou copiez-le ici)
}