package terraform

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
)

type InfraConfig struct {
	ProjectName string
	ProjectID   string // Optionnel (GCP)
	Region      string
}

// InitInfra génère les fichiers .tf
func InitInfra(projectPath string, provider string, cfg InfraConfig) error {
	tfDir := filepath.Join(projectPath, ".genius", "terraform")
	if err := os.MkdirAll(tfDir, 0755); err != nil {
		return err
	}

	// 1. Choix du Template
	var content string
	if provider == "gcp" {
		content = GcpTemplate
	} else if provider == "aws" {
		content = AwsTemplate
	} else {
		return fmt.Errorf("provider infra non supporté : %s", provider)
	}

	// 2. Écriture des fichiers
	if err := os.WriteFile(filepath.Join(tfDir, "main.tf"), []byte(content), 0644); err != nil { return err }
	if err := os.WriteFile(filepath.Join(tfDir, "variables.tf"), []byte(VariablesTemplate), 0644); err != nil { return err }

	// 3. Écriture des valeurs initiales (tfvars)
	tfvars := fmt.Sprintf(`
project_name = "%s"
project_id   = "%s"
region       = "%s"
node_count   = 1
`, cfg.ProjectName, cfg.ProjectID, cfg.Region)
	
	if err := os.WriteFile(filepath.Join(tfDir, "terraform.tfvars"), []byte(tfvars), 0644); err != nil { return err }

	fmt.Printf("✅ Code Terraform généré dans %s\n", tfDir)
	return nil
}

// Apply lance terraform init & apply
func Apply(projectPath string) error {
	tfDir := filepath.Join(projectPath, ".genius", "terraform")
	
	if _, err := exec.LookPath("terraform"); err != nil {
		return fmt.Errorf("terraform n'est pas installé")
	}

	// Init (idempotent, peut être lancé plusieurs fois)
	fmt.Println("🏗️  Initialisation de Terraform...")
	cmdInit := exec.Command("terraform", "init")
	cmdInit.Dir = tfDir
	if out, err := cmdInit.CombinedOutput(); err != nil {
		return fmt.Errorf("init failed: %s", string(out))
	}

	// Apply
	fmt.Println("🚀 Application de l'infrastructure (Cela peut prendre du temps)...")
	cmdApply := exec.Command("terraform", "apply", "-auto-approve")
	cmdApply.Dir = tfDir
	
	// On branche la sortie pour que l'utilisateur voie la progression
	cmdApply.Stdout = os.Stdout
	cmdApply.Stderr = os.Stderr
	
	return cmdApply.Run()
}

// Destroy détruit l'infrastructure
func Destroy(projectPath string) error {
	tfDir := filepath.Join(projectPath, ".genius", "terraform")
	
	fmt.Println("🔥 Destruction de l'infrastructure...")
	cmd := exec.Command("terraform", "destroy", "-auto-approve")
	cmd.Dir = tfDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	
	return cmd.Run()
}

// ScaleCluster met à jour le fichier tfvars et relance Apply
func ScaleCluster(projectPath string, count int) error {
	tfDir := filepath.Join(projectPath, ".genius", "terraform")
	tfVarsPath := filepath.Join(tfDir, "terraform.tfvars")

	// 1. Lire le fichier actuel
	content, err := os.ReadFile(tfVarsPath)
	if err != nil {
		return fmt.Errorf("impossible de lire la config actuelle: %v", err)
	}
	text := string(content)

	// 2. Remplacer la valeur node_count avec une Regex
	// On cherche "node_count = X" et on remplace par "node_count = Y"
	re := regexp.MustCompile(`node_count\s*=\s*\d+`)
	
	newText := ""
	if re.MatchString(text) {
		newText = re.ReplaceAllString(text, fmt.Sprintf("node_count = %d", count))
	} else {
		// Si pas trouvé (vieux fichier), on l'ajoute à la fin
		newText = text + fmt.Sprintf("\nnode_count = %d\n", count)
	}

	// 3. Écrire le fichier
	if err := os.WriteFile(tfVarsPath, []byte(newText), 0644); err != nil {
		return fmt.Errorf("erreur écriture config: %v", err)
	}

	fmt.Printf("📝 Configuration mise à jour (Nodes: %d)\n", count)

	// 4. Appliquer les changements
	return Apply(projectPath)
}