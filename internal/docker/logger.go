package docker

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
)

// StreamLogs lance la commande docker compose logs
func StreamLogs(projectPath string, services []string, follow bool, tail int) error {
	// 1. Localiser le fichier compose généré
	// On suppose qu'il existe déjà car l'utilisateur a lancé 'genius run' avant.
	composePath := filepath.Join(projectPath, ".genius", "tmp", "docker-compose.gen.yml")

	if _, err := os.Stat(composePath); os.IsNotExist(err) {
		return fmt.Errorf("aucune configuration active trouvée. Avez-vous lancé 'genius run' ?")
	}

	// 2. Construire la commande
	// docker compose -f ... logs [-f] [--tail n] [service1 service2...]
	args := []string{"compose", "-f", composePath, "logs"}

	if follow {
		args = append(args, "-f") // Suivre en temps réel
	}

	if tail > 0 {
		args = append(args, "--tail", strconv.Itoa(tail))
	} else {
		// Par défaut, on évite d'afficher tout l'historique (trop long)
		args = append(args, "--tail", "100")
	}

	// Ajouter les services spécifiques si demandés (ex: "mon-api")
	if len(services) > 0 {
		args = append(args, services...)
	}

	cmd := exec.Command("docker", args...)

	// 3. Brancher les sorties sur le terminal de l'utilisateur
	// Cela préserve les couleurs natives de Docker Compose
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Printf("📜 Affichage des logs (Ctrl+C pour quitter)...\n")
	return cmd.Run()
}