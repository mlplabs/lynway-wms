CREATE TABLE public.user_settings (
    user_id              integer     NOT NULL PRIMARY KEY REFERENCES public.users (id) ON DELETE CASCADE,
    thermal_printer_id   integer     NULL REFERENCES public.printers (id) ON DELETE SET NULL,
    document_printer_id  integer     NULL REFERENCES public.printers (id) ON DELETE SET NULL,
    updated_at           timestamptz NOT NULL DEFAULT now()
);

INSERT INTO public.user_settings (user_id, thermal_printer_id, document_printer_id)
SELECT w.user_id,
       NULLIF(w.values ->> 'print.printer.thermal', 'null')::integer,
       NULLIF(w.values ->> 'print.printer.document', 'null')::integer
FROM public.workconfig_workplaces w
WHERE w.user_id IS NOT NULL
  AND (w.values ? 'print.printer.thermal' OR w.values ? 'print.printer.document');

DROP TABLE IF EXISTS public.workconfig_workplaces;
DROP TABLE IF EXISTS public.workconfig_presets;
DROP TABLE IF EXISTS public.workconfig_base;
