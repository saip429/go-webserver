#!/usr/bin/env bash
#
# deploy.sh - build, transfer, and start the webserver on an EC2 instance.
#
# Usage:
#   ./deploy/deploy.sh <EC2_PUBLIC_IP> [path/to/key.pem] [arch]
#
#   arch: amd64 (default) or arm64 (for Graviton instances)
#
set -euo pipefail

EC2_IP="${1:?Usage: deploy.sh <EC2_IP> [key.pem] [arch]}"
KEY="${2:-~/.ssh/id_rsa}"
ARCH="${3:-amd64}"
REMOTE_USER="ubuntu"
REMOTE_DIR="/home/${REMOTE_USER}/webserver"

echo "==> Cross-compiling for linux/${ARCH}..."
GOOS=linux GOARCH="${ARCH}" CGO_ENABLED=0 go build -o webserver .

echo "==> Uploading binary + static files to ${EC2_IP}..."
ssh -i "${KEY}" "${REMOTE_USER}@${EC2_IP}" "mkdir -p ${REMOTE_DIR}"
scp -i "${KEY}" webserver "${REMOTE_USER}@${EC2_IP}:${REMOTE_DIR}/webserver"
scp -i "${KEY}" -r static/ "${REMOTE_USER}@${EC2_IP}:${REMOTE_DIR}/static"
scp -i "${KEY}" deploy/webserver.service "${REMOTE_USER}@${EC2_IP}:/tmp/webserver.service"

echo "==> Configuring systemd service on ${EC2_IP}..."
ssh -i "${KEY}" "${REMOTE_USER}@${EC2_IP}" bash -s <<'EOF'
  sudo mv /tmp/webserver.service /etc/systemd/system/webserver.service
  sudo setcap 'cap_net_bind_service=+ep' /home/ubuntu/webserver/webserver
  sudo systemctl daemon-reload
  sudo systemctl enable webserver
  sudo systemctl restart webserver
  echo "==> Service status:"
  sudo systemctl status webserver --no-pager
EOF

echo "==> Done. Server should be live at http://${EC2_IP}/"
