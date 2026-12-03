package containerlet

import (
	"docker-sdk-test/types/containerConfig"

	"log"
)

type ContainerLifecycle interface {
	CreateContainer(types.ContainerConfig) (string, error)
	StartContainer(string) (error)
	GetContainerErrorChan() (<-chan error)
	StopContainer(string) (error)
	DeleteContainer(string) (error)
}

type Containerlet struct {
	types.ContainerConfig
	ContainerLifecycle

	ContainerID string
	CallbackChan <-chan string // for piping persistent container failures to daemon
}

func (clet *Containerlet) MonitorAndRestartOnFailure(errChan <-chan error) {
	// continuously read values from error chan (if any) and respond arppropriately via CallbackChan
}

// creates container and if successful returns channel to listen to container events a.k.a detect failures
func (clet *Containerlet) CreateAndListen() {
	containerID, err := clet.CreateContainer(clet.ContainerConfig)
	if err != nil {
		log.Fatal(err)
	}
	clet.ContainerID = containerID

	err = clet.StartContainer(clet.ContainerID)
	if err != nil {
		log.Fatal(err)
	}

	errChan := clet.GetContainerErrorChan()
	go clet.MonitorAndRestartOnFailure(errChan)
}

func (clet *Containerlet) StopAndRemove() {
	err := clet.DeleteContainer(clet.ContainerID)
	if err != nil {
		log.Fatal(err)
	}
}

func New(ContainerConfig types.ContainerConfig, ContainerLifecycle ContainerLifecycle) *Containerlet {
	client := Containerlet{
		ContainerConfig:    ContainerConfig,
		ContainerLifecycle: ContainerLifecycle,
	}
	return &client
}
