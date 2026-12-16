ALTER TABLE branches
ADD COLUMN geofence_mode text NOT NULL DEFAULT 'STRICT'
CONSTRAINT branches_geofence_mode_check
CHECK (geofence_mode IN ('STRICT', 'FLEXIBLE'));