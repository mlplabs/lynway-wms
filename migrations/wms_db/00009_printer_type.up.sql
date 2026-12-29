-- Тип принтера: thermal (этикетки) или document (документы A4).
-- Существующие принтеры печати этикеток получают тип thermal.
ALTER TABLE public.printers
    ADD COLUMN type varchar(32) NOT NULL DEFAULT 'thermal';

CREATE INDEX idx_printers_type ON public.printers (type);
