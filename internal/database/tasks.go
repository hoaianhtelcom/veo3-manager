package database

import (
	"fmt"
	"veo3-manager/internal/models"
)

// CreateTask inserts a new pending task.
func (db *DB) CreateTask(t *models.Task) (int64, error) {
	res, err := db.conn.Exec(
		`INSERT INTO tasks (prompt, negative_prompt, aspect_ratio, resolution, duration, output_count, model, tags)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		t.Prompt, t.NegativePrompt, t.AspectRatio, t.Resolution, t.Duration, t.OutputCount, t.Model, t.Tags,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// GetTask returns a single task by ID.
func (db *DB) GetTask(id int64) (*models.Task, error) {
	t := &models.Task{}
	err := db.conn.QueryRow(
		`SELECT id, prompt, negative_prompt, status, aspect_ratio, resolution, duration,
		        output_count, model, tags, video_paths, media_ids, error_message,
		        automation_step, retry_count, created_at,
		        COALESCE(started_at, ''), COALESCE(completed_at, '')
		 FROM tasks WHERE id = ?`, id,
	).Scan(
		&t.ID, &t.Prompt, &t.NegativePrompt, &t.Status, &t.AspectRatio, &t.Resolution, &t.Duration,
		&t.OutputCount, &t.Model, &t.Tags, &t.VideoPaths, &t.MediaIDs, &t.ErrorMessage,
		&t.AutomationStep, &t.RetryCount, &t.CreatedAt, &t.StartedAt, &t.CompletedAt,
	)
	if err != nil {
		return nil, err
	}
	return t, nil
}

// ListTasks returns tasks filtered by status (empty = all), ordered by created_at desc.
func (db *DB) ListTasks(status string, limit, offset int) ([]models.Task, error) {
	query := `SELECT id, prompt, negative_prompt, status, aspect_ratio, resolution, duration,
	                 output_count, model, tags, video_paths, media_ids, error_message,
	                 automation_step, retry_count, created_at,
	                 COALESCE(started_at, ''), COALESCE(completed_at, '')
	          FROM tasks`
	args := []interface{}{}

	if status != "" {
		query += " WHERE status = ?"
		args = append(args, status)
	}
	query += " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	rows, err := db.conn.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []models.Task
	for rows.Next() {
		var t models.Task
		if err := rows.Scan(
			&t.ID, &t.Prompt, &t.NegativePrompt, &t.Status, &t.AspectRatio, &t.Resolution, &t.Duration,
			&t.OutputCount, &t.Model, &t.Tags, &t.VideoPaths, &t.MediaIDs, &t.ErrorMessage,
			&t.AutomationStep, &t.RetryCount, &t.CreatedAt, &t.StartedAt, &t.CompletedAt,
		); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, nil
}

// UpdateTaskStatus sets status and optionally started_at/completed_at.
func (db *DB) UpdateTaskStatus(id int64, status models.TaskStatus) error {
	switch status {
	case models.StatusRunning:
		_, err := db.conn.Exec("UPDATE tasks SET status = ?, started_at = CURRENT_TIMESTAMP WHERE id = ?", status, id)
		return err
	case models.StatusCompleted:
		_, err := db.conn.Exec("UPDATE tasks SET status = ?, completed_at = CURRENT_TIMESTAMP WHERE id = ?", status, id)
		return err
	default:
		_, err := db.conn.Exec("UPDATE tasks SET status = ? WHERE id = ?", status, id)
		return err
	}
}

// UpdateTaskVideoPaths stores downloaded video paths as JSON array.
func (db *DB) UpdateTaskVideoPaths(id int64, pathsJSON string) error {
	_, err := db.conn.Exec("UPDATE tasks SET video_paths = ? WHERE id = ?", pathsJSON, id)
	return err
}

// UpdateTaskMediaIDs stores media generation IDs as JSON array.
func (db *DB) UpdateTaskMediaIDs(id int64, idsJSON string) error {
	_, err := db.conn.Exec("UPDATE tasks SET media_ids = ? WHERE id = ?", idsJSON, id)
	return err
}

// UpdateTaskError sets error message and optionally increments retry count.
func (db *DB) UpdateTaskError(id int64, errMsg string) error {
	_, err := db.conn.Exec("UPDATE tasks SET error_message = ?, retry_count = retry_count + 1 WHERE id = ?", errMsg, id)
	return err
}

// UpdateTaskAutomationStep sets the current automation step for live UI display.
func (db *DB) UpdateTaskAutomationStep(id int64, step string) error {
	_, err := db.conn.Exec("UPDATE tasks SET automation_step = ? WHERE id = ?", step, id)
	return err
}

// DeleteTask removes a task by ID.
func (db *DB) DeleteTask(id int64) error {
	_, err := db.conn.Exec("DELETE FROM tasks WHERE id = ?", id)
	return err
}

// SearchTasks searches prompts and tags by keyword.
func (db *DB) SearchTasks(query string, status string, limit, offset int) ([]models.Task, error) {
	sql := `SELECT id, prompt, negative_prompt, status, aspect_ratio, resolution, duration,
	               output_count, model, tags, video_paths, media_ids, error_message,
	               automation_step, retry_count, created_at,
	               COALESCE(started_at, ''), COALESCE(completed_at, '')
	        FROM tasks WHERE (prompt LIKE ? OR tags LIKE ?)`
	like := fmt.Sprintf("%%%s%%", query)
	args := []interface{}{like, like}

	if status != "" {
		sql += " AND status = ?"
		args = append(args, status)
	}
	sql += " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	rows, err := db.conn.Query(sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []models.Task
	for rows.Next() {
		var t models.Task
		if err := rows.Scan(
			&t.ID, &t.Prompt, &t.NegativePrompt, &t.Status, &t.AspectRatio, &t.Resolution, &t.Duration,
			&t.OutputCount, &t.Model, &t.Tags, &t.VideoPaths, &t.MediaIDs, &t.ErrorMessage,
			&t.AutomationStep, &t.RetryCount, &t.CreatedAt, &t.StartedAt, &t.CompletedAt,
		); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, nil
}

// GetTaskStats returns counts by status.
func (db *DB) GetTaskStats() (map[string]int, error) {
	stats := map[string]int{"total": 0, "pending": 0, "running": 0, "completed": 0, "failed": 0}

	rows, err := db.conn.Query("SELECT status, COUNT(*) FROM tasks GROUP BY status")
	if err != nil {
		return stats, err
	}
	defer rows.Close()

	total := 0
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			continue
		}
		stats[status] = count
		total += count
	}
	stats["total"] = total
	return stats, nil
}

// CountTasks returns total count matching optional status and search query.
func (db *DB) CountTasks(status, query string) (int, error) {
	sql := "SELECT COUNT(*) FROM tasks WHERE 1=1"
	args := []interface{}{}

	if query != "" {
		sql += " AND (prompt LIKE ? OR tags LIKE ?)"
		like := fmt.Sprintf("%%%s%%", query)
		args = append(args, like, like)
	}
	if status != "" {
		sql += " AND status = ?"
		args = append(args, status)
	}

	var count int
	err := db.conn.QueryRow(sql, args...).Scan(&count)
	return count, err
}

// GetNextPendingTask returns the oldest pending task.
func (db *DB) GetNextPendingTask() (*models.Task, error) {
	tasks, err := db.ListTasks("pending", 1, 0)
	if err != nil {
		return nil, err
	}
	if len(tasks) == 0 {
		return nil, nil
	}
	return &tasks[0], nil
}
