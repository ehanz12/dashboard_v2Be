-- Composite indexes untuk query dashboard, analytics, recurring, dan budget.
CREATE INDEX idx_transactions_user_date ON transactions (user_id, transaction_date);
CREATE INDEX idx_transactions_user_type ON transactions (user_id, type);

CREATE INDEX idx_habits_user ON habits (user_id);

CREATE INDEX idx_tasks_user_completed_due ON tasks (user_id, is_completed, due_date);
CREATE INDEX idx_tasks_user_due ON tasks (user_id, due_date);
CREATE INDEX idx_tasks_user_updated ON tasks (user_id, updated_at);

CREATE INDEX idx_habit_logs_date_completed ON habit_logs (log_date, completed);
