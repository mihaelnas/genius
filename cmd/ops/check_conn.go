package ops

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/mihaelnas/genius/internal/global"
	"github.com/mihaelnas/genius/internal/utils"
	
)

var CheckConnCmd = &cobra.Command{
	Use:   "check-db [service]",
	Short: "Vérifie si un service déployé peut accéder à sa DB",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		serviceName := args[0]
		
		reg, _ := global.LoadRegistry()
		projectPath := reg.Projects[reg.CurrentProject]
		servicesDir := filepath.Join(projectPath, ".genius", "services")

		// 1. Lire la config du service pour trouver l'URL
		cfg, _ := utils.ReadServiceConfig(servicesDir, serviceName)
		dbURL := cfg.EnvProd["DATABASE_URL"]
		
		if dbURL == "" {
			fmt.Println("❌ Pas de DATABASE_URL configurée en Prod pour ce service.")
			return
		}

		fmt.Printf("🕵️  Test de connexion depuis le cluster Kubernetes...\n")
		fmt.Printf("   Cible : %s\n", maskPassword(dbURL))

		// 2. Lancer un Job K8s temporaire pour tester
		// On utilise une image qui contient 'pg_isready' ou 'psql'
		// Astuce : L'image postgres:alpine est légère
		
		// Commande : kubectl run tmp-check --rm -it --image=postgres:alpine -- restart=Never -- psql [URL] -c "SELECT 1"
		
		k8sCmd := exec.Command("kubectl", "run", "genius-conn-check", "--rm", "-i", "--restart=Never",
			"--image=postgres:alpine", 
			"--", "psql", dbURL, "-c", "SELECT 1;")
		
		out, err := k8sCmd.CombinedOutput()
		
		outputStr := string(out)
		if err == nil && (strings.Contains(outputStr, "1 row") || strings.Contains(outputStr, "tuples only")) {
			fmt.Println("\n✅ SUCCÈS ! La connexion est établie.")
		} else {
			fmt.Println("\n❌ ÉCHEC de la connexion.")
			fmt.Println("--- Logs Kubernetes ---")
			fmt.Println(outputStr)
			fmt.Println("-----------------------")
			fmt.Println("👉 Vérifiez :")
			fmt.Println("   1. Que le VPC Peering est actif (si Cloud SQL).")
			fmt.Println("   2. Que le mot de passe est correct.")
			fmt.Println("   3. Que le Security Group autorise le cluster.")
		}
	},
}

func maskPassword(url string) string {
	// Fonction simple pour cacher le mot de passe dans l'affichage
	return "postgresql://***:***@..." // Simplifié
}

