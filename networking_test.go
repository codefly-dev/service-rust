package main

import (
	"bytes"
	"embed"
	"fmt"
	"regexp"
	"testing"
	"text/template"

	"github.com/codefly-dev/core/standards"
)

func TestRustPortsFollowTheBuilder(t *testing.T) {
	// Inject a different value so a template spelling today's standard cannot pass.
	params := DockerTemplating{}
	params.HTTPPort = standards.Port(standards.HTTP) + 1
	for _, tc := range []struct {
		fs     embed.FS
		name   string
		fields string
		count  int
	}{
		{builderFS, "templates/builder/Dockerfile.tmpl", "EXPOSE", 1},
		{deploymentFS, "templates/deployment/kustomize/base/service.yaml.tmpl", "port:|targetPort:", 2},
		{deploymentFS, "templates/deployment/kustomize/base/deployment.yaml.tmpl", "port:|containerPort:", 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src, err := tc.fs.ReadFile(tc.name)
			if err != nil {
				t.Fatal(err)
			}
			tmpl, err := template.New(tc.name).Parse(string(src))
			if err != nil {
				t.Fatal(err)
			}
			var rendered bytes.Buffer
			err = tmpl.Execute(&rendered, map[string]any{
				"Deployment": map[string]any{"Parameters": params}, "HTTPPort": params.HTTPPort,
			})
			if err != nil {
				t.Fatal(err)
			}
			want := regexp.MustCompile(fmt.Sprintf("(?m)^[[:blank:]]*(%s) %d$", tc.fields, params.HTTPPort))
			if got := len(want.FindAll(rendered.Bytes(), -1)); got != tc.count {
				t.Fatalf("%d fields rendered the supplied port, want %d", got, tc.count)
			}
		})
	}
}
