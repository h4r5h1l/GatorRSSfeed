package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	DBurl           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

const configFileName = ".gatorconfig.json"

func getConfigPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(homeDir, configFileName), nil
}

func ReadConfig() (Config, error) { // For large files and more control, consider using streaming JSON decoder
	configPath, err := getConfigPath()
	if err != nil {
		return Config{}, err
	}
	json_bytes, err := os.ReadFile(configPath) //file, err := os.Open(configPath)
	if err != nil {
		return Config{}, err
	}
	//defer file.Close()
	//decoder := json.NewDecoder(file)
	cfg := Config{}
	err = json.Unmarshal(json_bytes, &cfg) //decoder.Decode(&cfg)
	if err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func write(config Config) error {
	configPath, err := getConfigPath()
	if err != nil {
		return err
	}
	json_bytes, err := json.MarshalIndent(config, "", "    ") //file, err := os.Create(configPath)
	if err != nil {
		return err
	}
	//defer file.Close()
	//encoder := json.NewEncoder(file)
	err = os.WriteFile(configPath, json_bytes, 0644) //encoder.Encode(config)
	if err != nil {
		return err
	}
	return nil
}

func (cfg *Config) SetUser(username string) error {
	cfg.CurrentUserName = username
	return write(*cfg)
}
