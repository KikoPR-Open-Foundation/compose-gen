package tui

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	iofs "io/fs"
	"path"
	"gopkg.in/yaml.v3"
)

// ServiceItem represents a selectable service template with parsed metadata
type ServiceItem struct {
	Key         string
	Label       string
	Category    string
	Services    map[string]interface{}
	Volumes     map[string]interface{}
	Image       string
	Ports       []string
	ExtraFiles  []string
	EnvVars     []string
	Selected    bool
}

// GenerationLog represents the result of generating compose and scaffolding files
type GenerationLog struct {
	ServicesGenerated []string
	FilesScaffolded   []string
	ExistingPreserved []string
	Error             error
	Mode              string // "merged" or "overwritten" or "created"
}

// LoadServices parses all templates from the embedded filesystem
func LoadServices(fs iofs.FS) ([]ServiceItem, error) {
	entries, err := iofs.ReadDir(fs, "templates")
	if err != nil {
		return nil, err
	}

	var items []ServiceItem

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".yml") {
			continue
		}

		data, err := iofs.ReadFile(fs, "templates/" + entry.Name())
		if err != nil {
			continue
		}

		var raw struct {
			Name     string                 `yaml:"name"`
			Category string                 `yaml:"category"`
			Services map[string]interface{} `yaml:"services"`
			Volumes  map[string]interface{} `yaml:"volumes"`
		}

		if err := yaml.Unmarshal(data, &raw); err != nil {
			continue
		}

		key := strings.TrimSuffix(entry.Name(), ".yml")
		label := raw.Name
		if label == "" {
			label = key
		}

		category := strings.TrimSpace(raw.Category)
		if category == "" {
			category = "Other"
		}

		// Each template holds one service. GenerateCompose adds its key later.
		image, _ := raw.Services["image"].(string)
		var ports []string
		var envVars []string
		if values, ok := raw.Services["ports"].([]interface{}); ok {
			for _, port := range values {
				ports = append(ports, fmt.Sprint(port))
			}
		}
		switch env := raw.Services["environment"].(type) {
		case []interface{}:
			for _, value := range env {
				name, _, _ := strings.Cut(fmt.Sprint(value), "=")
				envVars = append(envVars, name)
			}
		case map[string]interface{}:
			for name := range env {
				envVars = append(envVars, name)
			}
			sort.Strings(envVars)
		}

		// Map known extra files scaffolded
		var extraFiles []string
		switch key {
		case "grafana-k6":
			extraFiles = append(extraFiles, "tests/k6/load-test.js")
		case "nginx":
			extraFiles = append(extraFiles, "configs/nginx.conf", "html/")
		case "otel":
			extraFiles = append(extraFiles, "configs/otel-collector-config.yaml")
		case "cloudflared":
			extraFiles = append(extraFiles, "configs/.env")

		case "reactjs":
			extraFiles =  append(extraFiles, "reactjs/package.json", "reactjs/src/App.jsx")

		case "nextjs" :
			extraFiles = append(extraFiles, "nextjs/package.json" , "nextjs/app/page.jsx")
		}

		

		items = append(items, ServiceItem{
			Key:        key,
			Label:      label,
			Category:   category,
			Services:   raw.Services,
			Volumes:    raw.Volumes,
			Image:      image,
			Ports:      ports,
			ExtraFiles: extraFiles,
			EnvVars:    envVars,
			Selected:   false,
		})
	}

	// Keep the fallback last and keep service keys ordered within each category.
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Category == items[j].Category {
			return items[i].Key < items[j].Key
		}
		if items[i].Category == "Other" {
			return false
		}
		if items[j].Category == "Other" {
			return true
		}
		return items[i].Category < items[j].Category
	})

	return items, nil
}

// function to scaffold frontend frameworks ( react js and next js for now , we check if the package.json is empty or not to start scaffolding)
func ScaffoldFrontendApp(fs embed.FS, key string)(scaffolded[] string, preserved []string, err error){
	
	targetPkg := filepath.Join(key, "package.json")

	if _,statErr := os.Stat(targetPkg); statErr == nil{
		return nil, []string{filepath.ToSlash(targetPkg)}, nil
	}

	root:= path.Join("templates", "configs", key)
	walkErr := iofs.WalkDir(fs, root, func(p string , d iofs.DirEntry, wErr error) error{
		if wErr != nil {
			return wErr
		}

		if d.IsDir(){
			return nil
		}

		rel := strings.TrimPrefix(p, root+"/")
		dest:= filepath.Join(key , filepath.FromSlash(rel))

		if _, statErr := os.Stat(dest); statErr == nil {
			preserved = append(preserved, filepath.ToSlash(dest))
			return nil
		}

		data, readErr := fs.ReadFile(p)
		if readErr != nil {
			return readErr
		}

		if mkErr := os.MkdirAll(filepath.Dir(dest) , 0755); mkErr != nil {
			return mkErr
		}


		if writeErr := os.WriteFile(dest, data, 0644); writeErr != nil {
			return writeErr
		}

		scaffolded = append(scaffolded, filepath.ToSlash(dest))
		return nil
	})

	if walkErr != nil {
		return scaffolded, preserved, walkErr
	}

	return scaffolded, preserved, nil
	
}

// GenerateCompose writes the docker-compose.yml and scaffolds extra files
func GenerateCompose(fs embed.FS, selected []ServiceItem, mergeWithExisting bool) GenerationLog {
	log := GenerationLog{
		Mode: "created",
	}

	targetFile := "docker-compose.yml"
	composeMap := map[string]interface{}{
		"services": make(map[string]interface{}),
	}
	volumeMap := make(map[string]interface{})

	// Check if existing file should be merged
	if mergeWithExisting {
		if existingData, err := os.ReadFile(targetFile); err == nil {
			var existingConfig map[string]interface{}
			if err := yaml.Unmarshal(existingData, &existingConfig); err == nil {
				if existingServices, ok := existingConfig["services"].(map[string]interface{}); ok {
					for k, v := range existingServices {
						composeMap["services"].(map[string]interface{})[k] = v
					}
				}
				if existingVolumes, ok := existingConfig["volumes"].(map[string]interface{}); ok {
					for k, v := range existingVolumes {
						volumeMap[k] = v
					}
				}
				log.Mode = "merged"
			}
		}
	} else if _, err := os.Stat(targetFile); err == nil {
		log.Mode = "overwritten"
	}

	// Add selected services
	for _, s := range selected {
		composeMap["services"].(map[string]interface{})[s.Key] = s.Services
		log.ServicesGenerated = append(log.ServicesGenerated, s.Key)

		if s.Volumes != nil {
			for volKey, volVal := range s.Volumes {
				volumeMap[volKey] = volVal
			}
		}
	}

	if len(volumeMap) > 0 {
		composeMap["volumes"] = volumeMap
	}

	// Marshal YAML
	outData, err := yaml.Marshal(composeMap)
	if err != nil {
		log.Error = fmt.Errorf("failed to encode docker-compose.yml: %w", err)
		return log
	}

	if err := os.WriteFile(targetFile, outData, 0644); err != nil {
		log.Error = fmt.Errorf("failed to write docker-compose.yml: %w", err)
		return log
	}

	// Scaffold extra files
	for _, s := range selected {
		switch s.Key {
		case "grafana-k6":
			targetScript := "tests/k6/load-test.js"
			if _, err := os.Stat(targetScript); err == nil {
				log.ExistingPreserved = append(log.ExistingPreserved, targetScript)
			} else {
				data, err := fs.ReadFile("templates/configs/load-test.js")
				if err == nil {
					_ = os.MkdirAll(filepath.Dir(targetScript), 0755)
					if err := os.WriteFile(targetScript, data, 0644); err == nil {
						log.FilesScaffolded = append(log.FilesScaffolded, targetScript)
					}
				}
			}

		case "nginx":
			targetConf := "configs/nginx.conf"
			if _, err := os.Stat(targetConf); err == nil {
				log.ExistingPreserved = append(log.ExistingPreserved, targetConf)
			} else {
				data, err := fs.ReadFile("templates/configs/nginx.conf")
				if err == nil {
					_ = os.MkdirAll(filepath.Dir(targetConf), 0755)
					if err := os.WriteFile(targetConf, data, 0644); err == nil {
						log.FilesScaffolded = append(log.FilesScaffolded, targetConf)
					}
				}
			}
			_ = os.MkdirAll("html", 0755)

		case "otel":
			targetConf := "configs/otel-collector-config.yaml"
			if _, err := os.Stat(targetConf); err == nil {
				log.ExistingPreserved = append(log.ExistingPreserved, targetConf)
			} else {
				data, err := fs.ReadFile("templates/configs/otel-collector-config.yaml")
				if err == nil {
					_ = os.MkdirAll(filepath.Dir(targetConf), 0755)
					if err := os.WriteFile(targetConf, data, 0644); err == nil {
						log.FilesScaffolded = append(log.FilesScaffolded, targetConf)
					}
				}
			}

		case "cloudflared":
			targetEnv := "configs/.env"
			if _, err := os.Stat(targetEnv); err == nil {
				log.ExistingPreserved = append(log.ExistingPreserved, targetEnv)
			} else {
				defaultEnv := "# Base URL for Mobile & Web Services\nAPP_BASE_URL=http://localhost:8025\n"
				_ = os.MkdirAll(filepath.Dir(targetEnv), 0755)
				if err := os.WriteFile(targetEnv, []byte(defaultEnv), 0644); err == nil {
					log.FilesScaffolded = append(log.FilesScaffolded, targetEnv)
				}
			}

		case "reactjs" , "nextjs":
			scaffolded, preserved, err := ScaffoldFrontendApp(fs, s.Key)
			
			if err != nil {
				log.Error = fmt.Errorf("failed to scaffold %s starter app: %w" ,s.Key , err)
				return log
			}

			log.FilesScaffolded = append(log.FilesScaffolded, scaffolded...)
			log.ExistingPreserved = append(log.ExistingPreserved, preserved...)
		}
	}

	return log
}

