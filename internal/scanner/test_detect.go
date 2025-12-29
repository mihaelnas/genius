package scanner

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// DetectTestCommand essaie de deviner la commande de test
func DetectTestCommand(path string, lang string) string {
	// 1. Node.js : lire package.json
	if lang == "Node.js" || fileExists(path, "package.json") {
		pkgPath := filepath.Join(path, "package.json")
		content, err := os.ReadFile(pkgPath)
		if err == nil {
			var pkg map[string]interface{}
			json.Unmarshal(content, &pkg)
			if scripts, ok := pkg["scripts"].(map[string]interface{}); ok {
				if _, hasTest := scripts["test"]; hasTest {
					return "npm test"
				}
			}
		}
		return "npm test" // fallback standard
	}

	// 2. Python
	if lang == "Python" {
		if fileExists(path, "pytest.ini") || dirExists(filepath.Join(path, "tests")) {
			return "pytest"
		}
		return "python -m unittest discover"
	}

	// 3. Go
	if lang == "Go" {
		return "go test ./..."
	}

	// Par défaut
	return "echo 'Aucun test configuré'"
}
func fileExists(path string, filename string) bool {
	filePath := filepath.Join(path, filename)
	info, err := os.Stat(filePath)
	return err == nil && !info.IsDir()
}


func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}