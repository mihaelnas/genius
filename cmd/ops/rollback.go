package ops

import (
	"fmt"
	"os/exec"
	"github.com/spf13/cobra"
	"github.com/mihaelnas/genius/internal/global"
	"github.com/mihaelnas/genius/internal/utils"	
)

var targetVersion string

var RollbackCmd = &cobra.Command{
	Use:   "rollback [nom-du-service]",
	Short: "Revient à une version précédente (automatique ou spécifique)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		serviceName := args[0]

		reg, err := global.LoadRegistry()
		if err != nil || reg.CurrentProject == "" { return }
		projectPath := reg.Projects[reg.CurrentProject]

		_, registry, _, namespace := utils.GetGlobalConfig(projectPath)
		if namespace == "" { namespace = "default" }

		// CAS 1 : ROLLBACK CIBLÉ (Version précise)
		if targetVersion != "" {
			fmt.Printf("⏪ Restauration de la version %s pour %s...\n", targetVersion, serviceName)
			
			// On reconstruit le nom complet de l'image
			fullImage := fmt.Sprintf("%s/%s:%s", registry, serviceName, targetVersion)
			// (Appliquez le fix GCR ici si nécessaire comme dans deploy.go)

			// Commande K8s : Set Image
			// kubectl set image deployment/backend backend=gcr.io/...:v123
			k8sCmd := exec.Command("kubectl", "set", "image", "deployment/"+serviceName, 
				fmt.Sprintf("%s=%s", serviceName, fullImage),
				"-n", namespace,
			)
			
			if out, err := k8sCmd.CombinedOutput(); err != nil {
				fmt.Printf("❌ Erreur : %s\n", string(out))
				fmt.Println("   Vérifiez que la version existe avec 'genius history'.")
			} else {
				fmt.Println("✅ Version appliquée avec succès !")
			}
			return
		}

		// CAS 2 : ROLLBACK KUBERNETES STANDARD (Undo dernier déploiement)
		fmt.Printf("⏪ Annulation du dernier déploiement pour %s...\n", serviceName)
		cmdDeploy := exec.Command("kubectl", "rollout", "undo", "deployment/"+serviceName, "-n", namespace)
		if out, err := cmdDeploy.CombinedOutput(); err == nil {
			fmt.Printf("✅ Rollback réussi : %s", string(out))
		} else {
			fmt.Println("❌ Erreur rollback standard.")
		}
	},
}

func init() {
	RollbackCmd.Flags().StringVarP(&targetVersion, "version", "v", "", "Version cible (tag) pour le rollback")
}

// ... (getGlobalConfig doit être dispo ou copié) ...