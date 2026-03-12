package database

import (
	"strconv"
	"veo3-manager/internal/models"
)

// GetSetting reads a single key.
func (db *DB) GetSetting(key string) (string, error) {
	var value string
	err := db.conn.QueryRow("SELECT value FROM settings WHERE key = ?", key).Scan(&value)
	return value, err
}

// SetSetting upserts a key-value pair.
func (db *DB) SetSetting(key, value string) error {
	_, err := db.conn.Exec(
		"INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = ?",
		key, value, value,
	)
	return err
}

// GetAllSettings hydrates an AppSettings struct from the settings table.
func (db *DB) GetAllSettings() *models.AppSettings {
	s := models.DefaultSettings()

	if v, err := db.GetSetting("chromePath"); err == nil {
		s.ChromePath = v
	}
	if v, err := db.GetSetting("userDataDir"); err == nil {
		s.UserDataDir = v
	}
	if v, err := db.GetSetting("debugPort"); err == nil {
		if n, err := strconv.Atoi(v); err == nil {
			s.DebugPort = n
		}
	}
	if v, err := db.GetSetting("downloadDir"); err == nil {
		s.DownloadDir = v
	}
	if v, err := db.GetSetting("selectorConfigPath"); err == nil {
		s.SelectorConfigPath = v
	}
	if v, err := db.GetSetting("aspectRatio"); err == nil {
		s.AspectRatio = v
	}
	if v, err := db.GetSetting("outputCount"); err == nil {
		if n, err := strconv.Atoi(v); err == nil {
			s.OutputCount = n
		}
	}
	if v, err := db.GetSetting("pollInterval"); err == nil {
		if n, err := strconv.Atoi(v); err == nil {
			s.PollInterval = n
		}
	}
	if v, err := db.GetSetting("pollTimeout"); err == nil {
		if n, err := strconv.Atoi(v); err == nil {
			s.PollTimeout = n
		}
	}

	return s
}

// SaveAllSettings persists an AppSettings struct to the settings table.
func (db *DB) SaveAllSettings(s *models.AppSettings) error {
	pairs := map[string]string{
		"chromePath":         s.ChromePath,
		"userDataDir":        s.UserDataDir,
		"debugPort":          strconv.Itoa(s.DebugPort),
		"downloadDir":        s.DownloadDir,
		"selectorConfigPath": s.SelectorConfigPath,
		"aspectRatio":        s.AspectRatio,
		"outputCount":        strconv.Itoa(s.OutputCount),
		"pollInterval":       strconv.Itoa(s.PollInterval),
		"pollTimeout":        strconv.Itoa(s.PollTimeout),
	}
	for k, v := range pairs {
		if err := db.SetSetting(k, v); err != nil {
			return err
		}
	}
	return nil
}
