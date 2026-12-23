package serial

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

var (
	ErrNotExist = os.ErrNotExist
	ErrClosed   = os.ErrClosed

	ErrNoDeadline       = os.ErrNoDeadline
	ErrDeadlineExceeded = os.ErrDeadlineExceeded
)

type Port struct {
	file *os.File
}

func (p *Port) Read(b []byte) (int, error) {
	return p.file.Read(b)
}

func (p *Port) Write(b []byte) (int, error) {
	return p.file.Write(b)
}

func (p *Port) Close() error {
	return p.file.Close()
}

func (p *Port) SetDeadline(t time.Time) error {
	return p.file.SetDeadline(t)
}

func (p *Port) SetReadDeadline(t time.Time) error {
	return p.file.SetReadDeadline(t)
}

func (p *Port) SetWriteDeadline(t time.Time) error {
	return p.file.SetWriteDeadline(t)
}

func setFileConfig(f *os.File, config Config) error {
	flags, rate, err := config.flagsRate()
	if err != nil {
		return err
	}

	termios, err := unix.IoctlGetTermios(int(f.Fd()), unix.TCGETS)
	if err != nil {
		return fmt.Errorf("reading termios: %w", err)
	}

	termios.Cflag &^= unix.CBAUD | unix.CSIZE | unix.CSTOPB | unix.PARENB | unix.PARODD | unix.CMSPAR
	termios.Cflag |= uint32(flags)
	termios.Cflag |= unix.CREAD | unix.CLOCAL

	termios.Iflag &^= unix.IGNBRK | unix.BRKINT | unix.PARMRK |
		unix.ISTRIP | unix.INLCR | unix.IGNCR | unix.ICRNL | unix.IXON
	termios.Iflag |= unix.IGNPAR
	termios.Oflag &^= unix.OPOST
	termios.Lflag &^= unix.ECHO | unix.ECHONL | unix.ICANON | unix.ISIG | unix.IEXTEN
	termios.Cc[unix.VMIN] = 1
	termios.Cc[unix.VTIME] = 0
	termios.Ispeed = rate
	termios.Ospeed = rate

	if err := unix.IoctlSetTermios(int(f.Fd()), unix.TCSETS, termios); err != nil {
		return fmt.Errorf("writing termios: %w", err)
	}
	return nil
}

func Open(name string, config *Config) (*Port, error) {
	// Open with O_NOCTTY (don't become controlling terminal) and O_NONBLOCK
	// (don't hang waiting for carrier detect / DCD line).
	devPath := name
	if !filepath.IsAbs(devPath) {
		devPath = filepath.Join("/dev", devPath)
	}

	f, err := os.OpenFile(devPath, os.O_RDWR|syscall.O_NOCTTY|syscall.O_NONBLOCK, 0)
	if err != nil {
		// If another process already called TIOCEXCL on this port,
		// the kernel immediately fails OpenFile with EBUSY.
		if errors.Is(err, syscall.EBUSY) {
			return nil, fmt.Errorf("%s is already in use (EBUSY)", devPath)
		}
		return nil, fmt.Errorf("opening %s: %w", devPath, err)
	}

	// 1. Try a non-blocking advisory flock (standard across Linux tools like minicom/picocom/go.bug.st/serial)
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN) {
			return nil, fmt.Errorf("%s is locked by another process (flock)", devPath)
		}
		return nil, fmt.Errorf("locking %s: %w", devPath, err)
	}

	// 2. Set TIOCEXCL so subsequent openers get EBUSY even if they don't use flock
	const TIOCEXCL = 0x540C
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), TIOCEXCL, 0); errno != 0 {
		f.Close()
		return nil, fmt.Errorf("setting TIOCEXCL on %s: %w", devPath, errno)
	}

	if config != nil {
		if err := setFileConfig(f, *config); err != nil {
			f.Close()
			return nil, fmt.Errorf("configuring %s: %w", devPath, err)
		}
	}

	return &Port{file: f}, nil
}

func ListPorts() ([]string, error) {
	var ports []string
	const basepath = "/sys/class/tty"
	if files, err := os.ReadDir(basepath); err != nil {
		return nil, err
	} else {
		for _, node := range files {
			name := node.Name()

			devNode := filepath.Join("/dev", name)
			if _, err := os.Stat(devNode); err != nil {
				continue
			}

			devicePath := filepath.Join(basepath, name, "device")
			if _, err := os.Stat(devicePath); err != nil {
				continue
			}

			driverPath := filepath.Join(basepath, name, "device", "driver")
			if _, err := os.Stat(driverPath); err != nil {
				continue
			}
			typePath := filepath.Join(basepath, name, "type")
			if typeBytes, err := os.ReadFile(typePath); err == nil { //usb devices don't have a type file
				if strings.TrimSpace(string(typeBytes)) == "0" {
					continue
				}
			}

			if f, err := Open(name, nil); err == nil {
				f.Close()
			} else {
				continue
			}
			ports = append(ports, devNode)

		}
	}
	return ports, nil
}
