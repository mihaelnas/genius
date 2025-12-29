package ops

import (
	"fmt"
	"os"
	"time"
	"os/exec"
	"strings"
	"path/filepath"
	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
	"github.com/mihaelnas/genius/internal/system"
	"github.com/mihaelnas/genius/internal/global"
)

// --- STYLE ---
var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#7D56F4")).MarginBottom(1)
	itemStyle  = lipgloss.NewStyle().PaddingLeft(2)
	selectedStyle = lipgloss.NewStyle().PaddingLeft(2).Foreground(lipgloss.Color("#04B575")).Bold(true)
	statusRunning = lipgloss.NewStyle().Foreground(lipgloss.Color("42")).SetString("🟢")
	statusStopped = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).SetString("🔴")
)

// --- MODEL ---
type model struct {
	choices  []string // Noms des services
	cursor   int      // Position du curseur
	status   map[string]bool // map[service]isRunning
	quitting bool
}

// Initialisation
func initialModel() model {
    // 1. Charger les services réels
	// Assuming `global` is a package that should be imported
	reg, _ := global.LoadRegistry()
    var services []string
    
    if reg.CurrentProject != "" {
        projectPath := reg.Projects[reg.CurrentProject]
        files, _ := os.ReadDir(filepath.Join(projectPath, ".genius", "services"))
        for _, f := range files {
            if filepath.Ext(f.Name()) == ".yaml" {
                name := strings.TrimSuffix(f.Name(), ".yaml")
                services = append(services, name)
            }
        }
    }

    // 2. Initialiser le status
    statusMap := make(map[string]bool)
    for _, s := range services {
        statusMap[s] = false // Sera mis à jour au premier tick
    }

    return model{
        choices: services,
        cursor:  0,
        status:  statusMap,
    }
}

// Init lance une commande au démarrage (ex: un Tick pour rafraichir)
func (m model) Init() tea.Cmd {
	return tickCmd()
}

// Tick pour rafraichir l'état docker
type tickMsg time.Time

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second*2, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

// Update gère les événements (clavier, timer)
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}
		case "enter", "l":
			// TODO: Ouvrir les logs du service sélectionné
			// Pour la V1, on peut juste afficher un message
		}

	case tickMsg:
		// ICI : On ferait un check docker ps réel
		// m.status = docker.GetContainerStatuses()
		for _, svc := range m.choices {
            m.status[svc] = isContainerRunning(svc)
        }
		return m, tickCmd()
	}

	return m, nil
}

// View affiche l'UI
func (m model) View() string {
	if m.quitting {
		return "Bye Genius !\n"
	}

	s := titleStyle.Render("🧠 GENIUS DASHBOARD") + "\n\n"

	for i, choice := range m.choices {
		cursor := " " 
		style := itemStyle
		
		if m.cursor == i {
			cursor = "👉"
			style = selectedStyle
		}

		// Status Icon
		icon := statusStopped.String()
		if m.status[choice] {
			icon = statusRunning.String()
		}

		s += fmt.Sprintf("%s %s %s\n", cursor, icon, style.Render(choice))
	}

	s += "\n[Q]uit • [Enter] Logs • [↑/↓] Naviguer\n"
	return s
}

// --- COMMANDE ---
var DashboardCmd = &cobra.Command{
	Use:   "dashboard",
	Short: "Lance le cockpit interactif (TUI)",
	Run: func(cmd *cobra.Command, args []string) {
		// Vérif basique Docker
		if !system.IsDockerRunning() {
			fmt.Println("Docker n'est pas lancé.")
			return
		}

		p := tea.NewProgram(initialModel())
		if _, err := p.Run(); err != nil {
			fmt.Printf("Erreur dashboard: %v", err)
			os.Exit(1)
		}
	},
}

func isContainerRunning(serviceName string) bool {
    // Astuce : Docker Compose nomme les conteneurs : [projet]_[service]_1
    // On fait un grep large pour trouver le service
    cmd := exec.Command("docker", "ps", "--format", "{{.Names}}")
    out, _ := cmd.Output()
    
    return strings.Contains(string(out), serviceName)
}
