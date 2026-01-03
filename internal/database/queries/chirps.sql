-- name: CreateChirp :one
insert into chirps (
  body,
  user_id
) values (
  $1,
  $2
  )
returning *;

-- name: SelectAllChirps :many
select * from chirps;

-- name: SelectChirp :one
select * from chirps
where id = $1;
