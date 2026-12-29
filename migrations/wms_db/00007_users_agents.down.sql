DROP INDEX IF EXISTS public.idx_agents_active;
DROP INDEX IF EXISTS public.idx_agents_type;

ALTER TABLE public.agents
    DROP COLUMN IF EXISTS updated_at,
    DROP COLUMN IF EXISTS created_at,
    DROP COLUMN IF EXISTS last_seen_at,
    DROP COLUMN IF EXISTS is_active,
    DROP COLUMN IF EXISTS description,
    DROP COLUMN IF EXISTS type;

COMMENT ON COLUMN public.agents.name IS 'токен доступа, c которым регистрируется агент';

ALTER TABLE public.users
    DROP COLUMN IF EXISTS must_change_password;
