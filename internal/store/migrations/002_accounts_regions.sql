-- Accounts, server-side sessions, richer audit records, transfer counters and
-- per-node subnets. Every change is additive or replaces a CHECK with a wider one,
-- so devices, peers and lifecycle history from version 1 are preserved.

ALTER TABLE users
 ADD COLUMN password_hash text,
 ADD COLUMN role text NOT NULL DEFAULT 'user' CHECK (role IN ('user','admin')),
 ADD COLUMN active boolean NOT NULL DEFAULT true,
 ADD COLUMN deactivated_at timestamptz;
-- The version 1 operator owns every existing device. It becomes the first admin,
-- but cannot sign in until an operator sets its email and password (-create-admin).
UPDATE users SET role = 'admin' WHERE id = 1;
CREATE UNIQUE INDEX users_email_lower ON users (lower(email));

CREATE TABLE sessions (
 token_hash bytea PRIMARY KEY CHECK (length(token_hash) = 32),
 user_id bigint NOT NULL REFERENCES users(id),
 csrf text NOT NULL,
 created_at timestamptz NOT NULL DEFAULT now(),
 expires_at timestamptz NOT NULL
);
CREATE INDEX sessions_user ON sessions (user_id);

ALTER TABLE audit_log
 ADD COLUMN target text NOT NULL DEFAULT '',
 ADD COLUMN detail text NOT NULL DEFAULT '';
CREATE INDEX audit_log_recent ON audit_log (id DESC);

-- A device type only selects the dashboard icon; existing devices become "other".
ALTER TABLE devices ADD COLUMN kind text NOT NULL DEFAULT 'other'
 CHECK (kind IN ('laptop','phone','tablet','desktop','other'));

ALTER TABLE peers
 ADD COLUMN rx_bytes bigint NOT NULL DEFAULT 0 CHECK (rx_bytes >= 0),
 ADD COLUMN tx_bytes bigint NOT NULL DEFAULT 0 CHECK (tx_bytes >= 0);

-- Each region gets its own /24 inside 10.8.0.0/16 (10.8.1.0/24, 10.8.2.0/24, ...).
ALTER TABLE nodes DROP CONSTRAINT nodes_subnet_check;
ALTER TABLE nodes ADD CONSTRAINT nodes_subnet_range
 CHECK (masklen(subnet) = 24 AND subnet << '10.8.0.0/16'::cidr);
CREATE UNIQUE INDEX nodes_subnet_unique ON nodes (subnet);

-- .1 is the gateway and .2 stays reserved for the original unmanaged demo peer.
ALTER TABLE peers DROP CONSTRAINT peers_address_check;
ALTER TABLE peers ADD CONSTRAINT peers_address_host CHECK (
 masklen(address) = 32 AND address << inet '10.8.0.0/16'
 AND (address & inet '0.0.0.255') BETWEEN inet '0.0.0.3' AND inet '0.0.0.254');
