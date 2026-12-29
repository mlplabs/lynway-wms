DROP INDEX IF EXISTS public.idx_printers_type;

ALTER TABLE public.printers
    DROP COLUMN IF EXISTS type;
