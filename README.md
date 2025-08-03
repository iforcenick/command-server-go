# Command Server Go

A WebSocket server implemented in Go that provides the same functionality as the Node.js version.

## Features

- WebSocket server for real-time communication
- Room-based message broadcasting
- Command execution across room members
- Slack notifications integration

## Installation

1. Make sure you have Go 1.21 or later installed
2. Clone this repository
3. Install dependencies:
   ```bash
   go mod tidy
   ```

## Configuration

1. Copy the example environment file:
   ```bash
   cp env.example .env
   ```

2. Edit `.env` file with your configuration:
   ```
   REMOTE_COMMAND_WSS_PORT=8080
   NOTIFICATION_POST_SLACK_API=https://hooks.slack.com/services/YOUR/SLACK/WEBHOOK
   ```

## Running the Server

```bash
go run main.go
```

The server will start on the port specified in `REMOTE_COMMAND_WSS_PORT` (default: 8080).

## WebSocket API

Connect to the WebSocket server at `ws://localhost:8080/ws`

### Message Types

#### Join Room
```json
{
  "type": "join",
  "room": "room-name"
}
```

#### Send Command
```json
{
  "type": "cmd",
  "room": "room-name",
  "command": "command-to-execute"
}
```

#### Send Notification
```json
{
  "type": "notification",
  "text": "Notification message"
}
```

## Message Flow

1. **Connection**: Clients connect to the WebSocket server
2. **Join Room**: Clients send a "join" message with a room name
3. **Command Execution**: When a "cmd" message is received, the command is broadcast to all connections in the specified room
4. **Notifications**: "notification" messages are sent to Slack via the configured webhook

## Building

To build the executable:

```bash
go build -o command-server-go main.go
```

## Dependencies

- `github.com/gorilla/websocket` - WebSocket implementation
- `github.com/joho/godotenv` - Environment variable loading 