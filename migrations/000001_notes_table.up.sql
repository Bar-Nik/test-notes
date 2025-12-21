create table notes
(
    id              uuid      not null default gen_random_uuid(),
    text            text      not null,
    created_at      timestamp not null default now(),
    updated_at      timestamp not null default now(),
    primary key (id)
);