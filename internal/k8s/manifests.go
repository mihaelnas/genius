package k8s

import (
	"fmt"
	"strings"
)

// GenerateDeployment génère le YAML pour un service stateless (API/Front)
func GenerateDeployment(name, image string, port int, env map[string]string, replicas int) string {
	envBlock := generateEnvBlock(env)
	
	return fmt.Sprintf(`
apiVersion: apps/v1
kind: Deployment
metadata:
  name: %s
  labels:
    app: %s
spec:
  replicas: %d
  selector:
    matchLabels:
      app: %s
  template:
    metadata:
      labels:
        app: %s
    spec:
      containers:
      - name: %s
        image: %s
        ports:
        - containerPort: %d
        env:
%s
`, name, name, replicas, name, name, name, image, port, envBlock)
}

// GenerateStatefulSet génère le YAML pour une DB (avec Volume)
func GenerateStatefulSet(name, image string, port int, env map[string]string, volumeName string) string {
	envBlock := generateEnvBlock(env)
	
	return fmt.Sprintf(`
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: %s
  labels:
    app: %s
spec:
  serviceName: %s
  replicas: 1
  selector:
    matchLabels:
      app: %s
  template:
    metadata:
      labels:
        app: %s
    spec:
      containers:
      - name: %s
        image: %s
        ports:
        - containerPort: %d
        env:
%s
        volumeMounts:
        - name: data
          mountPath: /var/lib/postgresql/data # TODO: Adapter selon l'image (mysql=/var/lib/mysql)
  volumeClaimTemplates:
  - metadata:
      name: data
    spec:
      accessModes: [ "ReadWriteOnce" ]
      resources:
        requests:
          storage: 1Gi # 1GB gratuit pour commencer
`, name, name, name, name, name, name, image, port, envBlock)
}

// GenerateService expose le pod en interne (ClusterIP) ou externe (LoadBalancer)
func GenerateService(name string, port int, isPublic bool) string {
	typeSvc := "ClusterIP"
	if isPublic {
		typeSvc = "LoadBalancer"
	}

	return fmt.Sprintf(`
apiVersion: v1
kind: Service
metadata:
  name: %s
spec:
  selector:
    app: %s
  ports:
    - protocol: TCP
      port: %d
      targetPort: %d
  type: %s
`, name, name, port, port, typeSvc)
}

// Helper pour formater les variables d'environnement
func generateEnvBlock(env map[string]string) string {
	var sb strings.Builder
	for k, v := range env {
		// On échappe les guillemets au cas où
		safeVal := strings.ReplaceAll(v, "\"", "\\\"")
		sb.WriteString(fmt.Sprintf("        - name: %s\n          value: \"%s\"\n", k, safeVal))
	}
	return sb.String()
}