#!/usr/bin/env bash
set -euo pipefail

DEPLOY_USER="${1:-deployer}"
SSH_PORT="${2:-22}"
PUB_KEY_PATH="${3:-/tmp/vm_ssh_key.pub}"

if [[ ! -f "$PUB_KEY_PATH" ]]; then
  echo "Public key not found: $PUB_KEY_PATH"
  exit 1
fi

sudo apt-get update -y
sudo apt-get install -y openssh-server python3

if ! id -u "$DEPLOY_USER" >/dev/null 2>&1; then
  sudo useradd -m -s /bin/bash "$DEPLOY_USER"
fi

sudo install -d -m 700 -o "$DEPLOY_USER" -g "$DEPLOY_USER" "/home/$DEPLOY_USER/.ssh"
sudo cp "$PUB_KEY_PATH" "/home/$DEPLOY_USER/.ssh/authorized_keys"
sudo chown "$DEPLOY_USER:$DEPLOY_USER" "/home/$DEPLOY_USER/.ssh/authorized_keys"
sudo chmod 600 "/home/$DEPLOY_USER/.ssh/authorized_keys"

sudo sed -i 's/^#\?PasswordAuthentication .*/PasswordAuthentication no/' /etc/ssh/sshd_config
sudo sed -i 's/^#\?PubkeyAuthentication .*/PubkeyAuthentication yes/' /etc/ssh/sshd_config
sudo sed -i 's/^#\?PermitRootLogin .*/PermitRootLogin no/' /etc/ssh/sshd_config

if ! grep -q "^Port $SSH_PORT$" /etc/ssh/sshd_config; then
  echo "Port $SSH_PORT" | sudo tee -a /etc/ssh/sshd_config >/dev/null
fi

sudo mkdir -p /run/sshd
sudo systemctl enable ssh || true
sudo systemctl restart ssh || sudo service ssh restart

echo "SSH setup complete"
ss -tlnp | grep ":$SSH_PORT" || true
