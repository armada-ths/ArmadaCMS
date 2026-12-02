create table public.recruitment_page_contents (
    id text primary key check (id in ('pg', 'ot', 'host')),
    content jsonb check (content is null or jsonb_typeof(content) = 'object'),
    pm_profile_id bigint references public.profiles(id) on delete set null,
    pm_image_url text not null default '',
    testimonial_image_url text not null default '',
    check (id = 'pg' or (pm_profile_id is null and pm_image_url = '' and testimonial_image_url = ''))
);

create index recruitment_page_contents_pm_profile_id_idx
    on public.recruitment_page_contents(pm_profile_id)
    where pm_profile_id is not null;

alter table public.recruitment_page_contents enable row level security;
revoke all on public.recruitment_page_contents from public, anon, authenticated;

insert into public.recruitment_page_contents (id) values ('pg'), ('ot'), ('host');

alter table public.teams
    add column recruitment_description text,
    add column recruitment_description_sv text;
