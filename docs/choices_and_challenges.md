# Valg og Udfordringer

## Framework (Gin)
### Fordele
- Det mest udbredte Go-framework med guides, eksempler og hurtige svar.
- Mindsker kode end brug af standardbiblioteket via routing med parametre, route-grupper m.m
- Middleware: Flere muligheder for at lægge forskellige middlewares på udvalgte eller alle routes som fx  logging, auth og CORS.
- Indbygget understøttelse af html/template der gør det let at servere sider.
- En af de hurtigste routere i Go-verdenen.
### Ulemper:
- Gin har egne konventioner og kan derfor være sværere at udskifte.
- Der er mange afhængigheder og derfor kan det være sværere at vedligeholde og eventuelt have flere sårbarheder.
- Debug-mode og trust-all-proxies slået til fra start.
- Go kan i dag selv route med metoder og parametre, så Gin tilføjer mindre end før.
### Alternativer
- Echo blev valgt fra grundet et mindre community og derfor sværere at finde hjælp.
- Chi blev valgt fra grundet manglende JSON-binding og validering, manglende hjælpe-funktioner til templates og rendering.
- Standardbibliotek blev valgt fra grundet manglende JSON-binding og validering, manglende hjælpe-funktioner til templates og rendering, middleware skal skrives som wrapper-funktioner og route grupper skal skrives som muxes.
-Disse ville have lagt ekstra arbejde ind fremfor fokus på DevOps.


## Sprog (Go)
### Fordele:
- Én binær fil uden afhængigheder, der kræves hverken interpreter eller virtual environments på serveren. Deployment og Docker gøres derved simpelt og hurtigt.
- Små Docker-images fremfor større ved andre sprog.
- Hurtige tests og builds der gør CI-pipelinen hurtigere.
- Indbyggede værktøjer til kodekvalitet og tests næsten uden opsætning
- Et hurtigt og effektivt sprog med lav hukommelsesforbrug.
- Kommer med et stort standardbibliotek fx HTTP, templates JSON m.m
### Ulemper
- Det kræver læring af et nyt sprog. Dog er Go meget veldokumenteret, så dette anses for værende en mindre ulempe.
- Mindre web-økosystemer end Python og JavaScript, så færrere biblioteker - derved skrives mere kode selv.
- SQLite kan være mere problematisk da det mest brugte SQLite bibliotek kræver en C-kompiler. Det ville besværliggøre builds og Docker.
- Fejlhåndteringer har ikke exceptions, så de bliver sværere at gennemskue.
### Alternativer
- Rust er et meget krævende sprog at lære bl.a grundet ownership og borrow-checker, det ville derfor tage fokus fra DevOps.
- Java og C# starter langsommere, kræver mere hukommelse samt en runtime (JVM eller .NET) på serveren eller containeren, det har også en påvirkning på hvor store driftsomkostningerne er. Derudover ville også forårsage større Docker-images end ved Go.
- Python (Flask) som legacy er skrevet i er forbudt, dog findes der andre Python-frameworks som FastAPI det har dog ikke samme eksekveringshastighed, større hukommelsesbrug m.m

## HTML/Templates
### Fordele
- Beskytter mod XSS uden ekstra arbejde.
- Er en del af standard biblioteket
- Legacy templates skal have mindre rettelser for at virke.
### Ulemper
- Ingen extends som i Jinja2 og sider laves anderledes, derved kan templates ikke kopieres over.
- Færre funktioner end Jinja2 og fejl i templates opdages først ved rendering
### Alternativer
- Templ blev valgt fra da det er en ekstern pakke og er afhængig af en CLI-værktøj til generering af kode. Har egen syntaks og derfor et nyt sprog at lære.
- Pongo2 blev valgt fra da det er mindre brugt og mindre vedligeholdt og er en ekstra afhængighed.
- Gomponents blev valgt fra da Go kode og HTML ville blive blandet sammen og legacy-templates kan ikke genbruges.

## HTMX
### Fordele
- Kræver ingen build process, så ingen npm, bundler og mest af alt ingen ekstra pipeline
- Interaktivitet uden en SPA: opdatér dele af siden uden genindlæsning, med HTML-attributter.
- Logik forbliver på serveren hvilket resulterer i en kodebase og et sted at teste.
- Meget lille footprint for sider, så hurtigt at loade.
- Kan tilføjes gradvist og virker uden, så kan implementeres hvor nødvendigt og senere udbygges
### Ulemper 
- Logik i HTML-attributter og derved opførsel der er spredt i markup frem for i koden. Kan gøre det sværere at overskue og besværligt at teste i større projekter
- Kan ikke håndtere komplekse klient-tilstande så SPA er bedre til meget interaktive sider.
- Der kan være problemer i forhold til spec'en hvad angår returnering af JSON, det kræver flere routes at løse, men er den mest almindelige løsning, da HTMX forventer HTML tilbage og spec'en kræver JSON
### Alternativer
- Alternativet ville være SPA'er som Vue, Svelte og React, men de er store , har build-proces og ekstra pipelines. Det blev frarådet af underviser.

## HTMX vs JSON
### Valg
- Flere routes da det separerer ansvar og ikke kræver en HTMX-udvidelse for JSON.
### Alternativer
- Samme endpoint, forskellige svar men det gør det sværere at læse, teste og ændre.
- Ingen HTMX og derved fuld genindlæsning det gør oplevelsen mindre flydende og er en knap så moderne løsning.
- HTMX-udvidelsen blev valgt fra da den er en ekstra afhængighed.

## Udfordringer
### Python 3
- `print "..."` er en fejl og skulle laves om til `print("...")`
- from `__future__` import with_statement er overflødigt i Python 3
- Afhængighederne låste Flask til 0.5, Werkzeug til 0.6.1, Jinja2 2.4 alle fra 2009. Løsningen var at bruge Flask 3 som selv henter kompatible versioner.
- Test fejlede efter opgradering da NamedTemporaryFile objekter ikke længere har en unlink metode. Det blev rettet til `os.unlink(...)`
- `Makefile` og run_forever_sh kaldte python 2 direkte og skulle ændres.
- Undervejs blev det tydeligt at testene kører mod den rigtige database.
#### Refleksioner
- Ved at låse versioner og aldrig opdatere dem, risikerer man at sikkerhedsfejl aldrig bliver patchet og man kommer ind i dependency gæld hvor det hurtigt ender i at flere ting ikke længere fungerer 
- Da testene fandtes, var det hurtigt at finde ud af hvad det var der fejlede ved opgraderingen, så det kunne løses hurtigt.