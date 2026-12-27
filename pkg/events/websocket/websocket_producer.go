package websocket_producer

import (
	"net/http"
	"strings"
	"sync"

	logger_wrapper "github.com/evolution-foundation/evolution-go/pkg/logger"
	"github.com/gomessguii/logger"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		logger.LogInfo("Checking the WebSocket connection origin")
		return true
	},
}

type websocketProducer struct {
	clients       map[string]*websocket.Conn // connections specific to each instance
	broadcast     []*websocket.Conn          // connections that receive all events
	clientsMux    sync.RWMutex
	loggerWrapper *logger_wrapper.LoggerManager
}

func NewWebsocketProducer(loggerWrapper *logger_wrapper.LoggerManager) *websocketProducer {
	return &websocketProducer{
		clients:       make(map[string]*websocket.Conn),
		broadcast:     make([]*websocket.Conn, 0),
		clientsMux:    sync.RWMutex{},
		loggerWrapper: loggerWrapper,
	}
}

// ServeWs handles WebSocket upgrade requests
func ServeWs(w http.ResponseWriter, r *http.Request, instanceId string, producer *websocketProducer) {
	logger.LogInfo("Starting WebSocket connection upgrade")
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		logger.LogError("Error upgrading the WebSocket connection: %v", err)
		return
	}

	logger.LogInfo("WebSocket connection established successfully")

	if instanceId == "" {
		producer.AddBroadcastClient(conn)
	} else {
		producer.AddClient(instanceId, conn)
	}

	// Goroutine to clean up the connection when it closes
	go func() {
		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				if instanceId == "" {
					producer.RemoveBroadcastClient(conn)
				} else {
					producer.RemoveClient(instanceId)
				}
				conn.Close()
				break
			}
		}
	}()
}

func (p *websocketProducer) AddBroadcastClient(conn *websocket.Conn) {
	p.clientsMux.Lock()
	defer p.clientsMux.Unlock()
	p.broadcast = append(p.broadcast, conn)
	logger.LogInfo("Broadcast WebSocket client added")
}

func (p *websocketProducer) RemoveBroadcastClient(conn *websocket.Conn) {
	p.clientsMux.Lock()
	defer p.clientsMux.Unlock()
	for i, c := range p.broadcast {
		if c == conn {
			p.broadcast = append(p.broadcast[:i], p.broadcast[i+1:]...)
			break
		}
	}
	logger.LogInfo("Broadcast WebSocket client removed")
}

func (p *websocketProducer) AddClient(instanceID string, conn *websocket.Conn) {
	p.clientsMux.Lock()
	defer p.clientsMux.Unlock()
	p.clients[instanceID] = conn
	p.loggerWrapper.GetLogger(instanceID).LogInfo("WebSocket client added for instance: %s", instanceID)
}

func (p *websocketProducer) RemoveClient(instanceID string) {
	p.clientsMux.Lock()
	defer p.clientsMux.Unlock()
	delete(p.clients, instanceID)
	p.loggerWrapper.GetLogger(instanceID).LogInfo("WebSocket client removed for instance: %s", instanceID)
}

func (p *websocketProducer) Produce(queueName string, payload []byte, instanceID string, _ string) error {
	message := map[string]interface{}{
		"queue":   strings.ToLower(queueName),
		"payload": string(payload),
	}

	p.clientsMux.RLock()
	defer p.clientsMux.RUnlock()

	// Send to the instance-specific client
	if client, exists := p.clients[instanceID]; exists {
		err := client.WriteJSON(message)
		if err != nil {
			p.loggerWrapper.GetLogger(instanceID).LogError("Error sending WebSocket message to %s: %v", instanceID, err)
			// Do not remove the client here because we hold the RLock
			return err
		}
		p.loggerWrapper.GetLogger(instanceID).LogInfo("WebSocket message sent successfully for instance %s on queue %s", instanceID, queueName)
	}

	// Send to all broadcast clients
	for _, conn := range p.broadcast {
		err := conn.WriteJSON(message)
		if err != nil {
			p.loggerWrapper.GetLogger(instanceID).LogError("Error sending broadcast WebSocket message: %v", err)
			continue
		}
	}

	return nil
}

// CreateGlobalQueues does nothing for the WebSocket producer
func (p *websocketProducer) CreateGlobalQueues() error {
	return nil
}
