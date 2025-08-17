CREATE TABLE IF NOT EXISTS cards (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    number_pgpencrypted BYTEA NOT NULL,
    expiry_pgpencrypted BYTEA NOT NULL,
    cvv_hash TEXT NOT NULL,
    hmac TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now()
    );
