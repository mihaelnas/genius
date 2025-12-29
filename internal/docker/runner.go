package docker

import (
	"fmt"
	"os"
	"os/exec"
)

// RunCompose lance docker compose up
func RunCompose(composePath string, detached bool) error {
	args := []string{"compose","-f", composePath, "up", "--build", "--remove-orphans"}
	if detached {
		args = append(args, "-d")
	}

	cmd := exec.Command("docker", args...)
	
	// On connecte la sortie standard pour voir les logs en couleur dans le terminal
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	
	fmt.Printf("🐳 Démarrage de la stack Docker (Fichier: %s)...\n", composePath)
	return cmd.Run()
}

// StopCompose arrête et supprime les conteneurs
func StopCompose(composePath string) error {
	// "down" est plus propre que "stop" car il supprime aussi le réseau virtuel
	// --remove-orphans nettoie les conteneurs qui ne sont plus dans le fichier yaml
	args := []string{"compose", "-f", composePath, "down", "--remove-orphans"}

	cmd := exec.Command("docker", args...)
	
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	
	fmt.Printf("🛑 Arrêt de la stack Docker (Fichier: %s)...\n", composePath)
	return cmd.Run()
}