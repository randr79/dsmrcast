package dsmr

import "dsmrcast/serial"

type DSMRVersion int

const (
	DSMRVersion2 DSMRVersion = 2
	DSMRVersion3 DSMRVersion = 3
	DSMRVersion4 DSMRVersion = 4
	DSMRVersion5 DSMRVersion = 5
)

func (d DSMRVersion) Config() *serial.Config {
	switch d {
	case DSMRVersion2, DSMRVersion3:
		// DSMR 2 / 3: 9600 baud, 7 databits, even pariteit (E), 1 stopbit (9600 7E1)
		return &serial.Config{
			Baudrate: serial.Baudrate9600,
			StopBits: serial.Stop1,
			DataBits: serial.DataBits7,
			Parity:   serial.ParityEven,
		}

	case DSMRVersion4, DSMRVersion5:
		// DSMR 4 / 5: 115200 baud, 8 databits, geen pariteit (N), 1 stopbit (115200 8N1)
		return &serial.Config{
			Baudrate: serial.Baudrate115200,
			StopBits: serial.Stop1,
			DataBits: serial.DataBits8,
			Parity:   serial.ParityNone,
		}
	}
	return nil

}
