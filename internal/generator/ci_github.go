package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"text/template"
)

type CIMeta struct {
	ProjectName string
	Target      string // gcp, k8s, vercel
	Registry    string
	Namespace   string
	Services    []ServiceMeta
}

type ServiceMeta struct {
	Name     string
	Path     string
	Type     string
	Provider string // Permet de gérer le multi-cloud hybride dans la CI
}

// -------------------------------------------------------------------
// TEMPLATES
// -------------------------------------------------------------------

// Template pour Kubernetes (Standard)
const k8sTemplate = `name: Deploy [[ .ProjectName ]] to K8s

on:
  push:
    branches: [ "main" ]

env:
  REGISTRY: [[ .Registry ]]
  NAMESPACE: [[ .Namespace ]]

jobs:
  build-and-deploy:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout code
        uses: actions/checkout@v3

      # 1. Login Docker (Nécessaire pour Push)
      - name: Login to Docker Registry
        uses: docker/login-action@v2
        with:
          username: ${{ secrets.DOCKER_USERNAME }}
          password: ${{ secrets.DOCKER_PASSWORD }}

      # 2. Setup Kubectl
      - name: Set up Kubectl
        uses: azure/setup-kubectl@v3

      # 3. Inject Kubeconfig
      - name: Set Kubeconfig
        uses: azure/k8s-set-context@v1
        with:
          method: kubeconfig
          kubeconfig: ${{ secrets.KUBE_CONFIG }}

      [[ range .Services ]]
      [[ if eq .Provider "k8s" ]]
      # --- Service: [[ .Name ]] ---
      - name: Build & Push [[ .Name ]]
        run: |
          IMAGE_TAG=$REGISTRY/[[ .Name ]]:${{ github.sha }}
          docker build -t $IMAGE_TAG [[ .Path ]]
          docker push $IMAGE_TAG

      - name: Deploy [[ .Name ]] to K8s
        run: |
          # Note: Genius utilise une logique interne pour générer le YAML.
          # Dans une CI simple, on utilise souvent une image générique ou on remplace les tags.
          # Ici, nous allons utiliser 'kubectl set image' qui est la méthode impérative simple.
          
          # Assure que le deployment existe (pré-requis : avoir lancé genius deploy une fois en local pour créer les objets)
          kubectl set image deployment/[[ .Name ]] [[ .Name ]]=$REGISTRY/[[ .Name ]]:${{ github.sha }} -n $NAMESPACE
      [[ end ]]
      [[ end ]]
`

// Template pour GCP (Cloud Run)
const gcpTemplate = `name: Deploy [[ .ProjectName ]] to GCP

on:
  push:
    branches: [ "main" ]

env:
  PROJECT_ID: ${{ secrets.GCP_PROJECT_ID }}
  REGION: us-central1
  REGISTRY: [[ .Registry ]]

jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3

      - id: auth
        uses: google-github-actions/auth@v1
        with:
          credentials_json: '${{ secrets.GCP_CREDENTIALS }}'

      - name: Set up Cloud SDK
        uses: google-github-actions/setup-gcloud@v1

      - name: Configure Docker
        run: gcloud auth configure-docker

      [[ range .Services ]]
      [[ if eq .Provider "gcp" ]]
      # --- Service: [[ .Name ]] ---
      - name: Build & Push [[ .Name ]]
        run: |
          IMAGE_TAG=$REGISTRY/[[ .Name ]]:${{ github.sha }}
          docker build --platform linux/amd64 -t $IMAGE_TAG [[ .Path ]]
          docker push $IMAGE_TAG

      - name: Deploy [[ .Name ]]
        run: |
          gcloud run deploy [[ .Name ]] \
            --image $REGISTRY/[[ .Name ]]:${{ github.sha }} \
            --region $REGION \
            --platform managed \
            --allow-unauthenticated
      [[ end ]]
      [[ end ]]
`

// -------------------------------------------------------------------
// GENERATOR
// -------------------------------------------------------------------

func GenerateGithubAction(projectPath, target, registry, namespace string, services []ServiceMeta) error {
	// Sélection du template
	var tmplStr string
	switch target {
	case "k8s", "kubernetes":
		tmplStr = k8sTemplate
	case "gcp", "google":
		tmplStr = gcpTemplate
	default:
		// Fallback simple ou erreur (pour Vercel on pourrait ajouter un template aussi)
		return fmt.Errorf("générateur CI non implémenté pour la cible : %s", target)
	}

	data := CIMeta{
		ProjectName: filepath.Base(projectPath),
		Target:      target,
		Registry:    registry,
		Namespace:   namespace,
		Services:    services,
	}

	// Création dossier
	workflowsDir := filepath.Join(projectPath, ".github", "workflows")
	if err := os.MkdirAll(workflowsDir, 0755); err != nil {
		return err
	}

	destPath := filepath.Join(workflowsDir, "genius-deploy.yml")
	f, err := os.Create(destPath)
	if err != nil { return err }
	defer f.Close()

	// Utilisation de [[ ]] pour ne pas casser la syntaxe ${{ }} de GitHub
	t, err := template.New("ci").Delims("[[", "]]").Parse(tmplStr)
	if err != nil { return err }

	return t.Execute(f, data)
}