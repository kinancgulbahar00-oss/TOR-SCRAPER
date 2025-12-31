package main

import (
	"bufio" //kullanicidan guvenli input alma
	"fmt" //ekrana yazi basmak
	"os" //dosya islemleri
	"gopkg.in/yaml.v3"
)

type Target struct {
	Name string `yaml:"name"`
	URL  string `yaml:"url"`
}

type TargetConfig struct {
	Targets []Target `yaml:"targets"`
}

func LoadTargetsFromYAML(path string) ([]Target, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg TargetConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return cfg.Targets, nil
}

func main() {
	os.MkdirAll("output/screenshots", 0755)
	InitLogger() 

	targets, err := LoadTargetsFromYAML("targets.yaml")
	if err != nil {
		Log("ERR", "targets.yaml okunamadi: "+err.Error())
		return
	}

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n=== Dark Web Forum Scraper ===\n")

		for i, t := range targets {   //target listesi yazdirma
			fmt.Printf("%d. %s\n", i+1, t.Name)
		}
		fmt.Println("99. Scrape all forums")
		fmt.Println("0. Exit")

		fmt.Print("\nSelect an option: ")
		var choice int
		fmt.Scanln(&choice)

		switch {
		case choice == 0:  //cikis
			Log("INFO", "Program terminated")
			return

		case choice == 99:  //tum formlarin taranmasi
			for _, t := range targets {
				Scrape(t)
			}

		case choice > 0 && choice <= len(targets):  //tek formun taranmasi
			Scrape(targets[choice-1])

		default:
			fmt.Println("Invalid option") //hatali giris
		}

		fmt.Print("\nPress Enter to continue...")
		reader.ReadString('\n')
	}
}
