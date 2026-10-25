# Distributed Telecom System

## Architecture

```
┌─────────────┐     ┌─────────────┐     ┌─────────────┐
│   SIP Phone │────▶│  Asterisk   │────▶│   Backend   │
│   / SIPp    │     │   (PJSIP)   │     │    (Go)     │
└─────────────┘     └─────────────┘     └─────────────┘
                           │                    │
                           │                    │
                           ▼                    ▼
                    ┌─────────────┐     ┌─────────────┐
                    │   Sounds    │     │  Frontend   │
                    │   (WAV)     │     │  (Next.js)  │
                    └─────────────┘     └─────────────┘
```

## Quick Start

### Standalone Asterisk IVR Only

```bash
cd standalone-asterisk-ivr
docker-compose up -d

# Test with SIPp
sipp -sn uac 127.0.0.1:5060 -m 1 -s 100 -aa

# Or with softphone (Zoiper, MicroSIP)
# Server: 127.0.0.1:5060
# Username: 100, Password: asterisk123
```

### Full Distributed System

```bash
cd distributed-telecom-system
docker-compose up -d

# Access
# Frontend: http://localhost:3000
# Backend API: http://localhost:8080
# Asterisk ARI: http://localhost:8088/ari

# Test call
curl -X POST http://localhost:8080/calls \
  -H "Content-Type: application/json" \
  -d '{"from":"web","to":"300"}'
```

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Health check |
| GET | `/system/stats` | System statistics |
| GET | `/calls` | List all calls |
| POST | `/calls` | Create call |
| GET | `/calls/{id}` | Get call details |
| POST | `/calls/{id}/answer` | Answer call |
| POST | `/calls/{id}/dtmf` | Send DTMF |
| POST | `/calls/{id}/hangup` | Hangup call |
| GET | `/events/stream` | SSE event stream |

## IVR Flow

```
Welcome Message
      │
      ▼
Language Selection (1=English, 2=Spanish, 3=French)
      │
      ▼
Main Menu
├── 1: Account Services
├── 2: Technical Support
├── 3: Sales
├── 9: Live Agent
└── 0: Repeat Menu
```

## Testing Commands

```bash
# SIPp test calls
sipp -sn uac 127.0.0.1:5060 -m 5 -s 300 -aa

# With DTMF
sipp -sn uac 127.0.0.1:5060 -m 1 -s 300 -key 1 -d 2000 -aa

# Watch events
curl -N http://localhost:8080/events/stream

# Check Asterisk
docker exec -it telecom-asterisk asterisk -rvvv
```

## Environment Variables

### Backend
- `PORT`: HTTP port (default: 8080)
- `ASTERISK_URL`: ARI endpoint (default: http://localhost:8088/ari)
- `ASTERISK_USER`: ARI username (default: admin)
- `ASTERISK_PASSWORD`: ARI password (default: asterisk123)

### Frontend
- `NEXT_PUBLIC_API_URL`: Backend API URL (default: http://localhost:8080)