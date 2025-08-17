CREATE TABLE IF NOT EXISTS payment_schedules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    credit_id UUID NOT NULL REFERENCES credits(id) ON DELETE CASCADE,
    due_date DATE NOT NULL,
    amount NUMERIC(18,2) NOT NULL,
    paid BOOLEAN NOT NULL DEFAULT false,
    penalty_applied BOOLEAN NOT NULL DEFAULT false
    );
