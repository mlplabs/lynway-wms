-- Транспортные упаковки (короба, палеты с кодами SSCC / GS1-128)
CREATE TABLE IF NOT EXISTS logistic_units (
                                id              BIGSERIAL PRIMARY KEY,
                                sscc            VARCHAR(32) NOT NULL UNIQUE,
                                parent_id       BIGINT NULL REFERENCES logistic_units(id) ON DELETE SET NULL,
                                location_id     BIGINT NULL,
                                unit_type       VARCHAR(20) NOT NULL DEFAULT 'BOX',
                                status          VARCHAR(20) NOT NULL DEFAULT 'SEALED',
                                receipt_id      BIGINT NULL,
                                shipment_id     BIGINT NULL,
                                created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                                updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_logistic_units_location ON logistic_units(location_id);
CREATE INDEX IF NOT EXISTS idx_logistic_units_parent ON logistic_units(parent_id);

-- Универсальный реестр кодов маркировки / серийных экземпляров
CREATE TABLE IF NOT EXISTS track_codes (
                             id                BIGSERIAL PRIMARY KEY,
                             product_id        BIGINT NOT NULL,
                             serial_id         BIGINT NULL,
                             code_type         VARCHAR(20) NOT NULL DEFAULT 'GS1_DM',
                             unique_key        VARCHAR(128) NOT NULL UNIQUE,
                             raw_code          TEXT NOT NULL,
                             gtin              VARCHAR(14) NULL,
                             serial_number     VARCHAR(64) NULL,
                             batch_lot         VARCHAR(32) NULL,
                             expiry_date       DATE NULL,
                             logistic_unit_id  BIGINT NULL REFERENCES logistic_units(id) ON DELETE SET NULL,
                             location_id       BIGINT NULL,
                             status            VARCHAR(20) NOT NULL DEFAULT 'IN_STOCK',
                             receipt_id        BIGINT NULL,
                             shipment_id       BIGINT NULL,
                             created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                             updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE public.track_codes
    ADD COLUMN IF NOT EXISTS serial_id BIGINT NULL;

CREATE INDEX IF NOT EXISTS idx_track_codes_product_status ON track_codes(product_id, status);
CREATE INDEX IF NOT EXISTS idx_track_codes_shipment ON track_codes(shipment_id) WHERE shipment_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_track_codes_receipt ON track_codes(receipt_id) WHERE receipt_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_track_codes_logistic_unit ON track_codes(logistic_unit_id) WHERE logistic_unit_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_track_codes_gtin ON track_codes(gtin);
CREATE INDEX IF NOT EXISTS idx_track_codes_serial_id ON track_codes(serial_id) WHERE serial_id IS NOT NULL;

-- Аудит-лог движения экземпляров
CREATE TABLE IF NOT EXISTS track_code_events (
                                   id              BIGSERIAL PRIMARY KEY,
                                   track_code_id   BIGINT NOT NULL REFERENCES track_codes(id) ON DELETE CASCADE,
                                   event_type      VARCHAR(30) NOT NULL,
                                   old_status      VARCHAR(20) NULL,
                                   new_status      VARCHAR(20) NOT NULL,
                                   doc_type        VARCHAR(30) NULL,
                                   doc_id          BIGINT NULL,
                                   location_id     BIGINT NULL,
                                   user_id         BIGINT NULL,
                                   created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_track_code_events_code_id ON track_code_events(track_code_id);
CREATE INDEX IF NOT EXISTS idx_track_code_events_doc ON track_code_events(doc_type, doc_id);
