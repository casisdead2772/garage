BEGIN;

CREATE TABLE booking_resource_intervals (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_resource_id uuid NOT NULL REFERENCES booking_resources(id) ON DELETE CASCADE,
    booking_id uuid REFERENCES bookings(id) ON DELETE CASCADE,
    booking_request_id uuid REFERENCES booking_requests(id) ON DELETE CASCADE,
    time_range tstzrange NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK (num_nonnulls(booking_id, booking_request_id) = 1),
    CHECK (NOT isempty(time_range)),
    CHECK (lower_inc(time_range) AND NOT upper_inc(time_range)),
    EXCLUDE USING gist (booking_resource_id WITH =, time_range WITH &&)
);

CREATE UNIQUE INDEX booking_resource_intervals_booking_idx
    ON booking_resource_intervals (booking_id) WHERE booking_id IS NOT NULL;
CREATE UNIQUE INDEX booking_resource_intervals_request_idx
    ON booking_resource_intervals (booking_request_id) WHERE booking_request_id IS NOT NULL;
CREATE INDEX booking_resource_intervals_resource_idx
    ON booking_resource_intervals (booking_resource_id, lower(time_range));

CREATE FUNCTION sync_booking_resource_interval() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        IF TG_TABLE_NAME = 'bookings' THEN
            DELETE FROM booking_resource_intervals WHERE booking_id = OLD.id;
        ELSE
            DELETE FROM booking_resource_intervals WHERE booking_request_id = OLD.id;
        END IF;
        RETURN OLD;
    END IF;

    IF TG_TABLE_NAME = 'bookings' THEN
        DELETE FROM booking_resource_intervals WHERE booking_id = NEW.id;
        IF NEW.status = 'confirmed' THEN
            INSERT INTO booking_resource_intervals (booking_resource_id, booking_id, time_range)
            VALUES (NEW.booking_resource_id, NEW.id, NEW.time_range);
        END IF;
    ELSE
        DELETE FROM booking_resource_intervals WHERE booking_request_id = NEW.id;
        IF NEW.status = 'confirmed' AND NEW.booking_resource_id IS NOT NULL THEN
            INSERT INTO booking_resource_intervals (booking_resource_id, booking_request_id, time_range)
            VALUES (NEW.booking_resource_id, NEW.id, NEW.agreed_time_range);
        END IF;
    END IF;
    RETURN NEW;
END;
$$;

CREATE TRIGGER bookings_resource_interval_sync
    AFTER INSERT OR UPDATE OF status, booking_resource_id, time_range OR DELETE ON bookings
    FOR EACH ROW EXECUTE FUNCTION sync_booking_resource_interval();
CREATE TRIGGER booking_requests_resource_interval_sync
    AFTER INSERT OR UPDATE OF status, booking_resource_id, agreed_time_range OR DELETE ON booking_requests
    FOR EACH ROW EXECUTE FUNCTION sync_booking_resource_interval();

INSERT INTO booking_resource_intervals (booking_resource_id, booking_id, time_range)
SELECT booking_resource_id, id, time_range FROM bookings WHERE status = 'confirmed';
INSERT INTO booking_resource_intervals (booking_resource_id, booking_request_id, time_range)
SELECT booking_resource_id, id, agreed_time_range
FROM booking_requests
WHERE status = 'confirmed' AND booking_resource_id IS NOT NULL;

INSERT INTO user_roles (user_id, role)
SELECT DISTINCT user_id, 'service_staff'
FROM auto_service_point_memberships
WHERE status = 'active'
ON CONFLICT DO NOTHING;

COMMIT;
