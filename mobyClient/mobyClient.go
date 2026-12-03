package mobyClient

import (
	"docker-sdk-test/types" 
	"docker-sdk-test/utils"

	"log"
	"context"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
)

type MobyClient struct {
	Ctx    context.Context
	Client *client.Client
}

// aka pull image if not there
func (mb *MobyClient) PrepareImage() () {}

func (mb *MobyClient) CreateContainer(cfg types.ContainerConfig) (string, error) {
	envVars := utils.MapToEnvArr(cfg.EnvMap)

	exposedPorts, portBindings := ConvertPortConfig([]types.PortConfig{cfg.PortConfig}) // not good practices change later !!! for port flexibility

	log.Println(exposedPorts)
	log.Println(portBindings)

	res, err := mb.Client.ContainerCreate(mb.Ctx, client.ContainerCreateOptions{
		Name:  cfg.ContainerName,
		Image: cfg.ImageName,
		Config: &container.Config{
			Env:          envVars,
			ExposedPorts: exposedPorts,
		},
		HostConfig: &container.HostConfig{
			PortBindings: portBindings,
		},
	})

	log.Println("Container ID is:", res.ID)

	return res.ID, err
}

func (mb *MobyClient) StartContainer(containerID string) error {
	_, err := mb.Client.ContainerStart(mb.Ctx, containerID, client.ContainerStartOptions{})
	return err
}

func (mb *MobyClient) GetContainerErrorChan() (<-chan error) {
	eventResults := mb.Client.Events(
		mb.Ctx,
		client.EventsListOptions{},
	)
	errChan := eventResults.Err
	return errChan
}

func (mb *MobyClient) StopContainer(containerID string) error {
	_, err := mb.Client.ContainerStop(
		mb.Ctx,
		containerID,
		client.ContainerStopOptions{},
	)
	return err
}

// technically stops and deletes container
func (mb *MobyClient) DeleteContainer(containerID string) error {
	_, err := mb.Client.ContainerRemove(
		mb.Ctx,
		containerID,
		client.ContainerRemoveOptions{},
	)
	return err
}

func New(ctx context.Context) (*MobyClient, error) {
	c, err := client.New(
		client.FromEnv,
	) // use fromenv later to inject env variables
	// defer client.Close()
	mobyClient := MobyClient{
		Ctx:    ctx,
		Client: c, // dont forget to close
	}
	return &mobyClient, err
}