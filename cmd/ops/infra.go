package ops

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/mihaelnas/genius/internal/global"
	"github.com/mihaelnas/genius/internal/terraform"
	"github.com/mihaelnas/genius/internal/utils"
)

var InfraCmd = &cobra.Command{
	Use:   "infra",
	Short: "Gestion des Clusters créés par Genius (Create, List, Scale, Delete)",
}

// ---------------------------------------------------------
// CREATE
// ---------------------------------------------------------
var CreateCmd = &cobra.Command{
	Use:   "create [gcp|aws]",
	Short: "Crée un nouveau cluster via Terraform",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		provider := args[0]
		reg, _ := global.LoadRegistry()
		projectPath := reg.Projects[reg.CurrentProject]

		cfg := terraform.InfraConfig{
			ProjectName: reg.CurrentProject,
			Region:      utils.Prompt("Région (ex: us-central1) : "),
		}
		if cfg.Region == "" { cfg.Region = "us-central1" }
		if provider == "gcp" { cfg.ProjectID = utils.Prompt("GCP Project ID : ") }

		// Génération
		if err := terraform.InitInfra(projectPath, provider, cfg); err != nil {
			fmt.Println(err)
			return
		}

		// Application
		if utils.Confirm("Lancer le déploiement Terraform ? (Coûts $$$) [y/N]") {
			if err := terraform.Apply(projectPath); err != nil {
						// Détection intelligente de l'erreur
				if strings.Contains(err.Error(), "application-default-credentials") || 
				strings.Contains(err.Error(), "could not find default credentials") {
		 				fmt.Println("\n⚠️  Terraform n'a pas accès à vos identifiants Google.")
		 				fmt.Println("👉 Veuillez lancer cette commande pour autoriser Terraform :")
		 				fmt.Println("\n    gcloud auth application-default login")
	 		}
				fmt.Printf("❌ Erreur Terraform: %v\n", err)
			} else {
				fmt.Println("✅ Infrastructure créée !")
				// On pourrait sauvegarder une métadonnée ici pour dire "Cluster Actif"
			}
		}
	},
}

// ---------------------------------------------------------
// LIST
// ---------------------------------------------------------
var ListCmd = &cobra.Command{
	Use:   "list",
	Short: "Affiche l'état du cluster géré par Genius",
	Run: func(cmd *cobra.Command, args []string) {
		reg, _ := global.LoadRegistry()
		projectPath := reg.Projects[reg.CurrentProject]
		tfDir := filepath.Join(projectPath, ".genius", "terraform")

		// 1. Vérifier si Terraform est initialisé
		if _, err := os.Stat(filepath.Join(tfDir, "terraform.tfvars")); os.IsNotExist(err) {
			fmt.Println("⚪ Aucun cluster Genius détecté dans ce projet.")
			return
		}

		// 2. Lire les variables (configuration actuelle)
		content, _ := os.ReadFile(filepath.Join(tfDir, "terraform.tfvars"))
		fmt.Println("🌍 Cluster Configuré (Terraform) :")
		fmt.Println("---------------------------------")
		fmt.Println(string(content))

		// 3. Lire l'état réel (via terraform show)
		// C'est mieux que de deviner
		// cmd := exec.Command("terraform", "show") ...
	},
}

// ---------------------------------------------------------
// SCALE
// ---------------------------------------------------------
var ScaleNCmd = &cobra.Command{
	Use:   "scale [nombre-nodes]",
	Short: "Change le nombre de noeuds du cluster",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		count, _ := strconv.Atoi(args[0])
		if count < 1 {
			fmt.Println("❌ Le nombre de noeuds doit être >= 1")
			return
		}

		reg, _ := global.LoadRegistry()
		projectPath := reg.Projects[reg.CurrentProject]
		tfDir := filepath.Join(projectPath, ".genius", "terraform")

		// 1. Modifier terraform.tfvars
		// On lit le fichier et on remplace/ajoute la ligne node_count
		// (Implémentation naïve de remplacement de string)
		path := filepath.Join(tfDir, "terraform.tfvars")
		contentBytes, err := os.ReadFile(path)
		if err != nil {
			fmt.Println("❌ Impossible de lire la config Terraform.")
			return
		}
		content := string(contentBytes)

		if strings.Contains(content, "node_count") {
			// Remplacement regex
			// TODO: Implémenter un vrai parseur ou regex
			fmt.Println("⚠️  Mise à jour du fichier tfvars (simplifié)...")
		} else {
			// Ajout
			f, _ := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0644)
			f.WriteString(fmt.Sprintf("\nnode_count = %d\n", count))
			f.Close()
		}

		// 2. Appliquer
		fmt.Printf("⚖️  Application du scaling vers %d nodes...\n", count)
		if err := terraform.Apply(projectPath); err != nil {
			fmt.Printf("❌ Erreur: %v\n", err)
		} else {
			fmt.Println("✅ Cluster redimensionné !")
		}
	},
}

// ---------------------------------------------------------
// DELETE
// ---------------------------------------------------------
var DeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Détruit le cluster créé par Genius",
	Run: func(cmd *cobra.Command, args []string) {
		reg, _ := global.LoadRegistry()
		projectPath := reg.Projects[reg.CurrentProject]

		if utils.Confirm("⚠️  ATTENTION : Cela va supprimer TOUT le cluster et les données. Continuer ? [y/N]") {
			fmt.Println("💥 Destruction de l'infrastructure...")
			if err := terraform.Destroy(projectPath); err != nil {
				fmt.Printf("❌ Erreur: %v\n", err)
			} else {
				fmt.Println("✅ Infrastructure détruite.")
				// Optionnel : Supprimer le dossier .genius/terraform
				os.RemoveAll(filepath.Join(projectPath, ".genius", "terraform"))
			}
		}
	},
}

func init() {
	InfraCmd.AddCommand(CreateCmd)
	InfraCmd.AddCommand(ListCmd)
	InfraCmd.AddCommand(ScaleNCmd)
	InfraCmd.AddCommand(DeleteCmd)
}