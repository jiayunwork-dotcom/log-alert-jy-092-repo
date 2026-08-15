package handlers

import (
	"log-alert/config"
	"log-alert/models"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func GetRetentionPolicy(c echo.Context) error {
	appID := c.Param("id")
	applicationID, err := uuid.Parse(appID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid application ID"})
	}

	rows, err := config.DB.Query(`
		SELECT id, application_id, environment, retention_days, created_at, updated_at
		FROM retention_policies WHERE application_id = $1
	`, applicationID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to fetch policies"})
	}
	defer rows.Close()

	var policies []models.RetentionPolicy
	for rows.Next() {
		var p models.RetentionPolicy
		err := rows.Scan(&p.ID, &p.ApplicationID, &p.Environment, &p.RetentionDays, &p.CreatedAt, &p.UpdatedAt)
		if err != nil {
			continue
		}
		policies = append(policies, p)
	}

	return c.JSON(http.StatusOK, policies)
}

func CreateRetentionPolicy(c echo.Context) error {
	appID := c.Param("id")
	applicationID, err := uuid.Parse(appID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid application ID"})
	}

	var policy models.RetentionPolicy
	if err := c.Bind(&policy); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	policy.ID = uuid.New()
	policy.ApplicationID = applicationID
	policy.CreatedAt = time.Now()
	policy.UpdatedAt = time.Now()

	_, err = config.DB.Exec(`
		INSERT INTO retention_policies (id, application_id, environment, retention_days, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (application_id, environment) DO UPDATE
		SET retention_days = EXCLUDED.retention_days, updated_at = NOW()
	`, policy.ID, policy.ApplicationID, policy.Environment, policy.RetentionDays, policy.CreatedAt, policy.UpdatedAt)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to save policy"})
	}

	return c.JSON(http.StatusCreated, policy)
}

func GetCleanupStats(c echo.Context) error {
	rows, err := config.DB.Query(`
		SELECT id, application_id, environment, deleted_count, freed_space_bytes, cleaned_before, created_at
		FROM cleanup_stats ORDER BY created_at DESC LIMIT 100
	`)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to fetch stats"})
	}
	defer rows.Close()

	var stats []models.CleanupStats
	for rows.Next() {
		var s models.CleanupStats
		err := rows.Scan(&s.ID, &s.ApplicationID, &s.Environment, &s.DeletedCount, &s.FreedSpaceBytes, &s.CleanedBefore, &s.CreatedAt)
		if err != nil {
			continue
		}
		stats = append(stats, s)
	}

	return c.JSON(http.StatusOK, stats)
}
