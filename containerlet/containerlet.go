package containerlet

import (
	"github.com/Jumpr15/clet/config"

	"log"
)

type ContainerLifecycle interface {
	CreateContainer(config.Container) (string, error)
	StartContainer(string) (error)
	GetContainerErrorChan() (<-chan error)
	StopContainer(string) (error)
	DeleteContainer(string) (error)
}

type Containerlet struct {
	config.Container
	ContainerLifecycle

	ContainerID string
	ErrorChan chan error // for piping persistent container failures to daemon
}

func (clet *Containerlet) MonitorAndRestartOnFailure(errChan <-chan error) {
	go func() {
		log.Println("monitoring container errors")
		for {
			err := <-errChan
			log.Println(err)
		}
		// continuously read values from error chan (if any) and respond arppropriately via CallbackChan
	} ()
}

// creates container and if successful returns channel to listen to container events a.k.a detect failures
func (clet *Containerlet) CreateAndListen() {
	containerID, err := clet.CreateContainer(clet.Container)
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
	err := clet.StopContainer(clet.ContainerID)
	if err != nil {
		log.Fatal(err)
	}	

	err = clet.DeleteContainer(clet.ContainerID)
	if err != nil {
		log.Fatal(err)
	}
}

func New(Container config.Container, ContainerLifecycle ContainerLifecycle, ErrorChan chan error) *Containerlet {
	client := Containerlet{
		Container:    Container,
		ContainerLifecycle: ContainerLifecycle,
		ErrorChan: ErrorChan,
	}
	return &client
}
