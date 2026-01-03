-- +goose Up
create table users (
  id uuid primary key default gen_random_uuid(),
  created_at timestamptz default now() not null,
  updated_at timestamptz default now() not null,
  email text not null unique
);

-- +goose Down
drop table if exists users;
