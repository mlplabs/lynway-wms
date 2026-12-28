ALTER TABLE public.storage
    ADD COLUMN IF NOT EXISTS lot_id    bigint NULL,
    ADD COLUMN IF NOT EXISTS serial_id bigint NULL;

DROP INDEX IF EXISTS public.idx_storage_balance;
CREATE INDEX idx_storage_balance ON public.storage (zone_id, cell_id, container_id, item_id, lot_id, serial_id) INCLUDE (quantity);

DROP INDEX IF EXISTS public.idx_storage_item;
CREATE INDEX idx_storage_item ON public.storage (item_id, lot_id, serial_id) INCLUDE (zone_id, cell_id, container_id, quantity);

DROP INDEX IF EXISTS public.idx_storage_container;
CREATE INDEX idx_storage_container ON public.storage (container_id, lot_id, serial_id) INCLUDE (zone_id, cell_id, item_id, quantity);
