#!/bin/bash
# start.sh - Start Standalone Asterisk IVR

echo "═══════════════════════════════════════════════════════"
echo "📞 STANDALONE ASTERISK IVR - STARTING"
echo "═══════════════════════════════════════════════════════"

# Get the correct directory
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

# Check if audio files exist
if [ ! -d "sounds/en" ] || [ -z "$(ls -A sounds/en 2>/dev/null)" ]; then
    echo "⚠️  Audio files not found!"
    echo "   Please run ./prepare-audio.sh first"
    exit 1
fi

echo "✅ Audio files found"

# Load environment variables if .env exists
if [ -f .env ]; then
    echo "📋 Loading environment variables..."
    export $(cat .env | grep -v '^#' | xargs)
fi

# Check if Docker is running
if ! docker info > /dev/null 2>&1; then
    echo "❌ Docker is not running. Please start Docker first."
    exit 1
fi

# Check if ports are available
check_port() {
    if netstat -tulpn 2>/dev/null | grep -q ":$1 "; then
        echo "⚠️  Port $1 is already in use"
        return 1
    fi
    return 0
}

echo "🔍 Checking ports..."
check_port 5060 || echo "   SIP port conflict - stop other SIP services"
check_port 8088 || echo "   ARI port conflict"
check_port 5038 || echo "   AMI port conflict"

# Stop existing container if running
if docker ps -a --format '{{.Names}}' | grep -q "standalone-asterisk-ivr"; then
    echo "🛑 Stopping existing container..."
    docker-compose down
fi

# Start the container
echo ""
echo "🐳 Starting Docker container..."
docker-compose up -d --build

if [ $? -ne 0 ]; then
    echo "❌ Failed to start container"
    exit 1
fi

# Wait for Asterisk to be ready
echo "⏳ Waiting for Asterisk to initialize (15 seconds)..."
sleep 15

# Test Asterisk connection
echo "🔍 Testing Asterisk connection..."
if docker exec standalone-asterisk-ivr asterisk -rx "core show version" > /dev/null 2>&1; then
    echo "✅ Asterisk is running"
else
    echo "⚠️  Asterisk may still be starting..."
fi

# Show endpoints
echo ""
echo "📞 Registered endpoints:"
docker exec standalone-asterisk-ivr asterisk -rx "pjsip show endpoints" 2>/dev/null | grep -A 5 "Endpoint:"

echo ""
echo "═══════════════════════════════════════════════════════"
echo "✅ STANDALONE ASTERISK IVR IS READY!"
echo "═══════════════════════════════════════════════════════"
echo ""
echo "📞 TEST THE IVR:"
echo "───────────────────────────────────────────────────────"
echo ""
echo "Method 1 - Using SIPp (recommended):"
echo "  sipp -sn uac 127.0.0.1:5060 -m 1 -s 100 -aa"
echo ""
echo "Method 2 - With DTMF (press 1 during call):"
echo "  sipp -sn uac 127.0.0.1:5060 -m 1 -s 100 -key 1 -d 2000 -aa"
echo ""
echo "Method 3 - Using softphone:"
echo "  Server: 127.0.0.1:5060"
echo "  Username: 100"
echo "  Password: password123"
echo ""
echo "Method 4 - Using curl (ARI):"
echo "  curl -u admin:asterisk123 -X POST \"http://localhost:8088/ari/channels\" \\"
echo "       -H \"Content-Type: application/json\" \\"
echo "       -d '{\"endpoint\":\"PJSIP/100\",\"extension\":\"100\",\"context\":\"default\",\"priority\":1}'"
echo ""
echo "📊 MONITORING:"
echo "───────────────────────────────────────────────────────"
echo "View logs:      docker logs -f standalone-asterisk-ivr"
echo "Asterisk CLI:   docker exec -it standalone-asterisk-ivr asterisk -rvvv"
echo "Show channels:  docker exec standalone-asterisk-ivr asterisk -rx \"core show channels\""
echo "Show endpoints: docker exec standalone-asterisk-ivr asterisk -rx \"pjsip show endpoints\""
echo ""
echo "🎮 IVR MENU FLOW (during call):"
echo "───────────────────────────────────────────────────────"
echo "Call → Welcome → Press 1 (English) → Main Menu"
echo ""
echo "  Main Menu Options:"
echo "    ┌─────────────────────────────────────────────┐"
echo "    │  1 → Recharge Account → Enter amount       │"
echo "    │  2 → Support → 1=Tech, 2=Billing, 3=Account│"
echo "    │  3 → Check Balance → Hear $25.50           │"
echo "    │  9 → Live Agent → Queue                     │"
echo "    │  0 → Repeat Menu                            │"
echo "    │  8 → Exit                                   │"
echo "    └─────────────────────────────────────────────┘"
echo ""
echo "═══════════════════════════════════════════════════════"
echo ""
echo "💡 Tip: Run './stop.sh' to stop the server"
echo ""

# Show logs
echo "📋 Showing logs (Ctrl+C to exit logs, container keeps running)..."
echo ""
docker-compose logs -f