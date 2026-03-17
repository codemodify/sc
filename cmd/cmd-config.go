package cmd

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

const (
	BackendNone      = "NONE"
	BackendCVS       = "cvs"
	BackendGIT       = "git"
	BackendJUJUTSU   = "jj"
	BackendMERCURIAL = "hg"
	BackendPERFORCE  = "pf"
	BackendSVN       = "svn"
)

var (
	k_ConfigFile = "sc.json"
)

type Config struct {
	Backend string `json:"-"`
}

func NewDefaultConfig() Config {
	return Config{
		Backend: detectBackend(),
	}
}

func configCommand(cmd *cliflags.Command) {
	flags, ok := cmd.Flags.(*spec.ConfigFlags)
	if !ok {
		log.Fatalf("bad flags")
	}

	configFilePath := getConfigFileCWD()
	if flags.Default {
		configFilePath = getConfigFileDefault()
	}

	data, err := json.Marshal(Config{})
	if err != nil {
		log.Fatal(err)
	}

	os.WriteFile(configFilePath, data, fs.FileMode(os.O_CREATE|os.O_APPEND))
}

func LoadConfig() Config {
	config, err := loadConfigFromFile(getConfigFileCWD())
	if err == nil {
		return config
	}

	config, err = loadConfigFromFile(getConfigFileDefault())
	if err == nil {
		return config
	}

	return NewDefaultConfig()
}

func getConfigFileCWD() string {
	cwd, err := os.Getwd()
	if err != nil {
		return ""
	}

	configFilePath := filepath.Join(cwd, k_ConfigFile)

	return configFilePath
}

func getConfigFileDefault() string {
	return filepath.Join(os.Getenv("HOME"), ".config", k_ConfigFile)
}

func loadConfigFromFile(configFilePath string) (Config, error) {
	info, err := os.Stat(configFilePath)
	if err == nil && !info.IsDir() {
		data, err := os.ReadFile(configFilePath)
		if err == nil {
			var config Config
			err = json.Unmarshal(data, &config)
			if err == nil {
				config.Backend = detectBackend()
				return config, nil
			}
		}
	}

	return Config{}, fmt.Errorf("can't load config")
}

func detectBackend() string {
	cwd, err := os.Getwd()
	if err != nil {
		return BackendNone
	}

	info, err := os.Stat(filepath.Join(cwd, ".cvs"))
	if err == nil && info.IsDir() {
		return BackendGIT
	}

	info, err = os.Stat(filepath.Join(cwd, ".git"))
	if err == nil && info.IsDir() {
		return BackendGIT
	}

	info, err = os.Stat(filepath.Join(cwd, ".jj"))
	if err == nil && info.IsDir() {
		return BackendGIT
	}

	info, err = os.Stat(filepath.Join(cwd, ".hg"))
	if err == nil && info.IsDir() {
		return BackendGIT
	}

	info, err = os.Stat(filepath.Join(cwd, ".pf"))
	if err == nil && info.IsDir() {
		return BackendGIT
	}

	info, err = os.Stat(filepath.Join(cwd, ".svn"))
	if err == nil && info.IsDir() {
		return BackendGIT
	}

	return BackendNone
}
