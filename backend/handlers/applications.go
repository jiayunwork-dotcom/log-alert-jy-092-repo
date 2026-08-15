package handlers

import (
	"log-alert/config"
	"log-alert/models"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func ListApplications(c echo.Context) error {
	rows, err := config.DB.Query(`
		SELECT id, name, description, created_at, updated_at FROM applications ORDER BY created_at DESC
	`)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to fetch applications"})
	}
	defer rows.Close()

	var applications []models.Application
	for rows.Next() {
		var app models.Application
		err := rows.Scan(&app.ID, &app.Name, &app.Description, &app.CreatedAt, &app.UpdatedAt)
		if err != nil {
			continue
		}
		applications = append(applications, app)
	}

	return c.JSON(http.StatusOK, applications)
}

func CreateApplication(c echo.Context) error {
	var app models.Application
	if err := c.Bind(&app); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	app.ID = uuid.New()
	app.CreatedAt = time.Now()
	app.UpdatedAt = time.Now()

	_, err := config.DB.Exec(`
		INSERT INTO applications (id, name, description, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
	`, app.ID, app.Name, app.Description, app.CreatedAt, app.UpdatedAt)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to create application"})
	}

	return c.JSON(http.StatusCreated, app)
}

func GetApplication(c echo.Context) error {
	id := c.Param("id")
	appID, err := uuid.Parse(id)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid ID"})
	}

	var app models.Application
	err = config.DB.QueryRow(`
		SELECT id, name, description, created_at, updated_at FROM applications WHERE id = $1
	`, appID).Scan(&app.ID, &app.Name, &app.Description, &app.CreatedAt, &app.UpdatedAt)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Application not found"})
	}

	return c.JSON(http.StatusOK, app)
}

func UpdateApplication(c echo.Context) error {
	id := c.Param("id")
	appID, err := uuid.Parse(id)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid ID"})
	}

	var app models.Application
	if err := c.Bind(&app); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	app.UpdatedAt = time.Now()

	_, err = config.DB.Exec(`
		UPDATE applications SET name = $1, description = $2, updated_at = $3 WHERE id = $4
	`, app.Name, app.Description, app.UpdatedAt, appID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update application"})
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "success"})
}

func DeleteApplication(c echo.Context) error {
	id := c.Param("id")
	appID, err := uuid.Parse(id)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid ID"})
	}

	_, err = config.DB.Exec("DELETE FROM applications WHERE id = $1", appID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to delete application"})
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "success"})
}

func GetParseRule(c echo.Context) error {
	id := c.Param("id")
	appID, err := uuid.Parse(id)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid ID"})
	}

	var rule models.ParseRule
	err = config.DB.QueryRow(`
		SELECT id, application_id, rule_type, pattern, field_mappings, created_at, updated_at
		FROM parse_rules WHERE application_id = $1
	`, appID).Scan(
		&rule.ID, &rule.ApplicationID, &rule.RuleType, &rule.Pattern,
		&rule.FieldMappings, &rule.CreatedAt, &rule.UpdatedAt,
	)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Parse rule not found"})
	}

	return c.JSON(http.StatusOK, rule)
}

func CreateParseRule(c echo.Context) error {
	id := c.Param("id")
	appID, err := uuid.Parse(id)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid ID"})
	}

	var rule models.ParseRule
	if err := c.Bind(&rule); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	rule.ID = uuid.New()
	rule.ApplicationID = appID
	rule.CreatedAt = time.Now()
	rule.UpdatedAt = time.Now()

	_, err = config.DB.Exec(`
		INSERT INTO parse_rules (id, application_id, rule_type, pattern, field_mappings, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, rule.ID, rule.ApplicationID, rule.RuleType, rule.Pattern, rule.FieldMappings, rule.CreatedAt, rule.UpdatedAt)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to create parse rule"})
	}

	return c.JSON(http.StatusCreated, rule)
}

func UpdateParseRule(c echo.Context) error {
	id := c.Param("id")
	appID, err := uuid.Parse(id)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid ID"})
	}

	var rule models.ParseRule
	if err := c.Bind(&rule); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	rule.UpdatedAt = time.Now()

	_, err = config.DB.Exec(`
		UPDATE parse_rules SET rule_type = $1, pattern = $2, field_mappings = $3, updated_at = $4
		WHERE application_id = $5
	`, rule.RuleType, rule.Pattern, rule.FieldMappings, rule.UpdatedAt, appID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update parse rule"})
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "success"})
}
