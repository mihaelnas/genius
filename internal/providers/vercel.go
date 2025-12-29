package provider

import (
	"fmt"
	"os"
	"os/exec"
)

type VercelProvider struct {
	Token string // Optionnel si l'utilisateur est déjà login via CLI
}

func NewVercelProvider() *VercelProvider {
	return &VercelProvider{}
}

func (v *VercelProvider) Name() string { return "Vercel" }

func (v *VercelProvider) CheckAuth() error {
	// Vérifie si la CLI vercel est installée
	if _, err := exec.LookPath("vercel"); err != nil {
		return fmt.Errorf("vercel CLI n'est pas installée (npm i -g vercel)")
	}
	
	// Vérifie le login (vercel whoami)
	cmd := exec.Command("vercel", "whoami")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("non authentifié sur Vercel. Lancez 'vercel login'")
	}
	return nil
}

// Vercel n'utilise pas de Docker Registry, donc on retourne vide ou une string dummy
func (v *VercelProvider) GetRegistryURL(serviceName string) (string, error) {
	return "vercel-direct-upload", nil
}

func (v *VercelProvider) Deploy(ctx DeployContext, remoteImage string) error {
	fmt.Printf("🚀 Déploiement sur Vercel (Frontend: %s)...\n", ctx.ServiceName)

	// Commande : vercel deploy --prod [path]
	// On doit se placer dans le dossier du service ou passer le path
	
	// 1. Préparation des variables d'env
	// Vercel CLI permet d'ajouter des env vars via la commande `vercel env add` 
	// mais c'est complexe à scripter (interactif).
	// L'alternative simple : utiliser l'argument -e KEY=VAL lors du deploy
	
	args := []string{"deploy", "--prod", ctx.ServicePath}

	for k, val := range ctx.Environment {
		args = append(args, "--env", fmt.Sprintf("%s=%s", k, val))
	}

	// Pour éviter les prompts interactifs "Voulez-vous déployer ?", on ajoute --yes
	args = append(args, "--yes")

	cmd := exec.Command("vercel", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

func (v *VercelProvider) ProvisionDatabase(ctx DatabaseContext) (string, error) {
	return "", fmt.Errorf("le provider Vercel ne supporte pas le provisioning de base de données (Frontend only). Veuillez déployer votre DB sur GCP ou AWS")
}