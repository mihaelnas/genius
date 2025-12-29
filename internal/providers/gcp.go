package provider

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

type GCPProvider struct {
	ProjectID string
	Region    string
}

func NewGCPProvider(projectID, region string) *GCPProvider {
	return &GCPProvider{
		ProjectID: projectID,
		Region:    region,
	}
}

func (g *GCPProvider) Name() string { return "Google Cloud Platform" }

func (g *GCPProvider) CheckAuth() error {
	// Vérifie si gcloud est installé
	if _, err := exec.LookPath("gcloud"); err != nil {
		return fmt.Errorf("gcloud CLI n'est pas installé")
	}
	
	// Vérifie l'auth active
	cmd := exec.Command("gcloud", "auth", "print-access-token")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("non authentifié via gcloud. Lancez 'gcloud auth login'")
	}

	
	// L'option --quiet évite le prompt "Do you want to continue?"
	fmt.Println("🔑 Configuration automatique de Docker pour GCP...")
	cmdDockerAuth := exec.Command("gcloud", "auth", "configure-docker", "--quiet")
	
	// On ne veut pas forcément afficher la sortie standard qui est verbeuse, 
	// mais on veut voir les erreurs
	cmdDockerAuth.Stderr = os.Stderr
	
	if err := cmdDockerAuth.Run(); err != nil {
		// On ne bloque pas forcément ici car ça peut échouer si déjà configuré, 
		// mais on prévient.
		fmt.Printf("⚠️ Attention: Impossible de configurer docker-auth (%v)\n", err)
	}
	return nil
}

func (g *GCPProvider) GetRegistryURL(serviceName string) (string, error) {
	// Format GCR: gcr.io/[PROJECT-ID]/[SERVICE-NAME]
	if g.ProjectID == "" {
		return "", fmt.Errorf("project ID manquant pour GCP")
	}
	return fmt.Sprintf("gcr.io/%s/%s", g.ProjectID, serviceName), nil
}

func (g *GCPProvider) Deploy(ctx DeployContext, remoteImage string) error {
	fmt.Printf("🚀 Déploiement sur Cloud Run (%s)...\n", g.Region)

	// Commande : gcloud run deploy [nom] --image [url] --region [region] --platform managed --allow-unauthenticated
	args := []string{
		"run", "deploy", ctx.ServiceName,
		"--image", remoteImage,
		"--region", g.Region,
		"--platform", "managed",
		"--port", fmt.Sprintf("%d", ctx.Port),
		"--allow-unauthenticated", // Pour démo publique (A retirer pour prod privée)
	}

	// Si on trouve la clé magique, on ajoute le flag Cloud Run
	if connName, ok := ctx.Environment["__GCP_SQL_CONNECTION"]; ok {
		fmt.Printf("🔗 Attachement Cloud SQL : %s\n", connName)
		args = append(args, "--add-cloudsql-instances", connName)
		
		// On supprime la clé interne pour ne pas polluer les variables d'env
		delete(ctx.Environment, "__GCP_SQL_CONNECTION")
	}

	// Injection des variables d'env
	// Format: --set-env-vars KEY=VAL,KEY2=VAL2
	if len(ctx.Environment) > 0 {
		var envs []string
		for k, v := range ctx.Environment {
			// Echappement basique des virgules
			safeVal := strings.ReplaceAll(v, ",", "\\,")
			envs = append(envs, fmt.Sprintf("%s=%s", k, safeVal))
		}
		args = append(args, "--set-env-vars", strings.Join(envs, ","))
	}

	cmd := exec.Command("gcloud", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

// ProvisionDatabase crée une instance Cloud SQL si elle n'existe pas
func (g *GCPProvider) ProvisionDatabase(ctx DatabaseContext) (string, error) {
	instanceName := ctx.Name
	
	// 1. Vérification si l'instance existe
	fmt.Printf("🔍 Vérification de l'instance Cloud SQL '%s'...\n", instanceName)
	checkCmd := exec.Command("gcloud", "sql", "instances", "describe", instanceName, "--format=value(connectionName)")
	output, err := checkCmd.Output()
	
	connectionName := strings.TrimSpace(string(output))
	if err == nil && connectionName != "" {
		fmt.Printf("✅ L'instance existe déjà : %s\n", connectionName)
		return connectionName, nil
	}

	// 2. Préparation
	fmt.Printf("🏗️  Création de l'instance Cloud SQL (Tier: db-f1-micro)...\n")
	fmt.Println("☕ Prenez un café, cela va prendre 5 à 10 minutes.")

	dbVersion := "POSTGRES_15"
	if strings.Contains(ctx.Type, "mysql") { dbVersion = "MYSQL_8_0" }

	buildCreateCmd := func() *exec.Cmd {
		return exec.Command("gcloud", "sql", "instances", "create", instanceName,
			"--database-version", dbVersion,
			"--tier", "db-f1-micro",
			"--region", g.Region,
			"--root-password", ctx.Password,
			"--quiet",
		)
	}

	// 3. Première tentative
	createCmd := buildCreateCmd()
	out, err := createCmd.CombinedOutput()

	// 4. Gestion d'erreur "API Disabled" avec boucle de retry
	if err != nil {
		errorMsg := string(out)

		if strings.Contains(errorMsg, "sqladmin.googleapis.com") || 
		   strings.Contains(errorMsg, "SERVICE_DISABLED") {
			
			fmt.Println("⚠️  L'API Cloud SQL Admin n'est pas activée.")
			fmt.Println("⚙️  Activation en cours...")

			exec.Command("gcloud", "services", "enable", "sqladmin.googleapis.com").Run()
			fmt.Println("✅ API activée.")
			
			// BOUCLE DE RETRY (Propagation Delay)
			maxRetries := 5
			for i := 1; i <= maxRetries; i++ {
				fmt.Printf("⏳ Attente de la propagation Google Cloud (%d/%d)... (Attente 30s)\n", i, maxRetries)
				time.Sleep(30 * time.Second) // On attend que Google se réveille

				fmt.Println("🔄 Nouvelle tentative de création...")
				retryCmd := buildCreateCmd()
				retryOut, retryErr := retryCmd.CombinedOutput()

				if retryErr == nil {
					// SUCCÈS !
					err = nil 
					break
				}
				
				// Si c'est encore la même erreur, on continue la boucle
				if strings.Contains(string(retryOut), "sqladmin.googleapis.com") {
					continue
				} else {
					// Si c'est une AUTRE erreur (ex: nom déjà pris), on arrête
					return "", fmt.Errorf("erreur fatale lors du retry : %s", string(retryOut))
				}
			}
			
			if err != nil {
				return "", fmt.Errorf("timeout : l'API met trop de temps à s'activer. Réessayez dans 2 minutes")
			}

		} else {
			// Erreur standard (pas liée à l'API)
			fmt.Println(errorMsg)
			return "", fmt.Errorf("échec création DB : %v", err)
		}
	}

	// 5. Suite du processus (Database interne + Connection Name)
	fmt.Println("🗄️  Création de la base de données interne...")
	exec.Command("gcloud", "sql", "databases", "create", ctx.Name, "--instance", instanceName, "--quiet").Run()

	cmdConn := exec.Command("gcloud", "sql", "instances", "describe", instanceName, "--format=value(connectionName)")
	outConn, _ := cmdConn.Output()
	connectionName = strings.TrimSpace(string(outConn))

	return connectionName, nil
}


func (g *GCPProvider) GetInstanceIP(name string) (string, error) {
    // Récupère l'IP publique (type PRIMARY)
    cmd := exec.Command("gcloud", "sql", "instances", "describe", name, 
        "--format=value(ipAddresses[0].ipAddress)")
    
    out, err := cmd.Output()
    if err != nil {
        return "", err
    }
    return strings.TrimSpace(string(out)), nil
}