package types

import (
	"log"
	"strings"
	"net/netip"

	"github.com/moby/moby/api/types/network"
)

type PortConfig struct {
	Protocol    network.IPProtocol // represented by string type
	Address     netip.Addr
	HostPort    network.Port
	ExposedPort network.Port
}


func New(Address string, HostPort uint16, ExposedPort uint16, Protocol network.IPProtocol) PortConfig {
	address, err := netip.ParseAddr(Address)
	if err != nil {
		log.Fatal(err)
	}
	hostPort, ok := network.PortFrom(HostPort, Protocol)
	if ok == false {
		log.Fatal("Error occurred during converting HostInt to HostPort")
	}
	exposedPort, ok := network.PortFrom(ExposedPort, Protocol)
	if ok == false {
		log.Fatal("Error occurred during converting ExposedInt to ExposedPort")
	}
	portConfig := PortConfig{
		Protocol:    Protocol,
		Address:     address,
		HostPort:    hostPort,
		ExposedPort: exposedPort,
	}
	return portConfig
}

func ConvertPortConfig(portConfigList []PortConfig) (network.PortSet, network.PortMap) {
	exposedPorts := make(map[network.Port]struct{})              // map of type network.PortSet
	portBindings := make(map[network.Port][]network.PortBinding) // map of type network.PortMap

	for _, portConfig := range portConfigList {

		hostPort, _, _ := strings.Cut(portConfig.HostPort.String(), "/")

		exposedPorts[portConfig.ExposedPort] = struct{}{}
		portBindings[portConfig.ExposedPort] = []network.PortBinding{{
			HostIP:   portConfig.Address,
			HostPort: hostPort,
		}}
	}

	return exposedPorts, portBindings
}