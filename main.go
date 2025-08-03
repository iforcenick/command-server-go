package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/joho/godotenv"
)

// Message represents the structure of incoming WebSocket messages
type Message struct {
	Type    string `json:"type"`
	Room    string `json:"room,omitempty"`
	Command string `json:"command,omitempty"`
	Text    string `json:"text,omitempty"`
	Id      string `json:"id,omitempty"`
}

// Connection represents a WebSocket connection with room information
type Connection struct {
	ws   *websocket.Conn
	room string
	id   string
	mu   sync.RWMutex
}

// WebSocketServer manages all WebSocket connections
type WebSocketServer struct {
	connections []*Connection
	mu          sync.RWMutex
	upgrader    websocket.Upgrader
}

// NewWebSocketServer creates a new WebSocket server instance
func NewWebSocketServer() *WebSocketServer {
	return &WebSocketServer{
		connections: make([]*Connection, 0),
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // Allow all origins for simplicity
			},
		},
	}
}

// AddConnection adds a new connection to the server
func (s *WebSocketServer) AddConnection(conn *Connection) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.connections = append(s.connections, conn)
}

// RemoveConnection removes a connection from the server
func (s *WebSocketServer) RemoveConnection(conn *Connection) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, c := range s.connections {
		if c == conn {
			s.connections = append(s.connections[:i], s.connections[i+1:]...)
			break
		}
	}
}

// GetConnectionsByRoom returns all connections in a specific room
func (s *WebSocketServer) GetConnectionsByRoom(room string) []*Connection {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var roomConnections []*Connection
	for _, conn := range s.connections {
		conn.mu.RLock()
		if conn.room == room {
			roomConnections = append(roomConnections, conn)
		}
		conn.mu.RUnlock()
	}
	return roomConnections
}

// GetConnectionById returns a connection with the specified ID
func (s *WebSocketServer) GetConnectionById(id string) *Connection {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, conn := range s.connections {
		conn.mu.RLock()
		if conn.id == id {
			conn.mu.RUnlock()
			return conn
		}
		conn.mu.RUnlock()
	}
	return nil
}

// SetRoom sets the room for a connection
func (c *Connection) SetRoom(room string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.room = room
}

// GetRoom gets the room for a connection
func (c *Connection) GetRoom() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.room
}

// SetId sets the ID for a connection
func (c *Connection) SetId(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.id = id
}

// GetId gets the ID for a connection
func (c *Connection) GetId() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.id
}

// SendMessage sends a message to this connection
func (c *Connection) SendMessage(message string) error {
	return c.ws.WriteMessage(websocket.TextMessage, []byte(message))
}

// handleWebSocket handles individual WebSocket connections
func (s *WebSocketServer) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Error upgrading connection: %v", err)
		return
	}
	defer conn.Close()

	connection := &Connection{ws: conn}
	s.AddConnection(connection)

	fmt.Println("new connection!")

	// Handle incoming messages
	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			log.Printf("Error reading message: %v", err)
			break
		}

		// Convert message to string and check if it's a ping
		messageStr := string(message)
		if messageStr == "ping" {
			continue // Ignore ping messages
		}

		var msg Message
		if err := json.Unmarshal(message, &msg); err != nil {
			log.Printf("Error parsing message: %v", err)
			continue
		}

		fmt.Printf("Received message: %+v\n", msg)

		switch msg.Type {
		case "join":
			// If an ID is provided, check for existing connection with same ID
			if msg.Id != "" {
				existingConn := s.GetConnectionById(msg.Id)
				if existingConn != nil {
					// Close the existing connection
					log.Printf("Disconnecting existing connection with ID: %s", msg.Id)
					existingConn.ws.Close()
					s.RemoveConnection(existingConn)
				}
				connection.SetId(msg.Id)
			}
			connection.SetRoom(msg.Room)

		case "cmd":
			roomConnections := s.GetConnectionsByRoom(msg.Room)
			for _, roomConn := range roomConnections {
				if err := roomConn.SendMessage(msg.Command); err != nil {
					log.Printf("Error sending command to connection: %v", err)
				}
			}

		case "notification":
			if err := sendSlackNotification(msg.Text); err != nil {
				log.Printf("Error sending Slack notification: %v", err)
			}
		}
	}

	s.RemoveConnection(connection)
	fmt.Println("connection closed")
}

// sendSlackNotification sends a notification to Slack
func sendSlackNotification(text string) error {
	slackAPI := os.Getenv("NOTIFICATION_POST_SLACK_API")
	if slackAPI == "" {
		return fmt.Errorf("NOTIFICATION_POST_SLACK_API environment variable not set")
	}

	payload := map[string]string{
		"text": fmt.Sprintf("<!channel> %s", text),
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("error marshaling payload: %v", err)
	}

	resp, err := http.Post(slackAPI, "application/json", strings.NewReader(string(jsonData)))
	if err != nil {
		return fmt.Errorf("error posting to Slack API: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Slack API returned status: %d", resp.StatusCode)
	}

	return nil
}

func main() {
	// Load environment variables from .env file
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found: %v", err)
	}

	port := os.Getenv("REMOTE_COMMAND_WSS_PORT")
	if port == "" {
		port = "10001" // Default port
	}

	server := NewWebSocketServer()

	// Set up HTTP server with WebSocket endpoint
	http.HandleFunc("/ws", server.handleWebSocket)

	log.Printf("Starting WebSocket server on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
