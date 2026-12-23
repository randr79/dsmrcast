package network

import (
	"context"
	"dsmrcast/dsmr"
	"errors"
	"fmt"
	"log"
	"net"

	"golang.org/x/sys/unix"
)

type udpServer struct {
	Mode NetworkMode
	IP   string
	Port uint16
}

var _ Server = &udpServer{}

func (s *udpServer) Start(ctx context.Context, reader *dsmr.Reader) error {
	address, err := s.destination()
	if err != nil {
		return err
	}

	conn, err := net.DialUDP("udp4", nil, address)
	if err != nil {
		return fmt.Errorf("opening UDP destination %s: %w", address, err)
	}
	defer conn.Close()

	if err := s.configure(conn); err != nil {
		return err
	}
	log.Printf("sending UDP %s datagrams to %s", s.Mode, address)

	cctx, cancel := context.WithCancel(ctx)
	defer cancel()

	messages := make(chan []byte)
	readerResult := make(chan error, 1)
	go func() {
		readerResult <- reader.Read(cctx, messages)
	}()

	sendErr := sendUDP(cctx, conn, messages)
	cancel()
	conn.Close()

	errs := make([]error, 0, 2)
	if sendErr != nil && !errors.Is(sendErr, context.Canceled) {
		errs = append(errs, sendErr)
	}
	readErr := <-readerResult
	if readErr != nil && !errors.Is(readErr, context.Canceled) {
		errs = append(errs, readErr)
	}
	if err := ctx.Err(); err != nil {
		if errors.Is(err, context.Canceled) {
			return nil
		}
		return err
	}
	return errors.Join(errs...)
}

func (s *udpServer) destination() (*net.UDPAddr, error) {
	ipText := s.IP
	if s.Mode == DestinationBroadcast && ipText == "" {
		ipText = net.IPv4bcast.String()
	}
	ip := net.ParseIP(ipText)
	if ip == nil || ip.To4() == nil {
		return nil, fmt.Errorf("invalid %s address %q", s.Mode, ipText)
	}
	ip = ip.To4()
	switch s.Mode {
	case DestinationMulticast:
		if !ip.IsMulticast() {
			return nil, fmt.Errorf("%q is not a multicast address", ipText)
		}
	case DestinationBroadcast:
		// IPv4 broadcast permission is enabled in configure.
	case DestinationUnicast:
		if ip.IsMulticast() || ip.IsUnspecified() || ip.Equal(net.IPv4bcast) {
			return nil, fmt.Errorf("%q is not a unicast address", ipText)
		}
	default:
		return nil, fmt.Errorf("unsupported UDP mode %q", s.Mode)
	}
	return &net.UDPAddr{IP: ip, Port: int(s.Port)}, nil
}

func (s *udpServer) configure(conn *net.UDPConn) error {
	rawConn, err := conn.SyscallConn()
	if err != nil {
		return fmt.Errorf("accessing UDP socket: %w", err)
	}

	var socketErr error
	err = rawConn.Control(func(fd uintptr) {
		switch s.Mode {
		case DestinationBroadcast:
			socketErr = unix.SetsockoptInt(int(fd), unix.SOL_SOCKET, unix.SO_BROADCAST, 1)
		case DestinationMulticast:
			socketErr = unix.SetsockoptInt(int(fd), unix.IPPROTO_IP, unix.IP_MULTICAST_TTL, 1)
		}
	})
	if err != nil {
		return fmt.Errorf("controlling UDP socket: %w", err)
	}
	if socketErr != nil {
		return fmt.Errorf("configuring UDP %s socket: %w", s.Mode, socketErr)
	}
	return nil
}

func sendUDP(ctx context.Context, conn *net.UDPConn, messages <-chan []byte) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case message, ok := <-messages:
			if !ok {
				return nil
			}
			if _, err := conn.Write(message); err != nil {
				return fmt.Errorf("sending UDP datagram: %w", err)
			}
		}
	}
}
