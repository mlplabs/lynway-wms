-- Настройки с наследованием: база -> пользовательский набор.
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

CREATE TABLE public.workconfig_user_sets (
    id         serial      PRIMARY KEY,
    user_id    integer     NOT NULL REFERENCES public.users (id) ON DELETE CASCADE,
    name       text        NOT NULL DEFAULT 'default',
    values     jsonb       NOT NULL DEFAULT '{}'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK (btrim(name) <> ''),
    UNIQUE (user_id, name)
);

COMMENT ON TABLE public.workconfig_presets IS 'Именованные шаблоны настроек для копирования в пользовательские наборы';
COMMENT ON TABLE public.workconfig_user_sets IS 'Пользовательские наборы настроек, наследующие базовые';
COMMENT ON COLUMN public.workconfig_base.values IS 'Разреженные значения: наличие ключа — маска переопределения';
COMMENT ON COLUMN public.workconfig_presets.values IS 'Разреженные значения: наличие ключа — маска переопределения';
COMMENT ON COLUMN public.workconfig_user_sets.values IS 'Разреженные значения: наличие ключа — маска переопределения';

DROP TABLE IF EXISTS public.user_settings;
