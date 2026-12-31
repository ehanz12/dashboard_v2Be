DROP INDEX idx_transactions_user_date ON transactions;
DROP INDEX idx_transactions_user_type ON transactions;

DROP INDEX idx_habits_user ON habits;

DROP INDEX idx_tasks_user_completed_due ON tasks;
DROP INDEX idx_tasks_user_due ON tasks;
DROP INDEX idx_tasks_user_updated ON tasks;

DROP INDEX idx_habit_logs_date_completed ON habit_logs;
