-- Пользовательские настройки: отдельная таблица 1:1 с пользователем.
CREATE TABLE public.user_settings (
    user_id              integer     NOT NULL PRIMARY KEY REFERENCES public.users (id) ON DELETE CASCADE,
    thermal_printer_id   integer     NULL REFERENCES public.printers (id) ON DELETE SET NULL,
    document_printer_id  integer     NULL REFERENCES public.printers (id) ON DELETE SET NULL,
    updated_at           timestamptz NOT NULL DEFAULT now()
);
