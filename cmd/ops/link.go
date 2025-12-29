package ops

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/mihaelnas/genius/internal/global"
	"github.com/mihaelnas/genius/internal/scanner"
	"github.com/mihaelnas/genius/internal/utils" // Import des structs partagées
	
)

var LinkCmd = &cobra.Command{
	Use:   "link [source] [target]",
	Short: "Connecte un service à un autre (ou à une ressource)",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		sourceName := args[0]
		targetName := args[1]

		reg, err := global.LoadRegistry()
		if err != nil || reg.CurrentProject == "" {
			fmt.Println("❌ Aucun projet actif.")
			return
		}
		projectPath := reg.Projects[reg.CurrentProject]
		servicesDir := filepath.Join(projectPath, ".genius", "services")
		resourcesDir := filepath.Join(projectPath, ".genius", "resources")

		// 1. Lire la Source (Le Service qui a besoin de se connecter)
		sourceCfg, err := utils.ReadServiceConfig(servicesDir, sourceName)
		if err != nil {
			fmt.Printf("❌ Service source '%s' introuvable.\n", sourceName)
			return
		}

		// 2. Identifier la Cible (Est-ce un Service ou une Ressource ?)
		var targetSvc *utils.ServiceConfigMap
		var targetRes *ResourceConfig // Défini dans db.go ou utils

		// Essai Service
		targetSvc, errSvc := utils.ReadServiceConfig(servicesDir, targetName)
		// Essai Ressource
		targetRes, errRes := readResourceConfig(resourcesDir, targetName) // Helper local

		if errSvc != nil && errRes != nil {
			fmt.Printf("❌ Cible '%s' introuvable (ni service, ni ressource).\n", targetName)
			return
		}

		fmt.Printf("🕵️  Analyse du code de '%s'...\n", sourceName)
		detectedVars, _ := scanner.FindUsedEnvVars(sourceCfg.Path)

		// --- CAS 1 : LIAISON AVEC UNE RESSOURCE D'INFRA (PROD) ---
		if errRes == nil {
			fmt.Printf("🔗 Liaison avec la Ressource : %s (Infra)\n", targetName)
			
			if sourceCfg.EnvProd == nil { sourceCfg.EnvProd = make(map[string]string) }
			
			// Injection URL
			sourceCfg.EnvProd["DATABASE_URL"] = targetRes.Connection.URL
			if targetRes.Connection.ConnectionName != "" {
				sourceCfg.EnvProd["INSTANCE_CONNECTION_NAME"] = targetRes.Connection.ConnectionName
			}
			fmt.Printf("   ✅ DATABASE_URL injectée dans EnvProd (%s)\n", targetRes.Connection.URL)

			// Injection champs individuels
			prefix := strings.ToUpper(strings.ReplaceAll(targetName, "-", "_"))
			sourceCfg.EnvProd[prefix+"_USER"] = targetRes.Connection.User
			sourceCfg.EnvProd[prefix+"_PASSWORD"] = targetRes.Connection.Password
			sourceCfg.EnvProd[prefix+"_DB"] = targetRes.Connection.DBName
			
			// On ajoute la dépendance explicite
			addDependency(sourceCfg, targetName)
			
			utils.WriteServiceConfig(servicesDir, sourceName, sourceCfg)
			return
		}

		// --- CAS 2 : LIAISON AVEC UN AUTRE SERVICE (DEV/DOCKER) ---
		if errSvc == nil {
			fmt.Printf("🔗 Liaison avec le Service : %s (Code)\n", targetName)
			
			// Préparation des valeurs Docker vs Local
			dockerValues := make(map[string]string)
			localValues := make(map[string]string)
			
			// Host
			dockerValues["HOST"] = targetName // DNS Docker
			localValues["HOST"] = "localhost"
			
			portStr := fmt.Sprintf("%d", targetSvc.Port)
			dockerValues["PORT"] = portStr
			localValues["PORT"] = portStr

			// Construction URL (Si c'est une DB connue)
			if targetSvc.Image != "" {
				user := utils.ExtractEnv(targetSvc.Environment, "USER", "USERNAME")
				pass := utils.ExtractEnv(targetSvc.Environment, "PASSWORD", "PASS")
				if user == "" { user = "postgres" }
				if pass == "" { pass = "root" }
				
				dockerURL := fmt.Sprintf("postgresql://%s:%s@%s:%d/%s", user, pass, targetName, targetSvc.Port, targetName)
				localURL := fmt.Sprintf("postgresql://%s:%s@localhost:%d/%s", user, pass, targetSvc.Port, targetName)
				
				dockerValues["CONNECTION_URL"] = dockerURL
				localValues["CONNECTION_URL"] = localURL
			}

			// Assistant Interactif
			if sourceCfg.EnvDocker == nil { sourceCfg.EnvDocker = make(map[string]string) }
			if sourceCfg.EnvLocal == nil { sourceCfg.EnvLocal = make(map[string]string) }

			if val, ok := dockerValues["CONNECTION_URL"]; ok {
				fmt.Printf("   URL Docker : %s\n", val)
				suggestion := suggestVar(detectedVars, "URL", "URI", "DSN")
				userVar := askMapping("Variable à injecter ?", suggestion)
				if userVar != "" {
					sourceCfg.EnvDocker[userVar] = dockerValues["CONNECTION_URL"]
					sourceCfg.EnvLocal[userVar] = localValues["CONNECTION_URL"]
				}
			}

			addDependency(sourceCfg, targetName)
			utils.WriteServiceConfig(servicesDir, sourceName, sourceCfg)
			fmt.Println("\n✅ Configuration locale terminée ! Relancez 'genius run'.")
		}
	},
}

// ---------------------------------------------------------
// HELPERS LOCAUX
// ---------------------------------------------------------


func addDependency(cfg *utils.ServiceConfigMap, target string) {
	exists := false
	for _, dep := range cfg.Dependencies {
		if dep == target { exists = true }
	}
	if !exists {
		cfg.Dependencies = append(cfg.Dependencies, target)
	}
}

func suggestVar(detected []string, keywords ...string) string {
	for _, d := range detected {
		for _, k := range keywords {
			if strings.Contains(d, k) { return d }
		}
	}
	return ""
}

func askMapping(question, suggestion string) string {
	prompt := question
	if suggestion != "" {
		prompt = fmt.Sprintf("%s [Suggéré: %s] : ", question, suggestion)
	} else {
		prompt = prompt + " : "
	}
	fmt.Print(prompt)
	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	if input == "" { return suggestion }
	return input
}