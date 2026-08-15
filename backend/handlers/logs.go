package handlers

import (
	"encoding/json"
	"log-alert/config"
	"log-alert/models"
	"log-alert/services"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func PushLogs(c echo.Context) error {
	var req models.LogPushRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request: " + err.Error()})
	}

	if len(req.Logs) == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "No logs provided"})
	}

	if len(req.Logs) > 1000 {
		return c.JSON(http.StatusTooManyRequests, map[string]string{"error": "Too many logs in single request"})
	}

	tx, err := config.DB.Begin()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Database error: " + err.Error()})
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT INTO logs (application_id, environment, level, message, parsed_fields, parse_success, timestamp)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Prepare error: " + err.Error()})
	}
	defer stmt.Close()

	parseRule, _ := services.GetParseRule(req.ApplicationID)

	for _, logItem := range req.Logs {
		parsedFields, parseSuccess := services.ParseLog(logItem.Message, parseRule)
		
		var fieldsJSON interface{}
		if parsedFields != nil {
			fieldsJSON, _ = json.Marshal(parsedFields)
		} else {
			fieldsJSON = nil
		}

		timestamp := logItem.Timestamp
		if timestamp.IsZero() {
			timestamp = time.Now()
		}

		_, err = stmt.Exec(
			req.ApplicationID,
			req.Environment,
			logItem.Level,
			logItem.Message,
			fieldsJSON,
			parseSuccess,
			timestamp,
		)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Insert error: " + err.Error()})
		}
	}

	if err := tx.Commit(); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to commit transaction"})
	}

	go services.CheckAlertRules(req.ApplicationID, req.Environment)
	go services.BroadcastNewLogs(req.ApplicationID, req.Logs)

	return c.JSON(http.StatusOK, map[string]string{"status": "success", "count": strconv.Itoa(len(req.Logs))})
}

func SearchLogs(c echo.Context) error {
	query := c.QueryParam("query")
	applicationIDStr := c.QueryParam("application_id")
	environment := c.QueryParam("environment")
	level := c.QueryParam("level")
	startTimeStr := c.QueryParam("start_time")
	endTimeStr := c.QueryParam("end_time")
	pageStr := c.QueryParam("page")
	pageSizeStr := c.QueryParam("page_size")

	page := 1
	if pageStr != "" {
		p, _ := strconv.Atoi(pageStr)
		if p > 0 {
			page = p
		}
	}

	pageSize := 50
	if pageSizeStr != "" {
		ps, _ := strconv.Atoi(pageSizeStr)
		if ps > 0 && ps <= 100 {
			pageSize = ps
		}
	}

	offset := (page - 1) * pageSize

	sqlQuery := `
		SELECT id, application_id, environment, level, message, parsed_fields, parse_success, timestamp, created_at
		FROM logs
		WHERE 1=1
	`
	countQuery := `SELECT COUNT(*) FROM logs WHERE 1=1`
	args := []interface{}{}
	argIdx := 1

	if query != "" {
		sqlQuery += ` AND message ILIKE $` + strconv.Itoa(argIdx)
		countQuery += ` AND message ILIKE $` + strconv.Itoa(argIdx)
		args = append(args, "%"+query+"%")
		argIdx++
	}

	var applicationID uuid.UUID
	if applicationIDStr != "" {
		applicationID, _ = uuid.Parse(applicationIDStr)
		sqlQuery += ` AND application_id = $` + strconv.Itoa(argIdx)
		countQuery += ` AND application_id = $` + strconv.Itoa(argIdx)
		args = append(args, applicationID)
		argIdx++
	}

	if environment != "" {
		sqlQuery += ` AND environment = $` + strconv.Itoa(argIdx)
		countQuery += ` AND environment = $` + strconv.Itoa(argIdx)
		args = append(args, environment)
		argIdx++
	}

	if level != "" {
		sqlQuery += ` AND level = $` + strconv.Itoa(argIdx)
		countQuery += ` AND level = $` + strconv.Itoa(argIdx)
		args = append(args, level)
		argIdx++
	}

	if startTimeStr != "" {
		startTime, _ := time.Parse(time.RFC3339, startTimeStr)
		sqlQuery += ` AND timestamp >= $` + strconv.Itoa(argIdx)
		countQuery += ` AND timestamp >= $` + strconv.Itoa(argIdx)
		args = append(args, startTime)
		argIdx++
	}

	if endTimeStr != "" {
		endTime, _ := time.Parse(time.RFC3339, endTimeStr)
		sqlQuery += ` AND timestamp <= $` + strconv.Itoa(argIdx)
		countQuery += ` AND timestamp <= $` + strconv.Itoa(argIdx)
		args = append(args, endTime)
		argIdx++
	}

	sqlQuery += ` ORDER BY timestamp DESC LIMIT $` + strconv.Itoa(argIdx) + ` OFFSET $` + strconv.Itoa(argIdx+1)
	args = append(args, pageSize, offset)

	rows, err := config.DB.Query(sqlQuery, args...)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Search failed"})
	}
	defer rows.Close()

	var logs []models.Log
	for rows.Next() {
		var log models.Log
		var parsedFields []byte
		err := rows.Scan(
			&log.ID, &log.ApplicationID, &log.Environment, &log.Level,
			&log.Message, &parsedFields, &log.ParseSuccess, &log.Timestamp, &log.CreatedAt,
		)
		if err != nil {
			continue
		}
		log.ParsedFields = parsedFields
		logs = append(logs, log)
	}

	countArgs := args[:len(args)-2]
	var total int
	config.DB.QueryRow(countQuery, countArgs...).Scan(&total)

	result := models.SearchResult{
		Logs:     logs,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}

	return c.JSON(http.StatusOK, result)
}
