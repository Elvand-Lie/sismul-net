-- Explicit administrator requests to delete unmanaged (drift) peers. The web
-- handler only records the request; the node's reconciler performs it and records
-- whether the node removed or refused it.
CREATE TABLE drift_removals (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 node_id text NOT NULL REFERENCES nodes(id),
 public_key text NOT NULL CHECK (public_key ~ '^[A-Za-z0-9+/]{43}=$'),
 requested_by bigint NOT NULL REFERENCES users(id),
 state text NOT NULL DEFAULT 'pending' CHECK (state IN ('pending','removed','refused')),
 last_error text NOT NULL DEFAULT '',
 attempts integer NOT NULL DEFAULT 0 CHECK (attempts >= 0),
 created_at timestamptz NOT NULL DEFAULT now(),
 completed_at timestamptz
);
CREATE UNIQUE INDEX drift_removal_pending ON drift_removals (node_id, public_key) WHERE state = 'pending';

-- Whether the issued configuration sends all traffic through the region (full
-- tunnel) or only the region's VPN subnet (split tunnel). Display only.
ALTER TABLE devices ADD COLUMN full_tunnel boolean NOT NULL DEFAULT false;
