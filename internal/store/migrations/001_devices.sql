CREATE TABLE users (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 display_name text NOT NULL,
 email text UNIQUE,
 created_at timestamptz NOT NULL DEFAULT now()
);
INSERT INTO users(display_name) VALUES ('Local operator (no authentication)');
CREATE TABLE nodes (
 id text PRIMARY KEY,
 region text NOT NULL,
 endpoint text NOT NULL,
 public_key text NOT NULL CHECK (public_key ~ '^[A-Za-z0-9+/]{43}=$'),
 subnet cidr NOT NULL DEFAULT '10.8.1.0/24' CHECK (subnet = '10.8.1.0/24'::cidr),
 enabled boolean NOT NULL DEFAULT true,
 last_observed_at timestamptz,
 last_error text NOT NULL DEFAULT '',
 drift jsonb NOT NULL DEFAULT '[]'
);
CREATE TABLE devices (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 owner_id bigint NOT NULL REFERENCES users(id),
 name text NOT NULL CHECK (length(btrim(name)) BETWEEN 1 AND 100),
 public_key text NOT NULL UNIQUE CHECK (public_key ~ '^[A-Za-z0-9+/]{43}=$'),
 created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE peers (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 device_id bigint NOT NULL REFERENCES devices(id),
 node_id text NOT NULL REFERENCES nodes(id),
 address inet NOT NULL CHECK (masklen(address)=32 AND address >= inet '10.8.1.3' AND address <= inet '10.8.1.254'),
 state text NOT NULL DEFAULT 'pending' CHECK (state IN ('pending','active','revoking','revoked')),
 applied_at timestamptz,
 revoked_at timestamptz,
 last_handshake bigint NOT NULL DEFAULT 0 CHECK (last_handshake>=0),
 last_observed_at timestamptz,
 last_error text NOT NULL DEFAULT '',
 attempts integer NOT NULL DEFAULT 0 CHECK (attempts>=0)
);
CREATE UNIQUE INDEX peer_address_in_use ON peers(node_id,address) WHERE state <> 'revoked';
CREATE UNIQUE INDEX peer_device_assignment ON peers(device_id,node_id) WHERE state <> 'revoked';
CREATE TABLE audit_log (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 actor_id bigint REFERENCES users(id),
 device_id bigint REFERENCES devices(id),
 event text NOT NULL,
 created_at timestamptz NOT NULL DEFAULT now()
);
