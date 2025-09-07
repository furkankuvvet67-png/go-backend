-- Index on users.email for faster lookups (login, auth)
CREATE INDEX IF NOT EXISTS idx_users_email ON users (email);

-- Indexes on transactions for history lookups
CREATE INDEX IF NOT EXISTS idx_transactions_from_user_id ON transactions (from_user_id);
CREATE INDEX IF NOT EXISTS idx_transactions_to_user_id ON transactions (to_user_id);

-- Optional but useful: index on transactions.created_at for history queries
CREATE INDEX IF NOT EXISTS idx_transactions_created_at ON transactions (created_at);
