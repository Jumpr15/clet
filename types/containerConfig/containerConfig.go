package types 

import (
	"docker-sdk-test/types/portConfig"
)

type ContainerConfig struct {
	ImageName     string
	ContainerName string
	EnvMap        map[string]any
	PortConfig    types.PortConfig
}

func NewContainerConfig(imageName string, containerName string, EnvMap map[string]any, PortConfig PortConfig) ContainerConfig {
	config := ContainerConfig{
		ImageName:     imageName,
		ContainerName: containerName,
		EnvMap:        EnvMap,
		PortConfig:    PortConfig,
	}
	return config
}