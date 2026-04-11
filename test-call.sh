#!/bin/bash

echo "═══════════════════════════════════════════════════════"
echo "📞 MAKING TEST CALL TO ASTERISK"
echo "═══════════════════════════════════════════════════════"

# Check endpoints first
echo ""
echo "1. Current PJSIP endpoints:"
docker exec asterisk-lab asterisk -rx "pjsip show endpoints" 2>/dev/null | grep -v "No objects"

echo ""
echo "2. Making SIP call to extension 100..."
sipp -sn uac 127.0.0.1:5060 -m 1 -s 100 -aa -trace_msg 2>&1 | grep -E "Call|SIP/2.0|INVITE|200 OK|BYE" | head -20

echo ""
echo "3. Checking backend calls:"
curl -s http://localhost:8081/calls | python3 -m json.tool 2>/dev/null || curl -s http://localhost:8081/calls

echo ""
echo "═══════════════════════════════════════════════════════"
echo "✅ Test complete! Check backend logs for call details."
echo "═══════════════════════════════════════════════════════"
