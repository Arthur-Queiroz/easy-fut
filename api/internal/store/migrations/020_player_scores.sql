-- Nota de 0 a 10 de cada jogador por partida, gravada como fotografia: mudar
-- os pesos depois não altera o histórico (só um recálculo explícito).
create table if not exists match_player_scores (
    match_id        uuid not null references matches (id) on delete cascade,
    user_id         uuid not null references users (id),
    score           numeric(3,1) not null check (score between 0 and 10),
    breakdown       jsonb not null,
    formula_version int not null,
    computed_at     timestamptz not null default now(),
    primary key (match_id, user_id)
);

-- Partidas anteriores às notas não recebem nota: não têm gols, assistências
-- nem as categorias novas. Inclui as que estão em votação neste momento.
alter table matches add column if not exists scoring_enabled boolean not null default true;
update matches set scoring_enabled = false where status in ('voting', 'finished', 'cancelled');
