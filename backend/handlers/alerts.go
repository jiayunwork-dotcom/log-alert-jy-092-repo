package handlers

import (
	"log-alert/config"
	"log-alert/models"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func ListAlertRules(c echo.Context) error {
	rows, err := config.DB.Query(`
		SELECT id, application_id, name, description, rule_type, enabled, severity, 
		       conditions, suppress_window, upgrade_threshold, webhook_url, created_at, updated_at
		FROM alert_rules ORDER BY created_at DESC
	`)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to fetch rules"})
	}
	defer rows.Close()

	var rules []models.AlertRule
	for rows.Next() {
		var rule models.AlertRule
		err := rows.Scan(
			&rule.ID, &rule.ApplicationID, &rule.Name, &rule.Description,
			&rule.RuleType, &rule.Enabled, &rule.Severity, &rule.Conditions,
			&rule.SuppressWindow, &rule.UpgradeThreshold, &rule.WebhookURL,
			&rule.CreatedAt, &rule.UpdatedAt,
		)
		if err != nil {
			continue
		}
		rules = append(rules, rule)
	}

	return c.JSON(http.StatusOK, rules)
}

func CreateAlertRule(c echo.Context) error {
	var rule models.AlertRule
	if err := c.Bind(&rule); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	rule.ID = uuid.New()
	rule.CreatedAt = time.Now()
	rule.UpdatedAt = time.Now()
	if rule.SuppressWindow == 0 {
		rule.SuppressWindow = 300
	}

	_, err := config.DB.Exec(`
		INSERT INTO alert_rules (id, application_id, name, description, rule_type, enabled, 
		                          severity, conditions, suppress_window, upgrade_threshold, 
		                          webhook_url, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`, rule.ID, rule.ApplicationID, rule.Name, rule.Description, rule.RuleType, rule.Enabled,
		rule.Severity, rule.Conditions, rule.SuppressWindow, rule.UpgradeThreshold,
		rule.WebhookURL, rule.CreatedAt, rule.UpdatedAt)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to create rule"})
	}

	return c.JSON(http.StatusCreated, rule)
}

func GetAlertRule(c echo.Context) error {
	id := c.Param("id")
	ruleID, err := uuid.Parse(id)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid ID"})
	}

	var rule models.AlertRule
	err = config.DB.QueryRow(`
		SELECT id, application_id, name, description, rule_type, enabled, severity, 
		       conditions, suppress_window, upgrade_threshold, webhook_url, created_at, updated_at
		FROM alert_rules WHERE id = $1
	`, ruleID).Scan(
		&rule.ID, &rule.ApplicationID, &rule.Name, &rule.Description,
		&rule.RuleType, &rule.Enabled, &rule.Severity, &rule.Conditions,
		&rule.SuppressWindow, &rule.UpgradeThreshold, &rule.WebhookURL,
		&rule.CreatedAt, &rule.UpdatedAt,
	)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Rule not found"})
	}

	return c.JSON(http.StatusOK, rule)
}

func UpdateAlertRule(c echo.Context) error {
	id := c.Param("id")
	ruleID, err := uuid.Parse(id)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid ID"})
	}

	var rule models.AlertRule
	if err := c.Bind(&rule); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	rule.UpdatedAt = time.Now()

	_, err = config.DB.Exec(`
		UPDATE alert_rules SET name = $1, description = $2, rule_type = $3, enabled = $4,
		                       severity = $5, conditions = $6, suppress_window = $7,
		                       upgrade_threshold = $8, webhook_url = $9, updated_at = $10
		WHERE id = $11
	`, rule.Name, rule.Description, rule.RuleType, rule.Enabled, rule.Severity,
		rule.Conditions, rule.SuppressWindow, rule.UpgradeThreshold, rule.WebhookURL,
		rule.UpdatedAt, ruleID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update rule"})
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "success"})
}

func DeleteAlertRule(c echo.Context) error {
	id := c.Param("id")
	ruleID, err := uuid.Parse(id)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid ID"})
	}

	_, err = config.DB.Exec("DELETE FROM alert_rules WHERE id = $1", ruleID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to delete rule"})
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "success"})
}

func ListAlertHistory(c echo.Context) error {
	rows, err := config.DB.Query(`
		SELECT id, rule_id, application_id, severity, message, trigger_count, 
		       is_upgrade, acknowledged, acknowledged_at, created_at
		FROM alert_history ORDER BY created_at DESC LIMIT 100
	`)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to fetch history"})
	}
	defer rows.Close()

	var history []models.AlertHistory
	for rows.Next() {
		var h models.AlertHistory
		err := rows.Scan(
			&h.ID, &h.RuleID, &h.ApplicationID, &h.Severity, &h.Message,
			&h.TriggerCount, &h.IsUpgrade, &h.Acknowledged, &h.AcknowledgedAt, &h.CreatedAt,
		)
		if err != nil {
			continue
		}
		history = append(history, h)
	}

	return c.JSON(http.StatusOK, history)
}

func AcknowledgeAlert(c echo.Context) error {
	id := c.Param("id")
	historyID, err := uuid.Parse(id)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid ID"})
	}

	now := time.Now()
	_, err = config.DB.Exec(`
		UPDATE alert_history SET acknowledged = true, acknowledged_at = $1 WHERE id = $2
	`, now, historyID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to acknowledge alert"})
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "success"})
}

func GetDashboardStats(c echo.Context) error {
	var todayAlerts int
	config.DB.QueryRow(`
		SELECT COUNT(*) FROM alert_history WHERE created_at >= CURRENT_DATE
	`).Scan(&todayAlerts)

	var totalLogs int
	config.DB.QueryRow("SELECT COUNT(*) FROM logs").Scan(&totalLogs)

	severityStats := make(map[string]int)
	rows, _ := config.DB.Query(`
		SELECT severity, COUNT(*) FROM alert_history 
		WHERE created_at >= CURRENT_DATE - INTERVAL '7 days'
		GROUP BY severity
	`)
	for rows.Next() {
		var sev string
		var count int
		rows.Scan(&sev, &count)
		severityStats[sev] = count
	}
	rows.Close()

	return c.JSON(http.StatusOK, map[string]interface{}{
		"today_alerts":    todayAlerts,
		"total_logs":      totalLogs,
		"severity_stats":  severityStats,
	})
}
