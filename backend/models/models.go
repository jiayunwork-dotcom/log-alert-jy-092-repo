package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Application struct {
	ID          uuid.UUID `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description" db:"description"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type ParseRule struct {
	ID            uuid.UUID       `json:"id" db:"id"`
	ApplicationID uuid.UUID       `json:"application_id" db:"application_id"`
	RuleType      string          `json:"rule_type" db:"rule_type"`
	Pattern       string          `json:"pattern" db:"pattern"`
	FieldMappings json.RawMessage `json:"field_mappings" db:"field_mappings"`
	CreatedAt     time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at" db:"updated_at"`
}

type RetentionPolicy struct {
	ID            uuid.UUID `json:"id" db:"id"`
	ApplicationID uuid.UUID `json:"application_id" db:"application_id"`
	Environment   string    `json:"environment" db:"environment"`
	RetentionDays int       `json:"retention_days" db:"retention_days"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}

type Log struct {
	ID            uuid.UUID       `json:"id" db:"id"`
	ApplicationID uuid.UUID       `json:"application_id" db:"application_id"`
	Environment   string          `json:"environment" db:"environment"`
	Level         string          `json:"level" db:"level"`
	Message       string          `json:"message" db:"message"`
	ParsedFields  json.RawMessage `json:"parsed_fields" db:"parsed_fields"`
	ParseSuccess  bool            `json:"parse_success" db:"parse_success"`
	Timestamp     time.Time       `json:"timestamp" db:"timestamp"`
	CreatedAt     time.Time       `json:"created_at" db:"created_at"`
}

type LogPushRequest struct {
	ApplicationID uuid.UUID `json:"application_id"`
	Environment   string    `json:"environment"`
	Logs          []LogItem `json:"logs"`
}

type LogItem struct {
	Level     string    `json:"level"`
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
}

type AlertRule struct {
	ID               uuid.UUID       `json:"id" db:"id"`
	ApplicationID    uuid.UUID       `json:"application_id" db:"application_id"`
	Name             string          `json:"name" db:"name"`
	Description      string          `json:"description" db:"description"`
	RuleType         string          `json:"rule_type" db:"rule_type"`
	Enabled          bool            `json:"enabled" db:"enabled"`
	Severity         string          `json:"severity" db:"severity"`
	Conditions       json.RawMessage `json:"conditions" db:"conditions"`
	SuppressWindow   int             `json:"suppress_window" db:"suppress_window"`
	UpgradeThreshold *int            `json:"upgrade_threshold" db:"upgrade_threshold"`
	WebhookURL       string          `json:"webhook_url" db:"webhook_url"`
	CreatedAt        time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at" db:"updated_at"`
}

type AlertHistory struct {
	ID            uuid.UUID `json:"id" db:"id"`
	RuleID        uuid.UUID `json:"rule_id" db:"rule_id"`
	ApplicationID uuid.UUID `json:"application_id" db:"application_id"`
	Severity      string    `json:"severity" db:"severity"`
	Message       string    `json:"message" db:"message"`
	TriggerCount  int       `json:"trigger_count" db:"trigger_count"`
	IsUpgrade     bool      `json:"is_upgrade" db:"is_upgrade"`
	Acknowledged  bool      `json:"acknowledged" db:"acknowledged"`
	AcknowledgedAt *time.Time `json:"acknowledged_at" db:"acknowledged_at"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
}

type FileTailPosition struct {
	ID            uuid.UUID `json:"id" db:"id"`
	ApplicationID uuid.UUID `json:"application_id" db:"application_id"`
	Environment   string    `json:"environment" db:"environment"`
	FilePath      string    `json:"file_path" db:"file_path"`
	LastOffset    int64     `json:"last_offset" db:"last_offset"`
	LastReadTime  time.Time `json:"last_read_time" db:"last_read_time"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}

type CleanupStats struct {
	ID              uuid.UUID `json:"id" db:"id"`
	ApplicationID   uuid.UUID `json:"application_id" db:"application_id"`
	Environment     string    `json:"environment" db:"environment"`
	DeletedCount    int       `json:"deleted_count" db:"deleted_count"`
	FreedSpaceBytes int64     `json:"freed_space_bytes" db:"freed_space_bytes"`
	CleanedBefore   time.Time `json:"cleaned_before" db:"cleaned_before"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
}

type SearchRequest struct {
	Query        string    `json:"query"`
	ApplicationID *uuid.UUID `json:"application_id"`
	Environment  *string   `json:"environment"`
	Level        *string   `json:"level"`
	StartTime    *time.Time `json:"start_time"`
	EndTime      *time.Time `json:"end_time"`
	Page         int       `json:"page"`
	PageSize     int       `json:"page_size"`
}

type SearchResult struct {
	Logs     []Log `json:"logs"`
	Total    int   `json:"total"`
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
}
