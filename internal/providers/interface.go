package provider

type DeployContext struct {
	ServiceName string
	ServicePath string
	DockerImage string // Nom local de l'image
	Version     string // Tag (ex: v1, git-sha)
	Environment map[string]string
	Port        int
}

// DatabaseContext contient les infos pour créer la DB
type DatabaseContext struct {
	Name     string
	Type     string // postgres, mysql
	User     string
	Password string
}


type CloudProvider interface {
	// Name retourne le nom du provider (ex: "gcp", "aws")
	Name() string

	// CheckAuth vérifie si l'utilisateur est connecté (gcloud auth login...)
	CheckAuth() error

	// GetRegistryURL retourne l'URL où l'image doit être poussée
	// ex: gcr.io/mon-projet/mon-service
	GetRegistryURL(serviceName string) (string, error)

	// Deploy crée ou met à jour le service sur le cloud
	Deploy(ctx DeployContext, remoteImage string) error

	ProvisionDatabase(ctx DatabaseContext) (string, error)
}