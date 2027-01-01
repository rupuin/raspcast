#!/bin/bash
set -euo pipefail

cd ~/raspcast
curl -fL https://github.com/rupuin/raspcast/releases/latest/download/raspcast-linux-arm64.tar.gz -o /tmp/raspcast.tar.gz
rm -rf dist
tar -xzf /tmp/raspcast.tar.gz
sudo systemctl restart raspcast
