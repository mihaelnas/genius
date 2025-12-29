package k8s

import (
	"bytes"
	"sort"
	"gopkg.in/yaml.v3"
)

// ---------------------------------------------------------
// STRUCTURES YAML KUBERNETES
// ---------------------------------------------------------

type K8sMeta struct {
	Name   string            `yaml:"name"`
	Labels map[string]string `yaml:"labels,omitempty"`
}

type K8sEnvVar struct {
	Name  string `yaml:"name"`
	Value string `yaml:"value"`
}

type K8sContainer struct {
	Name            string                 `yaml:"name"`
	Image           string                 `yaml:"image"`
	Ports           []map[string]int       `yaml:"ports,omitempty"` // omitempty car le proxy n'a pas de port exposé
	Args            []string               `yaml:"args,omitempty"`  // INDISPENSABLE pour le Proxy
	Env             []K8sEnvVar            `yaml:"env,omitempty"`
	Resources       map[string]interface{} `yaml:"resources,omitempty"`
	SecurityContext map[string]interface{} `yaml:"securityContext,omitempty"` // map[string]interface{} pour gérer bool/int
	VolumeMounts    []map[string]string    `yaml:"volumeMounts,omitempty"`
}

type K8sPodSpec struct {
	Containers      []K8sContainer `yaml:"containers"`
	SecurityContext map[string]int `yaml:"securityContext,omitempty"`
}

type K8sTemplate struct {
	Metadata K8sMeta    `yaml:"metadata"`
	Spec     K8sPodSpec `yaml:"spec"`
}

type K8sSelector struct {
	MatchLabels map[string]string `yaml:"matchLabels"`
}

// Structure générique pour Deployment (et potentiellement StatefulSet si besoin)
type K8sWorkload struct {
	ApiVersion string      `yaml:"apiVersion"`
	Kind       string      `yaml:"kind"`
	Metadata   K8sMeta     `yaml:"metadata"`
	Spec       struct {
		Replicas             int           `yaml:"replicas"`
		ServiceName          string        `yaml:"serviceName,omitempty"`
		Selector             K8sSelector   `yaml:"selector"`
		Template             K8sTemplate   `yaml:"template"`
		VolumeClaimTemplates []interface{} `yaml:"volumeClaimTemplates,omitempty"`
	} `yaml:"spec"`
}

type K8sService struct {
	ApiVersion string  `yaml:"apiVersion"`
	Kind       string  `yaml:"kind"`
	Metadata   K8sMeta `yaml:"metadata"`
	Spec       struct {
		Selector map[string]string `yaml:"selector"`
		Ports    []struct {
			Protocol   string `yaml:"protocol"`
			Port       int    `yaml:"port"`
			TargetPort int    `yaml:"targetPort"`
		} `yaml:"ports"`
		Type string `yaml:"type"`
	} `yaml:"spec"`
}

// INGRESS
type K8sIngress struct {
	ApiVersion string      `yaml:"apiVersion"`
	Kind       string      `yaml:"kind"`
	Metadata   K8sMeta     `yaml:"metadata"`
	Spec       IngressSpec `yaml:"spec"`
}

type IngressSpec struct {
	Rules []IngressRule `yaml:"rules"`
}

type IngressRule struct {
	Host string `yaml:"host,omitempty"`
	Http struct {
		Paths []IngressPath `yaml:"paths"`
	} `yaml:"http"`
}



// ---------- INGRESS STRUCTURES ----------

type K8sIngressServicePort struct {
	Number int `yaml:"number"`
}

type K8sIngressService struct {
	Name string                `yaml:"name"`
	Port K8sIngressServicePort `yaml:"port"`
}

type K8sIngressBackend struct {
	Service K8sIngressService `yaml:"service"`
}

type IngressPath struct {
	Path     string            `yaml:"path"`
	PathType string            `yaml:"pathType"`
	Backend  K8sIngressBackend `yaml:"backend"`
}

// ---------------------------------------------------------
// TRADUCTEUR
// ---------------------------------------------------------

func TranslateService(name string, image string, configuredPort int, env map[string]string, svcType string, resources map[string]interface{}, replicas int, exposureType, domain, path string) string {
	
	var output bytes.Buffer
	encoder := yaml.NewEncoder(&output)
	encoder.SetIndent(2)

	// 1. ANALYSE DU BESOIN DE PROXY (Sidecar)
	// Genius injecte cette variable spéciale si le service dépend d'une Cloud SQL
	var cloudSqlInstance string
	if val, ok := env["_GENIUS_GCP_PROXY"]; ok {
		cloudSqlInstance = val
		delete(env, "_GENIUS_GCP_PROXY") // On retire la variable interne pour qu'elle n'apparaisse pas dans l'app
	}

	// 2. PRÉPARATION ENVIRONNEMENT
	var envList []K8sEnvVar
	// On trie les clés pour avoir un YAML stable
	keys := make([]string, 0, len(env))
	for k := range env { keys = append(keys, k) }
	sort.Strings(keys)
	for _, k := range keys {
		envList = append(envList, K8sEnvVar{Name: k, Value: env[k]})
	}

	// 3. CONTENEUR PRINCIPAL (L'Application)
	mainContainer := K8sContainer{
		Name:      name,
		Image:     image,
		Ports:     []map[string]int{{"containerPort": configuredPort}},
		Env:       envList,
		Resources: resources,
	}

	// Liste des conteneurs du Pod
	containers := []K8sContainer{mainContainer}

	// 4. INJECTION SIDECAR (Si Cloud SQL détecté)
	if cloudSqlInstance != "" {
		// Le proxy Cloud SQL permet de se connecter à localhost:5432
		proxyContainer := K8sContainer{
			Name:  "cloud-sql-proxy",
			// Image officielle Google (légère)
			Image: "gcr.io/cloud-sql-connectors/cloud-sql-proxy:2.1.0",
			// Commande pour ouvrir le port 5432 sur localhost
			Args: []string{
				"--port=5432",
				cloudSqlInstance, // "projet:region:instance"
			},
			// Ressources minimales pour ne pas bloquer Autopilot
			Resources: map[string]interface{}{
				"requests": map[string]string{"cpu": "100m", "memory": "256Mi"},
			},
			// Sécurité
			SecurityContext: map[string]interface{}{
				"runAsNonRoot": true,
			},
		}
		containers = append(containers, proxyContainer)
	}

	// 5. GÉNÉRATION DEPLOYMENT
	labels := map[string]string{"app": name}
	
	// On crée toujours un Deployment maintenant (plus de StatefulSet car DB Managée)
	deployment := K8sWorkload{
		ApiVersion: "apps/v1",
		Kind:       "Deployment",
		Metadata:   K8sMeta{Name: name, Labels: labels},
	}
	deployment.Spec.Replicas = replicas
	if replicas == 0 { deployment.Spec.Replicas = 1 }
	
	deployment.Spec.Selector = K8sSelector{MatchLabels: labels}
	deployment.Spec.Template = K8sTemplate{
		Metadata: K8sMeta{Labels: labels},
		Spec: K8sPodSpec{
			Containers: containers, // Contient App + Proxy éventuel
		},
	}

	encoder.Encode(deployment)
	output.WriteString("---\n")

	// 6. GÉNÉRATION SERVICE
	k8sType := "ClusterIP"
	if exposureType == "LoadBalancer" {
		k8sType = "LoadBalancer"
	}

	svcK8s := K8sService{
		ApiVersion: "v1", Kind: "Service", Metadata: K8sMeta{Name: name},
	}
	svcK8s.Spec.Selector = labels
	svcK8s.Spec.Ports = []struct{Protocol string `yaml:"protocol"`; Port int `yaml:"port"`; TargetPort int `yaml:"targetPort"`}{
		{Protocol: "TCP", Port: configuredPort, TargetPort: configuredPort},
	}
	svcK8s.Spec.Type = k8sType
	encoder.Encode(svcK8s)

	// 7. GÉNÉRATION INGRESS (Optionnel)
if exposureType == "Ingress" {
	if path == "" {
		path = "/"
	}

	ingress := K8sIngress{
		ApiVersion: "networking.k8s.io/v1",
		Kind:       "Ingress",
		Metadata:   K8sMeta{Name: name + "-ingress"},
		Spec: IngressSpec{
			Rules: []IngressRule{
				{
					Host: domain,
					Http: struct{ Paths []IngressPath `yaml:"paths"` }{
						Paths: []IngressPath{
							{
								Path:     path,
								PathType: "Prefix",
								Backend: K8sIngressBackend{
									Service: K8sIngressService{
										Name: name,
										Port: K8sIngressServicePort{
											Number: configuredPort,
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}

	encoder.Encode(ingress)
}


	return output.String()
}