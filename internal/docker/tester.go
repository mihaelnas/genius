package docker

import (
	"fmt"
	"os"
	"os/exec"
)

// RunTestViaCompose utilise docker-compose pour lancer les tests
// Cela gère le réseau, les volumes et les dépendances (depends_on) automatiquement.
func RunTestViaCompose(composePath string, serviceName string, testCmd string) error {
	
	fmt.Printf("🐳 Utilisation de Docker Compose pour tester '%s'...\n", serviceName)

	// Commande : docker compose -f [file] run --rm [service] [cmd]
	// --rm : Supprime le conteneur de test après exécution (garde la DB propre)
	args := []string{
		"compose", 
		"-f", composePath, 
		"run", 
		"--rm", 
		// "--service-ports", // Décommentez si vous voulez debugger (expose les ports)
		serviceName, 
		"sh", "-c", testCmd,
	}

	cmd := exec.Command("docker", args...)
	
	// On connecte la sortie pour voir les logs des tests en temps réel
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Printf("🧪 Exécution : %s\n", testCmd)
	return cmd.Run()
}