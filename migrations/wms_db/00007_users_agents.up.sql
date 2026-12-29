-- Пользователи: флаг просьбы сменить пароль при следующем входе.
ALTER TABLE public.users
    ADD COLUMN must_change_password boolean NOT NULL DEFAULT false;

-- Агенты: универсальные локальные исполнители (печать, оборудование, датчики и т.д.).
ALTER TABLE public.agents
    ADD COLUMN type         varchar(32) NOT NULL DEFAULT 'print',
    ADD COLUMN description  text,
    ADD COLUMN is_active    boolean     NOT NULL DEFAULT true,
    ADD COLUMN last_seen_at timestamptz,
    ADD COLUMN created_at   timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN updated_at   timestamptz NOT NULL DEFAULT now();

COMMENT ON COLUMN public.agents.name IS 'название агента';

CREATE INDEX idx_agents_type ON public.agents (type);
CREATE INDEX idx_agents_active ON public.agents (is_active);
