package main

import (
	"context"
	"log"
	"net/netip"
	"strings"
	"time"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
	"github.com/moby/moby/client"
)

func main() {
	imageName := "nginx:stable-alpine3.24-perl"
	containerName := "Docker-web-server-example-2"
	envMap := map[string]any{
		"PORT": 80,
	}
	portConfig := NewPortConfig("127.0.0.1", 8090, 80, "tcp")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	mobyClient, err := NewMobyClient(ctx)
	if err != nil {
		log.Fatal("encountered enough when creating moby api client", err)
	}

	containerConfig := NewContainerConfig(imageName, containerName, envMap, portConfig)

	containerlet := NewContainerlet(containerConfig, mobyClient)
	// fmt.Println(containerlet)

	// need to pull iamge before creating

	containerlet.CreateAndListen()

}
