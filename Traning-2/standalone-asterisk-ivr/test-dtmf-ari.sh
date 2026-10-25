#!/bin/bash

ARI_URL="http://localhost:8088/ari"
AUTH="admin:asterisk123"

echo "═══════════════════════════════════════════════════════"
echo "📞 Testing IVR with DTMF via ARI"
echo "═══════════════════════════════════════════════════════"

# Create channel
echo "Creating channel..."
RESPONSE=$(curl -s -u $AUTH -X POST "$ARI_URL/channels" \
  -H "Content-Type: application/json" \
  -d '{
    "endpoint": "PJSIP/100",
    "extension": "100",
    "context": "default",
    "priority": 1,
    "callerId": "dtmf_tester"
  }')

CHANNEL_ID=$(echo $RESPONSE | python3 -c "import sys, json; print(json.load(sys.stdin).get('id', ''))" 2>/dev/null)

if [ -z "$CHANNEL_ID" ]; then
    echo "❌ Failed to create channel"
    exit 1
fi

echo "✅ Channel created: $CHANNEL_ID"

# Answer call
echo "Answering call..."
curl -s -u $AUTH -X POST "$ARI_URL/channels/$CHANNEL_ID/answer"

# Send DTMF 1 (select English)
echo "Sending DTMF 1 (English)..."
sleep 2
curl -s -u $AUTH -X POST "$ARI_URL/channels/$CHANNEL_ID/play" \
  -H "Content-Type: application/json" \
  -d '{"dtmf": "1"}'

sleep 3

# Send DTMF 2 (select Support)
echo "Sending DTMF 2 (Support)..."
curl -s -u $AUTH -X POST "$ARI_URL/channels/$CHANNEL_ID/play" \
  -H "Content-Type: application/json" \
  -d '{"dtmf": "2"}'

sleep 5

# Hangup
echo "Hanging up..."
curl -s -u $AUTH -X DELETE "$ARI_URL/channels/$CHANNEL_ID"

echo "✅ Test complete"
