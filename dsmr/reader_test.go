package dsmr

import (
	"fmt"
	"testing"
)

func TestReaderHandleSplitTelegram(t *testing.T) {
	reader := &Reader{version: DSMRVersion5}
	message := []byte("/XMX5LGBBFFB231181757\r\n")
	crc := fmt.Sprintf("%04X", reader.crc16ARC(append(append([]byte(nil), message...), '!')))

	reader.buffer = append(reader.buffer, message[:5]...)
	if telegram := reader.handleLatest(); telegram != nil {
		t.Fatalf("incomplete telegram was returned: %q", telegram)
	}

	reader.buffer = append(reader.buffer, message[5:]...)
	reader.buffer = append(reader.buffer, '!')
	reader.buffer = append(reader.buffer, crc...)

	telegram := reader.handleLatest()
	if telegram == nil {
		t.Fatal("complete telegram was not returned")
	}
	expected := append(append(append([]byte(nil), message...), '!'), crc...)
	if string(telegram) != string(expected) {
		t.Fatalf("telegram = %q, want %q", telegram, expected)
	}
}

func TestReaderHandleMultipleTelegrams(t *testing.T) {
	reader := &Reader{version: DSMRVersion3}
	reader.buffer = []byte("/one!/two!")

	telegram := reader.handleLatest()
	telegramWithoutCRC := []byte("/two!")
	expected := fmt.Sprintf("%s%04X", telegramWithoutCRC, reader.crc16ARC(telegramWithoutCRC))
	if string(telegram) != expected {
		t.Fatalf("latest telegram = %q, want %q", telegram, expected)
	}
}

func TestReaderHandleNextPartialNextTelegramRetained(t *testing.T) {
	reader := &Reader{version: DSMRVersion3}
	reader.buffer = []byte("/one!/two")

	telegram := reader.handleLatest()
	telegramWithoutCRC := []byte("/one!")
	expected := fmt.Sprintf("%s%04X", telegramWithoutCRC, reader.crc16ARC(telegramWithoutCRC))
	if string(telegram) != expected {
		t.Fatalf("latest telegram = %q, want %q", telegram, expected)
	}
	if string(reader.buffer) != "/two" {
		t.Fatalf("remaining buffer = %q, want %q", reader.buffer, "/two")
	}
}

func TestReaderHandleSkipsInvalidCRC(t *testing.T) {
	reader := &Reader{version: DSMRVersion4}
	reader.buffer = []byte("/bad!0000")
	message := []byte("/good")
	crc := fmt.Sprintf("%04X", reader.crc16ARC(append(append([]byte(nil), message...), '!')))
	reader.buffer = append(reader.buffer, message...)
	reader.buffer = append(reader.buffer, '!')
	reader.buffer = append(reader.buffer, crc...)

	telegram := reader.handleLatest()
	if telegram == nil {
		t.Fatal("telegram after invalid CRC was not returned")
	}
	expected := append(append(append([]byte(nil), message...), '!'), crc...)
	if string(telegram) != string(expected) {
		t.Fatalf("telegram = %q, want %q", telegram, expected)
	}
}
