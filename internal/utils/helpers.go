package utils

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// ---------------------------------------------------------
// STRUCTURES (Modèle de Données)
// ---------------------------------------------------------

type ServiceConfigMap struct {
	Name        string            `yaml:"name"`
	Type        string            `yaml:"type"`
	Language    string            `yaml:"language,omitempty"`
	Framework   string            `yaml:"framework,omitempty"`
	Image       string            `yaml:"image,omitempty"`
	Path        string            `yaml:"path,omitempty"`
	Dockerfile  string            `yaml:"dockerfile,omitempty"`
	Port        int               `yaml:"port"`
	
	// Environnements Multi-Niveaux
	Environment map[string]string `yaml:"environment,omitempty"` // Commun
	EnvLocal    map[string]string `yaml:"env_local,omitempty"`   // Localhost
	EnvDocker   map[string]string `yaml:"env_docker,omitempty"`  // Docker Compose
	EnvProd     map[string]string `yaml:"env_prod,omitempty"`    // Cloud / K8s
	
	Dependencies []string          `yaml:"dependencies,omitempty"`
	Volume       string            `yaml:"volume,omitempty"`
	DataPath     string            `yaml:"data_path,omitempty"`
	TestCmd      string            `yaml:"test_cmd,omitempty"`

	// Surcharge Multi-Cloud
	DeploymentProvider string            `yaml:"deployment_provider,omitempty"`
	DeploymentConfig   map[string]string `yaml:"deployment_config,omitempty"`

	// Scaling & Ressources
	Resources struct {
		Requests map[string]string `yaml:"requests,omitempty"`
		Limits   map[string]string `yaml:"limits,omitempty"`
	} `yaml:"resources,omitempty"`

	Placement struct {
		Replicas int `yaml:"replicas,omitempty"`
	} `yaml:"placement,omitempty"`

	// Exposition (Ingress/LB)
	Exposure struct {
		Type   string `yaml:"type,omitempty"`
		Domain string `yaml:"domain,omitempty"`
		Path   string `yaml:"path,omitempty"`
	} `yaml:"exposure,omitempty"`
}

type GlobalConfig struct {
	Deployment struct {
		Target    string			`yml:"target"`
		Registry  string            `yaml:"registry"`
		Namespace string            `yaml:"namespace"`
		Config    map[string]string `yaml:"config"`
	} `yaml:"deployment"`
}

// ---------------------------------------------------------
// IO HELPERS (Lecture/Ecriture)
// ---------------------------------------------------------

// ReadServiceConfig charge un fichier .genius/services/[name].yaml
func ReadServiceConfig(servicesDir, name string) (*ServiceConfigMap, error) {
	path := filepath.Join(servicesDir, name+".yaml")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, fmt.Errorf("service introuvable : %s", path)
	}
	data, err := os.ReadFile(path)
	if err != nil { return nil, err }
	
	var cfg ServiceConfigMap
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("erreur parsing yaml : %v", err)
	}
	return &cfg, nil
}

// WriteServiceConfig sauvegarde un fichier service
func WriteServiceConfig(servicesDir, name string, cfg *ServiceConfigMap) error {
	path := filepath.Join(servicesDir, name+".yaml")
	data, err := yaml.Marshal(cfg)
	if err != nil { return err }
	return os.WriteFile(path, data, 0644)
}

// GetGlobalConfig lit .genius/config.yaml et retourne les infos principales
func GetGlobalConfig(projectPath string) (target, registry string, config map[string]string, namespace string) {
	configPath := filepath.Join(projectPath, ".genius", "config.yaml")
	data, _ := os.ReadFile(configPath)
	
	var cfg GlobalConfig
	yaml.Unmarshal(data, &cfg)
	
	ns := cfg.Deployment.Namespace
	if ns == "" { ns = "default" }

	tgt := cfg.Deployment.Target
	if tgt == "" {
		tgt = "k8s"
	}

	return tgt, cfg.Deployment.Registry, cfg.Deployment.Config, ns
}

// ---------------------------------------------------------
// LOGIQUE HELPERS
// ---------------------------------------------------------

// IsContainerProvider vérifie si le provider nécessite Docker (K8s, GCP, AWS)
func IsContainerProvider(name string) bool {
	n := strings.ToLower(name)
	return n == "kubernetes" || n == "k8s" || strings.Contains(n, "google") || strings.Contains(n, "gcp") || strings.Contains(n, "aws")
}

// ExtractEnv cherche une valeur dans une map avec plusieurs clés possibles (insensible à la casse si besoin)
func ExtractEnv(env map[string]string, suffixes ...string) string {
	for k, v := range env {
		for _, s := range suffixes {
			if strings.HasSuffix(strings.ToUpper(k), strings.ToUpper(s)) {
				return v
			}
		}
	}
	return ""
}

// DetectRealPort scanne le Dockerfile pour trouver le vrai port EXPOSE
func DetectRealPort(svc ServiceConfigMap) int {
	realPort := svc.Port
	if realPort == 0 { realPort = 8080 }

	if svc.Path != "" && svc.Dockerfile != "" {
		dfPath := filepath.Join(svc.Path, svc.Dockerfile)
		content, err := os.ReadFile(dfPath)
		if err == nil {
			strContent := string(content)
			
			// Regex 1: EXPOSE 8000
			reExpose := regexp.MustCompile(`(?i)EXPOSE\s+(\d+)`)
			if m := reExpose.FindStringSubmatch(strContent); len(m) > 1 {
				fmt.Sscanf(m[1], "%d", &realPort)
			}
			
			// Regex 2: --port 8000 (uvicorn/gunicorn)
			reCmd := regexp.MustCompile(`--port["\s=]+(\d+)`)
			if m := reCmd.FindStringSubmatch(strContent); len(m) > 1 {
				fmt.Sscanf(m[1], "%d", &realPort)
			}
		}
	}
	return realPort
}

// Prompt demande une saisie utilisateur (CLI)
func Prompt(question string) string {
	fmt.Print(question)
	var s string
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		s = strings.TrimSpace(scanner.Text())
	}
	return s
}

// Confirm demande une validation Y/n
func Confirm(msg string) bool {
	fmt.Print(msg + " ")
	var input string
	fmt.Scanln(&input)
	input = strings.ToLower(strings.TrimSpace(input))
	return input == "" || input == "y" || input == "yes"
}