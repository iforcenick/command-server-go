#!/bin/bash

# Build the Go project in release mode with optimizations for Ubuntu and deploy via SSH
set -e

# Configuration
SERVER_HOST="5.133.9.244"
SERVER_USER="root"
REMOTE_DIR="~/command-server"
REMOTE_PATH="$REMOTE_DIR/command-server-go"
PM2_NAME="command-server"
PM2_PATH="/root/.nvm/versions/node/v18.20.2/bin/pm2"

echo "Building command-server-go for Ubuntu..."

# Set environment for Linux build
export GOOS=linux
export GOARCH=amd64
export CGO_ENABLED=0

# Build with optimizations
go build \
    -ldflags "-s -w" \
    -o command-server-go \
    -trimpath \
    main.go

echo "Build completed: command-server-go (Linux binary)"

# Deploy to server
echo "Deploying to server..."

# Kill existing PM2 process (with NVM environment)
ssh $SERVER_USER@$SERVER_HOST "source ~/.nvm/nvm.sh && $PM2_PATH stop $PM2_NAME || true && $PM2_PATH delete $PM2_NAME || true"

# Create remote directory
ssh $SERVER_USER@$SERVER_HOST "mkdir -p $REMOTE_DIR"

# Upload binary to server
scp command-server-go $SERVER_USER@$SERVER_HOST:$REMOTE_DIR

# Copy .env file to server
scp .env $SERVER_USER@$SERVER_HOST:$REMOTE_DIR

# Make binary executable
ssh $SERVER_USER@$SERVER_HOST "chmod +x $REMOTE_PATH"

# Start with PM2 (with NVM environment)
ssh $SERVER_USER@$SERVER_HOST "source ~/.nvm/nvm.sh && cd $REMOTE_DIR && $PM2_PATH start $REMOTE_PATH --name $PM2_NAME"

# copy start/stop script files to server
scp start-prod.sh $SERVER_USER@$SERVER_HOST:$REMOTE_DIR
scp stop-prod.sh $SERVER_USER@$SERVER_HOST:$REMOTE_DIR

echo "Deployment completed successfully!"
