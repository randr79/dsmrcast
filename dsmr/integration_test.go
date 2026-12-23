package dsmr

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestSerialIntegration(t *testing.T) {
	device := os.Getenv("DSMRCAST_INTEGRATION_DEVICE")
	if device == "" {
		t.Skip("set DSMRCAST_INTEGRATION_DEVICE to run")
	}

	readTimeout := 30 * time.Second
	reader, err := NewReader(device, DSMRVersion5, &readTimeout)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	telegrams := make(chan []byte)
	result := make(chan error, 1)
	go func() {
		result <- reader.Read(ctx, telegrams)
	}()

	select {
	case telegram, ok := <-telegrams:
		if !ok {
			t.Fatal("reader stopped before receiving a telegram")
		}
		if len(telegram) < 6 || telegram[0] != '/' || telegram[len(telegram)-5] != '!' {
			t.Fatalf("invalid telegram: %q", telegram)
		}
	case err := <-result:
		t.Fatalf("reader failed before receiving a telegram: %v", err)
	case <-time.After(35 * time.Second):
		t.Fatal("timed out waiting for a DSMR telegram")
	}

	cancel()
	select {
	case err := <-result:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("reader did not stop after cancellation")
	}
}
