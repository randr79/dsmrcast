package serial

import (
	"os"
	"testing"

	"golang.org/x/sys/unix"
)

func TestSetFileConfigUsesRawMode(t *testing.T) {
	file, err := os.OpenFile("/dev/ptmx", os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		t.Skipf("PTY unavailable: %v", err)
	}
	defer file.Close()

	config := Config{
		Baudrate: Baudrate115200,
		StopBits: Stop1,
		DataBits: DataBits8,
		Parity:   ParityNone,
	}
	if err := setFileConfig(file, config); err != nil {
		t.Fatal(err)
	}

	termios, err := unix.IoctlGetTermios(int(file.Fd()), unix.TCGETS)
	if err != nil {
		t.Fatal(err)
	}

	for name, mask := range map[string]uint32{
		"ICRNL":  unix.ICRNL,
		"IXON":   unix.IXON,
		"OPOST":  unix.OPOST,
		"ECHO":   unix.ECHO,
		"ICANON": unix.ICANON,
		"ISIG":   unix.ISIG,
	} {
		flags := termios.Iflag
		if mask == unix.OPOST {
			flags = termios.Oflag
		} else if mask != unix.ICRNL && mask != unix.IXON {
			flags = termios.Lflag
		}
		if flags&mask != 0 {
			t.Errorf("%s remains enabled", name)
		}
	}
	if termios.Cc[unix.VMIN] != 1 {
		t.Errorf("VMIN = %d, want 1", termios.Cc[unix.VMIN])
	}
	if termios.Cc[unix.VTIME] != 0 {
		t.Errorf("VTIME = %d, want 0", termios.Cc[unix.VTIME])
	}
}
