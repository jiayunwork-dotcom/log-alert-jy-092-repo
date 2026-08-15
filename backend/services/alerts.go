package services

import (
	"bytes"
	"encoding/json"
	"log-alert/config"
	"log-alert/models"
	"net/http"
	"regexp"
	"time"

	"github.com/google/uuid"
)

var lastAlertTime = make(map[uuid.UUID]time.Time)

func CheckAlertRules(applicationID uuid.UUID, environment string) {
	rows, err := config.DB.Query(`
		SELECT id, application_id, name, rule_type, severity, conditions, suppress_window, upgrade_threshold, webhook_url
		FROM alert_rules
		WHERE application_id = $1 AND enabled = true
	`, applicationID)
	if err != nil {
		return
	}
	defer rows.Close()

	for rows.Next() {
		var rule models.AlertRule
		err := rows.Scan(
			&rule.ID, &rule.ApplicationID, &rule.Name, &rule.RuleType,
			&rule.Severity, &rule.Conditions, &rule.SuppressWindow,
			&rule.UpgradeThreshold, &rule.WebhookURL,
		)
		if err != nil {
			continue
		}

		checkRule(&rule, applicationID, environment)
	}
}

func checkRule(rule *models.AlertRule, applicationID uuid.UUID, environment string) {
	switch rule.RuleType {
	case "keyword":
		checkKeywordRule(rule, applicationID, environment)
	case "frequency":
		checkFrequencyRule(rule, applicationID, environment)
	}
}

func checkKeywordRule(rule *models.AlertRule, applicationID uuid.UUID, environment string) {
	var conditions struct {
		Keyword string `json:"keyword"`
		Regex   bool   `json:"regex"`
	}
	json.Unmarshal(rule.Conditions, &conditions)

	timeAgo := time.Now().Add(-1 * time.Minute)
	rows, err := config.DB.Query(`
		SELECT message FROM logs
		WHERE application_id = $1 AND environment = $2 AND timestamp > $3
		LIMIT 1000
	`, applicationID, environment, timeAgo)
	if err != nil {
		return
	}
	defer rows.Close()

	var matched bool
	for rows.Next() {
		var message string
		rows.Scan(&message)
		if conditions.Regex {
			matched, _ = regexp.MatchString(conditions.Keyword, message)
		} else {
			matched = containsKeyword(message, conditions.Keyword)
		}
		if matched {
			triggerAlert(rule, applicationID, 1)
			break
		}
	}
}

func checkFrequencyRule(rule *models.AlertRule, applicationID uuid.UUID, environment string) {
	var conditions struct {
		Threshold   int    `json:"threshold"`
		WindowSeconds int  `json:"window_seconds"`
		Level       string `json:"level"`
	}
	json.Unmarshal(rule.Conditions, &conditions)

	window := time.Duration(conditions.WindowSeconds) * time.Second
	if window == 0 {
		window = 5 * time.Minute
	}

	timeAgo := time.Now().Add(-window)
	
	var count int
	query := `
		SELECT COUNT(*) FROM logs
		WHERE application_id = $1 AND environment = $2 AND timestamp > $3
	`
	args := []interface{}{applicationID, environment, timeAgo}
	
	if conditions.Level != "" {
		query += " AND level = $4"
		args = append(args, conditions.Level)
	}
	
	config.DB.QueryRow(query, args...).Scan(&count)

	if count >= conditions.Threshold {
		triggerAlert(rule, applicationID, count)
	}
}

func triggerAlert(rule *models.AlertRule, applicationID uuid.UUID, count int) {
	lastTime, exists := lastAlertTime[rule.ID]
	now := time.Now()
	suppressWindow := time.Duration(rule.SuppressWindow) * time.Second
	if suppressWindow == 0 {
		suppressWindow = 5 * time.Minute
	}

	isUpgrade := false
	if exists && now.Sub(lastTime) < suppressWindow {
		if rule.UpgradeThreshold != nil && count >= *rule.UpgradeThreshold {
			isUpgrade = true
		} else {
			return
		}
	}

	lastAlertTime[rule.ID] = now

	alertMsg := "Alert triggered: " + rule.Name
	if isUpgrade {
		alertMsg = "ALERT UPGRADE: " + rule.Name
	}

	_, err := config.DB.Exec(`
		INSERT INTO alert_history (rule_id, application_id, severity, message, trigger_count, is_upgrade)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, rule.ID, applicationID, rule.Severity, alertMsg, count, isUpgrade)
	if err != nil {
		return
	}

	alertData := map[string]interface{}{
		"id":            uuid.New(),
		"rule_id":       rule.ID,
		"application_id": applicationID,
		"severity":      rule.Severity,
		"message":       alertMsg,
		"trigger_count": count,
		"is_upgrade":    isUpgrade,
		"created_at":    now,
	}

	BroadcastAlert(alertData)

	if rule.WebhookURL != "" {
		go sendWebhook(rule.WebhookURL, alertData)
	}
}

func sendWebhook(url string, data interface{}) {
	jsonData, _ := json.Marshal(data)
	http.Post(url, "application/json", bytes.NewBuffer(jsonData))
}

func containsKeyword(message, keyword string) bool {
	return len(message) > 0 && len(keyword) > 0 && 
		(len(message) >= len(keyword)) && 
		(len(regexp.MustCompile(`(?i)`+regexp.QuoteMeta(keyword)).FindStringIndex(message)) > 0)
}
