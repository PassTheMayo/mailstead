#!/bin/sh
# Installs or upgrades Mailstead on a Linux server with systemd.
#
#   curl -fsSL https://github.com/PassTheMayo/mailstead/releases/latest/download/install.sh | sudo sh
#
# Options (as environment variables):
#   MAILSTEAD_VERSION     the release to install, such as v1.2.0 (default: the latest)
#   MAILSTEAD_BINARY      install this binary instead of downloading one, for builds from source
#   MAILSTEAD_REPOSITORY  the GitHub repository to download from (default: PassTheMayo/mailstead)
set -eu

REPOSITORY="${MAILSTEAD_REPOSITORY:-PassTheMayo/mailstead}"
VERSION="${MAILSTEAD_VERSION:-latest}"
BINARY_PATH=/usr/local/bin/mailstead
DATA_DIR=/etc/mailstead
SERVICE_FILE=/etc/systemd/system/mailstead.service
UPGRADE_SERVICE_FILE=/etc/systemd/system/mailstead-upgrade.service
UPGRADE_PATH_FILE=/etc/systemd/system/mailstead-upgrade.path

info() { printf '\033[1;34m==>\033[0m %s\n' "$1"; }
warn() { printf '\033[1;33mWarning:\033[0m %s\n' "$1"; }
fail() { printf '\033[1;31mError:\033[0m %s\n' "$1" >&2; exit 1; }

[ "$(id -u)" -eq 0 ] || fail "Run this script as root, for example with sudo."
[ "$(uname -s)" = "Linux" ] || fail "This script installs Mailstead on Linux. On other systems, download the binary from the releases page."
command -v systemctl >/dev/null 2>&1 || fail "This script needs systemd. Run the binary with your own service manager instead."

case "$(uname -m)" in
    x86_64 | amd64) ARCH=amd64 ;;
    aarch64 | arm64) ARCH=arm64 ;;
    *) fail "There is no Mailstead build for $(uname -m)." ;;
esac

UPGRADE=false
[ -x "$BINARY_PATH" ] && UPGRADE=true

# Install the binary
if [ -n "${MAILSTEAD_BINARY:-}" ]; then
    info "Installing $MAILSTEAD_BINARY"
    install -m 0755 "$MAILSTEAD_BINARY" "$BINARY_PATH.new"
else
    if [ "$VERSION" = "latest" ]; then
        URL="https://github.com/$REPOSITORY/releases/latest/download/mailstead-linux-$ARCH"
    else
        URL="https://github.com/$REPOSITORY/releases/download/$VERSION/mailstead-linux-$ARCH"
    fi

    info "Downloading Mailstead ($VERSION, linux-$ARCH)"

    if command -v curl >/dev/null 2>&1; then
        curl -fsSL "$URL" -o "$BINARY_PATH.new" || fail "Could not download $URL"
    elif command -v wget >/dev/null 2>&1; then
        wget -qO "$BINARY_PATH.new" "$URL" || fail "Could not download $URL"
    else
        fail "Install curl or wget first."
    fi

    chmod 0755 "$BINARY_PATH.new"
fi

mv "$BINARY_PATH.new" "$BINARY_PATH"
info "Installed $("$BINARY_PATH" -version) to $BINARY_PATH"

# The service runs as its own user, which may only bind the mail and web ports and write its data directory
if ! id mailstead >/dev/null 2>&1; then
    info "Creating the mailstead system user"
    useradd --system --home-dir "$DATA_DIR" --no-create-home --shell /usr/sbin/nologin mailstead
fi

mkdir -p "$DATA_DIR"
chown -R mailstead:mailstead "$DATA_DIR"
chmod 0750 "$DATA_DIR"

info "Writing $SERVICE_FILE"
cat > "$SERVICE_FILE" <<'EOF'
[Unit]
Description=Mailstead mail server
After=network-online.target mongod.service
Wants=network-online.target

[Service]
User=mailstead
Group=mailstead
ExecStart=/usr/local/bin/mailstead -dir /etc/mailstead
Restart=on-failure
RestartSec=5
LimitNOFILE=65536
AmbientCapabilities=CAP_NET_BIND_SERVICE
CapabilityBoundingSet=CAP_NET_BIND_SERVICE
NoNewPrivileges=true
ProtectSystem=strict
ProtectHome=true
PrivateTmp=true
ReadWritePaths=/etc/mailstead

[Install]
WantedBy=multi-user.target
EOF

# Upgrades from the web interface: the service can't replace its own binary, so it writes a request file, which starts
# this root service to install the latest release. Nothing in the request is used, so the service can't choose what
# gets installed.
info "Writing $UPGRADE_SERVICE_FILE and $UPGRADE_PATH_FILE"
cat > "$UPGRADE_SERVICE_FILE" <<'EOF'
[Unit]
Description=Mailstead upgrade, started from the web interface
After=network-online.target
Wants=network-online.target

[Service]
Type=oneshot
ExecStart=/usr/local/bin/mailstead -upgrade -dir /etc/mailstead
TimeoutStartSec=20min
PrivateTmp=true
EOF

cat > "$UPGRADE_PATH_FILE" <<'EOF'
[Unit]
Description=Watches for upgrades requested from the Mailstead web interface

[Path]
PathExists=/etc/mailstead/upgrade-request
Unit=mailstead-upgrade.service

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable --now mailstead-upgrade.path >/dev/null 2>&1

if [ "$UPGRADE" = true ] && systemctl is-active --quiet mailstead; then
    info "Restarting Mailstead"
    systemctl restart mailstead
    info "Mailstead was upgraded."
    exit 0
fi

# Other mail servers that come with some distributions (Exim on Debian, Postfix on others) would hold port 25
if command -v ss >/dev/null 2>&1; then
    for port in 25 80 443 587 465 143 993 110 995; do
        holder=$(ss -ltnpH "sport = :$port" 2>/dev/null | sed -n 's/.*users:(("\([^"]*\)".*/\1/p' | head -n 1)

        if [ -n "$holder" ] && [ "$holder" != "mailstead" ]; then
            warn "Port $port is already used by $holder. Stop it (for example: systemctl disable --now $holder) so Mailstead can use the port."
        fi
    done
fi

if ! command -v mongod >/dev/null 2>&1 && ! (command -v ss >/dev/null 2>&1 && ss -ltnH 'sport = :27017' | grep -q .); then
    warn "MongoDB does not seem to be installed on this server. Install it first, or have the connection details of another MongoDB server ready."
fi

info "Starting Mailstead"
systemctl enable --now mailstead >/dev/null 2>&1

# Mailstead writes the setup code on first start, until the setup wizard has been completed
for _ in $(seq 1 20); do
    [ -f "$DATA_DIR/setup-code" ] || [ -f "$DATA_DIR/config.yml" ] && break
    sleep 0.5
done

ADDRESS=$(hostname -I 2>/dev/null | awk '{print $1}')

echo
if [ -f "$DATA_DIR/setup-code" ]; then
    echo "Mailstead is running. To finish setting it up:"
    echo
    echo "  1. Open http://${ADDRESS:-<this server>}/ in your browser"
    echo "  2. Enter the setup code: $(cat "$DATA_DIR/setup-code")"
    echo
    echo "Make sure your firewall allows ports 25, 80, 443, 465, 587, 993 and 995 (and 110 and 143 if you use them)."
elif [ -f "$DATA_DIR/config.yml" ]; then
    echo "Mailstead is running with your existing configuration in $DATA_DIR."
else
    echo "Mailstead did not start. See what went wrong with: journalctl -u mailstead"
fi