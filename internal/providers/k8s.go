package provider

import (
	"fmt"
	"github.com/mihaelnas/genius/internal/k8s"
)

type K8sProvider struct {
	Namespace string
}

func NewK8sProvider(namespace string) *K8sProvider {
	if namespace == "" { namespace = "genius-app" }
	return &K8sProvider{Namespace: namespace}
}

func (k *K8sProvider) Name() string { return "Kubernetes" }

func (k *K8sProvider) CheckAuth() error {
	return k8s.CheckKubectl()
}

func (k *K8sProvider) GetRegistryURL(serviceName string) (string, error) {
	// Ici, c'est le point délicat.
	// Pour pousser l'image, il nous faut un Registry (Docker Hub, GCR...).
	// Genius doit demander à l'utilisateur : "Quel est ton registry ?"
	// Pour l'instant, on va retourner une erreur si ce n'est pas configuré.
	return "", fmt.Errorf("K8s nécessite un Registry configuré (docker.io/user ou gcr.io/proj)")
}

// ProvisionDatabase sur K8s = Déployer un StatefulSet
func (k *K8sProvider) ProvisionDatabase(ctx DatabaseContext) (string, error) {
	fmt.Printf("📦 Provisioning Database in Cluster: %s\n", ctx.Name)
	
	// Variables pour la DB
	env := map[string]string{
		"POSTGRES_USER": ctx.User,
		"POSTGRES_PASSWORD": ctx.Password,
		"POSTGRES_DB": ctx.Name, // ou autre
	}

	// 1. Générer le StatefulSet
	// Note: Pour faire propre, il faudrait détecter l'image (postgres vs mysql) pour le bon mountPath
	manifest := k8s.GenerateStatefulSet(ctx.Name, "postgres:15-alpine", 5432, env, ctx.Name+"-data")
	
	// 2. Générer le Service (ClusterIP) pour que le backend puisse le joindre
	manifest += "\n---\n" + k8s.GenerateService(ctx.Name, 5432, false)

	// 3. Appliquer
	err := k8s.ApplyManifest(manifest, k.Namespace)
	if err != nil { return "", err }

	// Sur K8s, le "Connection String" est juste le nom du service !
	// C'est la beauté du DNS interne.
	return ctx.Name, nil // ex: "main-db"
}

func (k *K8sProvider) Deploy(ctx DeployContext, remoteImage string) error {
	fmt.Printf("🚀 Déploiement sur K8s (Namespace: %s)...\n", k.Namespace)

	// 1. Générer le Deployment
	manifest := k8s.GenerateDeployment(ctx.ServiceName, remoteImage, ctx.Port, ctx.Environment, 1)

	// 2. Générer le Service (Public ou Privé ?)
	// Pour l'instant, disons que si c'est un backend API, on le met public (LoadBalancer) pour tester.
	manifest += "\n---\n" + k8s.GenerateService(ctx.ServiceName, ctx.Port, true)

	// 3. Appliquer
	return k8s.ApplyManifest(manifest, k.Namespace)
}