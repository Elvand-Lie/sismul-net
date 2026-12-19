-- Whether a region accepts new devices. Unlike enabled, closing a region does not
-- stop its reconciler, so pending revocations there still complete.
ALTER TABLE nodes ADD COLUMN accepting boolean NOT NULL DEFAULT true;
