package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"dsmrcast/dsmr"
	"dsmrcast/network"
)

const defaultConfigPath = "/etc/dsmrcast/config.json"

type config struct {
	SerialPort  string        `json:"serial_port"`
	DSMRVersion int           `json:"dsmr_version"`
	ReadTimeout string        `json:"read_timeout,omitempty"`
	Network     networkConfig `json:"network"`
}

type networkConfig struct {
	Mode network.NetworkMode `json:"mode"`
	IP   string              `json:"ip,omitempty"`
	Port uint16              `json:"port"`
}

func main() {
	configPath := flag.String("config", defaultConfigPath, "path to JSON configuration file")
	check := flag.Bool("check-config", false, "validate configuration and exit")
	flag.Parse()

	cfg, err := loadConfig(*configPath)
	if err != nil {
		log.Fatal(err)
	}
	if *check {
		log.Printf("configuration %s is valid", *configPath)
		return
	}
	if err := run(context.Background(), cfg); err != nil {
		log.Fatal(err)
	}
}

func loadConfig(path string) (config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return config{}, fmt.Errorf("reading config %s: %w", path, err)
	}

	var cfg config
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&cfg); err != nil {
		return config{}, fmt.Errorf("decoding config %s: %w", path, err)
	}
	if err := cfg.validate(); err != nil {
		return config{}, fmt.Errorf("invalid config %s: %w", path, err)
	}
	return cfg, nil
}

func (c config) validate() error {
	if c.SerialPort == "" {
		return errors.New("serial_port is required")
	}
	if c.DSMRVersion < 2 || c.DSMRVersion > 5 {
		return fmt.Errorf("dsmr_version must be between 2 and 5, got %d", c.DSMRVersion)
	}
	if c.ReadTimeout != "" {
		timeout, err := time.ParseDuration(c.ReadTimeout)
		if err != nil {
			return fmt.Errorf("read_timeout: %w", err)
		}
		if timeout <= 0 {
			return errors.New("read_timeout must be greater than zero")
		}
	}
	if c.Network.Port == 0 {
		return errors.New("network.port must be greater than zero")
	}
	switch c.Network.Mode {
	case network.DestinationTcpServer:
		if c.Network.IP != "" && net.ParseIP(c.Network.IP) == nil {
			return fmt.Errorf("network.ip %q is not an IP address", c.Network.IP)
		}
	case network.DestinationMulticast, network.DestinationBroadcast, network.DestinationUnicast:
	default:
		return fmt.Errorf("unsupported network.mode %q", c.Network.Mode)
	}
	_, err := network.New(c.networkConfig())
	return err
}

func (c config) networkConfig() network.NetConfig {
	return network.NetConfig{
		Network: c.Network.Mode,
		Ip:      c.Network.IP,
		Port:    c.Network.Port,
	}
}

func (c config) readTimeout() (*time.Duration, error) {
	if c.ReadTimeout == "" {
		return nil, nil
	}
	timeout, err := time.ParseDuration(c.ReadTimeout)
	if err != nil {
		return nil, err
	}
	return &timeout, nil
}

func run(parent context.Context, cfg config) error {
	timeout, err := cfg.readTimeout()
	if err != nil {
		return err
	}
	reader, err := dsmr.NewReader(cfg.SerialPort, dsmr.DSMRVersion(cfg.DSMRVersion), timeout)
	if err != nil {
		return err
	}
	server, err := network.New(cfg.networkConfig())
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(parent, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Printf("starting dsmrcast: serial=%s dsmr=%d mode=%s address=%s:%d",
		cfg.SerialPort, cfg.DSMRVersion, cfg.Network.Mode, cfg.Network.IP, cfg.Network.Port)
	return server.Start(ctx, reader)
}
