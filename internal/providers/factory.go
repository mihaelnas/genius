package provider

import (
	"fmt"
	
)

func GetProvider(name string, config map[string]string) (CloudProvider, error) {
	switch name {
	case "gcp", "google":
		project := config["project_id"]
		region := config["region"]
		if region == "" { region = "us-central1" }
		return NewGCPProvider(project, region), nil
	
	case "vercel":
		return NewVercelProvider(), nil 
	
	case "aws":
		return nil, fmt.Errorf("AWS provider pas encore implémenté") // À venir
	
	case "k8s", "kubernetes":
		namespace := config["namespace"]
		if namespace == "" { namespace = "default" }
		return NewK8sProvider(namespace), nil

	default:
		return nil, fmt.Errorf("provider inconnu : %s", name)
	}
		
}