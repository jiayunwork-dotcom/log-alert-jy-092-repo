package handlers

import (
	"log-alert/services"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v4"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func LogStreamWebSocket(c echo.Context) error {
	applicationIDStr := c.QueryParam("application_id")
	filterLevel := c.QueryParam("level")

	applicationID, err := uuid.Parse(applicationIDStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid application ID"})
	}

	conn, err := upgrader.Upgrade(c.Response(), c.Request(), nil)
	if err != nil {
		return err
	}

	client := &services.LogStreamClient{
		Conn:          conn,
		ApplicationID: applicationID,
		FilterLevel:   filterLevel,
	}

	services.AddLogStreamClient(client)

	defer services.RemoveLogStreamClient(client)

	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			break
		}
	}

	return nil
}

func AlertWebSocket(c echo.Context) error {
	conn, err := upgrader.Upgrade(c.Response(), c.Request(), nil)
	if err != nil {
		return err
	}

	client := &services.AlertClient{
		Conn: conn,
	}

	services.AddAlertClient(client)

	defer services.RemoveAlertClient(client)

	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			break
		}
	}

	return nil
}
