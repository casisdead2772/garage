BEGIN;

-- Fails on purpose while an offer uses a work: rolling back must not delete offers.
DELETE FROM search_areas;
DELETE FROM tags;

COMMIT;
