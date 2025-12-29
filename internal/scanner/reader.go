package scanner

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Fichiers à ignorer absolument pour ne pas saturer l'IA
var ignoredDirs = map[string]bool{
	".git":         true,
	"node_modules": true,
	"vendor":       true,
	".genius":      true,
	"__pycache__":  true,
	"dist":         true,
	"build":        true,
}

// Extensions pertinentes pour la détection
var relevantExts = map[string]bool{
	".json": true, ".toml": true, ".xml": true, ".yaml": true, ".yml": true, // Config
	".py": true, ".js": true, ".ts": true, ".go": true, ".java": true, ".php": true, // Code
	".lock": true, ".txt": true, // Deps
}

// GetProjectContext lit les fichiers clés et retourne une grosse chaîne de caractères
func GetProjectContext(rootPath string) (string, error) {
	var contextBuilder strings.Builder

	err := filepath.Walk(rootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}

		// Gestion des dossiers ignorés
		if info.IsDir() {
			if ignoredDirs[info.Name()] {
				return filepath.SkipDir
			}
			return nil
		}

		// Filtrage par extension ou fichiers spécifiques (Dockerfile, Makefile...)
		ext := filepath.Ext(path)
		if !relevantExts[ext] && info.Name() != "Dockerfile" && info.Name() != "Makefile" {
			return nil
		}

		// Lire le fichier (Limitation à 2KB par fichier pour éviter les buffers overflow)
		content, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		// On tronque si le fichier est trop gros
		text := string(content)
		if len(text) > 2000 {
			text = text[:2000] + "\n... (truncated)"
		}

		relPath, _ := filepath.Rel(rootPath, path)
		contextBuilder.WriteString(fmt.Sprintf("\n--- File: %s ---\n%s\n", relPath, text))
		
		// Sécurité : si le contexte total dépasse 10000 caractères, on arrête pour ne pas planter Ollama
		if contextBuilder.Len() > 12000 {
			return fmt.Errorf("stop_walk") // Astuce pour arrêter le Walk
		}

		return nil
	})

	if err != nil && err.Error() != "stop_walk" {
		return "", err
	}

	return contextBuilder.String(), nil
}