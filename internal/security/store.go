package security

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// SecretsMap : map[ServiceName]map[Key]Value
type SecretsMap map[string]map[string]string

func GetSecretsPath(projectPath string) string {
	return filepath.Join(projectPath, ".genius", "secrets.yaml")
}

func LoadSecrets(projectPath string) (SecretsMap, error) {
	path := GetSecretsPath(projectPath)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return make(SecretsMap), nil
	}

	data, err := os.ReadFile(path)
	if err != nil { return nil, err }

	var secrets SecretsMap
	if err := yaml.Unmarshal(data, &secrets); err != nil {
		return nil, err
	}
	if secrets == nil { secrets = make(SecretsMap) }
	return secrets, nil
}

func SaveSecret(projectPath, service, key, value string) error {
	secrets, err := LoadSecrets(projectPath)
	if err != nil { return err }

	if secrets[service] == nil {
		secrets[service] = make(map[string]string)
	}
	secrets[service][key] = value

	// Sauvegarde
	path := GetSecretsPath(projectPath)
	data, _ := yaml.Marshal(secrets)
	
	// 0600 = Lecture/Ecriture pour le propriétaire uniquement (Sécurité)
	if err := os.WriteFile(path, data, 0600); err != nil {
		return err
	}

	// S'assurer que secrets.yaml est ignoré par git
	ensureGitIgnore(projectPath)
	
	return nil
}

func ensureGitIgnore(projectPath string) {
	ignorePath := filepath.Join(projectPath, ".genius", ".gitignore")
	// On vérifie si secrets.yaml y est, sinon on l'ajoute
	// (Implémentation simplifiée : on l'écrit s'il n'existe pas)
	if _, err := os.Stat(ignorePath); os.IsNotExist(err) {
		os.WriteFile(ignorePath, []byte("secrets.yaml\n"), 0644)
	}
}