package global

import (
	"errors"
	"gopkg.in/yaml.v2"
	"os"
)

var Config config

type config struct {
	Address string `yaml:"address"`
}

// legacyDefaultAddress 旧版本默认的 WebUI 监听地址（对局域网暴露且无认证）
const legacyDefaultAddress = "0.0.0.0:18080"

func LoadConfig(path string) error {
	stat, err := os.Stat(path)
	if err != nil {
		Config = config{
			Address: "127.0.0.1:18080",
		}
		marshal, _ := yaml.Marshal(Config)
		if err := os.WriteFile(path, marshal, 0644); err != nil {
			return err
		}
		return nil
	}
	if stat.IsDir() {
		return errors.New(path + " is not file")
	}
	file, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := yaml.Unmarshal(file, &Config); err != nil {
		return err
	}
	// 旧版本默认值会无认证暴露在局域网，迁移为仅本机监听
	if Config.Address == legacyDefaultAddress {
		Config.Address = "127.0.0.1:18080"
		_ = SaveConfig(path)
	}
	return nil
}

func SaveConfig(path string) error {
	marshal, _ := yaml.Marshal(Config)
	return os.WriteFile(path, marshal, 0644)
}
