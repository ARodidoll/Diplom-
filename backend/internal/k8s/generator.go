package k8s

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"text/template"
)

type Input struct {
	ProjectID   string
	ProjectName string
	ProjectType string
	Port        int
	Image       string
}

type ManifestSet struct {
	Namespace string
	URL       string
	Files     map[string]string
}

type resourceProfile struct {
	CPU    string
	Memory string
}

func Generate(in Input) (ManifestSet, error) {
	slug := sanitize(in.ProjectName)
	if slug == "" {
		slug = "app"
	}
	namespace := "project-" + strings.ToLower(strings.ReplaceAll(in.ProjectID, "_", "-"))
	host := slug + ".platform.local"

	profile := resourcesFor(in.ProjectType)

	data := map[string]any{
		"Name":        slug,
		"Namespace":   namespace,
		"Image":       in.Image,
		"Port":        in.Port,
		"Host":        host,
		"CPU":         profile.CPU,
		"Memory":      profile.Memory,
		"IsBackend":   in.ProjectType == "backend",
		"MetricsPath": "/metrics",
	}

	files := map[string]string{}
	for filename, tpl := range templates {
		out, err := render(tpl, data)
		if err != nil {
			return ManifestSet{}, err
		}
		files[filename] = out
	}

	return ManifestSet{
		Namespace: namespace,
		URL:       fmt.Sprintf("http://%s", host),
		Files:     files,
	}, nil
}

func resourcesFor(projectType string) resourceProfile {
	switch strings.ToLower(projectType) {
	case "frontend":
		return resourceProfile{CPU: "100m", Memory: "128Mi"}
	case "worker":
		return resourceProfile{CPU: "300m", Memory: "512Mi"}
	default:
		return resourceProfile{CPU: "250m", Memory: "256Mi"}
	}
}

func sanitize(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	s = strings.ReplaceAll(s, "_", "-")
	s = strings.ReplaceAll(s, " ", "-")
	re := regexp.MustCompile(`[^a-z0-9-]+`)
	s = re.ReplaceAllString(s, "")
	s = strings.Trim(s, "-")
	if len(s) > 50 {
		s = s[:50]
		s = strings.Trim(s, "-")
	}
	return s
}

func render(tpl string, data map[string]any) (string, error) {
	t, err := template.New("k8s").Parse(strings.TrimSpace(tpl) + "\n")
	if err != nil {
		return "", err
	}
	var b bytes.Buffer
	if err := t.Execute(&b, data); err != nil {
		return "", err
	}
	return b.String(), nil
}

var templates = map[string]string{
	"namespace.yaml": `apiVersion: v1
kind: Namespace
metadata:
  name: {{.Namespace}}
`,
	"deployment.yaml": `apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{.Name}}
  namespace: {{.Namespace}}
spec:
  replicas: 1
  selector:
    matchLabels:
      app: {{.Name}}
  template:
    metadata:
      labels:
        app: {{.Name}}
    spec:
      containers:
        - name: {{.Name}}
          image: {{.Image}}
          imagePullPolicy: Always
          ports:
            - containerPort: {{.Port}}
          resources:
            requests:
              cpu: {{.CPU}}
              memory: {{.Memory}}
            limits:
              cpu: {{.CPU}}
              memory: {{.Memory}}
          readinessProbe:
{{- if .IsBackend }}
            httpGet:
              path: /health
              port: {{.Port}}
{{- else }}
            tcpSocket:
              port: {{.Port}}
{{- end }}
            initialDelaySeconds: 5
            periodSeconds: 10
          livenessProbe:
{{- if .IsBackend }}
            httpGet:
              path: /healthz
              port: {{.Port}}
{{- else }}
            tcpSocket:
              port: {{.Port}}
{{- end }}
            initialDelaySeconds: 10
            periodSeconds: 15
`,
	"service.yaml": `apiVersion: v1
kind: Service
metadata:
  name: {{.Name}}
  namespace: {{.Namespace}}
  labels:
    app: {{.Name}}
spec:
  type: ClusterIP
  selector:
    app: {{.Name}}
  ports:
    - name: http
      port: {{.Port}}
      targetPort: {{.Port}}
`,
	"ingress.yaml": `apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: {{.Name}}
  namespace: {{.Namespace}}
  annotations:
    kubernetes.io/ingress.class: nginx
spec:
  rules:
    - host: {{.Host}}
      http:
        paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: {{.Name}}
                port:
                  number: {{.Port}}
`,
	"servicemonitor.yaml": `apiVersion: monitoring.coreos.com/v1
kind: ServiceMonitor
metadata:
  name: {{.Name}}
  namespace: {{.Namespace}}
  labels:
    release: prometheus
spec:
  namespaceSelector:
    matchNames:
      - {{.Namespace}}
  selector:
    matchLabels:
      app: {{.Name}}
  endpoints:
    - port: http
      path: {{.MetricsPath}}
      interval: 30s
      scrapeTimeout: 10s
`,
	"hpa.yaml": `apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: {{.Name}}
  namespace: {{.Namespace}}
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: {{.Name}}
  minReplicas: 1
  maxReplicas: 5
  metrics:
    - type: Resource
      resource:
        name: cpu
        target:
          type: Utilization
          averageUtilization: 70
`,
	"kustomization.yaml": `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
namespace: {{.Namespace}}
resources:
  - namespace.yaml
  - deployment.yaml
  - service.yaml
  - ingress.yaml
  - servicemonitor.yaml
  - hpa.yaml
`,
}
