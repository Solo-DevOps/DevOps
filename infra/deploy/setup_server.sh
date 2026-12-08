#!/usr/bin/env bash
# One-time setup of the VM for the WhoKnows backend.
#
# Run on the VM from the folder containing this script and whoknows.service:
#   sudo bash setup_server.sh
#
# Safe to run again: existing users, folders and the environment file are kept.
set -euo pipefail

if [[ $EUID -ne 0 ]]; then
    echo "Run with sudo: sudo bash setup_server.sh" >&2
    exit 1
fi

# A system user without a login shell runs the server, so a vulnerability in
# the application does not give access to the admin account.
if ! id whoknows &>/dev/null; then
    useradd --system --home-dir /var/lib/whoknows --shell /usr/sbin/nologin whoknows
fi

install -d -o root -g root -m 755 /opt/whoknows          # binaries
install -d -o whoknows -g whoknows -m 750 /var/lib/whoknows  # database
install -d -o root -g whoknows -m 750 /etc/whoknows       # configuration

# Configuration with a random SECRET_KEY. Only root can change it and only the
# whoknows group can read it. An existing file is never overwritten, because a
# new SECRET_KEY would log out every user.
env_file=/etc/whoknows/whoknows.env
if [[ ! -f $env_file ]]; then
    umask 027
    cat > "$env_file" <<ENV
PORT=80
DATABASE_PATH=/var/lib/whoknows/whoknows.db
GIN_MODE=release
SECRET_KEY=$(openssl rand -hex 32)
ENV
    chown root:whoknows "$env_file"
    chmod 640 "$env_file"
    echo "Created $env_file"
fi

install -m 644 whoknows.service /etc/systemd/system/whoknows.service
systemctl daemon-reload
systemctl enable whoknows

echo "Setup complete. Deploy the binary with deploy.ps1, then check: systemctl status whoknows"
