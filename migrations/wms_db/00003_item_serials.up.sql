CREATE TABLE public.item_serials (
    id              bigserial   CONSTRAINT item_serials_pk PRIMARY KEY,
    name            text        NOT NULL,
    item_id         bigint      NULL,
    lot_id          bigint      NULL,
    serial_no       text        NULL,
    manufactured_at date        NULL,
    expires_at      date        NULL,
    packaging       text        NULL,
    country_id      integer     NULL
);

CREATE INDEX idx_item_serials_item_id ON public.item_serials (item_id);
