package serial

import (
	"errors"

	"golang.org/x/sys/unix"
)

var br = map[Baudrate]int{
	Baudrate(0):     unix.B115200, //default
	Baudrate50:      unix.B50,
	Baudrate75:      unix.B75,
	Baudrate110:     unix.B110,
	Baudrate134:     unix.B134,
	Baudrate150:     unix.B150,
	Baudrate200:     unix.B200,
	Baudrate300:     unix.B300,
	Baudrate600:     unix.B600,
	Baudrate1200:    unix.B1200,
	Baudrate1800:    unix.B1800,
	Baudrate2400:    unix.B2400,
	Baudrate4800:    unix.B4800,
	Baudrate9600:    unix.B9600,
	Baudrate19200:   unix.B19200,
	Baudrate38400:   unix.B38400,
	Baudrate57600:   unix.B57600,
	Baudrate115200:  unix.B115200,
	Baudrate230400:  unix.B230400,
	Baudrate460800:  unix.B460800,
	Baudrate500000:  unix.B500000,
	Baudrate576000:  unix.B576000,
	Baudrate921600:  unix.B921600,
	Baudrate1000000: unix.B1000000,
	Baudrate1152000: unix.B1152000,
	Baudrate1500000: unix.B1500000,
	Baudrate2000000: unix.B2000000,
	Baudrate2500000: unix.B2500000,
	Baudrate3000000: unix.B3000000,
	Baudrate3500000: unix.B3500000,
	Baudrate4000000: unix.B4000000,
}

type Baudrate uint32

const (
	Baudrate50      Baudrate = 50
	Baudrate75      Baudrate = 75
	Baudrate110     Baudrate = 110
	Baudrate134     Baudrate = 134
	Baudrate150     Baudrate = 150
	Baudrate200     Baudrate = 200
	Baudrate300     Baudrate = 300
	Baudrate600     Baudrate = 600
	Baudrate1200    Baudrate = 1200
	Baudrate1800    Baudrate = 1800
	Baudrate2400    Baudrate = 2400
	Baudrate4800    Baudrate = 4800
	Baudrate9600    Baudrate = 9600
	Baudrate19200   Baudrate = 19200
	Baudrate38400   Baudrate = 38400
	Baudrate57600   Baudrate = 57600
	Baudrate115200  Baudrate = 115200
	Baudrate230400  Baudrate = 230400
	Baudrate460800  Baudrate = 460800
	Baudrate500000  Baudrate = 500000
	Baudrate576000  Baudrate = 576000
	Baudrate921600  Baudrate = 921600
	Baudrate1000000 Baudrate = 1000000
	Baudrate1152000 Baudrate = 1152000
	Baudrate1500000 Baudrate = 1500000
	Baudrate2000000 Baudrate = 2000000
	Baudrate2500000 Baudrate = 2500000
	Baudrate3000000 Baudrate = 3000000
	Baudrate3500000 Baudrate = 3500000
	Baudrate4000000 Baudrate = 4000000
)

type StopBits byte

const (
	Stop1 StopBits = 1
	Stop2 StopBits = 2
)

var sb = map[StopBits]int{
	StopBits(0): 0, //default
	Stop1:       0,
	Stop2:       unix.CSTOPB,
}

type DataBits byte

const (
	DataBits5 DataBits = 5
	DataBits6 DataBits = 6
	DataBits7 DataBits = 7
	DataBits8 DataBits = 8
)

var db = map[DataBits]int{
	DataBits(0): unix.CS8, //default
	DataBits5:   unix.CS5,
	DataBits6:   unix.CS6,
	DataBits7:   unix.CS7,
	DataBits8:   unix.CS8,
}

type Parity byte

const (
	ParityNone Parity = 'N'
	ParityOdd  Parity = 'O'
	ParityEven Parity = 'E'

	ParityMark  Parity = 'M' // parity bit is always 1
	ParitySpace Parity = 'S' // parity bit is always 0
)

var pb = map[Parity]int{
	Parity(0):   0, //default
	ParityNone:  0,
	ParityOdd:   unix.PARENB | unix.PARODD,
	ParityEven:  unix.PARENB,
	ParityMark:  unix.PARENB | unix.CMSPAR | unix.PARODD,
	ParitySpace: unix.PARENB | unix.CMSPAR,
}

type Config struct {
	Baudrate Baudrate
	StopBits StopBits
	DataBits DataBits
	Parity   Parity
}

func (c Config) flagsRate() (flags int, baudrate uint32, err error) {
	// Base settings
	errs := make([]error, 4)
	flags = unix.CREAD | unix.CLOCAL
	if rate, ok := br[c.Baudrate]; !ok {
		errs[0] = errors.New("unknown baudrate")
	} else {
		baudrate = uint32(rate)
		flags |= rate
	}

	if databits, ok := db[c.DataBits]; !ok {
		errs[1] = errors.New("unsupported data bit count")
	} else {
		flags |= databits

	}

	if stopbits, ok := sb[c.StopBits]; !ok {
		errs[2] = errors.New("unsupported stop bit count")
	} else {
		flags |= stopbits
	}

	if parbits, ok := pb[c.Parity]; !ok {
		errs[3] = errors.New("unsupported parity")
	} else {
		flags |= parbits
	}
	return flags, baudrate, errors.Join(errs...)
}
