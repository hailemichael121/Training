# Call OTP System

A system for generating and verifying One-Time Passwords (OTPs) for call-based authentication.

## Architecture

- **Backend**: Go API server handling OTP generation, verification, and database operations.
- **Frontend**: Next.js web application with TypeScript for user interaction.
- **Database**: PostgreSQL for storing OTP data.

## Prerequisites

- Docker and Docker Compose
- Go 1.19+ (for local backend development)
- Node.js 20+ (for local frontend development)

## Quick Start

1. Clone the repository and navigate to the project directory.

2. Copy the environment file and update variables if needed:
   ```bash
   cp .env .env.local
   ```

3. Start the services using Docker Compose:
   ```bash
   docker compose up --build
   ```

4. Access the application:
   - Frontend: http://localhost:3000
   - Backend API: http://localhost:8080

## Development

### Backend (Go)

Navigate to the backend directory:
```bash
cd backend
go mod tidy
go run main.go
```

### Frontend (Next.js with TypeScript)

Navigate to the frontend directory:
```bash
cd frontend
npm install
npm run dev
```

## API Endpoints

- `GET /`: Hello message from backend
- `POST /generate-otp`: Generate and send OTP via call (only one active OTP per phone)
- `POST /verify-otp`: Verify an OTP

## Environment Variables

See `.env` file for required environment variables.

## Troubleshooting

- Ensure ports 3000 and 8080 are not in use.
- Check Docker logs: `docker compose logs`
- For database issues, verify PostgreSQL container is running (if using db service).