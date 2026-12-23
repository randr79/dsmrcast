package network

import (
	"context"
	"dsmrcast/dsmr"
	"errors"
	"fmt"
	"log"
	"net"
)

type tcpServer struct {
	IP   string
	Port uint16
}

var _ Server = &tcpServer{}

func (s *tcpServer) Start(ctx context.Context, reader *dsmr.Reader) error {
	address := fmt.Sprintf("%s:%d", s.IP, s.Port)
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return fmt.Errorf("listening on %s: %w", address, err)
	}
	log.Printf("listening on %s", listener.Addr())

	cctx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer listener.Close()

	accepted := make(chan net.Conn)
	messages := make(chan []byte)
	results := make(chan error, 3)

	go func() {
		results <- reader.Read(cctx, messages)
	}()
	go func() {
		results <- s.listen(cctx, listener, accepted)
	}()
	go func() {
		results <- dispatch(cctx, messages, accepted)
	}()

	firstErr := <-results
	cancel()
	listener.Close()

	var errs []error
	if firstErr != nil && !errors.Is(firstErr, context.Canceled) {
		errs = append(errs, firstErr)
	}
	for i := 0; i < 2; i++ {
		err := <-results
		if err != nil && !errors.Is(err, context.Canceled) {
			errs = append(errs, err)
		}
	}
	if err := ctx.Err(); err != nil {
		if errors.Is(err, context.Canceled) {
			return nil
		}
		return err
	}
	return errors.Join(errs...)
}

func (s *tcpServer) listen(ctx context.Context, listener net.Listener, accepted chan<- net.Conn) error {
	defer close(accepted)

	for {
		conn, err := listener.Accept()
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
				return nil
			}
			return fmt.Errorf("accepting connection: %w", err)
		}

		log.Printf("accepted connection from %s", conn.RemoteAddr())
		select {
		case accepted <- conn:
		case <-ctx.Done():
			conn.Close()
			return ctx.Err()
		}
	}
}

func dispatch(ctx context.Context, messages <-chan []byte, accepted <-chan net.Conn) error {
	clients := make([]net.Conn, 0)
	defer func() {
		for _, client := range clients {
			client.Close()
		}
	}()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case conn, ok := <-accepted:
			if !ok {
				accepted = nil
				continue
			}
			clients = append(clients, conn)
		case message, ok := <-messages:
			if !ok {
				return nil
			}

			remaining := clients[:0]
			for _, client := range clients {
				if _, err := client.Write(message); err != nil {
					log.Printf("closing connection to %s: %v", client.RemoteAddr(), err)
					client.Close()
					continue
				}
				remaining = append(remaining, client)
			}
			clients = remaining
		}
	}
}
