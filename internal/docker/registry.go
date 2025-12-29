package docker

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
	"strings"
)

// ListTags tente de récupérer les tags d'une image distante
func ListTags(fullImageURL string) ([]string, error) {
	// 1. Cas Google Cloud (GCR / Artifact Registry)
	if strings.Contains(fullImageURL, "gcr.io") || strings.Contains(fullImageURL, "pkg.dev") {
		return listTagsGCR(fullImageURL)
	}

	// 2. Cas Docker Hub (Public) - Simplifié
	if !strings.Contains(fullImageURL, "/") {
		fullImageURL = "library/" + fullImageURL
	}
	if !strings.Contains(fullImageURL, ".") { // Pas de domaine (ex: docker.io)
		return listTagsDockerHub(fullImageURL)
	}

	// 3. Fallback / Autres (AWS ECR...)
	// AWS ECR est complexe à scripter sans le SDK AWS. 
	// On retourne une erreur explicative pour l'instant.
	return nil, fmt.Errorf("listing des tags non supporté pour ce registry (seulement GCR/Artifact et DockerHub)")
}

// --- GCR IMPL (Via gcloud) ---
type gcrTag struct {
	Tags      []string `json:"tags"`
	Timestamp string   `json:"timestamp"` // On pourrait trier par date
}

func listTagsGCR(imageURL string) ([]string, error) {
	// gcloud container images list-tags [IMG] --format=json
	cmd := exec.Command("gcloud", "container", "images", "list-tags", imageURL, "--format=json", "--limit=10", "--sort-by=~timestamp")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("gcloud error: %v", err)
	}

	var data []gcrTag
	json.Unmarshal(output, &data)

	var tags []string
	for _, item := range data {
		if len(item.Tags) > 0 {
			tags = append(tags, item.Tags[0]) // On prend le premier tag
		}
	}
	return tags, nil
}

// --- DOCKER HUB IMPL (API V2) ---
func listTagsDockerHub(repo string) ([]string, error) {
	// ex: https://hub.docker.com/v2/repositories/library/postgres/tags
	url := fmt.Sprintf("https://hub.docker.com/v2/repositories/%s/tags/?page_size=10", repo)
	resp, err := http.Get(url)
	if err != nil { return nil, err }
	defer resp.Body.Close()

	var result struct {
		Results []struct {
			Name string `json:"name"`
		} `json:"results"`
	}
	json.NewDecoder(resp.Body).Decode(&result)

	var tags []string
	for _, r := range result.Results {
		tags = append(tags, r.Name)
	}
	return tags, nil
}