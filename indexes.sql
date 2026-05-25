-- optimising the table schema by creating indexes on foreign keys
-- this means i can do an index scan, rather than a full table scan on trades table to find rows that match t.user_id
CREATE INDEX IF NOT EXISTS idx_trades_user_id ON trades(user_id);

CREATE INDEX IF NOT EXISTS idx_trades_exchange_id ON trades(exchange_id);