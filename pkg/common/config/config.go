package config

import (
	"LittleLittleWeb/pkg/common"
	"gopkg.in/yaml.v3"
	"log"
	"os"
)

var config *Config

type Config struct {
	Mysql struct {
		User     string `yaml:"user"`
		Password string `yaml:"password"`
		Database string `yaml:"database"`
	} `yaml:"mysql"`
	//Server struct {
	//	Port  int  `yaml:"port"`
	//	Debug bool `yaml:"debug"`
	//} `yaml:"server"`
}

func loadConfig() (*Config, error) {
	data, err := os.ReadFile(common.CONFIG_PATH) // 读取文件

	if err != nil {
		return nil, err
	}

	var config Config
	err = yaml.Unmarshal(data, &config) // 解析 YAML
	if err != nil {
		return nil, err
	}
	//println(config.Mysql.User)
	return &config, nil
}

func InitConfig() {
	c, err := loadConfig()
	if err == nil {
		config = c
	} else {
		log.Panicf("config init failed: " + err.Error())
	}
}

func GetConfig() *Config {
	return config
}
