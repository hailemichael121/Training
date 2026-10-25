#!/bin/bash
# stop.sh - Stop Standalone Asterisk IVR

echo "═══════════════════════════════════════════════════════"
echo "🛑 STANDALONE ASTERISK IVR - STOPPING"
echo "═══════════════════════════════════════════════════════"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

docker-compose down

echo ""
echo "✅ Asterisk stopped"
echo ""