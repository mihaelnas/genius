package k8s

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// ApplyManifest écrit le YAML dans un pipe vers kubectl apply -f -
func ApplyManifest(manifestContent string, namespace string) error {
	// Création du namespace si besoin (commande silencieuse)
	exec.Command("kubectl", "create", "namespace", namespace).Run()

	cmd := exec.Command("kubectl", "apply", "-n", namespace, "-f", "-")
	
	// On injecte le YAML via l'entrée standard (stdin)
	cmd.Stdin = strings.NewReader(manifestContent)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Println("☸️  Application de la configuration Kubernetes...")
	return cmd.Run()
}

// CheckKubectl vérifie que l'outil est là et connecté
func CheckKubectl() error {
	if _, err := exec.LookPath("kubectl"); err != nil {
		return fmt.Errorf("kubectl n'est pas installé")
	}
	// Vérifie la connexion au cluster
	if err := exec.Command("kubectl", "cluster-info").Run(); err != nil {
		return fmt.Errorf("kubectl n'est pas connecté à un cluster")
	}
	return nil
}