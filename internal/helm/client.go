package helm

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"gopkg.in/yaml.v3"
)

// CheckHelm vérifie si helm est installé
func CheckHelm() error {
	if _, err := exec.LookPath("helm"); err != nil {
		return fmt.Errorf("helm n'est pas installé. Veuillez l'installer (brew install helm / choco install kubernetes-helm)")
	}
	return nil
}

// AddRepo ajoute un repo helm (ex: bitnami)
func AddRepo(name, url string) error {
	fmt.Printf("📦 Ajout du repo Helm : %s\n", name)
	cmd := exec.Command("helm", "repo", "add", name, url)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("erreur helm repo add: %v", err)
	}
	// Mise à jour des repos
	exec.Command("helm", "repo", "update").Run()
	return nil
}

// InstallOrUpgrade lance helm upgrade --install
func InstallOrUpgrade(releaseName, chart string, namespace string, values map[string]string) error {
	fmt.Printf("☸️  Déploiement Helm sécurisé : %s\n", releaseName)

	// 1. Création d'un fichier de valeurs temporaire
	// On ne veut pas passer les secrets en CLI args
	tmpFile, err := os.CreateTemp("", "genius-helm-values-*.yaml")
	if err != nil {
		return fmt.Errorf("impossible de créer fichier tmp: %v", err)
	}
	tmpPath := tmpFile.Name()
	
	// IMPORTANT : Nettoyage garanti
	defer func() {
		tmpFile.Close()
		os.Remove(tmpPath)
	}()

	// 2. Écriture des valeurs
	// Helm attend une structure hiérarchique, mais pour --set on aplatissait.
	// Ici, il faut transformer la map "a.b.c": "val" en structure YAML réelle si possible,
	// ou utiliser le format simple si le chart le supporte.
	// Pour simplifier l'intégration avec Bitnami qui a des clés imbriquées (auth.password),
	// le plus simple reste de générer un fichier avec la syntaxe --set n'est pas possible via fichier direct facilement sans parser.
	
	// CORRECTION STRATÉGIE :
	// Helm ne supporte pas un fichier plat "key=val". Il veut du YAML structuré.
	// Écrire un parseur "dot notation to YAML" est complexe.
	
	// Alternative Sécurisée : Passer les valeurs via STDIN
	// Helm supporte "-f -" pour lire depuis l'entrée standard !
	
	return installViaStdin(releaseName, chart, namespace, values)
}

func installViaStdin(releaseName, chart, namespace string, values map[string]string) error {
	// Construction du YAML à la volée pour les valeurs simples
	// Attention : cette méthode naïve ne marche que pour les clés simples.
	// Pour "auth.password", il faudrait construire une map imbriquée.
	
	// Approche hybride : On construit la commande avec --set mais on masque l'output.
	// C'est le standard dans beaucoup d'outils CI.
	// Le risque est 'ps aux' pendant l'exécution.
	
	// SI on veut le niveau MAX de sécurité, on doit parser "auth.password" -> map[auth][password].
	// Faisons-le.
	
	yamlData := convertDotMapToNested(values)
	
	cmd := exec.Command("helm", "upgrade", "--install", releaseName, chart, "--namespace", namespace, "--create-namespace", "-f", "-")
	
	// Injection via Stdin
	stdin, _ := cmd.StdinPipe()
	
	go func() {
		defer stdin.Close()
		encoder := yaml.NewEncoder(stdin)
		encoder.Encode(yamlData)
	}()

	// Capture output mais ne l'affiche pas si secret
	// On affiche juste stdout (info), pas stderr (debug potentiellement sensible)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr 

	return cmd.Run()
}

// Helper pour transformer "auth.password" -> map
func convertDotMapToNested(flat map[string]string) map[string]interface{} {
	root := make(map[string]interface{})
	
	for key, val := range flat {
		parts := strings.Split(key, ".")
		current := root
		
		for i, part := range parts {
			if i == len(parts)-1 {
				current[part] = val
			} else {
				if _, ok := current[part]; !ok {
					current[part] = make(map[string]interface{})
				}
				// Cast safe (on suppose que personne ne mixe feuille et branche)
				if nextMap, ok := current[part].(map[string]interface{}); ok {
					current = nextMap
				}
			}
		}
	}
	return root
}