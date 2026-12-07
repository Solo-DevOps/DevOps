# Problems with the codebase

Problems in the legacy WhoKnows code base, sorted by priority.

## HØJ

- SQL injection: brugerinput sættes direkte ind i SQL (`search`, `login`, `register`, `get_user_id`)
- Passwords hashes med MD5, som er forældet og kryptografisk brudt
- `SECRET_KEY` hardkodet i kildekoden, så session-cookies kan forfalskes med et vilkårligt `user_id`
- Standardbruger i `schema.sql`, og kommentaren afslører password'et i klartekst (`admin` / `password`)
- Testene sætter `app.DATABASE`, men koden bruger `DATABASE_PATH`, så testene kører mod den rigtige database
- `schema.sql` starter med `DROP TABLE`, så testene sletter alle rigtige brugere
- Hardkodede værdier, som burde være miljøvariabler: `DATABASE_PATH`, `SECRET_KEY`, host, port og `DEBUG`
- Databasen ligger i `/tmp`: forsvinder ved genstart og virker ikke på Windows
- Python 2.7, som ikke længere understøttes
- Låste 2009-versioner i `requirements.txt` (Flask 0.5, Werkzeug 0.6.1, Jinja2 2.4), som ikke kan installeres på Python 3
- `sys.exit(1)` i `check_db_exists()` kaldes midt i en request. Sammen med `/tmp` og `run_forever.sh` giver det en uendelig crash-løkke.

## MIDDEL

- Ingen salt på password-hashes
- Fortløbende bruger-ID'er gør det let at gætte andres ID (UUID som ekstra lag)
- `/api/logout` er en GET-request, så CSRF kan logge brugere ud fra fremmede sider
- Ingen CSRF-beskyttelse på formularerne
- API-endpoints returnerer HTML/redirects i stedet for JSON
- Fejlbeskeden viser altid exit-kode 0, fordi `$?` overskrives af `[`
- En hjemmelavet `while true`-løkke som procesmanager. Ingen logging og ingen overvågning af crashes
- Databaseforbindelse ved hver request, også til statiske filer, og den lukkes ikke ved fejl (`after_request` i stedet for `teardown_request`).

## LAV

- `test_search` er tom
- Fejlet login giver status 200 med en HTML-side. Bør være 401 (eller 400 eller 409, afhængigt af fejlen)
- Ubrugt import: `datetime`
- Overflødig import: `from __future__ import with_statement`
- `search` og `api_search` er næsten ens. Bør samles i en fælles hjælpefunktion
- Kommentarer markerer ikke, hvilke routes der er API-endpoints
- Kommentaren til `hash_password` kalder hashing for "encryption"
- `TMP`-variablen bliver aldrig brugt
- Inline styles i stedet for genbrugelig CSS
- Ikke mobilvenlig: ingen viewport-meta-tag og ingen `@media`-regler. Desuden mangler `<html>`, `<head>` og `<body>` i `layout.html`.