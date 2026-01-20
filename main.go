package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"text/template"

	flag "github.com/spf13/pflag"
)

type Config struct {
	OutDir     string
	Name       string
	Namespace  string
	WithSecret bool
}

const (
	tmplRelease = `apiVersion: helm.toolkit.fluxcd.io/v2
kind: HelmRelease
metadata:
  name: {{ .Name }}
  namespace: {{ .Namespace }}
spec:
  interval: 1m0s
  chart:
    spec:
      chart: {{ .Name }}
      version: "v0.0.0"
      sourceRef:
        kind: HelmRepository
        name: softlogic-helm-repository
        namespace: secrets
      interval: 5m
  releaseName: {{ .Name }}
  timeout: 10m0s
  valuesFrom:
    - kind: ConfigMap
      name: {{ .Name }}-values
`

	tmplKustomization = `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
namespace: {{ .Namespace }}
resources:
  - release.yaml
{{- if .WithSecret }}
  - secret.yaml
{{- end }}
configMapGenerator:
  - name: {{ .Name }}-values
    files:
      - values.yaml={{ .Name }}-values.yaml
configurations:
  - kustomizeconfig.yaml
`

	tmplKustomizeConfig = `nameReference:
- kind: ConfigMap
  version: v1
  fieldSpecs:
  - path: spec/valuesFrom/name
    kind: HelmRelease
`
)

func main() {
	log.SetFlags(0)

	var cfg Config

	flag.StringVarP(&cfg.Namespace, "namespace", "n", "", "Namespace (обязательно)")
	flag.BoolVar(&cfg.WithSecret, "secret", false, "Создать secret.yaml")
	flag.Parse()
	args := flag.Args()
	cfg.Name = args[0]

	if len(args) > 1 {
		cfg.OutDir = args[1]
	} else {
		cfg.OutDir = "."
	}

	if err := validateConfig(&cfg); err != nil {
		log.Fatal(err)
	}

	projectPath := filepath.Join(cfg.OutDir, cfg.Name)

	err := os.MkdirAll(projectPath, 0755)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("%s", "Generate files: "+projectPath)

	files := map[string]string{
		"release.yaml":            tmplRelease,
		"kustomization.yaml":      tmplKustomization,
		"kustomizeconfig.yaml":    tmplKustomizeConfig,
		cfg.Name + "-values.yaml": "",
	}

	if cfg.WithSecret {
		files["secret.yaml"] = ""
	}

	for filename, tmplContent := range files {
		fullPath := filepath.Join(projectPath, filename)

		err := generateFile(fullPath, tmplContent, cfg)
		if err != nil {
			log.Fatal(err)
		}

		log.Printf("Created: %s", filename)
	}

	os.Exit(0)
}

func validateConfig(cfg *Config) error {
	if cfg.Name == "" {
		return fmt.Errorf("флаг -n (name) обязателен")
	}
	if cfg.Namespace == "" {
		return fmt.Errorf("флаг -ns (namespace) обязателен")
	}
	if cfg.OutDir == "" {
		return fmt.Errorf("флаг -src (path) обязателен")
	}
	return nil
}

func generateFile(path, tmplStr string, cfg Config) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	if tmplStr == "" {
		return nil
	}

	t, err := template.New("").Parse(tmplStr)
	if err != nil {
		return err
	}

	return t.Execute(f, cfg)
}
