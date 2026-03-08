package main

import (
	_ "embed"
	"os"
	"text/template"

	"github.com/go-sprout/sprout/sprigin"
	"sigs.k8s.io/kustomize/kyaml/fn/framework"
	"sigs.k8s.io/kustomize/kyaml/fn/framework/command"
)

type OpenPolicyAgentGenerator struct {
	Spec OpenPolicyAgentGeneratorSpec `yaml:"spec" json:"spec"`
}

type OpenPolicyAgentGeneratorSpec struct {
	Name        string         `yaml:"name" json:"name"`
	Kind        string         `yaml:"kind" json:"kind"`
	RegoFile    string         `yaml:"regoFile" json:"regoFile"`
	LibFiles    []string       `yaml:"libFiles,omitempty" json:"libFiles,omitempty"`
	Schema      map[string]any `yaml:"schema,omitempty" json:"schema,omitempty"`
	Annotations map[string]any `yaml:"annotations,omitempty" json:"annotations,omitempty"`

	Rego string   `yaml:"rego,omitempty" json:"rego,omitempty"`
	Libs []string `yaml:"libs,omitempty" json:"libs,omitempty"`
}

func (o *OpenPolicyAgentGenerator) Validate() error {
	return nil
}

func (o *OpenPolicyAgentGenerator) Default() error {
	rego, err := os.ReadFile(o.Spec.RegoFile)
	if err != nil {
		return err
	}
	o.Spec.Rego = string(rego)

	if len(o.Spec.LibFiles) != 0 {
		var libs []string
		for _, libFile := range o.Spec.LibFiles {
			lib, err := os.ReadFile(libFile)
			if err != nil {
				return err
			}

			libs = append(libs, string(lib))
		}

		o.Spec.Libs = libs
	}

	return nil
}

//go:embed templates/constrainttemplate.template.yaml
var constraintTemplateTemplate string

type OpenPolicyAgentTemplateParser struct{}

func (o OpenPolicyAgentTemplateParser) Parse() ([]*template.Template, error) {
	var templates []*template.Template
	template, err := template.New("constrainttemplate").Funcs(sprigin.FuncMap()).Parse(constraintTemplateTemplate)
	if err != nil {
		return nil, err
	}

	templates = append(templates, template)
	return templates, nil
}

func buildProcessor(config *OpenPolicyAgentGenerator) framework.ResourceListProcessor {
	return framework.TemplateProcessor{
		ResourceTemplates: []framework.ResourceTemplate{
			{
				Templates: OpenPolicyAgentTemplateParser{},
			},
		},
		TemplateData: config,
	}
}

func main() {
	config := new(OpenPolicyAgentGenerator)
	cmd := command.Build(buildProcessor(config), command.StandaloneEnabled, false)
	command.AddGenerateDockerfile(cmd)
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
