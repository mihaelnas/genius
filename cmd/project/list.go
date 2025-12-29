package project

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"github.com/mihaelnas/genius/internal/global"
)

var ListCmd = &cobra.Command{
	Use:   "list",
	Short: "Liste tous les projets Genius enregistrés",
	Run: func(cmd *cobra.Command, args []string) {
		reg, err := global.LoadRegistry()
		if err != nil {
			fmt.Println("❌ Impossible de charger le registre.")
			return
		}

		if len(reg.Projects) == 0 {
			fmt.Println("Aucun projet enregistré. Utilisez 'genius init -e [nom]' pour commencer.")
			return
		}

		fmt.Println("🌍 Projets Genius enregistrés :")
		fmt.Println("")

		// Configuration du tableau (padding, alignement)
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
		fmt.Fprintln(w, "STATUS\tNOM\tCHEMIN")
		fmt.Fprintln(w, "------\t---\t------")

		for name, path := range reg.Projects {
			status := "  "
			if name == reg.CurrentProject {
				status = "🟢" // Indicateur visuel
			}
			fmt.Fprintf(w, "%s\t%s\t%s\n", status, name, path)
		}
		w.Flush()
	},
}