# dsmrcast

dsmrcast reads Dutch Smart Meter Requirements (DSMR) telegrams from a Linux
serial device and publishes complete telegrams over TCP or UDP.

Supported destinations:

- TCP server
- IPv4 unicast
- IPv4 broadcast
- IPv4 multicast

## Requirements

- Linux
- Go 1.26 or newer when building from source
- A serial device supported by the Linux serial subsystem

## Configuration

The daemon is configured with a JSON file. The recommended installation path
is `/etc/dsmrcast/config.json`:

```json
{
  "serial_port": "/dev/ttyUSB0",
  "dsmr_version": 5,
  "read_timeout": "30s",
  "network": {
    "mode": "multicast",
    "ip": "239.255.0.1",
    "port": 53667
  }
}
```

Fields:

- `serial_port`: absolute device path or a device name such as `ttyUSB0`
- `dsmr_version`: `2`, `3`, `4`, or `5`
- `read_timeout`: optional Go duration; omit it to wait indefinitely
- `network.mode`: `tcp-server`, `unicast`, `broadcast`, or `multicast`
- `network.ip`: destination address, or TCP listen address
- `network.port`: destination or listen port

DSMR versions 2 and 3 use 9600 baud, 7 data bits, even parity, and 1 stop bit.
Versions 4 and 5 use 115200 baud, 8 data bits, no parity, and 1 stop bit.

For broadcast, `network.ip` can be omitted to use `255.255.255.255`. Only IPv4
UDP destinations are supported. Multicast is sent with a TTL of 1, keeping
traffic on the local network by default.

Validate a config without opening the serial device:

```sh
./bin/dsmrcast -check-config -config configs/dsmrcast.example.json
```

## Build

```sh
./build.sh
```

The binary is written to `bin/dsmrcast`.

Run it directly during development:

```sh
./bin/dsmrcast -config configs/dsmrcast.example.json
```

Static Linux `amd64` and `arm64` binaries are also attached to GitHub
releases.

Stop it with `SIGINT` or `SIGTERM`.

## Install on systemd Linux

Install a prebuilt binary from the latest GitHub Release:

```sh
curl -fsSLO \
  https://raw.githubusercontent.com/randr79/dsmrcast/main/install-binary.sh
chmod +x install-binary.sh
sudo ./install-binary.sh
```

Set `DSMRCAST_VERSION=v1.0.0` to pin a release. The installer selects the
appropriate `amd64` or `arm64` Linux binary automatically, verifies the release
checksum, and does not replace an existing configuration.

To build from source instead:

```sh
sudo ./install.sh
```

The installer:

1. Builds `/usr/local/bin/dsmrcast`.
2. Creates the system user and group `dsmrcast`.
3. Adds the service user to the `dialout` group.
4. Installs the configuration directory and systemd unit.
5. Enables the service without starting it.

Review the configuration before starting the service:

```sh
sudoedit /etc/dsmrcast/config.json
sudo systemctl start dsmrcast
sudo systemctl status dsmrcast
```

If another group owns your serial device, add `dsmrcast` to that group instead
of `dialout` and restart the service.

The service can bind ports below 1024 using the narrowly scoped
`CAP_NET_BIND_SERVICE` systemd capability. Prefer an unprivileged port when
possible.

## Firewall and network notes

For the default multicast example, receivers subscribe to:

```text
239.255.0.1:53667
```

Allow UDP traffic on the receiver host. Switch and router configuration may
need IGMP/multicast support when devices are on different network segments.

## Development

```sh
go test ./...
go vet ./...
```

The default suite does not require serial hardware. To exercise a connected
DSMR 5 meter, opt into the integration test:

```sh
sudo env DSMRCAST_INTEGRATION_DEVICE=/dev/ttyUSB0 go test ./dsmr -run SerialIntegration -count=1
```

## License

Licensed under the [MIT License](LICENSE).
