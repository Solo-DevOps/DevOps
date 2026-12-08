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

## Docker (issue #29) → `backend/README.md` og `docs/choices_and_challenges.md`

_Udfyldes, når #29 er færdig._
