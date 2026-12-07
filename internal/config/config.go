package config

import (
	"os"
	"path/filepath"
)

const configFileName = ".gatorconfig.json"

type Config struct {
	CurrentUserName string `json:"current_user_name"`
	DBURL           string `json:"db_url"`
}

func getConfigFilePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, configFileName), nil

}

var E Config
