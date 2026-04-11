#!/bin/bash
echo "=== Asterisk Health Check ==="
echo ""

# Container status
echo "📦 Container:"
docker ps --filter "name=asterisk-lab" --format "table {{.Names}}\t{{.Status}}\t{{.Ports}}"
echo ""

# Version
echo "📌 Version:"
docker exec asterisk-lab asterisk -rx "core show version" 2>/dev/null | grep "Asterisk"
echo ""

# SIP
echo "📞 SIP Peers:"
docker exec asterisk-lab asterisk -rx "sip show peers" 2>/dev/null | grep -v "No such command"
echo ""

# ARI
echo "🔌 ARI Test:"
curl -s -u admin:asterisk123 http://localhost:8088/ari/applications 2>/dev/null && echo "✅ ARI OK" || echo "❌ ARI Failed"
echo ""

# Active calls
echo "📞 Active Channels:"
docker exec asterisk-lab asterisk -rx "core show channels" 2>/dev/null | tail -1
