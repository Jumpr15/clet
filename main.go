package main

import (
	"docker-sdk-test/config"
	"docker-sdk-test/mobyclient"
	"docker-sdk-test/containerlet"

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

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	mobyClient, err := mobyClient.New(ctx)
	if err != nil {
		log.Fatal("encountered enough when creating moby api client", err)
	}

	containerConfig := config.NewContainerConfig(imageName, containerName, envMap, portConfig)

	clet := containerlet.New(containerConfig, mobyClient)
	// need to pull iamge before creating

	clet.CreateAndListen()

}
