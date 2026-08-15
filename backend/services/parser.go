package services

import (
	"encoding/json"
	"log-alert/config"
	"log-alert/models"
	"regexp"
	"strings"

	"github.com/google/uuid"
)

func GetParseRule(applicationID uuid.UUID) (*models.ParseRule, error) {
	var rule models.ParseRule
	err := config.DB.QueryRow(`
		SELECT id, application_id, rule_type, pattern, field_mappings, created_at, updated_at
		FROM parse_rules WHERE application_id = $1
	`, applicationID).Scan(
		&rule.ID, &rule.ApplicationID, &rule.RuleType, &rule.Pattern,
		&rule.FieldMappings, &rule.CreatedAt, &rule.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &rule, nil
}

func ParseLog(message string, rule *models.ParseRule) (map[string]interface{}, bool) {
	if rule == nil {
		return nil, false
	}

	switch rule.RuleType {
	case "regex":
		return parseWithRegex(message, rule)
	case "json":
		return parseWithJSON(message)
	case "delimiter":
		return parseWithDelimiter(message, rule)
	default:
		return nil, false
	}
}

func parseWithRegex(message string, rule *models.ParseRule) (map[string]interface{}, bool) {
	re, err := regexp.Compile(rule.Pattern)
	if err != nil {
		return nil, true
	}

	match := re.FindStringSubmatch(message)
	if match == nil {
		return nil, true
	}

	result := make(map[string]interface{})
	names := re.SubexpNames()
	for i, name := range names {
		if i > 0 && name != "" {
			result[name] = match[i]
		}
	}

	return result, true
}

func parseWithJSON(message string) (map[string]interface{}, bool) {
	var result map[string]interface{}
	err := json.Unmarshal([]byte(message), &result)
	if err != nil {
		return result, true
	}
	return result, true
}

func parseWithDelimiter(message string, rule *models.ParseRule) (map[string]interface{}, bool) {
	var fieldMappings []string
	if rule.FieldMappings != nil {
		json.Unmarshal(rule.FieldMappings, &fieldMappings)
	}

	parts := strings.Split(message, rule.Pattern)
	result := make(map[string]interface{})

	for i, part := range parts {
		if i < len(fieldMappings) {
			result[fieldMappings[i]] = part
		} else {
			result["field"+string(rune(i))] = part
		}
	}

	return result, true
}
