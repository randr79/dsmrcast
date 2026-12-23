package dsmr

import (
	"bytes"
	"context"
	"dsmrcast/serial"
	"errors"
	"fmt"
	"log"
	"strconv"
	"time"
)

const maxTelegramSize = 64 * 1024

type Reader struct {
	version  DSMRVersion
	buffer   []byte
	portName string
	config   serial.Config
	timeout  *time.Duration
}

func NewReader(portName string, d DSMRVersion, timeout *time.Duration) (*Reader, error) {
	cfg := d.Config()
	if cfg == nil {
		return nil, fmt.Errorf("invalid dsmr version")
	}
	return &Reader{
		version:  d,
		portName: portName,
		config:   *cfg,
		timeout:  timeout,
	}, nil
}

func (r *Reader) Read(ctx context.Context, into chan<- []byte) error {
	defer close(into)

	port, err := serial.Open(r.portName, &r.config)
	if err != nil {
		return err
	}
	defer port.Close()

	stopCancellation := context.AfterFunc(ctx, func() {
		port.Close()
	})
	defer stopCancellation()

	readBuf := make([]byte, 1024)
	for {
		if r.timeout != nil {
			if err := port.SetReadDeadline(time.Now().Add(*r.timeout)); err != nil {
				return err
			}
		} else if err := port.SetReadDeadline(time.Time{}); err != nil {
			return err
		}

		read, err := port.Read(readBuf)
		if err != nil {
			if errors.Is(ctx.Err(), context.Canceled) {
				return nil
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return err
		}
		if read == 0 {
			log.Print("got 0 bytes?\n")
			continue
		}

		r.buffer = append(r.buffer, readBuf[:read]...)
		latest := r.handleLatest()
		if latest != nil {
			select {
			case into <- latest:
			case <-ctx.Done():
				if errors.Is(ctx.Err(), context.Canceled) {
					return nil
				}
				return ctx.Err()
			}
		}
		if len(r.buffer) > maxTelegramSize {
			return fmt.Errorf("DSMR telegram exceeds %d bytes", maxTelegramSize)
		}
	}
}

func (r *Reader) handleLatest() []byte {
	end := bytes.LastIndexByte(r.buffer, '!')
	if end < 0 {
		//no end marker found, flush anything before the last start marker '/'
		if start := bytes.LastIndexByte(r.buffer, '/'); start >= 0 {
			r.buffer = r.buffer[start:]
		} else {
			r.buffer = r.buffer[:0]
		}
		return nil
	}

	start := bytes.LastIndexByte(r.buffer[:end], '/')
	if start < 0 {
		r.buffer = r.buffer[:0]
		return nil
	}

	msg := r.buffer[start:end]
	consume := end + 1
	if r.version >= 4 {
		if len(r.buffer) < end+5 {
			r.buffer = r.buffer[start:]
			return nil
		}
		consume = end + 5

		crc := r.buffer[end+1 : end+5]
		crcExpected := r.crc16ARC(r.buffer[start : end+1])
		crcActual, err := strconv.ParseUint(string(crc), 16, 16)
		telegram := append([]byte(nil), r.buffer[start:end+1]...)
		r.buffer = r.buffer[consume:]
		if err != nil || crcActual != uint64(crcExpected) {
			return nil
		}
		return append(telegram, crc...)
	}

	telegram := append(append([]byte(nil), msg...), '!')
	telegram = append(telegram, fmt.Sprintf("%04X", r.crc16ARC(telegram))...)
	r.buffer = r.buffer[consume:]
	return telegram
}

func (r *Reader) crc16ARC(data []byte) uint16 {
	var crc uint16 = 0x0000
	for _, b := range data {
		crc ^= uint16(b)
		for i := 0; i < 8; i++ {
			if (crc & 0x0001) != 0 {
				crc = (crc >> 1) ^ 0xA001
			} else {
				crc >>= 1
			}
		}
	}
	return crc
}
