#!/usr/bin/env bash
set -euo pipefail

repo="${DSMRCAST_REPOSITORY:-randr79/dsmrcast}"
version="${DSMRCAST_VERSION:-latest}"
binary=/usr/local/bin/dsmrcast
config_dir=/etc/dsmrcast
service_file=/etc/systemd/system/dsmrcast.service

if [[ $EUID -ne 0 ]]; then
	echo "Run this installer as root." >&2
	exit 1
fi

case "$(uname -s):$(uname -m)" in
	Linux:x86_64 | Linux:amd64) arch=amd64 ;;
	Linux:aarch64 | Linux:arm64) arch=arm64 ;;
	*)
		echo "Unsupported platform: $(uname -s) $(uname -m)" >&2
		exit 1
		;;
esac

if command -v curl >/dev/null; then
	download() {
		curl --fail --location --silent --show-error "$1" --output "$2"
	}
elif command -v wget >/dev/null; then
	download() {
		wget --quiet "$1" -O "$2"
	}
else
	echo "curl or wget is required." >&2
	exit 1
fi

if [[ $version == latest ]]; then
	base_url="https://github.com/$repo/releases/latest/download"
else
	base_url="https://github.com/$repo/releases/download/$version"
fi

asset="dsmrcast-linux-$arch"
temp_dir="$(mktemp -d)"
trap 'rm -rf -- "$temp_dir"' EXIT

echo "Downloading $asset from $repo ($version)..."
download "$base_url/$asset" "$temp_dir/dsmrcast"
if download "$base_url/SHA256SUMS" "$temp_dir/SHA256SUMS" 2>/dev/null; then
	expected="$(awk -v asset="$asset" '$2 == asset { print $1 }' "$temp_dir/SHA256SUMS")"
	if [[ -z $expected ]]; then
		echo "Checksum for $asset not found in SHA256SUMS." >&2
		exit 1
	fi
	actual="$(sha256sum "$temp_dir/dsmrcast" | awk '{ print $1 }')"
	if [[ $actual != "$expected" ]]; then
		echo "Checksum mismatch for $asset." >&2
		exit 1
	fi
	echo "Checksum verified: $actual"
else
	echo "SHA256SUMS unavailable; continuing without checksum verification." >&2
fi

if ! getent group dsmrcast >/dev/null; then
	groupadd --system dsmrcast
fi
if ! id -u dsmrcast >/dev/null 2>&1; then
	useradd --system --gid dsmrcast --home-dir /nonexistent \
		--no-create-home --shell /usr/sbin/nologin dsmrcast
fi

serial_group="dialout"
if [[ -e /dev/ttyUSB0 ]]; then
	serial_group="$(stat -c '%G' /dev/ttyUSB0)"
fi
if ! getent group "$serial_group" >/dev/null; then
	echo "Serial device group $serial_group does not exist." >&2
	exit 1
fi
if ! id -nG dsmrcast | tr ' ' '\n' | grep -qx "$serial_group"; then
	usermod --append --groups "$serial_group" dsmrcast
fi

install -o root -g root -m 0755 "$temp_dir/dsmrcast" "$binary"
install -d -o root -g dsmrcast -m 0750 "$config_dir"

if [[ ! -e "$config_dir/config.json" ]]; then
	cat >"$config_dir/config.json" <<'EOF'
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
EOF
	chown root:dsmrcast "$config_dir/config.json"
	chmod 0640 "$config_dir/config.json"
	echo "Created $config_dir/config.json; review it before starting."
else
	echo "Keeping existing $config_dir/config.json"
fi

download "https://raw.githubusercontent.com/$repo/main/init/dsmrcast.service" \
	"$temp_dir/dsmrcast.service"
install -o root -g root -m 0644 "$temp_dir/dsmrcast.service" "$service_file"

systemctl daemon-reload
systemctl enable dsmrcast.service

echo "Installed dsmrcast."
echo "Validate: $binary -check-config -config $config_dir/config.json"
echo "Start:    systemctl start dsmrcast.service"
echo "Logs:     journalctl -u dsmrcast.service -f"
