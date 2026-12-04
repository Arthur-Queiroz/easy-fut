create table match_award_images (
    id                  uuid primary key default gen_random_uuid(),
    match_id            uuid not null references matches (id) on delete cascade,
    category            text not null check (category in ('top_scorer', 'best_defender', 'best_passer', 'worst_player', 'best_goal')),
    winners_json        jsonb not null default '[]'::jsonb,
    status              text not null default 'pending' check (status in ('pending', 'generating', 'ready', 'failed')),
    image_url           text not null default '',
    mime_type           text not null default '',
    model               text not null default '',
    attempts            int not null default 0,
    error               text not null default '',
    whatsapp_status     text not null default 'skipped' check (whatsapp_status in ('pending', 'sent', 'failed', 'skipped')),
    whatsapp_sent_at    timestamptz,
    whatsapp_message_id text not null default '',
    whatsapp_error      text not null default '',
    created_at          timestamptz not null default now(),
    updated_at          timestamptz not null default now(),
    unique (match_id, category)
);

create index idx_match_award_images_pending
    on match_award_images (status, updated_at)
    where status in ('pending', 'generating');

create index idx_match_award_images_wa_pending
    on match_award_images (whatsapp_status, updated_at)
    where status = 'ready' and whatsapp_status = 'pending';

insert into settings (key, value) values
    ('awards_whatsapp_group_jid', ''),
    ('awards_whatsapp_auto_send', 'true'),
    ('awards_prompt_extra', '')
on conflict (key) do nothing;
