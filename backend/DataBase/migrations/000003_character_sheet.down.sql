BEGIN;
ALTER TABLE characters ALTER COLUMN starting_gear SET DEFAULT '[]'::jsonb;
ALTER TABLE characters DROP COLUMN IF EXISTS backstory;
COMMIT;
