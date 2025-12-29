package scanner

import (
	"os"
	"path/filepath"
	"regexp"
)

// FindUsedEnvVars scanne le dossier pour trouver des patterns d'utilisation de vars
func FindUsedEnvVars(rootPath string) ([]string, error) {
	foundVars := make(map[string]bool)
	
	// Regex pour différents langages
	patterns := []*regexp.Regexp{
		// Python: os.getenv("VAR") ou os.environ["VAR"]
		regexp.MustCompile(`os\.(?:getenv|environ\.get|environ\[)\s*[\("']([A-Z_0-9]+)["']`),
		// Node.js: process.env.VAR ou process.env["VAR"]
		regexp.MustCompile(`process\.env\.([A-Z_0-9]+)`),
		regexp.MustCompile(`process\.env\[["']([A-Z_0-9]+)["']\]`),
		// Go: os.Getenv("VAR")
		regexp.MustCompile(`os\.Getenv\s*\(\s*["']([A-Z_0-9]+)["']`),
		// PHP: getenv('VAR') or $_ENV['VAR']
		regexp.MustCompile(`getenv\s*\(\s*["']([A-Z_0-9]+)["']`),
		regexp.MustCompile(`\$_ENV\[["']([A-Z_0-9]+)["']\]`),
	}

	err := filepath.Walk(rootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil { return nil }
		if info.IsDir() {
			if info.Name() == "node_modules" || info.Name() == ".git" || info.Name() == "venv" {
				return filepath.SkipDir
			}
			return nil
		}

		// On ne lit que les fichiers de code
		ext := filepath.Ext(path)
		if ext != ".py" && ext != ".js" && ext != ".ts" && ext != ".go" && ext != ".php" {
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil { return nil }

		for _, regex := range patterns {
			matches := regex.FindAllStringSubmatch(string(content), -1)
			for _, match := range matches {
				if len(match) > 1 {
					foundVars[match[1]] = true
				}
			}
		}
		return nil
	})

	// Convertir map en slice
	var results []string
	for v := range foundVars {
		results = append(results, v)
	}
	return results, err
}