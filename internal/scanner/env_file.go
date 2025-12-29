package scanner

import (
	"bufio"
	"os"
	"strings"
)

// ParseEnvFile lit les valeurs réelles contenues dans le .env
func ParseEnvFile(path string) (map[string]string, error) {
	envMap := make(map[string]string)
	file, err := os.Open(path)
	if err != nil { return nil, err } // Pas de fichier, pas grave
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") { continue }
		
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			val := strings.TrimSpace(parts[1])
			val = strings.Trim(val, `"'`) // Enlever les quotes
			envMap[key] = val
		}
	}
	return envMap, nil
}