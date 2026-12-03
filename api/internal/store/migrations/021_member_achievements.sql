-- Conquistas desbloqueadas por membro (.agents/specs/design/2026-12-03-conquistas.md).
-- Uma linha por nível alcançado; nunca é apagada. unlocked_at é a data da
-- partida em que o nível foi alcançado; backfill marca a carga inicial do
-- histórico (sem feed); seen_at é quando o membro viu o destaque no app.
create table if not exists member_achievements (
    user_id     uuid not null references users (id) on delete cascade,
    achievement text not null,
    tier        int  not null check (tier between 1 and 3),
    match_id    uuid references matches (id) on delete set null,
    unlocked_at date not null,
    backfill    boolean not null default false,
    seen_at     timestamptz,
    created_at  timestamptz not null default now(),
    primary key (user_id, achievement, tier)
);
