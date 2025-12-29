package gcp

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type GKECluster struct {
	Name     string
	Location string // Zone ou Region
	Status   string
}

// ListClusters récupère la liste des clusters GKE du projet courant
func ListClusters() ([]GKECluster, error) {
	// gcloud container clusters list --format="value(name,location,status)"
	cmd := exec.Command("gcloud", "container", "clusters", "list", "--format=value(name,location,status)")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("impossible de lister les clusters (êtes-vous authentifié ?): %v", err)
	}

	var clusters []GKECluster
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	
	for _, line := range lines {
		parts := strings.Fields(line)
		if len(parts) >= 3 {
			clusters = append(clusters, GKECluster{
				Name:     parts[0],
				Location: parts[1],
				Status:   parts[2],
			})
		}
	}
	return clusters, nil
}

// ConnectToCluster configure kubectl pour pointer vers ce cluster
func ConnectToCluster(name, location string) error {
	fmt.Printf("🔌 Connexion au cluster GKE '%s' (%s)...\n", name, location)
	
	// gcloud container clusters get-credentials [NAME] --region/--zone [LOC]
	// On doit deviner si c'est region ou zone, mais gcloud est assez malin si on met juste le flag
	// La méthode sûre est de passer l'argument tel quel.
	
	// Astuce : location peut être us-central1 (region) ou us-central1-a (zone)
	flag := "--region"
	if strings.Count(location, "-") > 1 { // ex: us-central1-a a deux tirets
		flag = "--zone"
	}

	cmd := exec.Command("gcloud", "container", "clusters", "get-credentials", name, flag, location)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	
	return cmd.Run()
}


