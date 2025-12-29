package project

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/mihaelnas/genius/internal/global" // Remplacez par votre module
)

var ProjectName string

var InitCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialise un nouveau projet Genius",
	Run: func(cmd *cobra.Command, args []string) {
		// 1. Vérification du nom
		if ProjectName == "" {
			fmt.Println("❌ Erreur: Vous devez spécifier un nom de projet avec -e ou --env")
			return
		}

		// 2. Création de la structure locale (.genius/)
		localGeniusDir := ".genius"
		if _, err := os.Stat(localGeniusDir); !os.IsNotExist(err) {
			fmt.Println("⚠️  Ce dossier est déjà un projet Genius.")
			return
		}

		fmt.Println("📂 Création de l'espace de travail...")
		os.MkdirAll(filepath.Join(localGeniusDir, "services"), 0755)
		os.MkdirAll(filepath.Join(localGeniusDir, "secrets"), 0700) // Sécurisé (chmod 700)

		// 3. Création des fichiers de base
		createFile(filepath.Join(localGeniusDir, "config.yaml"), fmt.Sprintf("project: %s\nversion: 1.0\n", ProjectName))
		createFile(filepath.Join(localGeniusDir, "env.yaml"), "global:\n  ENV: development\n")
		createFile(filepath.Join(localGeniusDir, ".gitignore"), "secrets/\ntmp/\n")

		// 4. Enregistrement dans le Global Registry
		reg, err := global.LoadRegistry()
		if err != nil {
			fmt.Printf("❌ Erreur de chargement registre global: %v\n", err)
			return
		}

		currentDir, _ := os.Getwd()
		err = reg.AddProject(ProjectName, currentDir)
		if err != nil {
			fmt.Printf("❌ Erreur de sauvegarde registre global: %v\n", err)
			return
		}

		fmt.Printf("✅ Projet '%s' initialisé avec succès !\n", ProjectName)
		fmt.Printf("📍 Enregistré dans le registre global : %s\n", currentDir)
	},
}

func createFile(path, content string) {
	os.WriteFile(path, []byte(content), 0644)
}

func init() {
	// Configuration des flags
	InitCmd.Flags().StringVarP(&ProjectName, "env", "e", "", "Nom unique du projet (ex: mon-projet)")
	InitCmd.MarkFlagRequired("env")
}