package ops

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/mihaelnas/genius/internal/global"
	"github.com/mihaelnas/genius/internal/k8s"
	"github.com/mihaelnas/genius/internal/providers"
	"github.com/mihaelnas/genius/internal/utils"
)

// Stockage état
type ServiceOutput struct {
	ConnectionName string 
	User, Password, DBName, Host string
	Port int
	PublicURL string
}
var deploymentState = make(map[string]ServiceOutput)

var DeployCmd = &cobra.Command{
	Use:   "deploy",
	Short: "Déploie la stack (App sur K8s + DB sur Cloud SQL)",
	Run: func(cmd *cobra.Command, args []string) {
		reg, err := global.LoadRegistry()
		if err != nil || reg.CurrentProject == "" {
			fmt.Println("❌ Aucun projet actif.")
			return
		}
		projectPath := reg.Projects[reg.CurrentProject]

		globalTarget, globalRegistry, globalConfig, globalNs := utils.GetGlobalConfig(projectPath)
		if globalTarget == "" {
			fmt.Println("❌ Aucune cible configurée. Lancez 'genius target'.")
			return
		}

		fmt.Printf("🚀 Démarrage du déploiement (Cible: %s, Namespace: %s)\n", strings.ToUpper(globalTarget), globalNs)

		services, err := loadAndSortServices(projectPath)
		if err != nil { return }

		// BOUCLE DE DÉPLOIEMENT
		for _, svc := range services {
			fmt.Println("\n------------------------------------------------")
			fmt.Printf("🔄 Traitement : %s (%s)\n", svc.Name, svc.Type)

			// A. BASE DE DONNÉES (Cloud SQL)
			if svc.Type == "database" {
				if err := deployManagedDatabase(svc, globalConfig); err != nil {
					fmt.Printf("❌ Echec DB %s: %v\n", svc.Name, err)
					return
				}
				continue
			}

			// B. APPLICATION (K8s)
			k8sCloud, _ := provider.GetProvider("k8s", map[string]string{"namespace": globalNs})
			
			if err := deployAppOnK8s(k8sCloud, svc, globalRegistry, globalNs); err != nil {
				fmt.Printf("❌ Echec App %s: %v\n", svc.Name, err)
				return
			}
		}

		fmt.Println("\n✅✅ SUCCÈS TOTAL ! 🎉")
	},
}

// ---------------------------------------------------------
// LOGIQUE DATABASE
// ---------------------------------------------------------

func deployManagedDatabase(svc utils.ServiceConfigMap, globalConfig map[string]string) error {
	user := utils.ExtractEnv(svc.Environment, "USER", "USERNAME")
	pass := utils.ExtractEnv(svc.Environment, "PASSWORD", "PASS")
	dbName := utils.ExtractEnv(svc.Environment, "DB", "DATABASE", "NAME")
	if user == "" { user = "postgres" }
	if dbName == "" { dbName = svc.Name }

	projectID := globalConfig["project_id"]
	region := globalConfig["region"]
	if region == "" { region = "us-central1" }
	if projectID == "" {
		out, _ := exec.Command("gcloud", "config", "get-value", "project").Output()
		projectID = strings.TrimSpace(string(out))
	}

	if projectID == "" {
		return fmt.Errorf("impossible de déterminer le Project ID GCP")
	}

	gcpCloud := provider.NewGCPProvider(projectID, region)

	fmt.Printf("☁️  Provisioning Cloud SQL sur %s (%s)...\n", projectID, region)

	dbCtx := provider.DatabaseContext{
		Name: svc.Name, Type: svc.Image, User: user, Password: pass,
	}

	connString, err := gcpCloud.ProvisionDatabase(dbCtx)
	if err != nil { return err }

	output := ServiceOutput{
		ConnectionName: connString, 
		User: user, Password: pass, DBName: dbName, Port: 5432,
	}
	deploymentState[svc.Name] = output
	fmt.Printf("💾 Connexion Cloud mémorisée : %s\n", connString)
	
	return nil
}

// ---------------------------------------------------------
// LOGIQUE APP (KUBERNETES)
// ---------------------------------------------------------

func deployAppOnK8s(cloud provider.CloudProvider, svc utils.ServiceConfigMap, registry, namespace string) error {
	fullImageTag := ""
	
	// 1. BUILD & PUSH
	if registry != "" {
		version := fmt.Sprintf("v%d", time.Now().Unix())
		fullImageTag = fmt.Sprintf("%s/%s:%s", registry, svc.Name, version)
		if strings.Contains(registry, "gcr.io") && !strings.Contains(fullImageTag, "gcr.io/") {
			fullImageTag = fmt.Sprintf("%s:%s", registry, version)
		}

		fmt.Printf("🔨 Build & Push %s...\n", fullImageTag)
		exec.Command("docker", "build", "--platform", "linux/amd64", "-t", fullImageTag, svc.Path).Run()
		if err := exec.Command("docker", "push", fullImageTag).Run(); err != nil {
			return fmt.Errorf("push failed")
		}
	} else {
		return fmt.Errorf("registry manquant")
	}

	// 2. WIRING & SECRETS
	finalEnv := make(map[string]string)
	for k, v := range svc.Environment { finalEnv[k] = v }
	for k, v := range svc.EnvProd { finalEnv[k] = v } // Contient peut-être déjà INSTANCE_CONNECTION_NAME

	// Injection Dépendances (Live)
	for _, depName := range svc.Dependencies {
		if output, exists := deploymentState[depName]; exists {

			// Si le backend a une URL publique, on l'injecte !
            if output.PublicURL != "" {
                fmt.Printf("🔗 Injection URL API : %s\n", output.PublicURL)
                
                // On injecte sous plusieurs noms standards pour couvrir React/Vue/Vite/Next
                finalEnv["REACT_APP_API_URL"] = output.PublicURL
                finalEnv["VITE_API_URL"] = output.PublicURL
                finalEnv["NEXT_PUBLIC_API_URL"] = output.PublicURL
                finalEnv["API_URL"] = output.PublicURL
            }
			
			fmt.Printf("🔗 Link Actif vers %s\n", depName)
			// On injecte les infos fraîches (écrasent potentiellement EnvProd)
			finalEnv["INSTANCE_CONNECTION_NAME"] = output.ConnectionName
			
			// Pour être sûr d'avoir user/pass à jour
			dbURL := fmt.Sprintf("postgresql://%s:%s@127.0.0.1:5432/%s", 
					output.User, output.Password, output.DBName)
			finalEnv["DATABASE_URL"] = dbURL
		}
	}

	// -----------------------------------------------------------------
	// ⚡ CORRECTIF CRUCIAL : DÉTECTION DU PROXY SUR LES VARIABLES FINALES
	// -----------------------------------------------------------------
	// Même si la DB n'a pas été déployée à l'instant (ex: déjà existante et linkée),
	// on vérifie si finalEnv contient un Connection Name valide.
	
	connName := finalEnv["INSTANCE_CONNECTION_NAME"]
	if connName != "" && strings.Count(connName, ":") >= 2 {
        fmt.Printf("🛡️  Proxy Cloud SQL activé pour : %s\n", connName)
        finalEnv["_GENIUS_GCP_PROXY"] = connName
        
        // RECONSTRUCTION DE L'URL ENTIÈRE
        // On a besoin de User/Pass/DBName.
        // On les récupère depuis les variables d'env qui sont déjà chargées dans finalEnv
        // (soit via EnvProd, soit via EnvDocker)
        
        user := utils.ExtractEnv(finalEnv, "USER", "USERNAME")
        pass := utils.ExtractEnv(finalEnv, "PASSWORD", "PASS")
        dbName := utils.ExtractEnv(finalEnv, "DB", "DATABASE", "NAME")
        
        // Fallback si vide (pour éviter une URL cassée)
        if user == "" { user = "postgres" }
        if dbName == "" { dbName = "postgres" } // ou nom du service

        // Construction propre
        dbURL := fmt.Sprintf("postgresql://%s:%s@127.0.0.1:5432/%s", 
            user, pass, dbName)
        
        finalEnv["DATABASE_URL"] = dbURL
        fmt.Printf("   -> URL Localhost forcée : %s\n", dbURL)
    }
	// -----------------------------------------------------------------

	// 3. APPLY
	realPort := utils.DetectRealPort(svc)
	res := prepareResources(svc)
	replicas := svc.Placement.Replicas
	if replicas == 0 { replicas = 1 }

	fmt.Printf("☸️  Génération K8s (Sidecar: %v)...\n", finalEnv["_GENIUS_GCP_PROXY"] != "")
	
	manifest := k8s.TranslateService(
        svc.Name, 
        fullImageTag, 
        realPort, 
        finalEnv, 
        svc.Type, 
        res, 
        replicas,
        svc.Exposure.Type, svc.Exposure.Domain, svc.Exposure.Path,
    )
	
	if err := k8s.ApplyManifest(manifest, namespace); err != nil {
		return err
	}

	publicURL := ""

	if svc.Exposure.Type == "LoadBalancer" {
		fmt.Print("⏳ Attente de l'IP Publique (LoadBalancer)...")
		// Boucle d'attente (Polling kubectl)
		for i := 0; i < 12; i++ { // 1 minute max
			cmd := exec.Command("kubectl", "get", "service", svc.Name, "-n", namespace, "-o", "jsonpath={.status.loadBalancer.ingress[0].ip}")
			out, _ := cmd.Output()
			ip := strings.TrimSpace(string(out))
			if ip != "" {
				publicURL = "http://" + ip
				if svc.Port > 0 { publicURL += fmt.Sprintf(":%d", svc.Port) }
				fmt.Printf(" OK -> %s\n", publicURL)
				break
			}
			time.Sleep(5 * time.Second)
			fmt.Print(".")
		}
	} else if svc.Exposure.Type == "Ingress" {
		publicURL = "http://" + svc.Exposure.Domain // On suppose que le DNS est configuré
	} else {
        // Fallback ClusterIP (pour communication interne front->back en SSR)
        publicURL = fmt.Sprintf("http://%s:%d", svc.Name, svc.Port)
    }

		// SAUVEGARDE ÉTAT
	// On met à jour ou crée l'entrée
	out := deploymentState[svc.Name] // Récup existant (DB info) ou vide
	out.PublicURL = publicURL
    deploymentState[svc.Name] = out
	
	fmt.Printf("✅ %s déployé sur K8s !\n", svc.Name)
	return nil
}

// Helpers... (Gardez les mêmes qu'avant: prepareResources, loadAndSortServices)
func prepareResources(svc utils.ServiceConfigMap) map[string]interface{} {
	res := make(map[string]interface{})
	if len(svc.Resources.Requests) > 0 {
		res["requests"] = svc.Resources.Requests
	} else {
		res["requests"] = map[string]string{"cpu": "250m", "memory": "512Mi"}
	}
	return res
}

func loadAndSortServices(projectPath string) ([]utils.ServiceConfigMap, error) {
	servicesDir := filepath.Join(projectPath, ".genius", "services")
	files, err := os.ReadDir(servicesDir)
	if err != nil { return nil, err }

	var dbs, apps []utils.ServiceConfigMap
	for _, f := range files {
		if filepath.Ext(f.Name()) != ".yaml" { continue }
		name := strings.TrimSuffix(f.Name(), ".yaml")
		cfg, err := utils.ReadServiceConfig(servicesDir, name)
		if err != nil { continue }

		if cfg.Type == "database" { dbs = append(dbs, *cfg) } else { apps = append(apps, *cfg) }
	}
	return append(dbs, apps...), nil
}