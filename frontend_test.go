package main

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"compose-gen/tui"
	"gopkg.in/yaml.v3"
)

func TestFrontendTemplates(t *testing.T) {
	plain, err := loadTemplate()
	if err != nil {
		t.Fatal(err)
	}
	items, err := tui.LoadServices(templatesFS)
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	var selected []tui.ServiceItem
	for key, port := range map[string]string{"nextjs": "3000", "reactjs": "5173"} {
		i := slices.IndexFunc(items, func(s tui.ServiceItem) bool { return s.Key == key })
		j := slices.IndexFunc(plain, func(s ServiceOptions) bool { return s.Key == key })
		if i < 0 || j < 0 {
			t.Fatalf("%s missing from service list", key)
		}
		item := items[i]
		if !reflect.DeepEqual(item.Services, plain[j].Services) {
			t.Errorf("%s differs between generators", key)
		}
		if item.Image == "" || !slices.Contains(item.Ports, "127.0.0.1:"+port+":"+port) || !slices.Contains(item.EnvVars, "NODE_ENV") {
			t.Errorf("incomplete inspector metadata for %s: %+v", key, item)
		}
		selected = append(selected, item)
	}
	result := tui.GenerateCompose(templatesFS, selected, false)
	if result.Error != nil {
		t.Fatal(result.Error)
	}
	data, err := os.ReadFile("docker-compose.yml")
	if err != nil {
		t.Fatal(err)
	}
	var generated struct {
		Services map[string]struct {
			Volumes []string
			Command []string
		}
	}
	if err := yaml.Unmarshal(data, &generated); err != nil {
		t.Fatal(err)
	}
	for _, item := range selected {
		svc := generated.Services[item.Key]
		if !slices.Contains(svc.Volumes, "./"+item.Key+":/app") || !slices.Contains(svc.Volumes, "/app/node_modules") {
			t.Errorf("%s mounts = %v", item.Key, svc.Volumes)
		}
		if !strings.Contains(strings.Join(svc.Command, "\n"), "if [ ! -f package.json ]") {
			t.Errorf("%s command missing package.json guard: %v", item.Key, svc.Command)
		}
		pkgPath := filepath.Join(item.Key, "package.json")
		if _, err := os.Stat(pkgPath); err != nil {
			t.Errorf("expected starter %s to be scaffolded: %v", pkgPath, err)
		}
	}
}

func TestFrontendScaffoldPreservesExistingApp(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll("reactjs", 0755); err != nil {
		t.Fatal(err)
	}
	custom := `{"name":"my-existing-app"}`
	if err := os.WriteFile(filepath.Join("reactjs", "package.json"), []byte(custom), 0644); err != nil {
		t.Fatal(err)
	}

	scaffolded, preserved, err := tui.ScaffoldFrontendApp(templatesFS, "reactjs")
	if err != nil {
		t.Fatal(err)
	}
	if len(scaffolded) != 0 {
		t.Errorf("expected no files scaffolded when package.json exists, got %v", scaffolded)
	}
	if !slices.Contains(preserved, "reactjs/package.json") {
		t.Errorf("expected reactjs/package.json in preserved list, got %v", preserved)
	}
	got, err := os.ReadFile(filepath.Join("reactjs", "package.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != custom {
		t.Errorf("existing package.json was overwritten: got %q", string(got))
	}
}

func TestServiceTemplateCategories(t *testing.T) {
	items, err := tui.LoadServices(templatesFS)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := loadTemplate()
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"activemq": "Queue", "cloudflared": "Observability / Tools", "grafana-k6": "Observability / Tools", "mailpit": "Observability / Tools", "minio": "Storage", "nextjs": "Frontend", "nginx": "Observability / Tools", "otel": "Observability / Tools", "postgres": "Database", "reactjs": "Frontend", "redis": "Database"}
	if len(items) != len(plain) {
		t.Fatalf("TUI has %d items, plain has %d", len(items), len(plain))
	}
	for _, item := range items {
		if category, ok := want[item.Key]; ok && item.Category != category {
			t.Errorf("%s: got category %q want %q", item.Key, item.Category, category)
		}
		delete(want, item.Key)
		i := slices.IndexFunc(plain, func(s ServiceOptions) bool { return s.Key == item.Key })
		if i < 0 || !reflect.DeepEqual(item.Services, plain[i].Services) || !reflect.DeepEqual(item.Volumes, plain[i].Volumes) {
			t.Errorf("plain service %s metadata differs", item.Key)
		}
	}
	if len(want) != 0 {
		t.Errorf("missing templates: %v", want)
	}
}
