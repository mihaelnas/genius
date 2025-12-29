package ops

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/mihaelnas/genius/internal/gcp" // Assurez-vous d'avoir ce package (listClusters)
	"github.com/mihaelnas/genius/internal/global"
	"gopkg.in/yaml.v3"
)

var TargetCmd = &cobra.Command{
	Use:   "target",
	Short: "Configure le cluster Kubernetes cible",
	Run: func(cmd *cobra.Command, args []string) {
		// 1. Charger Projet
		reg, err := global.LoadRegistry()
		if err != nil || reg.CurrentProject == "" {
			fmt.Println("❌ Aucun projet actif.")
			return
		}
		projectPath := reg.Projects[reg.CurrentProject]

		fmt.Println("🌐 SÉLECTION DU CLUSTER KUBERNETES")
		fmt.Println("===================================")
		fmt.Println("1. Google Cloud (GKE)")
		fmt.Println("2. Amazon AWS (EKS)")
		fmt.Println("3. Autre / Local (Minikube, Docker Desktop, DigitalOcean)")

		choice := prompt("Votre choix [3] : ")
		if choice == "" { choice = "3" }
		
		var registry string
		var namespace = "default"

		// --- CAS GKE ---
		if choice == "1" {
			fmt.Println("\n--- Configuration GKE ---")
			
			// Lister les clusters automatiquement via gcloud
			fmt.Println("🔍 Recherche de vos clusters GKE...")
			clusters, err := gcp.ListClusters()
			
			if err == nil && len(clusters) > 0 {
				for i, c := range clusters {
					fmt.Printf("%d. %s (%s) - %s\n", i+1, c.Name, c.Location, c.Status)
				}
				
				idxStr := prompt("Lequel utiliser ? [1] : ")
				idx := 0
				if idxStr != "" { fmt.Sscanf(idxStr, "%d", &idx); idx-- }
				
				if idx >= 0 && idx < len(clusters) {
					c := clusters[idx]
					if err := gcp.ConnectToCluster(c.Name, c.Location); err != nil {
						fmt.Println("❌ Erreur connexion GKE.")
						return
					}
					fmt.Println("✅ Connecté !")
					
					// Suggestion Registry GCR
					// On essaie d'extraire le projet ID de gcloud config
					// cmd := exec.Command("gcloud", "config", "get-value", "project") ...
					// Pour simplifier ici, on demande juste l'ID
					projectID := prompt("Confirmez votre Project ID pour le registry (ex: my-project) : ")
					registry = fmt.Sprintf("gcr.io/%s", projectID)
				}
			} else {
				fmt.Println("⚠️  Aucun cluster trouvé ou erreur gcloud.")
				fmt.Println("   Veuillez configurer kubectl manuellement ou créer un cluster.")
				return
			}
		} else if choice == "2" {
			fmt.Println("\n--- Configuration AWS EKS ---")
			clusterName := prompt("Nom du cluster : ")
			region := prompt("Region (ex: us-east-1) : ")
			
			fmt.Printf("🔌 Connexion à EKS...\n")
			err := exec.Command("aws", "eks", "update-kubeconfig", "--name", clusterName, "--region", region).Run()
			if err != nil {
				fmt.Println("❌ Erreur connexion AWS. Vérifiez aws configure.")
				return
			}
			
			fmt.Println("📦 URL du Registry ECR (Elastic Container Registry) :")
			fmt.Println("   ex: 123456789.dkr.ecr.us-east-1.amazonaws.com")
			registry = prompt("URL : ")
		} else {
			fmt.Println("\n--- Configuration Générique ---")
			fmt.Println("Genius utilisera le contexte kubectl actuel.")
			
			fmt.Println("📦 URL du Registry Docker :")
			fmt.Println("   ex: docker.io/mon-pseudo")
			registry = prompt("URL : ")
		}

		if registry == "" {
			fmt.Println("❌ Registry obligatoire pour Kubernetes.")
			return
		}

		// Optionnel : Namespace
		ns := prompt(fmt.Sprintf("Namespace Kubernetes [%s] : ", namespace))
		if ns != "" { namespace = ns }

		// SAUVEGARDE
		configPath := filepath.Join(projectPath, ".genius", "config.yaml")
		data, _ := os.ReadFile(configPath)
		var cfg map[string]interface{}
		yaml.Unmarshal(data, &cfg)
		if cfg == nil { cfg = make(map[string]interface{}) }

		cfg["deployment"] = map[string]string{
			"target":    "k8s", 
			"registry":  registry,
			"namespace": namespace,
			// On ne stocke plus "provider", c'est implicitement k8s
		}

		out, _ := yaml.Marshal(cfg)
		os.WriteFile(configPath, out, 0644)

		fmt.Println("\n✅ Cible configurée. Prêt à déployer !")
	},
}

func prompt(q string) string {
	fmt.Print(q)
	var s string
	fmt.Scanln(&s)
	return s
}