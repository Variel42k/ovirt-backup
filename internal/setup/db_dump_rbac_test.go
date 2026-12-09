package setup

import (
	"io"
	"os"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

func TestDatabaseDumpExecIsLimitedToNamedPods(t *testing.T) {
	file, err := os.Open("../../deploy/db-dump/k8s-rbac.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	decoder := yaml.NewDecoder(file)
	found := false
	for {
		var manifest struct {
			Kind  string
			Rules []struct {
				Resources     []string
				ResourceNames []string `yaml:"resourceNames"`
				Verbs         []string
			}
		}
		err := decoder.Decode(&manifest)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		for _, rule := range manifest.Rules {
			if slices.Contains(rule.Resources, "*") {
				t.Fatal("database dump RBAC grants access to all resources")
			}
			if !slices.Contains(rule.Resources, "pods/exec") {
				continue
			}
			found = true
			if manifest.Kind != "Role" || len(rule.ResourceNames) == 0 {
				t.Fatal("database dump exec must be limited to named pods in one namespace")
			}
			for _, name := range rule.ResourceNames {
				if strings.TrimSpace(name) == "" || strings.Contains(name, "*") {
					t.Fatalf("invalid database pod name %q", name)
				}
			}
			for _, verb := range rule.Verbs {
				if verb != "create" && verb != "get" {
					t.Fatalf("unexpected pods/exec verb %q", verb)
				}
			}
		}
	}
	if !found {
		t.Fatal("database dump Role is missing its pods/exec rule")
	}
}
