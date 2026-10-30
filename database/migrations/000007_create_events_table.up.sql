CREATE TYPE event_type AS ENUM(
  'NATIONAL_HOLIDAY',
  'MUNICIPAL_HOLIDAY',
  'VACATION'
);

CREATE TABLE events (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name VARCHAR(255) NOT NULL,
  type event_type NOT NULL,
  start_date DATE NOT NULL,
  end_date DATE NOT NULL,
  user_id UUID REFERENCES users (id) ON DELETE CASCADE,
  created_at TIMESTAMP NOT NULL DEFAULT now(),
  updated_at TIMESTAMP NOT NULL DEFAULT now()
);