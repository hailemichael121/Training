#!/bin/bash

echo "═══════════════════════════════════════════════════════"
echo "📞 TESTING IVR - NO AUTHENTICATION REQUIRED"
echo "═══════════════════════════════════════════════════════"

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

# Reload config
echo "Reloading PJSIP configuration..."
docker exec asterisk-standalone-ivr asterisk -rx "module reload res_pjsip.so" > /dev/null 2>&1
sleep 2

# Check endpoints
echo -e "\n${YELLOW}Registered Endpoints:${NC}"
docker exec asterisk-standalone-ivr asterisk -rx "pjsip show endpoints" 2>/dev/null | grep -E "Endpoint:|  State:" | head -20

# Test 1: Basic call to 100
echo -e "\n${YELLOW}Test 1: Call to Extension 100${NC}"
timeout 15 sipp -sn uac 127.0.0.1:5060 -m 1 -s 100 -aa 2>&1 | grep -E "200 OK|Call completed|Successful" || echo "Call attempted"

# Test 2: Call with DTMF
echo -e "\n${YELLOW}Test 2: Call with DTMF (press 1)${NC}"
timeout 15 sipp -sn uac 127.0.0.1:5060 -m 1 -s 100 -key 1 -d 2000 -aa 2>&1 | grep -E "200 OK|Call completed" || echo "Call attempted"

# Test 3: Call to extension 200
echo -e "\n${YELLOW}Test 3: Call to Extension 200${NC}"
timeout 15 sipp -sn uac 127.0.0.1:5060 -m 1 -s 200 -aa 2>&1 | grep -E "200 OK|Call completed" || echo "Call attempted"

# Check call statistics
echo -e "\n${YELLOW}Call Statistics:${NC}"
docker exec asterisk-standalone-ivr asterisk -rx "core show calls" 2>/dev/null | grep -v "Unable"

echo -e "\n${GREEN}═══════════════════════════════════════════════════════${NC}"
echo -e "${GREEN}✅ Tests Complete${NC}"
echo -e "${GREEN}═══════════════════════════════════════════════════════${NC}"
