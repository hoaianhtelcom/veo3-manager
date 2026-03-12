package database

const schemaSQL = `
CREATE TABLE IF NOT EXISTS tasks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    prompt TEXT NOT NULL,
    negative_prompt TEXT DEFAULT '',
    status TEXT NOT NULL DEFAULT 'pending',
    aspect_ratio TEXT NOT NULL DEFAULT '16:9',
    resolution TEXT NOT NULL DEFAULT '720p',
    duration INTEGER NOT NULL DEFAULT 6,
    output_count INTEGER NOT NULL DEFAULT 4,
    model TEXT NOT NULL DEFAULT 'veo_3_1_t2v_fast_ultra',
    tags TEXT DEFAULT '[]',
    video_paths TEXT DEFAULT '[]',
    media_ids TEXT DEFAULT '[]',
    error_message TEXT DEFAULT '',
    automation_step TEXT DEFAULT '',
    retry_count INTEGER DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    started_at DATETIME,
    completed_at DATETIME
);

CREATE TABLE IF NOT EXISTS settings (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks(status);
CREATE INDEX IF NOT EXISTS idx_tasks_created_at ON tasks(created_at);
`
