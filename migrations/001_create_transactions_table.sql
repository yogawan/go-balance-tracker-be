-- Create ENUM type for transaction types
CREATE TYPE transaction_type AS ENUM ('INCOME', 'EXPENSE');

-- Create transactions table
CREATE TABLE IF NOT EXISTS "Transaction" (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL,
    type transaction_type NOT NULL,
    amount NUMERIC(15, 2) NOT NULL,
    category TEXT NOT NULL,
    description TEXT,
    date TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for common queries
CREATE INDEX idx_transaction_user_id ON "Transaction"(user_id);
CREATE INDEX idx_transaction_date ON "Transaction"(date);
CREATE INDEX idx_transaction_user_date ON "Transaction"(user_id, date DESC);
