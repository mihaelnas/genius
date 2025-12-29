package system

import (
	"context"
	"os/exec"
	"runtime"
	"strings"
	"time"
	"fmt"
)

type SystemInfo struct {
	OS           string
	Arch         string
	DockerStatus bool
	DockerVersion string
}

// CheckSystem inspecte la machine hôte
func CheckSystem() SystemInfo {
	info := SystemInfo{
		OS:   runtime.GOOS,   // "windows", "linux", "darwin" (mac)
		Arch: runtime.GOARCH, // "amd64", "arm64"
	}

	// Vérification Docker
	// On lance "docker --version" avec un timeout pour ne pas bloquer
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "docker", "--version")
	output, err := cmd.Output()

	if err != nil {
		info.DockerStatus = false
		info.DockerVersion = "Not found"
	} else {
		info.DockerStatus = true
		info.DockerVersion = strings.TrimSpace(string(output))
	}

	return info
}

// IsDockerInstalled vérifie juste si le binaire existe
func IsDockerInstalled() bool {
	_, err := exec.LookPath("docker")
	return err == nil
}

// IsDockerRunning vérifie si le démon répond
func IsDockerRunning() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	// "docker info" renvoie une erreur si le démon est éteint, même si "docker --version" marche
	cmd := exec.CommandContext(ctx, "docker", "info")
	return cmd.Run() == nil
}

// StartDocker tente de lancer Docker Desktop
func StartDocker() error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "windows":
		// Chemin standard Windows. Peut varier.
		cmd = exec.Command("powershell", "-Command", "Start-Process 'C:\\Program Files\\Docker\\Docker\\Docker Desktop.exe'")
	case "darwin": // Mac
		cmd = exec.Command("open", "-a", "Docker")
	case "linux":
		cmd = exec.Command("systemctl", "start", "docker")
	default:
		return fmt.Errorf("OS non supporté pour le démarrage auto")
	}

	fmt.Println("⏳ Démarrage de Docker en cours... (Cela peut prendre ~30 secondes)")
	if err := cmd.Start(); err != nil {
		return err
	}

	// On attend que Docker soit prêt (polling)
	// On essaie pendant 60 secondes max
	for i := 0; i < 30; i++ {
		if IsDockerRunning() {
			return nil
		}
		time.Sleep(2 * time.Second)
		fmt.Print(".")
	}
	fmt.Println()

	return fmt.Errorf("timeout: Docker n'a pas démarré assez vite")
}