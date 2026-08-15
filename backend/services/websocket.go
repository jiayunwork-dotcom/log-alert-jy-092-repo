package services

import (
	"encoding/json"
	"log-alert/models"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/google/uuid"
)

type LogStreamClient struct {
	Conn          *websocket.Conn
	ApplicationID uuid.UUID
	FilterLevel   string
}

type AlertClient struct {
	Conn *websocket.Conn
}

var (
	logStreamClients = make(map[*LogStreamClient]bool)
	alertClients     = make(map[*AlertClient]bool)
	mu               sync.Mutex
)

func AddLogStreamClient(client *LogStreamClient) {
	mu.Lock()
	defer mu.Unlock()
	logStreamClients[client] = true
}

func RemoveLogStreamClient(client *LogStreamClient) {
	mu.Lock()
	defer mu.Unlock()
	delete(logStreamClients, client)
	client.Conn.Close()
}

func AddAlertClient(client *AlertClient) {
	mu.Lock()
	defer mu.Unlock()
	alertClients[client] = true
}

func RemoveAlertClient(client *AlertClient) {
	mu.Lock()
	defer mu.Unlock()
	delete(alertClients, client)
	client.Conn.Close()
}

func BroadcastNewLogs(applicationID uuid.UUID, logs []models.LogItem) {
	mu.Lock()
	defer mu.Unlock()

	for client := range logStreamClients {
		if client.ApplicationID == applicationID {
			for _, log := range logs {
				if client.FilterLevel != "" && client.FilterLevel != log.Level {
					continue
				}
				msg, _ := json.Marshal(log)
				client.Conn.WriteMessage(websocket.TextMessage, msg)
			}
		}
	}
}

func BroadcastAlert(alertData interface{}) {
	mu.Lock()
	defer mu.Unlock()

	for client := range alertClients {
		msg, _ := json.Marshal(alertData)
		client.Conn.WriteMessage(websocket.TextMessage, msg)
	}
}
