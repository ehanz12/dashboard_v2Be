CREATE TABLE task_reminder_logs (
    id CHAR(36) NOT NULL,
    task_id CHAR(36) NOT NULL,
    user_id CHAR(36) NOT NULL,
    reminder_date DATE NOT NULL,
    due_date DATE NOT NULL,
    days_left TINYINT NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'sent',
    attempts INT NOT NULL DEFAULT 1,
    devices_sent INT NOT NULL DEFAULT 0,
    error_message TEXT NULL,
    sent_at DATETIME NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    PRIMARY KEY (id),
    UNIQUE KEY idx_task_reminder_date (task_id, reminder_date),
    INDEX idx_task_reminder_user_date (user_id, reminder_date),
    CONSTRAINT fk_task_reminder_task FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE
) ENGINE=InnoDB;

CREATE INDEX idx_tasks_reminder_lookup ON tasks (is_completed, due_date);
