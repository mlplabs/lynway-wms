-- Настройки с наследованием: база -> пресет -> рабочее место.
-- Слои хранятся разреженно: ключи в JSONB-объекте являются маской
-- переопределённых полей. Явный null отличается от отсутствующего ключа.
CREATE TABLE public.workconfig_base (
    id         smallint    PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    values     jsonb       NOT NULL DEFAULT '{}'::jsonb,
    updated_at timestamptz NOT NULL DEFAULT now()
);

INSERT INTO public.workconfig_base (id, values)
VALUES (1, '{}'::jsonb)
ON CONFLICT (id) DO NOTHING;

CREATE TABLE public.workconfig_presets (
    id         serial      PRIMARY KEY,
    name       text        NOT NULL,
    values     jsonb       NOT NULL DEFAULT '{}'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK (btrim(name) <> '')
);

CREATE TABLE public.workconfig_workplaces (
    id         serial      PRIMARY KEY,
    user_id    integer     NULL REFERENCES public.users (id) ON DELETE CASCADE,
    zone_id    integer     NULL REFERENCES public.zones (id) ON DELETE CASCADE,
    preset_id  integer     NULL REFERENCES public.workconfig_presets (id) ON DELETE SET NULL,
    values     jsonb       NOT NULL DEFAULT '{}'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK ((user_id IS NOT NULL) <> (zone_id IS NOT NULL))
);

CREATE UNIQUE INDEX uq_workconfig_workplaces_user
    ON public.workconfig_workplaces (user_id)
    WHERE user_id IS NOT NULL;

CREATE UNIQUE INDEX uq_workconfig_workplaces_zone
    ON public.workconfig_workplaces (zone_id)
    WHERE zone_id IS NOT NULL;

COMMENT ON TABLE public.workconfig_presets IS 'Общие профили настроек (верхний слой после базовых настроек)';
COMMENT ON TABLE public.workconfig_workplaces IS 'Явные переопределения неявного рабочего места пользователя или контекста зоны';
COMMENT ON COLUMN public.workconfig_base.values IS 'Разреженные значения: наличие ключа — маска переопределения';
COMMENT ON COLUMN public.workconfig_presets.values IS 'Разреженные значения: наличие ключа — маска переопределения';
COMMENT ON COLUMN public.workconfig_workplaces.values IS 'Разреженные значения: наличие ключа — маска переопределения';

-- Переносим старые пользовательские настройки принтеров в единую модель.
INSERT INTO public.workconfig_workplaces (user_id, values)
SELECT us.user_id,
       jsonb_strip_nulls(jsonb_build_object(
           'print.printer.thermal', to_jsonb(us.thermal_printer_id),
           'print.printer.document', to_jsonb(us.document_printer_id)
       ))
FROM public.user_settings us
WHERE us.thermal_printer_id IS NOT NULL
   OR us.document_printer_id IS NOT NULL;

DROP TABLE public.user_settings;
