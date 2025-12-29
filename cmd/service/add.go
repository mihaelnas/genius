package service

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"github.com/spf13/cobra"
	"github.com/mihaelnas/genius/internal/ai"
	"github.com/mihaelnas/genius/internal/global"
	"github.com/mihaelnas/genius/internal/scanner"
	"gopkg.in/yaml.v2"
)

// Variables globales
var servicePath string
var serviceType string

var AddCmd = &cobra.Command{
	Use:   "add [nom-du-service]",
	Short: "Ajoute un service (Analyse & Génération 100% IA)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		serviceName := args[0]
		
		// 1. Setup Projet (Identique avant)
		reg, err := global.LoadRegistry()
		if err != nil || reg.CurrentProject == "" {
			fmt.Println("❌ Aucun projet actif.")
			return
		}
		projectPath := reg.Projects[reg.CurrentProject]
		

		if serviceType == "database" {
			addDatabaseService(projectPath, serviceName)
			return
		}




		// 2. Résolution chemin (Identique avant)
		fullServicePath := servicePath
		if !filepath.IsAbs(servicePath) {
			wd, _ := os.Getwd()
			fullServicePath = filepath.Join(wd, servicePath)
		}

		// 3. Lecture du contexte (NOUVEAU)
		fmt.Println("📖 Lecture des fichiers du projet...")
		contextContent, err := scanner.GetProjectContext(fullServicePath)
		if err != nil {
			fmt.Printf("❌ Erreur de lecture : %v\n", err)
			return
		}

		// 4. Détection IA (NOUVEAU)
		fmt.Println("🕵️  Analyse IA (Ollama) en cours...")
		lang, framework, err := ai.DetectStack(contextContent)
		if err != nil {
			fmt.Printf("❌ Erreur IA : %v\n", err)
			return
		}
		fmt.Printf("✅ Stack détectée : Langage=[%s], Framework=[%s]\n", lang, framework)

		// 5. Boucle de Génération (NOUVEAU : Validate/Regenerate)
		var dockerfileContent string
		
		for {
			fmt.Println("⏳ Génération du Dockerfile...")
			dockerfileContent, err = ai.GenerateDockerfile(contextContent, lang, framework)
			if err != nil {
				fmt.Printf("❌ Erreur génération : %v\n", err)
				return
			}

			fmt.Println("\n--- APERÇU DU DOCKERFILE ---")
			fmt.Println(dockerfileContent)
			fmt.Println("----------------------------")

			choice := promptUser("Que voulez-vous faire ? [V]alider / [R]égénérer / [A]nnuler : ")
			
			if choice == "v" || choice == "valider" {
				break // On sort de la boucle et on sauvegarde
			} else if choice == "a" || choice == "annuler" {
				fmt.Println("❌ Opération annulée.")
				return
			} else if choice == "r" || choice == "regenerer" {
				fmt.Println("🔄 Ok, on réessaie avec l'IA...")
				continue // On recommence la boucle
			}
		}

		// 6. Sauvegarde (Identique avant)
		destDockerPath := filepath.Join(fullServicePath, "Dockerfile")
		os.WriteFile(destDockerPath, []byte(dockerfileContent), 0644)
		saveServiceConfig(projectPath, serviceName, fullServicePath, lang,framework, dockerfileContent)
		
		fmt.Printf("✅ Service '%s' ajouté et Dockerfile créé !\n", serviceName)
	},
}


func addDatabaseService(projectPath, name string) {
	fmt.Println("🗄️  Ajout d'une base de données...")

	// 1. Choix du moteur (Menu interactif simple)
	fmt.Println("Choisissez le moteur :")
	fmt.Println("1. PostgreSQL")
	fmt.Println("2. MySQL")
	fmt.Println("3. Redis")
	fmt.Println("4. MongoDB")
	
	choice := promptUser("Votre choix [1-4] : ")
	
	var image, defaultPort, containerDataPath string
	var envVars = make(map[string]string)
	
	switch choice {
	case "1", "postgres":
		image = "postgres:15-alpine"
		defaultPort = "5432"
		containerDataPath = "/var/lib/postgresql/data"
		
		// Questions interactives
		fmt.Println("\n--- Configuration PostgreSQL ---")
		envVars["POSTGRES_USER"] = promptUserWithDefault("Utilisateur", "postgres")
		envVars["POSTGRES_PASSWORD"] = promptUserWithDefault("Mot de passe", "root") // TODO: Masquer la saisie
		envVars["POSTGRES_DB"] = promptUserWithDefault("Nom de la DB", name)

	case "2", "mysql":
		image = "mysql:8"
		defaultPort = "3306"
		containerDataPath = "/var/lib/mysql"

		fmt.Println("\n--- Configuration MySQL ---")
		envVars["MYSQL_ROOT_PASSWORD"] = promptUserWithDefault("Mot de passe Root", "root")
		envVars["MYSQL_DATABASE"] = promptUserWithDefault("Nom de la DB", name)
		envVars["MYSQL_USER"] = promptUserWithDefault("Utilisateur secondaire", "user")
		envVars["MYSQL_PASSWORD"] = promptUserWithDefault("Mot de passe secondaire", "password")

	case "3", "mongo":
		image = "mongo:latest"
		defaultPort = "27017"
		containerDataPath = "/data/db"

		fmt.Println("\n--- Configuration MongoDB ---")
		envVars["MONGO_INITDB_ROOT_USERNAME"] = promptUserWithDefault("Utilisateur Root", "admin")
		envVars["MONGO_INITDB_ROOT_PASSWORD"] = promptUserWithDefault("Mot de passe Root", "root")

	case "4", "redis":
		image = "redis:alpine"
		defaultPort = "6379"
		containerDataPath = "/data"
		fmt.Println("\n--- Redis (Pas d'auth par défaut en dev) ---")

	default:
		fmt.Println("❌ Choix invalide.")
		return
	}

	// 2. Gestion du Volume (Persistence)
	var volumeName string
	fmt.Println("\n--- Persistance des données ---")
	if promptUser("Voulez-vous persister les données ? [Y/n] : ") != "n" {
		defaultVol := fmt.Sprintf("%s-data", name)
		volumeName = promptUserWithDefault("Nom du volume Docker", defaultVol)
	}

	// 3. Sauvegarde
	servicesDir := filepath.Join(projectPath, ".genius", "services")
	os.MkdirAll(servicesDir, 0755)
	configPath := filepath.Join(servicesDir, name+".yaml")

	// Nouvelle structure complète
	type DbConfig struct {
		Name        string            `yaml:"name"`
		Type        string            `yaml:"type"`
		Image       string            `yaml:"image"`
		Port        int               `yaml:"port"`
		Environment map[string]string `yaml:"environment"` // Map pour les variables
		Volume      string            `yaml:"volume"`      // Nom du volume hôte
		DataPath    string            `yaml:"data_path"`   // Chemin interne conteneur
	}

	portInt := 0
	fmt.Sscanf(defaultPort, "%d", &portInt)

	cfg := DbConfig{
		Name:        name,
		Type:        "database",
		Image:       image,
		Port:        portInt,
		Environment: envVars,
		Volume:      volumeName,
		DataPath:    containerDataPath,
	}

	data, _ := yaml.Marshal(cfg)
	os.WriteFile(configPath, data, 0644)

	fmt.Printf("✅ Base de données '%s' configurée avec succès !\n", name)
}

// Helper pour demander avec valeur par défaut
func promptUserWithDefault(question, def string) string {
	res := promptUser(fmt.Sprintf("%s [%s] : ", question, def))
	if res == "" {
		return def
	}
	return res
}




// Fonction utilitaire pour la config YAML (Déjà vue, on la garde)
func saveServiceConfig(projectPath, name, path, lang, framework, dockerfileContent string) {
	servicesDir := filepath.Join(projectPath, ".genius", "services")
	os.MkdirAll(servicesDir, 0755)
	
	// 1. Détection des variables utilisées dans le CODE (Noms uniquement)
	// ex: ["DATABASE_URL", "API_KEY"]
	usedVars, _ := scanner.FindUsedEnvVars(path)

	// 2. Lecture des valeurs dans le fichier .ENV (Valeurs)
	// ex: {"DATABASE_URL": "postgres://localhost", "DEBUG": "true"}
	envValues, _ := scanner.ParseEnvFile(filepath.Join(path, ".env"))
	if envValues == nil {
		envValues = make(map[string]string)
	}

	// 3. Fusion Intelligente
	// On prépare la map pour env_local
	localEnv := make(map[string]string)
	dockerEnv := make(map[string]string)

	for k, v := range localEnv {
		// On copie la valeur par défaut
		newVal := v
		
		// Si la valeur contient "localhost" ou "127.0.0.1"
		if strings.Contains(v, "localhost") || strings.Contains(v, "127.0.0.1") {
			// On essaie de deviner si c'est une URL de DB
			// Si on a déjà ajouté une DB, on pourrait remplacer par son nom.
			// Mais ici on ne connait pas encore le nom de la DB.
			
			// Stratégie : On remplace "localhost" par une variable placeholder ou on laisse l'utilisateur faire le link.
			// Mieux : On remplace par "host.docker.internal" (marche souvent) ou on laisse tel quel
			// en attendant le "genius link".
			
			// MAIS LE MIEUX : C'est "genius link" qui va remplir env_docker !
		}
		dockerEnv[k] = newVal
	}

	fmt.Println("🔍 Analyse des variables d'environnement...")

	// D'abord, on met tout ce qui est dans le .env
	for k, v := range envValues {
		localEnv[k] = v
	}

	// Ensuite, on vérifie s'il manque des variables détectées dans le code
	for _, v := range usedVars {
		if _, exists := localEnv[v]; !exists {
			// Le code utilise cette variable, mais elle n'est pas dans le .env
			// On l'ajoute vide pour que l'utilisateur sache qu'il doit la configurer
			localEnv[v] = "" 
			fmt.Printf("   ⚠️  Variable '%s' détectée dans le code mais manquante dans .env (ajoutée vide)\n", v)
		}
	}

	if len(localEnv) > 0 {
		fmt.Printf("   ✅ %d variables ajoutées à la configuration locale.\n", len(localEnv))
	}

	// 4. Création de la Config
	type ServiceConfigMap struct {
		Name        string            `yaml:"name"`
		Type        string            `yaml:"type"`
		Language    string            `yaml:"language"`
		Framework   string            `yaml:"framework"`
		Path        string            `yaml:"path"`
		Dockerfile  string            `yaml:"dockerfile"`
		Port        int               `yaml:"port"`
		EnvLocal    map[string]string `yaml:"env_local"`
		EnvProd     map[string]string `yaml:"env_prod"`
		EnvDocker   map[string]string `yaml:"env_docker"`
		Environment map[string]string `yaml:"environment"`
	}

	cfg := ServiceConfigMap{ // Utilisez bien la struct ServiceConfigMap qui a env_local/env_prod
		Name:        name,
		Type:        serviceType,
		Language:    lang,
		Framework:   framework,
		Path:        path,
		Dockerfile:  "Dockerfile",
		Port:        detectPortFromDocker(dockerfileContent), 
		EnvLocal:    localEnv,                 // Pour Genius Run (Docker)
		EnvProd:     make(map[string]string),  // Pour Genius Deploy (Vide au début)
		EnvDocker:   dockerEnv,
		Environment: make(map[string]string),  // Variables communes
		
	}

	// 5. Sauvegarde
	configPath := filepath.Join(servicesDir, name+".yaml")
	data, _ := yaml.Marshal(cfg)
	os.WriteFile(configPath, data, 0644)
    
    fmt.Printf("💾 Service '%s' sauvegardé !\n", name)
}

// Petit helper pour extraire le port (vous l'aviez déjà inline)
func detectPortFromDocker(content string) int {
    // ... votre regex existante ...
    return 8080
}

func promptUser(msg string) string {
	fmt.Print(msg)
	var input string
	fmt.Scanln(&input)
	return strings.ToLower(strings.TrimSpace(input))
}

func init() {
    // Ici on attache les flags à la variable AddCmd
	AddCmd.Flags().StringVarP(&servicePath, "path", "p", ".", "Chemin vers le code source du service")
	AddCmd.Flags().StringVarP(&serviceType, "type", "t", "backend", "Type de service (backend, frontend, database)")
}