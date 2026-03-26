package compose

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Project struct {
	Version  string             `yaml:"version"`
	Services map[string]Service `yaml:"services"`
}

type Service struct {
	Image       string   `yaml:"image"`
	Environment []string `yaml:"environment"`
	Ports       []string `yaml:"ports"` // 注意：containerd 原生不处理端口映射，需借助 CNI 或 iptables
	Command     []string `yaml:"command"`
}

func Parse(filename string) (*Project, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	var project Project
	if err := yaml.Unmarshal(data, &project); err != nil {
		return nil, err
	}
	return &project, nil
}
