#!/bin/bash

echo "═══════════════════════════════════════════════════════"
echo "🧪 TELECOM LAB COMPREHENSIVE TEST"
echo "═══════════════════════════════════════════════════════"

# Colors
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

# Test counters
PASSED=0
FAILED=0

test_result() {
    if [ $1 -eq 0 ]; then
        echo -e "${GREEN}✅ PASS${NC}: $2"
        ((PASSED++))
    else
        echo -e "${RED}❌ FAIL${NC}: $2"
        ((FAILED++))
    fi
}

echo ""
echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
echo "1. CHECKING SERVICES"
echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"

# Check Docker
echo ""
echo "📦 Docker containers:"
docker ps --format "table {{.Names}}\t{{.Status}}" | grep -E "asterisk|freeswitch|postgres" || echo "No containers found"

# Check Asterisk
echo ""
echo "📞 Asterisk status:"
if docker exec asterisk-lab asterisk -rx "core show version" 2>/dev/null | grep -q "Asterisk"; then
    VERSION=$(docker exec asterisk-lab asterisk -rx "core show version" 2>/dev/null | head -1)
    echo -e "${GREEN}✅${NC} Asterisk running: $VERSION"
    ((PASSED++))
else
    echo -e "${RED}❌${NC} Asterisk not responding"
    ((FAILED++))
fi

# Check Backend
echo ""
echo "🔌 Backend status:"
if curl -s http://localhost:8081/health | grep -q "healthy"; then
    echo -e "${GREEN}✅${NC} Backend running on port 8081"
    ((PASSED++))
else
    echo -e "${YELLOW}⚠️${NC} Backend not responding on port 8081"
    ((FAILED++))
fi

echo ""
echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
echo "2. ASTERISK ARI TESTS"
echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"

# Test ARI Applications
echo ""
echo "📱 ARI Applications:"
RESPONSE=$(curl -s -u admin:asterisk123 http://localhost:8089/ari/applications 2>/dev/null)
if [ $? -eq 0 ] && [ ! -z "$RESPONSE" ]; then
    echo "$RESPONSE" | python3 -m json.tool 2>/dev/null || echo "$RESPONSE"
    test_result 0 "ARI applications accessible"
else
    test_result 1 "ARI applications not accessible"
fi

# Test PJSIP Endpoints
echo ""
echo "📞 PJSIP Endpoints:"
ENDPOINTS=$(docker exec asterisk-lab asterisk -rx "pjsip show endpoints" 2>/dev/null | grep -c "Endpoint:")
echo "   Found $ENDPOINTS endpoints"
if [ $ENDPOINTS -gt 0 ]; then
    test_result 0 "PJSIP endpoints exist"
else
    test_result 1 "No PJSIP endpoints"
fi

echo ""
echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
echo "3. BACKEND API TESTS"
echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"

# Test Backend Health
echo ""
echo "🏥 Backend health:"
HEALTH=$(curl -s http://localhost:8081/health 2>/dev/null)
if [ $? -eq 0 ]; then
    echo "$HEALTH" | python3 -m json.tool 2>/dev/null || echo "$HEALTH"
    test_result 0 "Backend health endpoint"
else
    test_result 1 "Backend health endpoint"
fi

# Test System Info
echo ""
echo "ℹ️ System info:"
curl -s http://localhost:8081/system/info 2>/dev/null | python3 -m json.tool 2>/dev/null | head -20
test_result $? "System info endpoint"

# Test Create Call
echo ""
echo "📞 Creating test call via API..."
CALL_RESULT=$(curl -s -X POST http://localhost:8081/calls \
    -H "Content-Type: application/json" \
    -d '{"flow_id":"ivr_main","from":"test_script","to":"100","context":{"source":"test"}}' 2>/dev/null)

if echo "$CALL_RESULT" | grep -q "call"; then
    echo -e "${GREEN}✅${NC} Call created successfully"
    echo "$CALL_RESULT" | python3 -m json.tool 2>/dev/null | head -20
    ((PASSED++))
else
    echo -e "${YELLOW}⚠️${NC} Call creation may have failed"
    echo "$CALL_RESULT"
    ((FAILED++))
fi

echo ""
echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
echo "4. SIP CONNECTIVITY TESTS"
echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"

# Test SIP Port
echo ""
echo "🔌 SIP Port 5060:"
if netstat -tuln 2>/dev/null | grep -q ":5060" || ss -tuln 2>/dev/null | grep -q ":5060"; then
    echo -e "${GREEN}✅${NC} SIP port 5060 is listening"
    ((PASSED++))
else
    echo -e "${RED}❌${NC} SIP port 5060 not listening"
    ((FAILED++))
fi

# Test with SIP options
echo ""
echo "📡 SIP Options ping to extension 100:"
if command -v sip-options >/dev/null 2>&1; then
    sip-options -t udp -u 100 localhost:5060 2>&1 | head -5
    test_result $? "SIP options ping"
else
    echo -e "${YELLOW}⚠️${NC} sip-options not installed (sudo apt install sip-tester)"
fi

echo ""
echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
echo "5. SUMMARY"
echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"

echo ""
echo -e "Tests Passed: ${GREEN}$PASSED${NC}"
echo -e "Tests Failed: ${RED}$FAILED${NC}"
echo ""

if [ $FAILED -eq 0 ]; then
    echo -e "${GREEN}═══════════════════════════════════════════════════════${NC}"
    echo -e "${GREEN}🎉 ALL TESTS PASSED! System is fully operational!${NC}"
    echo -e "${GREEN}═══════════════════════════════════════════════════════${NC}"
else
    echo -e "${YELLOW}═══════════════════════════════════════════════════════${NC}"
    echo -e "${YELLOW}⚠️ Some tests failed. Check the output above.${NC}"
    echo -e "${YELLOW}═══════════════════════════════════════════════════════${NC}"
fi

echo ""
echo "📋 Next Steps:"
echo "   1. Run backend: cd call-otp-system/backend && PORT=8081 go run main.go"
echo "   2. Watch logs for incoming calls"
echo "   3. Make test call: sipp -sn uac 127.0.0.1:5060 -m 1 -s 100 -aa"
echo ""
