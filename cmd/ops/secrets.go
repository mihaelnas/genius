package ops

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/mihaelnas/genius/internal/global"
	"github.com/mihaelnas/genius/internal/security"
)

var SecretsCmd = &cobra.Command{
	Use:   "secrets",
	Short: "Gère les variables sensibles (API Keys, Passwords)",
}

var SetSecretCmd = &cobra.Command{
	Use:   "set [service] [KEY=VALUE]",
	Short: "Ajoute un secret sécurisé (Ne sera pas commité sur Git)",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		service := args[0]
		kv := strings.SplitN(args[1], "=", 2)
		if len(kv) != 2 {
			fmt.Println("Format invalide. Utilisez KEY=VALUE")
			return
		}

		reg, _ := global.LoadRegistry()
		projectPath := reg.Projects[reg.CurrentProject]

		err := security.SaveSecret(projectPath, service, kv[0], kv[1])
		if err != nil {
			fmt.Printf("❌ Erreur : %v\n", err)
			return
		}
		fmt.Printf("🔒 Secret %s ajouté pour %s (stocké dans .genius/secrets.yaml)\n", kv[0], service)
	},
}

func init() {
	SecretsCmd.AddCommand(SetSecretCmd)
}