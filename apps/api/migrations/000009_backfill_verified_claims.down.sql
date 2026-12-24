BEGIN;

-- No-op: a safe rollback is impossible because verification may have been
-- confirmed or changed independently after this backfill was applied.
-- Do not mass-downgrade verified cards to unverified.

COMMIT;
