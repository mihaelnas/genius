package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	OllamaURL = "http://localhost:11434/api/generate"
	// Tu peux changer le modèle ici (ex: "gpt-oss:120b-cloud" si tu l'as, sinon "mistral")
	ModelName = "gpt-oss:120b-cloud" 
)

type Request struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

type Response struct {
	Response string `json:"response"`
}

func sendPrompt(prompt string) (string, error) {
	reqBody := Request{
		Model:  ModelName,
		Prompt: prompt,
		Stream: false,
	}
	jsonData, _ := json.Marshal(reqBody)

	client := http.Client{Timeout: 120 * time.Second} // 2 min timeout (analyse longue)
	resp, err := client.Post(OllamaURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("❌ Ollama unreachable: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var apiResp Response
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return "", err
	}
	return strings.TrimSpace(apiResp.Response), nil
}

// DetectStack demande à l'IA ce que c'est
func DetectStack(projectContext string) (string, string, error) {
	prompt := fmt.Sprintf(`
Analyse ce code source et détecte :
1. Le langage principal (ex: Python, Node.js, Go)
2. Le framework principal s'il y en a (ex: Django, Express, Gin, None)

Réponds UNIQUEMENT sous le format : "Langage, Framework" (rien d'autre).

Code du projet :
%s
`, projectContext)

	result, err := sendPrompt(prompt)
	if err != nil {
		return "Unknown", "None", err
	}

	// Parsing basique de la réponse "Python, FastAPI"
	parts := strings.Split(result, ",")
	lang := strings.TrimSpace(parts[0])
	framework := "None"
	if len(parts) > 1 {
		framework = strings.TrimSpace(parts[1])
	}

	return lang, framework, nil
}

// GenerateDockerfile demande le fichier final
func GenerateDockerfile(projectContext, lang, framework string) (string, error) {
	prompt := fmt.Sprintf(`
Tu es un expert DevOps et Docker.
Génère un Dockerfile optimisé, sécurisé et prêt pour la production pour ce projet.

Infos détectées :
- Langage : %s
- Framework : %s

Règles :
1. Utilise une image de base légère (alpine ou slim).
2. N'oublie pas d'exposer les ports.
3. N'écris AUCUN commentaire introductif, uniquement le code du Dockerfile.
4. Ne mets pas de blocs markdown (pas de `+"```"+`dockerfile).

Code du projet pour contexte :
%s
`, lang, framework, projectContext)

	content, err := sendPrompt(prompt)
	if err != nil {
		return "", err
	}

	// Nettoyage des artefacts markdown si l'IA désobéit
	content = strings.ReplaceAll(content, "```dockerfile", "")
	content = strings.ReplaceAll(content, "```", "")
	return strings.TrimSpace(content), nil
}