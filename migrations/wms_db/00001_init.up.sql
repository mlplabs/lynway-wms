CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- 1. Физические склады
CREATE TABLE public.warehouses (
                                   id   serial CONSTRAINT warehouses_pk PRIMARY KEY,
                                   name varchar(100) NOT NULL,
                                   created_by int NULL,
                                   updated_by int NULL
);

-- 2. Зоны склада
CREATE TABLE public.zones (
                              id           serial CONSTRAINT zones_pk PRIMARY KEY,
                              name         varchar(100)          NOT NULL,
                              type         varchar(20)           NOT NULL, -- 'RECEIVING' | 'STORAGE' | 'DISPATCH'
                              is_system    boolean DEFAULT false NOT NULL,
                              warehouse_id integer               NOT NULL REFERENCES public.warehouses(id),
                              created_by   integer,
                              updated_by   integer
);

comment on column public.zones.is_system is 'зона системно создана вместе со складом, нельзя удалять';

-- 3. Ячейки / Адреса хранения
CREATE TABLE public.cells (
                              id              bigserial CONSTRAINT cells_pk PRIMARY KEY,
                              name            varchar(50)   DEFAULT ''::character varying NOT NULL,
                              whs_id          integer       DEFAULT 0                     NOT NULL,
                              zone_id         integer       DEFAULT 0                     NOT NULL REFERENCES public.zones(id),
                              passage_id      integer       DEFAULT 0                     NOT NULL,
                              rack_id         integer       DEFAULT 0                     NOT NULL,
                              section_id      integer       DEFAULT 0                     NOT NULL,
                              floor           integer       DEFAULT 0                     NOT NULL,
                              number          integer       DEFAULT 0                     NOT NULL,
                              sz_length       integer       DEFAULT 0                     NOT NULL,
                              sz_width        integer       DEFAULT 0                     NOT NULL,
                              sz_height       integer       DEFAULT 0                     NOT NULL,
                              sz_volume       numeric(8, 3) DEFAULT 0                     NOT NULL,
                              sz_uf_volume    numeric(8, 3) DEFAULT 0                     NOT NULL,
                              sz_weight       numeric(8, 3) DEFAULT 0                     NOT NULL,
                              is_size_free    boolean       DEFAULT false                 NOT NULL,
                              is_weight_free  boolean       DEFAULT false                 NOT NULL,
                              not_allowed_in  boolean       DEFAULT false                 NOT NULL,
                              not_allowed_out boolean       DEFAULT false                 NOT NULL,
                              is_service      boolean       DEFAULT false                 NOT NULL,
                              created_by      int,
                              updated_by      int
);

CREATE INDEX idx_cells_zone_service ON public.cells (zone_id, is_service);
CREATE INDEX idx_cells_hierarchy ON public.cells (whs_id, zone_id, section_id, passage_id, rack_id,  floor, number);

comment on column public.cells.name is 'наименование ячейки';
comment on column public.cells.zone_id is 'зона склада';
comment on column public.cells.section_id is 'блок/секция';
comment on column public.cells.passage_id is 'проезд/проход';
comment on column public.cells.rack_id is 'стеллаж/полка';
comment on column public.cells.floor is 'этаж/ярус';
comment on column public.cells.number is 'порядковый номер на стеллаже';

-- 4. Контейнеры / Тара (Математика тар)
CREATE TABLE public.containers (
                                   id           bigserial CONSTRAINT containers_pk PRIMARY KEY,
                                   name         text,
                                   type         integer DEFAULT 0 NOT NULL,
                                   parent_id    integer DEFAULT 0 NOT NULL,
                                   root_id      integer,
                                   depth        integer DEFAULT 0 NOT NULL,
                                   created_by   integer,
                                   updated_by   integer
);

CREATE INDEX idx_containers_root ON public.containers (root_id);
CREATE INDEX idx_containers_parent ON public.containers (parent_id);

-- 5. Производители и Номенклатура
CREATE TABLE public.manufacturers (
                                      id   serial CONSTRAINT manufacturers_pk PRIMARY KEY,
                                      name text UNIQUE NOT NULL,
                                      created_by   integer,
                                      updated_by   integer
);

CREATE INDEX idx_manufacturers_name_trgm ON public.manufacturers USING gin (name gin_trgm_ops);

CREATE TABLE public.items (
                              id              bigserial CONSTRAINT items_pk PRIMARY KEY,
                              name            text                            NOT NULL,
                              manufacturer_id integer                         REFERENCES public.manufacturers(id),
                              sku             text,
                              barcode         text UNIQUE,
                              description     text,
                              tags            text[]      DEFAULT '{}'        NOT NULL,
                              attributes      jsonb       DEFAULT '{}'::jsonb NOT NULL,
                              created_at      timestamptz DEFAULT now()       NOT NULL,
                              updated_at      timestamptz DEFAULT now()       NOT NULL,
                              created_by      integer,
                              updated_by      integer
);

CREATE INDEX idx_items_name_trgm ON public.items USING gin (name gin_trgm_ops);
CREATE INDEX idx_items_tags ON public.items USING gin (tags);
CREATE INDEX idx_items_attributes ON public.items USING gin (attributes);
CREATE UNIQUE INDEX idx_items_barcode_unique
    ON public.items (LOWER(TRIM(barcode)))
    WHERE barcode IS NOT NULL AND TRIM(barcode) <> '';



CREATE TABLE IF NOT EXISTS public.item_images (
                              id          SERIAL PRIMARY KEY,
                              item_id     INT NOT NULL REFERENCES public.items(id) ON DELETE CASCADE,
                              file_path   TEXT NOT NULL,
                              mime_type   TEXT NOT NULL DEFAULT 'image/jpeg',
                              sort_order  INT NOT NULL DEFAULT 0,
                              created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_item_images_item_id ON public.item_images (item_id, sort_order, id);



-- 6. Единый регистр движений
CREATE TABLE public.storage (
                                row_id       varchar(36)              DEFAULT ''::character varying NOT NULL,
                                row_time     timestamp with time zone DEFAULT now()                 NOT NULL,
                                whs_id       integer,
                                zone_id      integer,
                                cell_id      integer REFERENCES public.cells(id),
                                container_id integer,
                                item_id      integer,
                                quantity     integer,
                                created_by   integer,
                                CONSTRAINT chk_storage_location CHECK (whs_id IS NOT NULL
                                    AND zone_id IS NOT NULL
                                    AND (container_id IS NOT NULL OR item_id IS NOT NULL))
);

CREATE INDEX idx_storage_balance ON public.storage (zone_id, cell_id, container_id, item_id) INCLUDE (quantity);
CREATE INDEX idx_storage_item ON public.storage (item_id) INCLUDE (zone_id, cell_id, container_id, quantity);
CREATE INDEX idx_storage_container ON public.storage (container_id) INCLUDE (zone_id, cell_id, item_id, quantity);
CREATE INDEX idx_storage_row_id ON public.storage (row_id);

-- 7. Подсистема печати (CUPS-агент), Пользователи и Идемпотентность
CREATE TABLE public.agents
(
    id    bigserial PRIMARY KEY,
    name  varchar(100),
    created_by   integer,
    updated_by   integer,
    token text
        constraint agents_pk_token
            unique
);

comment on column public.agents.name is 'токен доступа, c которым регистрируется агент';

CREATE TABLE public.printers (
                                 id           serial PRIMARY KEY,
                                 agent_id     text                  NOT NULL,
                                 cups_name    text                  NOT NULL,
                                 display_name text                  NOT NULL,
                                 is_online    boolean DEFAULT true  NOT NULL,
                                 last_seen_at timestamptz DEFAULT now() NOT NULL,
                                 created_by   integer,
                                 updated_by   integer,
                                 UNIQUE (agent_id, cups_name)
);

CREATE TABLE public.print_jobs (
                                   id             bigserial PRIMARY KEY,
                                   printer_id     integer REFERENCES public.printers(id),
                                   print_type     integer, -- 1 = 'A4', 2 = 'TERMO'
                                   payload_type   varchar(10),
                                   payload_data   bytea,
                                   entity_type_id integer,
                                   entity_id      integer,
                                   copies         integer DEFAULT 1 NOT NULL,
                                   status         integer DEFAULT 0 NOT NULL,
                                   error_text     text,
                                   created_at     timestamptz DEFAULT now() NOT NULL,
                                   created_by     integer
);

CREATE INDEX idx_print_jobs_status ON public.print_jobs (printer_id, status, created_at);

CREATE TABLE IF NOT EXISTS public.users (
                                     id            serial      PRIMARY KEY,
                                     login         text        NOT NULL UNIQUE,
                                     name          text        NOT NULL,
                                     password_hash text        NULL, -- NULL, если require_password = false или external JWT
                                     external_sub  text        NULL UNIQUE,
                                     is_active     boolean     NOT NULL DEFAULT TRUE,
                                     created_at    timestamptz NOT NULL DEFAULT NOW(),
                                     updated_at    timestamptz NOT NULL DEFAULT NOW(),
                                     created_by    integer,
                                     updated_by    integer
);

CREATE TABLE public.operations_inbox (
                                         key           text PRIMARY KEY,
                                         response_code integer     NOT NULL,
                                         response_body jsonb       DEFAULT '{}'::jsonb NOT NULL,
                                         created_at    timestamptz DEFAULT now() NOT NULL
);

CREATE INDEX idx_operations_inbox_created_at ON public.operations_inbox (created_at);


-- Транспортные упаковки (короба, палеты с кодами SSCC / GS1-128)
CREATE TABLE logistic_units (
                                id              BIGSERIAL PRIMARY KEY,
                                sscc            VARCHAR(32) NOT NULL UNIQUE,         -- код SSCC (18 цифр, AI 00) или внутренний код места
                                parent_id       BIGINT NULL REFERENCES logistic_units(id) ON DELETE SET NULL, -- вложенность (короб внутри палеты)
                                location_id     BIGINT NULL,                         -- текущая ячейка хранения (FK на locations.id)
                                unit_type       VARCHAR(20) NOT NULL DEFAULT 'BOX',  -- 'PALLET', 'BOX', 'TOTE'
                                status          VARCHAR(20) NOT NULL DEFAULT 'SEALED', -- 'SEALED' (закрыт), 'OPENED' (вскрыт/разагрегирован), 'SHIPPED'
                                receipt_id      BIGINT NULL,                         -- документ приёмки, в котором пришёл короб
                                shipment_id     BIGINT NULL,                         -- документ отгрузки, если отгружен целиком
                                created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                                updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_logistic_units_location ON logistic_units(location_id);
CREATE INDEX idx_logistic_units_parent ON logistic_units(parent_id);

-- Универсальный реестр серийных экземпляров / кодов маркировки
CREATE TABLE track_codes (
                             id                BIGSERIAL PRIMARY KEY,
                             product_id        BIGINT NOT NULL,                   -- FK на products.id
                             code_type         VARCHAR(20) NOT NULL DEFAULT 'GS1_DM', -- 'GS1_DM' (Честный ЗНАК/Фарма), 'SERIAL', 'IMEI'
                             unique_key        VARCHAR(128) NOT NULL UNIQUE,      -- нормализованный ключ (напр. "01<GTIN>21<Serial>" или "IMEI:...")
                             raw_code          TEXT NOT NULL,                     -- полная строка с \x1d и криптохвостом (для УПД, МойСклад и печати)
                             gtin              VARCHAR(14) NULL,                  -- AI (01)
                             serial_number     VARCHAR(64) NULL,                  -- AI (21) или S/N
                             batch_lot         VARCHAR(32) NULL,                  -- AI (10) номер партии
                             expiry_date       DATE NULL,                         -- AI (17) срок годности
                             logistic_unit_id  BIGINT NULL REFERENCES logistic_units(id) ON DELETE SET NULL, -- если код внутри закрытого SSCC
                             location_id       BIGINT NULL,                       -- опционально: ячейка хранения (для строгой прослеживаемости в EE)
                             status            VARCHAR(20) NOT NULL DEFAULT 'IN_STOCK',
    -- Возможные статусы:
    -- 'POOL'      — загружен из CSV/PDF для печати этикеток, ещё не нанесён
    -- 'EXPECTED'  — ожидается по входящему УПД/накладной, физически ещё не принят
    -- 'IN_STOCK'  — физически принят на склад и доступен к отгрузке
    -- 'RESERVED'  — отсканирован в активный заказ на сборке/упаковке
    -- 'SHIPPED'   — отгружен клиенту / выгружен в УПД
    -- 'RETURNED'  — принят по возврату (требует проверки перед повторной продажей)
    -- 'WRITTEN_OFF' — списан / брак / утерян
                             receipt_id        BIGINT NULL,                       -- ID документа приёмки
                             shipment_id       BIGINT NULL,                       -- ID документа отгрузки
                             created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                             updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Индексы для мгновенного поиска при сканировании на ТСД и выгрузке в УПД
CREATE INDEX idx_track_codes_product_status ON track_codes(product_id, status);
CREATE INDEX idx_track_codes_shipment ON track_codes(shipment_id) WHERE shipment_id IS NOT NULL;
CREATE INDEX idx_track_codes_receipt ON track_codes(receipt_id) WHERE receipt_id IS NOT NULL;
CREATE INDEX idx_track_codes_logistic_unit ON track_codes(logistic_unit_id) WHERE logistic_unit_id IS NOT NULL;
CREATE INDEX idx_track_codes_gtin ON track_codes(gtin);

-- 3. Аудит-лог движения экземпляров (кто, когда и в каком документе отсканировал код)
CREATE TABLE track_code_events (
                                   id              BIGSERIAL PRIMARY KEY,
                                   track_code_id   BIGINT NOT NULL REFERENCES track_codes(id) ON DELETE CASCADE,
                                   event_type      VARCHAR(30) NOT NULL,                -- 'IMPORTED', 'PRINTED', 'RECEIVED', 'UNPACKED', 'PICKED', 'SHIPPED', 'RETURNED'
                                   old_status      VARCHAR(20) NULL,
                                   new_status      VARCHAR(20) NOT NULL,
                                   doc_type        VARCHAR(30) NULL,                    -- 'RECEIPT', 'ORDER', 'SHIPMENT', 'INVENTORY'
                                   doc_id          BIGINT NULL,
                                   location_id     BIGINT NULL,
                                   user_id         BIGINT NULL,                         -- оператор ТСД
                                   created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_track_code_events_code_id ON track_code_events(track_code_id);
CREATE INDEX idx_track_code_events_doc ON track_code_events(doc_type, doc_id);