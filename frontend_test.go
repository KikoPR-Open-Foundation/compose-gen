package main

import (
	"os"
	"reflect"
	"slices"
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
	if result := tui.GenerateCompose(templatesFS, selected, false); result.Error != nil {
		t.Fatal(result.Error)
	}
	data, err := os.ReadFile("docker-compose.yml")
	if err != nil {
		t.Fatal(err)
	}
	var generated struct {
		Services map[string]struct{ Volumes []string }
	}
	if err := yaml.Unmarshal(data, &generated); err != nil {
		t.Fatal(err)
	}
	for _, item := range selected {
		mounts := generated.Services[item.Key].Volumes
		if !slices.Contains(mounts, "./"+item.Key+":/app") || !slices.Contains(mounts, "/app/node_modules") {
			t.Errorf("%s mounts = %v", item.Key, mounts)
		}
	}
}
