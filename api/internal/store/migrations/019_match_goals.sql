-- Gols lançados pelo admin revendo o replay, um registro por gol, com a
-- assistência opcional. Gols contra não são registrados.
create table if not exists match_goals (
    id         uuid primary key default gen_random_uuid(),
    match_id   uuid not null references matches (id) on delete cascade,
    scorer_id  uuid not null references users (id),
    assist_id  uuid references users (id),
    replay_ref text not null default '',
    created_by uuid references users (id),
    created_at timestamptz not null default now(),
    check (assist_id is null or assist_id <> scorer_id)
);
create index if not exists match_goals_match_idx on match_goals (match_id);

-- Marca que o admin terminou de revisar o replay; antes disso a nota é provisória.
alter table matches
    add column if not exists stats_confirmed_at timestamptz,
    add column if not exists stats_confirmed_by uuid references users (id);
