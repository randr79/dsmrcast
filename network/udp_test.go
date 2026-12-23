package network

import (
	"context"
	"net"
	"testing"
)

func TestUDPServerDestination(t *testing.T) {
	tests := []struct {
		name   string
		server udpServer
		want   string
	}{
		{
			name:   "unicast",
			server: udpServer{Mode: DestinationUnicast, IP: "127.0.0.1", Port: 40000},
			want:   "127.0.0.1:40000",
		},
		{
			name:   "multicast",
			server: udpServer{Mode: DestinationMulticast, IP: "224.0.0.1", Port: 40000},
			want:   "224.0.0.1:40000",
		},
		{
			name:   "broadcast default",
			server: udpServer{Mode: DestinationBroadcast, Port: 40000},
			want:   "255.255.255.255:40000",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			destination, err := tt.server.destination()
			if err != nil {
				t.Fatal(err)
			}
			if got := destination.String(); got != tt.want {
				t.Fatalf("destination = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestUDPServerRejectsInvalidDestinations(t *testing.T) {
	tests := []udpServer{
		{Mode: DestinationUnicast, IP: "224.0.0.1", Port: 40000},
		{Mode: DestinationMulticast, IP: "127.0.0.1", Port: 40000},
		{Mode: DestinationBroadcast, IP: "::1", Port: 40000},
		{Mode: "unknown", IP: "127.0.0.1", Port: 40000},
	}

	for _, server := range tests {
		if _, err := server.destination(); err == nil {
			t.Fatalf("destination for %+v succeeded", server)
		}
	}
}

func TestSendUDP(t *testing.T) {
	listener, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	writer, err := net.DialUDP("udp4", nil, listener.LocalAddr().(*net.UDPAddr))
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()

	messages := make(chan []byte, 1)
	messages <- []byte("telegram")
	close(messages)
	if err := sendUDP(context.Background(), writer, messages); err != nil {
		t.Fatal(err)
	}

	buf := make([]byte, 32)
	n, _, err := listener.ReadFromUDP(buf)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(buf[:n]); got != "telegram" {
		t.Fatalf("datagram = %q, want %q", got, "telegram")
	}
}
