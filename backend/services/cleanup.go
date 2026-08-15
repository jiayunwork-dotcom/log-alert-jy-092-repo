package services

import (
	"log"
	"log-alert/config"
	"time"

	"github.com/google/uuid"
	"github.com/robfig/cron/v3"
)

var cleanupCron *cron.Cron

func InitCleanupScheduler() {
	cleanupCron = cron.New()
	cleanupCron.AddFunc("0 2 * * *", func() { // 每天凌晨2点执行
		log.Println("Starting log cleanup task...")
		runCleanup()
	})
	cleanupCron.Start()
	log.Println("Cleanup scheduler initialized")
}

func runCleanup() {
	rows, err := config.DB.Query(`
		SELECT application_id, environment, retention_days
		FROM retention_policies
	`)
	if err != nil {
		log.Printf("Error fetching retention policies: %v", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var appID uuid.UUID
		var env string
		var retentionDays int
		err := rows.Scan(&appID, &env, &retentionDays)
		if err != nil {
			log.Printf("Error scanning retention policy: %v", err)
			continue
		}

		cutoffDate := time.Now().AddDate(0, 0, -retentionDays)
		result, err := config.DB.Exec(`
			DELETE FROM logs
			WHERE application_id = $1 AND environment = $2 AND timestamp < $3
		`, appID, env, cutoffDate)
		if err != nil {
			log.Printf("Error cleaning logs for %s/%s: %v", appID, env, err)
			continue
		}

		deleted, _ := result.RowsAffected()
		if deleted > 0 {
			log.Printf("Cleaned %d logs for %s/%s (older than %s)", deleted, appID, env, cutoffDate.Format("2006-01-02"))

			_, err = config.DB.Exec(`
				INSERT INTO cleanup_stats (id, application_id, environment, deleted_count, freed_space_bytes, cleaned_before, created_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7)
			`, uuid.New(), appID, env, deleted, int64(deleted)*500, cutoffDate, time.Now())
			if err != nil {
				log.Printf("Error inserting cleanup stats: %v", err)
			}
		}
	}
}

func StopCleanupScheduler() {
	if cleanupCron != nil {
		cleanupCron.Stop()
	}
}
