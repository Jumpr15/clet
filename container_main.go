package main

import (
	"github.com/Jumpr15/clet/config"
	"github.com/Jumpr15/clet/mobyclient"
	"github.com/Jumpr15/clet/containerlet"

	"context"
	"log"
	"time"
)

func main() {
	imageName := "nginx:stable-alpine3.24-perl"
	containerName := "Docker-web-server-example-3"
	envMap := map[string]any{
		"PORT": 80,
	}
	portConfig := config.NewPortConfig("127.0.0.1", 8090, 80, "tcp")

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	mobyClient, err := mobyclient.New(ctx)
	if err != nil {
		log.Fatal("encountered error when creating moby api client", err)
	}

	errorChan := make(chan(error))
	containerConfig := config.NewContainerConfig(imageName, containerName, envMap, portConfig)

	clet := containerlet.New(containerConfig, mobyClient, errorChan)
	// need to pull iamge before creating

	clet.CreateAndListen()

	time.Sleep(30 * time.Second)

	clet.StopAndRemove()
}
