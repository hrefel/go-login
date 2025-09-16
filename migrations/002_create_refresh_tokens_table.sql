-- Create refresh_tokens table
CREATE TABLE refresh_tokens (
    id SERIAL PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash VARCHAR(64) NOT NULL UNIQUE,
    expires_at BIGINT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_refresh_tokens_user_id FOREIGN KEY (user_id) REFERENCES users(id)
);

-- Create unique constraint to ensure one refresh token per user
CREATE UNIQUE INDEX idx_refresh_tokens_user_id ON refresh_tokens(user_id);

-- Create index for token lookup
CREATE INDEX idx_refresh_tokens_token_hash ON refresh_tokens(token_hash);

-- Create index for expiration cleanup
CREATE INDEX idx_refresh_tokens_expires_at ON refresh_tokens(expires_at);