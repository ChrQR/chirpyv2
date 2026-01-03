-- +goose Up
create table chirps (
  id uuid primary key default gen_random_uuid(),
  created_at timestamptz default now() not null,
  updated_at timestamptz default now() not null,
  body text not null,
  user_id uuid not null references users(id) on delete cascade
);

-- +goose Down
drop table if exists chirps;
