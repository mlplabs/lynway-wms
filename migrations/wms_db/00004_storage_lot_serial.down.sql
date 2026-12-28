DROP INDEX IF EXISTS public.idx_storage_balance;
DROP INDEX IF EXISTS public.idx_storage_item;
DROP INDEX IF EXISTS public.idx_storage_container;

ALTER TABLE public.storage
    DROP COLUMN IF EXISTS serial_id,
    DROP COLUMN IF EXISTS lot_id;

CREATE INDEX idx_storage_balance ON public.storage (zone_id, cell_id, container_id, item_id) INCLUDE (quantity);
CREATE INDEX idx_storage_item ON public.storage (item_id) INCLUDE (zone_id, cell_id, container_id, quantity);
CREATE INDEX idx_storage_container ON public.storage (container_id) INCLUDE (zone_id, cell_id, item_id, quantity);
