package ops

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/mihaelnas/genius/internal/global"
	"github.com/mihaelnas/genius/internal/providers"
	"github.com/mihaelnas/genius/internal/utils"
	"gopkg.in/yaml.v3"
)

var (
	dbProvider string
)

var DbCmd = &cobra.Command{
	Use:   "db",
	Short: "Gestion des bases de données managées (Cloud SQL, RDS)",
}

// ---------------------------------------------------------
// CREATE
// ---------------------------------------------------------
var DbCreateCmd = &cobra.Command{
	Use:   "create [nom-db]",
	Short: "Provisionne une base de données managée",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		dbName := args[0]
		
		reg, err := global.LoadRegistry()
		if err != nil || reg.CurrentProject == "" {
			fmt.Println("❌ Aucun projet actif.")
			return
		}
		projectPath := reg.Projects[reg.CurrentProject]
		_, _, globalConfig, _ := utils.GetGlobalConfig(projectPath)

		if dbProvider == "" {
			fmt.Println("☁️  Sur quel Cloud voulez-vous créer la DB ?")
			fmt.Println("1. Google Cloud SQL (Postgres)")
			fmt.Println("2. AWS RDS (Postgres)")
			ans := utils.Prompt("Choix [1] : ")
			if ans == "2" { dbProvider = "aws" } else { dbProvider = "gcp" }
		}

		fmt.Printf("\n⚙️  Configuration de %s sur %s\n", dbName, strings.ToUpper(dbProvider))
		user := utils.Prompt("Utilisateur [postgres] : ")
		if user == "" { user = "postgres" }
		pass := utils.Prompt("Mot de passe [auto] : ")
		if pass == "" { pass = "secret123" }

		// Init Provider
		cloud, err := provider.GetProvider(dbProvider, globalConfig)
		if err != nil {
			fmt.Printf("❌ Erreur init: %v\n", err)
			return
		}

		dbCtx := provider.DatabaseContext{
			Name: dbName, Type: "postgres", User: user, Password: pass,
		}

		fmt.Println("\n🚀 Lancement de la création... (5 à 10 minutes)")
		connName, err := cloud.ProvisionDatabase(dbCtx)
		if err != nil {
			fmt.Printf("❌ Echec création : %v\n", err)
			return
		}

		// RECUPERATION IP PUBLIQUE (Spécifique GCP)
		// On le fait ici pour éviter de modifier l'interface CloudProvider partout
		var ipAddress string
		if dbProvider == "gcp" || dbProvider == "google" {
			fmt.Printf("🔍 Récupération de l'IP publique pour %s...\n", dbName)
			// Commande gcloud pour choper l'IP
			// --format=value(ipAddresses[0].ipAddress) prend la première IP (souvent publique)
			out, ipErr := exec.Command("gcloud", "sql", "instances", "describe", dbName, "--format=value(ipAddresses[0].ipAddress)").Output()
			if ipErr == nil {
				ipAddress = strings.TrimSpace(string(out))
			} else {
				fmt.Println("⚠️  Impossible de récupérer l'IP. L'instance est peut-être privée.")
			}
		}

		// Construction URL
		// Priorité à l'URL TCP (IP) si dispo, sinon Socket (fallback)
		finalURL := ""
		if ipAddress != "" {
			finalURL = fmt.Sprintf("postgresql://%s:%s@%s:5432/%s", user, pass, ipAddress, dbName)
		} else {
			// Fallback Socket
			finalURL = fmt.Sprintf("postgresql://%s:%s@/%s?host=/cloudsql/%s", user, pass, dbName, connName)
		}

		// SAUVEGARDE RESSOURCE
		resCfg := ResourceConfig{
			Name:     dbName,
			Type:     "database",
			SubType:  "postgres",
			Provider: dbProvider,
		}
		resCfg.Connection.User = user
		resCfg.Connection.Password = pass
		resCfg.Connection.DBName = dbName
		resCfg.Connection.ConnectionName = connName
		resCfg.Connection.Host = ipAddress
		resCfg.Connection.URL = finalURL

		saveResource(projectPath, resCfg)

		fmt.Println("\n✅✅ BASE DE DONNÉES CRÉÉE AVEC SUCCÈS !")
		if ipAddress != "" {
			fmt.Printf("   Host (IP) : %s\n", ipAddress)
			fmt.Println("   👉 URL TCP (Compatible K8s/Local) :")
			fmt.Println("      " + finalURL)
		} else {
			fmt.Printf("   Connection Name : %s\n", connName)
			fmt.Println("   👉 URL Socket (Cloud Run uniquement) :")
			fmt.Println("      " + finalURL)
		}
		
		fmt.Printf("\n📋 Ressource sauvegardée : .genius/resources/%s.yaml\n", dbName)
	},
}

// ---------------------------------------------------------
// CONNECT
// ---------------------------------------------------------
var DbConnectCmd = &cobra.Command{
	Use:   "connect [nom-db]",
	Short: "Ouvre un shell SQL sur la base",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		dbName := args[0]
		reg, _ := global.LoadRegistry()
		projectPath := reg.Projects[reg.CurrentProject]
		
		res, err := readResourceConfig(filepath.Join(projectPath, ".genius", "resources"), dbName)
		if err != nil {
			fmt.Println("ℹ️  Ressource introuvable, essai Kubernetes...")
			connectK8s(dbName)
			return
		}

		if res.Provider == "gcp" {
			fmt.Printf("🔌 Connexion Cloud SQL %s...\n", res.Connection.ConnectionName)
			c := exec.Command("gcloud", "sql", "connect", res.Name, "--user="+res.Connection.User, "--quiet")
			c.Stdin = os.Stdin
			c.Stdout = os.Stdout
			c.Stderr = os.Stderr
			c.Run()
		}
	},
}

// ---------------------------------------------------------
// LIST
// ---------------------------------------------------------
var DbListCmd = &cobra.Command{
	Use:   "list",
	Short: "Liste les bases configurées",
	Run: func(cmd *cobra.Command, args []string) {
		reg, _ := global.LoadRegistry()
		projectPath := reg.Projects[reg.CurrentProject]
		resDir := filepath.Join(projectPath, ".genius", "resources")
		
		files, _ := os.ReadDir(resDir)
		fmt.Println("NOM                  | TYPE       | PROVIDER | IP")
		fmt.Println("---------------------------------------------------------")
		for _, f := range files {
			if filepath.Ext(f.Name()) == ".yaml" {
				res, _ := readResourceConfig(resDir, strings.TrimSuffix(f.Name(), ".yaml"))
				fmt.Printf("%-20s | %-10s | %-8s | %s\n", res.Name, res.SubType, res.Provider, res.Connection.Host)
			}
		}
	},
}

// ---------------------------------------------------------
// STRUCTURES & HELPERS
// ---------------------------------------------------------

type ResourceConfig struct {
	Name       string `yaml:"name"`
	Type       string `yaml:"type"`     
	SubType    string `yaml:"sub_type"` 
	Provider   string `yaml:"provider"` 
	Connection struct {
		Host           string `yaml:"host"`
		Port           int    `yaml:"port"`
		User           string `yaml:"user"`
		Password       string `yaml:"password"`
		DBName         string `yaml:"db_name"`
		ConnectionName string `yaml:"connection_name,omitempty"`
		URL            string `yaml:"url"`
	} `yaml:"connection"`
}

func saveResource(projectPath string, cfg ResourceConfig) {
	dir := filepath.Join(projectPath, ".genius", "resources")
	os.MkdirAll(dir, 0755)
	path := filepath.Join(dir, cfg.Name+".yaml")
	data, _ := yaml.Marshal(cfg)
	os.WriteFile(path, data, 0644)
}

func readResourceConfig(dir, name string) (*ResourceConfig, error) {
	path := filepath.Join(dir, name+".yaml")
	data, err := os.ReadFile(path)
	if err != nil { return nil, err }
	var cfg ResourceConfig
	yaml.Unmarshal(data, &cfg)
	return &cfg, nil
}

func connectK8s(serviceName string) {
	cmd := exec.Command("kubectl", "run", "-it", "--rm", "genius-sql-client",
		"--image=postgres:alpine", "--restart=Never",
		"--", "psql", "-h", serviceName, "-U", "postgres")
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Run()
}

func init() {
	DbCreateCmd.Flags().StringVar(&dbProvider, "provider", "", "Provider (gcp, aws)")
	DbCmd.AddCommand(DbCreateCmd)
	DbCmd.AddCommand(DbConnectCmd)
	DbCmd.AddCommand(DbListCmd)
}