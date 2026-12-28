-- Справочник партий. Минимальная заготовка: модель партии (значение или документ) ещё не зафиксирована.
CREATE TABLE public.item_lots (
    id   bigserial CONSTRAINT item_lots_pk PRIMARY KEY,
    name text      NOT NULL
);
