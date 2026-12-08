# Noter til docs

Arbejdsnoter: fakta og stikord, der skal skrives ind i dokumenterne. Noterne er ikke selve teksten.
Mandatory II må ikke skrives med AI, så refleksionerne skal du selv formulere ud fra noterne.

Hver note har en checkboks. Sæt kryds, når den er skrevet ind i det rigtige dokument.

---

## Software quality (Mandatory II, issue #28) → nyt dokument, fx `docs/software_quality.md`

Kursets fire spørgsmål: *Er I enige i fundene? Hvilke rettede I? Hvilke ignorerede I? Hvorfor?*

- [ ] **Værktøj:** SonarQube Cloud. Det kører i CI (`.github/workflows/code-quality.yml`) på hver PR og ved push til `main` (PR #86).
- [ ] **Hvorfor i CI frem for SonarQube Clouds automatiske analyse:** Analysen bliver en del af pipelinen, og testdækningen (`go test -coverprofile`) kommer med. Den automatiske analyse kan ikke måle dækning.
- [ ] **Hvad analyseres:** kun `backend/`. Swags genererede kode (`backend/docs/`), testdata og billeder er undtaget. Legacy-koden i `src/` er også undtaget, fordi den erstattes.
  - Til refleksion: Er det rimeligt at undtage genereret kode og legacy-kode? Hvad ville tallene vise, hvis den var med?
- [ ] **Fund: `autofocus` i `search.html` (tilgængelighed)** (PR #87).
  - Delvist rettet: Søgefeltet har stadig autofocus på den tomme forside, men ikke når der vises resultater.
  - Begrundelse: På en søgemaskine er det første, næsten alle gør, at skrive. Når der vises resultater, vil brugeren læse dem.
  - Resten af fundet (den tomme forside) skal markeres som **Accepted** i SonarQube med den begrundelse. ⚠️ Tjek, at det er gjort.
  - Godt eksempel på "ikke enig i alt": Reglen er generel, men konteksten (en søgemaskine) ændrer vurderingen.
- [ ] **Quality gate:** Bestået på både #86 og #87.
- [ ] **Begrænsning ved målingerne:** #87 tilføjede en test, men SonarQube viste "0.0 % Coverage on New Code". Ændringen lå i en HTML-skabelon, og dækning måles kun på Go-kode. Tallet siger altså ikke alt.
- [ ] **Mangler:** den fulde liste over fund. Jeg kunne ikke hente den fra SonarQube Clouds API. Gå ind på dashboardet (Issues-fanen) og notér hvert fund: rettet, ignoreret eller accepteret, og hvorfor.

---

## Versionsstyring (Mandatory II, issue #52) → `docs/branching_strategy.md` (filen er tom endnu)

- [ ] **Branchnavne:** Konventionen er `<issue-nr>-<kort-beskrivelse>`, fx `16-environment-config` og `28-software-quality`.
  - I starten blev der brugt `feature/…` og `chore/…` (fx `feature/python3-upgrade`, `feature/go-backend-skeleton`). Konventionen har altså ændret sig undervejs. Hvorfor?
  - Enkelte branches uden issue-nummer: `fix-swag-dependency`, `line-endings-lf`.
- [ ] **PR'er:** Al kode kommer ind via PR'er med en skabelon (#75: What / Why / How it was tested / Checklist). PR'er linker til issues med `Refs #` eller `Closes #`.
- [ ] **Regler på `main` (ruleset, #25):**
  - Branchen kan ikke slettes, og der kan ikke force-pushes.
  - PR er påkrævet, men med 0 godkendelser, fordi projektet er solo. Til refleksion: Hvad betyder det for code review?
  - `Lint` og `Test and build` skal være grønne, og branchen skal være opdateret med `main` (strict).
  - SonarQube er *ikke* et påkrævet check. Til refleksion: Burde det være det?
- [ ] **Releases/tags:** `v0.1.0` (legacy-koden, #4) til `v0.4.0`.
- [ ] **Linjeskift:** LF håndhæves med `.gitattributes` (#72), så gofmt og golangci-lint opfører sig ens på Windows og i CI.
- [ ] **PR #83 (`WiiTee-patch-1`):** redigeret direkte på GitHub og ikke merged. Kan bruges som eksempel på et workflow, der ikke passede ind.
- [ ] **Backlog:** Issues blev oprettet med et script/workflow (`create-backlog.yml`) ud fra kursusopgaverne.

---

## How are we DevOps? (Mandatory II, issue #35) → nyt dokument, fx `docs/how_are_we_devops.md`

Argumenter for:
- [ ] CI på hver PR (lint, test med `-race`, build) og påkrævede checks på `main`.
- [ ] Automatisk kvalitetsanalyse (SonarQube) i pipelinen.
- [ ] Hemmeligheder ligger i GitHub Secrets og `.env` committes aldrig.
- [ ] Konfiguration via miljøvariabler (12-factor).
- [ ] Små PR'er knyttet til issues på et kanban-board.

Hvad mangler (og hvorfor):
- [ ] Deploy er manuel (`deploy.ps1` + systemd), endnu ingen Continuous Delivery/Deployment.
- [ ] Ingen monitorering eller alarmer endnu.
- [ ] Solo-projekt: Der er ingen opdeling mellem Dev og Ops, og der er ingen reviews.

---

## Docker (issue #29, PR #89) → `docs/choices_and_challenges.md`

Brugen er allerede beskrevet i `backend/README.md`. Her er valgene og udfordringerne:

- [ ] **Valg: Multi-stage build.** Der bygges i `golang:1.26-alpine`, og kun binærfilerne kopieres over i det endelige image. Imaget er 54 MB, og en stor del af det er de to Go-binærer (server og seed).
- [ ] **Valg: `distroless/static` frem for `alpine` som runtime-image.** Det har ingen shell og ingen pakkemanager, så der er mindre at angribe.
  - Ulempe: `docker exec … sh` kan ikke bruges til fejlfinding. Det er heller ikke muligt at lave en `HEALTHCHECK` med `curl`/`wget` inde i containeren. Det bliver relevant ved Docker Compose (#31) og smoke test (#37).
  - Muligt ved, fordi SQLite-driveren er ren Go (`CGO_ENABLED=0`), så binærfilen kræver ikke noget C-bibliotek.
- [ ] **Valg: non-root (uid 65532).** Kører processen ikke som root, kan et angreb på appen ikke umiddelbart overtage containeren.
- [ ] **Hemmeligheder (kursets "Keep it secret"):** Imaget skal kunne publiceres offentligt (#32), så `SECRET_KEY` gives med `-e` eller `--env-file`, når containeren startes. Databasen ligger på et volume i `/data`.
  - `GIN_MODE=release` er sat i imaget, så serveren nægter at starte uden en `SECRET_KEY`. Det beviser også, at imaget ikke indeholder en.
  - `.dockerignore` holder `.env` og `.db`-filer ude af build-konteksten.
- [ ] **Test i CI:** Jobbet `Docker image` bygger imaget med en falsk `.env` og database i mappen. Derefter tjekker det, at de ikke ender i imaget, at containeren svarer på `/health`, kører som non-root, nægter at starte uden `SECRET_KEY`, og at seed-programmet virker.
- [ ] **Udfordring:** Databasen forsvinder, når containeren slettes, medmindre den ligger på et volume. Til refleksion: Hvordan passer det med SQLite, når der senere skal opgraderes databasen (#47)?
- [ ] **Til "How are we DevOps":** Samme image kan nu køre lokalt, i CI og på serveren ("works on my machine"-problemet).

---

## Postman-monitor (issue #30, PR #90) → `docs/choices_and_challenges.md` og senere Monitoring Realization (#51)

- [ ] **Valg: én request (`/api/search`) frem for `/health`.** Gratisplanen giver ca. én monitor-request i timen. En søgning tjekker også databasen, mens `/health` kun viser, at processen kører.
  - Til refleksion: Hvad opdager monitoren *ikke*? Fx login/registrering, vejrsiden og om Open-Meteo svarer.
- [ ] **Valg: svartid under 1000 ms** frem for kursusets 200 ms. Monitoren kører fra Postman Cloud, langt fra VM'en i Sweden Central. I CI var svartiden 22 ms, så forskellen skyldes netværket og ikke serveren.
- [ ] **Collectionen ligger i repo'et** og køres med newman i CI mod Docker-imaget. Et API-skift, der ville knække monitoren, fejler derfor allerede i PR'en.
- [ ] **Udfordring:** Monitoren tjekker kun hver time, så nedetid kan vare op til en time, før nogen opdager den.
- [ ] **Til #51 (Monitoring Realization):** Notér, hvis monitoren nogensinde sender en alarm: hvornår, hvad der var galt, og hvad der blev rettet. Det er råmateriale til både #51 og en postmortem (#41).
- [ ] ⚠️ **Mangler stadig:** Opret monitoren i Postman, og test alarmen ved at stoppe servicen. Se `monitoring/README.md`.
