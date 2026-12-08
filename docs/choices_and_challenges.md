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

## Sprog (Go)
### Fordele:
- Én binær fil uden afhængigheder, der kræves hverken interpreter eller virtual environments på serveren. Deployment og Docker gøres derved simpelt og hurtigt.
- Små Docker-images fremfor størrere ved andre sprog.
- Hurtige tests og builds der gør CI-pipelinen hurtigere.
- Indbyggede værktøjer til kodekvalitet og tests næsten uden opsætning
- Et hurtigt og effektivt sprog med lav hukommelsesforbrug.
- Kommer med et stort standardbibliotek fx HTTP, templates JSON m.m
### Ulemper
- Det kræver læring af et nyt sprog. Dog er Go meget veldokumenteret, så dette anses for værende en mindre ulempe.
- Mindre web-økosystemer end Python og JavaScript, så færrere biblioteker - derved skrives mere kode selv.
- SQLite kan være mere problematisk
- Fejlhåndteringer har ikke exceptions, så de bliver sværere at gennemskue.

## HTML/Templates
### Fordele
- Beskytter mod XSS uden ekstra arbejde.
- Er en del af standard biblioteket
- Legacy templates skal have mindre rettelser for at virke.
### Ulemper
- Ingen extends som i Jinja2 og sider laves anderledes, derved kan templates ikke kopieres over.
- Færrere funktioner end Jinja2 og fejl i templates opdages først ved rendering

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