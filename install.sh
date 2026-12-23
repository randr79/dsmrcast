#!/usr/bin/env bash
set -euo pipefail

if [[ $EUID -ne 0 ]]; then
	echo "Run this installer as root." >&2
	exit 1
fi

script_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
binary=/usr/local/bin/dsmrcast
config_dir=/etc/dsmrcast
service=/etc/systemd/system/dsmrcast.service

if ! getent group dsmrcast >/dev/null; then
	groupadd --system dsmrcast
fi
if ! id -u dsmrcast >/dev/null 2>&1; then
	useradd --system --gid dsmrcast --groups dialout \
		--home-dir /nonexistent --no-create-home \
		--shell /usr/sbin/nologin dsmrcast
elif ! id -nG dsmrcast | tr ' ' '\n' | grep -qx dialout; then
	usermod --append --groups dialout dsmrcast
fi

build_dir="$(mktemp -d)"
trap 'rm -rf -- "$build_dir"' EXIT
cd "$script_dir"
CGO_ENABLED=0 go build -trimpath -ldflags="-w -s -buildid=" \
	-o "$build_dir/dsmrcast" ./cmd/dsmrcast
install -o root -g root -m 0755 "$build_dir/dsmrcast" "$binary"

install -d -o root -g dsmrcast -m 0750 "$config_dir"
if [[ ! -e "$config_dir/config.json" ]]; then
	install -o root -g dsmrcast -m 0640 \
		"$script_dir/configs/dsmrcast.example.json" "$config_dir/config.json"
else
	echo "Keeping existing $config_dir/config.json"
fi

install -o root -g root -m 0644 "$script_dir/init/dsmrcast.service" "$service"
systemctl daemon-reload
systemctl enable dsmrcast.service

echo "Installed dsmrcast."
echo "Review $config_dir/config.json, then run:"
echo "  systemctl start dsmrcast.service"
