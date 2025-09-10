CREATE TABLE IF NOT EXISTS users (
                                     id BIGSERIAL PRIMARY KEY,
                                     username VARCHAR(100) NOT NULL UNIQUE,
    balance BIGINT DEFAULT 0,
    referral_code VARCHAR(50) UNIQUE,
    referrer_id BIGINT REFERENCES users(id)
    );

CREATE INDEX IF NOT EXISTS idx_users_balance ON users(balance DESC);