package docker

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"


	"gopkg.in/yaml.v3"
)

// ServiceConfig représente le fichier .genius/services/*.yaml
type ServiceConfig struct {
	Name        string            `yaml:"name"`
	Type        string            `yaml:"type"`
	Path        string            `yaml:"path"`
	Dockerfile  string            `yaml:"dockerfile"`
	Image       string            `yaml:"image"`
	Port        int               `yaml:"port"` // Port Hôte (Localhost)
	Environment map[string]string `yaml:"environment"`
	EnvLocal    map[string]string `yaml:"env_local"`
	EnvDocker   map[string]string `yaml:"env_docker"`
	Dependencies []string          `yaml:"dependencies"`
	Volume       string            `yaml:"volume"`
	DataPath     string            `yaml:"data_path"`
}

type ComposeConfig struct {
	Version  string                    `yaml:"version"`
	Services map[string]ComposeService `yaml:"services"`
	Volumes  map[string]interface{}    `yaml:"volumes,omitempty"`
	Networks map[string]interface{}    `yaml:"networks,omitempty"`
}

type ComposeService struct {
	Build       *BuildObj         `yaml:"build,omitempty"`
	Image       string            `yaml:"image,omitempty"`
	Ports       []string          `yaml:"ports,omitempty"`
	Environment map[string]string `yaml:"environment,omitempty"`
	Volumes     []string          `yaml:"volumes,omitempty"`
	DependsOn   []string          `yaml:"depends_on,omitempty"`
	Networks    []string          `yaml:"networks,omitempty"`
}

type BuildObj struct {
	Context    string `yaml:"context"`
	Dockerfile string `yaml:"dockerfile"`
}

func GenerateComposeFile(projectPath string) (string, error) {
	servicesDir := filepath.Join(projectPath, ".genius", "services")
	networkName := "genius-network"

	compose := ComposeConfig{
		Version:  "3.8",
		Services: make(map[string]ComposeService),
		Volumes:  make(map[string]interface{}),
		Networks: make(map[string]interface{}),
	}

	compose.Networks[networkName] = map[string]string{"driver": "bridge"}

	files, err := os.ReadDir(servicesDir)
	if err != nil {
		return "", fmt.Errorf("impossible de lire le dossier services: %v", err)
	}

	for _, f := range files {
		if filepath.Ext(f.Name()) != ".yaml" { continue }

		content, _ := os.ReadFile(filepath.Join(servicesDir, f.Name()))
		var svc ServiceConfig
		if err := yaml.Unmarshal(content, &svc); err != nil {
			fmt.Printf("⚠️ Erreur parsing %s: %v\n", f.Name(), err)
			continue
		}

		compSvc := ComposeService{
			Environment: make(map[string]string),
			Networks:    []string{networkName},
			DependsOn:   svc.Dependencies,
		}

		// --- VARIABLES ENV ---
		if svc.Environment != nil {
			for k, v := range svc.Environment { compSvc.Environment[k] = v }
		}
		sourceEnv := svc.EnvDocker
		if len(sourceEnv) == 0 { sourceEnv = svc.EnvLocal }
		for k, v := range sourceEnv { compSvc.Environment[k] = v }

		// --- BUILD & PORTS ---
		if svc.Path != "" {
			compSvc.Build = &BuildObj{
				Context:    svc.Path,
				Dockerfile: svc.Dockerfile,
			}
			compSvc.Volumes = []string{fmt.Sprintf("%s:/app", svc.Path)}
			
			// INTELLIGENCE PORT : Mapping Hôte -> Conteneur
			hostPort := svc.Port
			containerPort := DetectInternalPort(svc) // On relit le Dockerfile
			
			if hostPort > 0 {
				mapping := fmt.Sprintf("%d:%d", hostPort, containerPort)
				compSvc.Ports = []string{mapping}
				
				if hostPort != containerPort {
					fmt.Printf("🔌 Mapping Port intelligent pour %s : %s (Hôte) -> %s (Interne)\n", svc.Name, strconv.Itoa(hostPort), strconv.Itoa(containerPort))
				}
			}
		} 
		
		if svc.Image != "" {
			compSvc.Image = svc.Image
			if svc.Port > 0 {
				compSvc.Ports = []string{fmt.Sprintf("%d:%d", svc.Port, svc.Port)}
			}
			if svc.Volume != "" && svc.DataPath != "" {
				mapping := fmt.Sprintf("%s:%s", svc.Volume, svc.DataPath)
				compSvc.Volumes = []string{mapping}
				compose.Volumes[svc.Volume] = map[string]string{}
			}
		}

		compose.Services[svc.Name] = compSvc
	}

	if len(compose.Volumes) == 0 { compose.Volumes = nil }

	tmpDir := filepath.Join(projectPath, ".genius", "tmp")
	os.MkdirAll(tmpDir, 0755)
	
	composePath := filepath.Join(tmpDir, "docker-compose.gen.yml")
	file, err := os.Create(composePath)
	if err != nil { return "", err }
	defer file.Close()

	encoder := yaml.NewEncoder(file)
	encoder.SetIndent(2)
	encoder.Encode(compose)

	return composePath, nil
}

// detectInternalPort ouvre le Dockerfile pour trouver le vrai EXPOSE
func DetectInternalPort(svc ServiceConfig) int {
	// Par défaut, on retourne le port configuré dans le YAML
	// Si le YAML dit 8080, on suppose que le conteneur écoute sur 8080
	defaultPort := svc.Port
	if defaultPort == 0 { defaultPort = 8080 }

	// Si pas de Dockerfile (ex: base de données), on fait confiance au YAML
	if svc.Path == "" || svc.Dockerfile == "" {
		return defaultPort
	}

	dockerfilePath := filepath.Join(svc.Path, svc.Dockerfile)
	content, err := os.ReadFile(dockerfilePath)
	if err != nil {
		return defaultPort
	}

	// Regex pour trouver "EXPOSE 3000" ou "EXPOSE 8000"
	re := regexp.MustCompile(`(?i)EXPOSE\s+(\d+)`)
	matches := re.FindStringSubmatch(string(content))

	if len(matches) > 1 {
		port, err := strconv.Atoi(matches[1])
		if err == nil {
			return port
		}
	}

	return defaultPort
}