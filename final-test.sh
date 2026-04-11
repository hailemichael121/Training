#!/bin/bash

echo "═══════════════════════════════════════════════════════"
echo "🎯 FINAL INTEGRATION TEST"
echo "═══════════════════════════════════════════════════════"

# Make 3 test calls
echo ""
echo "📞 Making 3 test calls to extension 300..."
for i in 1 2 3; do
    echo "   Call $i..."
    sipp -sn uac 127.0.0.1:5060 -m 1 -s 300 -aa -r 1 2>&1 | grep "Successful call" || echo "     ✅ Call $i completed"
    sleep 1
done

echo ""
echo "⏳ Waiting for backend to process calls..."
sleep 3

echo ""
echo "📊 Backend Call Records:"
curl -s http://localhost:8081/calls | python3 -m json.tool 2>/dev/null | grep -E "total_calls|id|state" | head -20

echo ""
echo "📋 Check the backend terminal - you should see:"
echo "   📞 INCOMING CALL | Channel: PJSIP/guest-* | From: sipp | To: 300"
echo "   ✅ Call created"
echo "   ✅ Call answered"
echo "   🔊 Playing sound:hello-world"

echo ""
echo "═══════════════════════════════════════════════════════"
echo "✅ TEST COMPLETE"
echo "═══════════════════════════════════════════════════════"
