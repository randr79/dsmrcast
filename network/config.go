package network

import (
	"context"
	"dsmrcast/dsmr"
	"errors"
)

type NetworkMode string

const (
	DestinationTcpServer NetworkMode = "tcp-server"
	DestinationMulticast NetworkMode = "multicast"
	DestinationBroadcast NetworkMode = "broadcast"
	DestinationUnicast   NetworkMode = "unicast"
)

type NetConfig struct {
	Network NetworkMode
	Ip      string
	Port    uint16
}

type Server interface {
	Start(ctx context.Context, reader *dsmr.Reader) error
}

func New(cfg NetConfig) (Server, error) {
	switch cfg.Network {
	case DestinationTcpServer:
		if cfg.Port == 0 {
			return nil, errors.New("TCP port must be greater than zero")
		}
		return &tcpServer{
			IP:   cfg.Ip,
			Port: cfg.Port,
		}, nil
	case DestinationMulticast, DestinationBroadcast, DestinationUnicast:
		server := &udpServer{
			Mode: cfg.Network,
			IP:   cfg.Ip,
			Port: cfg.Port,
		}
		if _, err := server.destination(); err != nil {
			return nil, err
		}
		return server, nil
	default:
		return nil, errors.New("unsupported network mode")
	}

}
