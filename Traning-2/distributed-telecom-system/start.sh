#!/bin/bash
# Traning-2/distributed-telecom-system/start.sh

echo "🚀 Starting Distributed Telecom System..."

# Load environment variables
if [ -f .env ]; then
    export $(cat .env | grep -v '^#' | xargs)
fi

# Build and start all services
docker-compose up -d --build

echo "✅ Services started!"
echo "📱 Frontend: http://localhost:3000"
echo "🔧 Backend API: http://localhost:8080"
echo "📞 Asterisk ARI: http://localhost:8088/ari"
echo "📊 Metrics: http://localhost:9090"

# Show logs
docker-compose logs -f