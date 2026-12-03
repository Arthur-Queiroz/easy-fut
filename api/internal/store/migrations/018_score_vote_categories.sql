-- Score de jogadores: melhor defensor e melhores passes entram na votação.
-- "top_scorer" continua sendo a chave do voto de MVP (compatível com a PWA
-- anterior); só o rótulo mudou.
alter table votes drop constraint if exists votes_category_check;
alter table votes add constraint votes_category_check
  check (category in ('top_scorer', 'best_defender', 'best_passer', 'worst_player', 'best_goal'));
