package docker

import (
	"bytes"
	"errors"
	"strings"
	"text/template"
)

type TemplateData struct {
	Port             int
	PythonEntrypoint string
	NodeInstallCmd   string
	NodeRunCmd       string
}

var templates = map[string]string{
	"Node.js": `FROM node:18-alpine
WORKDIR /app
COPY . .
RUN {{.NodeInstallCmd}}
EXPOSE {{.Port}}
CMD ["sh", "-c", "{{.NodeRunCmd}}"]
`,
	"Python": `FROM python:3.11-slim
WORKDIR /app
COPY requirements.txt ./
RUN pip install --no-cache-dir -r requirements.txt
COPY . .
EXPOSE {{.Port}}
CMD ["python", "{{.PythonEntrypoint}}"]
`,
	"Go": `FROM golang:1.22-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /app/app ./...

FROM alpine:3.20
WORKDIR /app
COPY --from=build /app/app /app/app
EXPOSE {{.Port}}
CMD ["./app"]
`,
}

func Generate(language string, port int, entrypoint, appDir string) (string, error) {
	tpl, ok := templates[language]
	if !ok {
		return "", errors.New("no Dockerfile template for this language")
	}

	pythonEntrypoint := "main.py"
	if language == "Python" {
		ep := strings.TrimSpace(entrypoint)
		ep = strings.TrimPrefix(ep, "python ")
		ep = strings.TrimSpace(ep)
		if ep != "" {
			pythonEntrypoint = ep
		}
	}

	nodeInstallCmd := "npm install"
	nodeRunCmd := "npm start"
	if language == "Node.js" {
		rel := strings.TrimSpace(appDir)
		if rel != "" && rel != "." {
			nodeInstallCmd = "npm install --prefix '" + rel + "'"
		}
		ep := strings.TrimSpace(entrypoint)
		if ep != "" {
			nodeRunCmd = ep
		}
	}

	parsed, err := template.New("dockerfile").Parse(tpl)
	if err != nil {
		return "", err
	}

	buf := new(bytes.Buffer)
	if err := parsed.Execute(buf, TemplateData{Port: port, PythonEntrypoint: pythonEntrypoint, NodeInstallCmd: nodeInstallCmd, NodeRunCmd: nodeRunCmd}); err != nil {
		return "", err
	}

	return strings.TrimSpace(buf.String()) + "\n", nil
}
