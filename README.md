# Http servers - Chirpy

## Purpose

Repo to learn Boot.dev http server course

## Run

. Create and run the binary:
```
go build -o out && ./out
```
.. Or alternatively, in one step:
```
go run .
```
. Install Goose
```
go install github.com/pressly/goose/v3/cmd/goose@latest
```
. Start postgres server in dev box container (as no systemd)
```
cd ./scratch-pgdata && pg_ctl -D ./ -l logfile start -o "-k ../scratch-pgsocket"
psql -h localhost -U "$USER" postgres
```
.. Note use the user that created the pg db as that username will be used for the superuser unless specified
. Manual db setup:
```
CREATE DATABASE chirpy;
\c chirpy
CREATE USER postgres;
ALTER USER <YOUR USER or postgres> WITH PASSWORD 'postgres';
SELECT version();
\password    # update password
```
. Run the up db migration via goose:
```
goose postgres <connection_string> up

# example:
# goose postgres "postgres://<user>:@localhost:5432/chirpy" up
```
.. Confirm host/port via ss -nltp | grep postgres. E.g. mine was:
`goose postgres "postgres://<my user>:postgres@[::1]:5432/chirpy" up`
