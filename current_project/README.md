# MakeupDB

## Run it
    cp .env.example .env      # then set DB_PASSWORD
    docker compose up --build -d
Open http://localhost:8000

## Everyday commands
    docker compose logs -f api       # see errors
    docker compose down              # stop (data is kept)
    docker compose down -v           # stop AND ERASE the database
    docker compose exec db psql -U makeup          # poke at the database
    docker compose exec -T db pg_dump -U makeup makeup > backup.sql

## Scaling
    docker compose up -d --scale api=3
    docker compose restart web       # so nginx sees the new copies

The database password is fixed the first time the database is created.

## Accounts
The first account created keeps everything saved before logins existed, so create yours first.
Each user sees only their own products and looks.
To stop new sign ups, set ALLOW_SIGNUPS=false in .env, then: docker compose up -d
There is no password reset yet.

## Categories
Edit frontend/src/categories.jsx, then rebuild.
