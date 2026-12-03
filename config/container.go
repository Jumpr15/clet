package config

type Container struct {
	ImageName     string
	ContainerName string
	EnvMap        map[string]any
	PortConfig    Port
}

func NewContainerConfig(imageName string, containerName string, EnvMap map[string]any, PortConfig Port) Container {
	config := Container{
		ImageName:     imageName,
		ContainerName: containerName,
		EnvMap:        EnvMap,
		PortConfig:    PortConfig,
	}
	return config
}