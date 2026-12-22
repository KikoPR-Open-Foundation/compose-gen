package main

import (
	"bufio"
	features "compose-gen/features"
	"compose-gen/tui"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"gopkg.in/yaml.v3"
)

//go:embed templates/*.yml templates/configs/*
var templatesFS embed.FS

// struct to store key templates for docker-compose.yml file
type TemplateFile struct {
	Name     string                 `yaml:"name"`
	Services map[string]interface{} `yaml:"services"`
	Volumes  map[string]interface{} `yaml:"volumes"`
}

// struct to store options for user to select from docker-compose.yml file
type ServiceOptions struct {
	Key      string                 `yaml:"key"`
	Label    string                 `yaml:"label"`
	Services map[string]interface{} `yaml:"services"`
	Volumes  map[string]interface{} `yaml:"volumes"`
}

func scaffoldExtraFiles(selected []ServiceOptions) {

	reader := bufio.NewReader(os.Stdin)
	for _, s := range selected {


		if s.Key == "reactjs" || s.Key =="nextjs"{
				scaffolded, preserved, err := tui.ScaffoldFrontendApp(templatesFS, s.Key)

				if err != nil {
					fmt.Println("Error scaffolding "+s.Key+" starter app:", err)
					continue
				}

				for _, f := range scaffolded{
					fmt.Println("Generated " + f)
				}

				for _, f := range preserved{
					fmt.Println("Preserved " + f)
				}
		}


		if s.Key == "nginx" {
			targetConfig := "configs/nginx.conf"

			if _, err := os.Stat(targetConfig); err == nil {

				fmt.Print("Nginx config file already exists (" + targetConfig + "). Overwrite? (y/n) [default: n]: ")

				confirm, err := reader.ReadString('\n')

				if err != nil {
					fmt.Println("Error reading input: ", err)
					continue
				}

				confirm = strings.ToLower(strings.TrimSpace(confirm))

				if confirm != "y" && confirm != "yes" {
					fmt.Println("Keeping existing " + targetConfig)
					continue
				}

			}

			confData, err := templatesFS.ReadFile("templates/configs/nginx.conf")
			if err != nil {
				fmt.Println("Error reading template file: ", err)
				continue
			}

			if err := os.MkdirAll(filepath.Dir(targetConfig), 0755); err != nil {
				fmt.Println("Error creating directory: ", err)
				continue
			}

			if err := os.WriteFile(targetConfig, confData, 0644); err != nil {
				fmt.Println("Error writing config file: ", err)
				continue
			}

			fmt.Println("Generated nginx.conf in " + targetConfig)

			if err := os.MkdirAll("html", 0755); err != nil {
				fmt.Println("Error creating directory: ", err)
				continue
			}

		}

		// detect if otel is selected
		if s.Key == "otel" {

			// init the target config file to copy
			targetConfig := "configs/otel-collector-config.yaml"

			// if the config file already exists in the filepath
			// ask the dev to clarify
			if _, err := os.Stat(targetConfig); err == nil {
				fmt.Println("Otel-collector config file already exists (" + targetConfig + "). Overwrite? (y/n) [default: n]: ")

				confirm, err := reader.ReadString('\n')

				if err != nil {
					fmt.Println("Error reading input: ", err)
					continue
				}

				confirm = strings.ToLower(strings.TrimSpace(confirm))

				// if answer is no , overwrite the file
				if confirm != "y" && confirm != "yes" {
					fmt.Println("Keeping existing " + targetConfig)
					continue
				}

			}

			// if yes , read the file line by line
			confData, err := templatesFS.ReadFile("templates/configs/otel-collector-config.yaml")
			if err != nil {
				fmt.Println("Error reading template file: ", err)
				continue
			}

			// create the directory if it doesn't exist
			if err := os.MkdirAll(filepath.Dir(targetConfig), 0755); err != nil {
				fmt.Println("Error creating directory: ", err)
				continue
			}

			// copy and generate the config file
			if err := os.WriteFile(targetConfig, confData, 0644); err != nil {
				fmt.Println("Error writing config file: ", err)
				continue
			}

			// log the success file name as success message
			fmt.Println("Generated otel-collector-config.conf in " + targetConfig)

			// if error , output the error that creating directory failed
			if err := os.MkdirAll(filepath.Dir(targetConfig), 0755); err != nil {
				fmt.Println("Error creating directory: ", err)
				continue
			}

		}

		if s.Key == "cloudflared" {
			targetEnv := "configs/.env"

			if _, err := os.Stat(targetEnv); os.IsNotExist(err) {
				defaultEnvContent := "#Base URL for Mobile & Web Services\nAPP_BASE_URL=http://localhost:8025\n"

				if err := os.MkdirAll(filepath.Dir(targetEnv), 0755); err != nil {
					fmt.Println("Error creating directory: ", err)
					continue
				}

				if err := os.WriteFile(targetEnv, []byte(defaultEnvContent), 0644); err != nil {
					fmt.Println("Error writing config file: ", err)
					continue
				}

				fmt.Println("Generated " + targetEnv)
			}
		}


		if s.Key == "grafana-k6" {
			targetScript := "tests/k6/load-test.js"

			if _ , err := os.Stat(targetScript) ; err == nil {
				fmt.Println("K6 Test Scripts already existed (" + targetScript + "). Overwrite? (y/n) [default: n]")

				confirm, err := reader.ReadString('\n')

				if err != nil {
					fmt.Println("Error reading input:" , err)
					continue
				}

				confirm = strings.ToLower(strings.TrimSpace(confirm))
				if confirm != "y" && confirm != "yes"{
					fmt.Println("Keep existing " + targetScript)
					continue
				}
			}

			scriptData , err := templatesFS.ReadFile("templates/configs/load-test.js")
			if err != nil {
				fmt.Println("Error reading template file:" , err)
				continue
			}

			if err := os.MkdirAll(filepath.Dir(targetScript), 0755); err != nil {
				fmt.Println("Error creating directory:" , err)
				continue
			}

			if err := os.WriteFile(targetScript, scriptData , 0644); err != nil {
				fmt.Println("Error writing test scripts:", err)
				continue
			}

			fmt.Println("Generated sample k6 test script in " + targetScript)


		}

	}
}

// this function will load all template from templates folder
func loadTemplate() ([]ServiceOptions, error) {
	entries, err := templatesFS.ReadDir("templates")

	if err != nil {
		return nil, err
	}

	var options []ServiceOptions

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		data, err := templatesFS.ReadFile("templates/" + entry.Name())
		if err != nil {
			continue
		}

		var tpl TemplateFile

		// unmarshal template file into tpl struct
		if err := yaml.Unmarshal(data, &tpl); err != nil {
			fmt.Printf("Warning: failed to parse template %s: %v\n", entry.Name(), err)
			continue
		}

		// extract key and label
		ext := filepath.Ext(entry.Name())
		key := strings.TrimSuffix(entry.Name(), ext)
		label := tpl.Name

		if label == "" {
			label = key
		}

		// load options by mapping to ServiceOptions struct
		options = append(options, ServiceOptions{
			Key:      key,
			Label:    label,
			Services: tpl.Services,
			Volumes:  tpl.Volumes,
		})

	}

	return options, nil
}

func runInteractiveGen() {

	// load templates
	templates, err := loadTemplate()

	if err != nil || len(templates) == 0 {
		println("No templates found")
		os.Exit(1)
	}

	// init read user input for selecting templates
	reader := bufio.NewReader(os.Stdin)

	// print available templates
	fmt.Println("Available templates:")
	for i, tpl := range templates {
		fmt.Printf("%d. %s\n", i+1, tpl.Label)
	}

	fmt.Print("\nEnter choices: ")

	// read user input
	input, _ := reader.ReadString('\n')

	input = strings.TrimSpace(input)

	if input == "" {
		println("No choices selected")
		os.Exit(1)
	}

	var selected []ServiceOptions

	// if user input is all , select all templates
	if strings.ToLower(input) == "all" {
		selected = templates
	} else {
		// if user input is comma separated , split and select templates
		indices := strings.Split(input, ",")
		for _, indexStr := range indices {
			idx, err := strconv.Atoi(strings.TrimSpace(indexStr))
			if err != nil || idx < 1 || idx > len(templates) {
				println("Invalid choice: " + indexStr)
				os.Exit(1)
			}

			selected = append(selected, templates[idx-1])
		}
	}

	if len(selected) == 0 {
		println("No valid choices selected")
		os.Exit(1)
	}

	// init docker compose file
	targetFile := "docker-compose.yml"
	composeConfig := make(map[string]interface{})

	// init compose map with services
	composeMap := map[string]interface{}{
		"services": make(map[string]interface{}),
	}

	// init volume map
	volumeMap := make(map[string]interface{})

	if _, err := os.Stat(targetFile); err == nil {
		println("docker-compose.yml already exists. Overwrite? (y/n): ")
		confirm, _ := reader.ReadString('\n')
		if strings.ToLower(strings.TrimSpace(confirm)) != "y" {

			existingData, err := os.ReadFile(targetFile)

			if err == nil {
				_ = yaml.Unmarshal(existingData, &composeConfig)

				if existingServices, ok := composeConfig["services"].(map[string]interface{}); ok {
					for k, v := range existingServices {
						composeMap["services"].(map[string]interface{})[k] = v
					}
				}

				if existingVolumes, ok := composeConfig["volumes"].(map[string]interface{}); ok {
					for k, v := range existingVolumes {
						volumeMap[k] = v
					}
				}
			}
		}

	}

	// loop through selected templates and add them to compose map
	for _, s := range selected {
		composeMap["services"].(map[string]interface{})[s.Key] = s.Services

		if s.Volumes != nil {
			for volKey, volVal := range s.Volumes {
				volumeMap[volKey] = volVal
			}
		}
	}

	if len(volumeMap) > 0 {
		composeMap["volumes"] = volumeMap
	}

	// call the function if nginx is chosen by the user
	scaffoldExtraFiles(selected)

	// marshal compose map to yaml format
	outData, err := yaml.Marshal(composeMap)

	if err != nil {
		println("Failed to marshal docker-compose.yml: " + err.Error())
		os.Exit(1)
	}

	// write docker compose file with chosen services
	if err := os.WriteFile(targetFile, outData, 0644); err != nil {
		println("Failed to write docker-compose.yml: " + err.Error())
		os.Exit(1)
	}

	fmt.Println("docker-compose.yml generated successfully in " + targetFile)

}

// main function to run our subcommand wrapper
// redirect to docker compose commands
func main() {

	// check if the number of arguments is more than 1
	// else run the interactive mode
	if len(os.Args) > 1 {

		// switch the subcommand
		switch os.Args[1] {
		case "up":
			features.RunCompose("up", []string{"-d"}, os.Args[2:])
			// call the function if cloudflared is chosen by the user
			features.FetchTunnelURL()
		case "down":
			features.RunCompose("down", nil, os.Args[2:])
		case "build":
			features.RunCompose("build", nil, os.Args[2:])
		case "ps":
			features.RunCompose("ps", nil, os.Args[2:])
		case "stop":
			features.RunCompose("stop", nil, os.Args[2:])
		case "logs":
			features.RunCompose("logs", []string{"-f"}, os.Args[2:])
		case "--plain", "--legacy":
			runInteractiveGen()
			return
		case "tui":
			// explicitly run TUI mode
			break
		case "help":
			features.PrintHelp()
			return
		default:
			println("Unknown command: " + os.Args[1])
			os.Exit(1)
		}

		return
	}

	// Launch modern Bubble Tea interactive generator
	model, err := tui.NewModel(templatesFS)
	if err != nil {
		fmt.Printf("Error initializing TUI: %v\nFalling back to plain mode...\n", err)
		runInteractiveGen()
		return
	}

	p := tea.NewProgram(model)
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running interactive TUI: %v\n", err)
		os.Exit(1)
	}

}
