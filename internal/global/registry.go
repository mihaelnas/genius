package global

import (
	"os"
	"fmt"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Constants
const GlobalDirName = ".genius"
const RegistryFileName = "global.yaml"

// Registry définit la structure de ~/.genius/global.yaml
type Registry struct {
	CurrentProject string            `yaml:"current_project"`
	Projects       map[string]string `yaml:"projects"` // Nom -> Chemin Absolu
}

// GetRegistryPath retourne le chemin du fichier global.yaml
func GetRegistryPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, GlobalDirName, RegistryFileName), nil
}

// LoadRegistry lit le fichier de configuration global
func LoadRegistry() (*Registry, error) {
	path, err := GetRegistryPath()
	if err != nil {
		return nil, err
	}

	// Si le fichier n'existe pas, on retourne une config vide
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return &Registry{
			Projects: make(map[string]string),
		}, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var reg Registry
	if err := yaml.Unmarshal(data, &reg); err != nil {
		return nil, err
	}
	
	// Sécurité : initialiser la map si vide
	if reg.Projects == nil {
		reg.Projects = make(map[string]string)
	}

	return &reg, nil
}

// Save sauvegarde le registre sur le disque
func (r *Registry) Save() error {
	path, err := GetRegistryPath()
	if err != nil {
		return err
	}

	// S'assurer que le dossier ~/.genius existe
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	data, err := yaml.Marshal(r)
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

// AddProject ajoute un projet au registre et le définit comme courant
func (r *Registry) AddProject(name string, path string) error {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	r.Projects[name] = absPath
	r.CurrentProject = name
	return r.Save()
}

// SetCurrent change le projet actif
func (r *Registry) SetCurrent(name string) error {
	if _, exists := r.Projects[name]; !exists {
		return fmt.Errorf("le projet '%s' n'existe pas", name)
	}
	r.CurrentProject = name
	return r.Save()
}

// RemoveProject supprime un projet du registre
func (r *Registry) RemoveProject(name string) error {
	if _, exists := r.Projects[name]; !exists {
		return fmt.Errorf("le projet '%s' n'existe pas", name)
	}
	
	// Supprimer de la map
	delete(r.Projects, name)

	// Si on supprime le projet courant, on vide la sélection
	if r.CurrentProject == name {
		r.CurrentProject = ""
	}

	return r.Save()
}