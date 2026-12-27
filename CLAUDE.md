# FotoZine

App web open source per fare fanzine fotografiche in gruppo: foto e testi liberi sulla doppia pagina, libretto A4 da piegare e spillare. La versione 0.1 è costruita; che cosa resta è in `STATO.md`.

## Progetto
- Skill: secondo la carta (plugin carta-skill) · Stato e consegna: STATO.md (una consegna sola, le vecchie in archivio) · Decisioni: docs/INTENZIONI.md · Archivio: _archivio/
- Sessioni: chiudere verso 200k con consegna; dopo un'ora di pausa, sopra 150k sessione nuova · Ogni modifica su un ramo con PR: quelle di soli documenti le unisce Claude senza chiedere (Lorenzo, 14/12), quelle con codice aspettano il suo «unisci»
- Stack: Go 1.26 + SQLite + pagine web senza framework · Uso: computer · Test: `FOTOZINE_CHROME=<chromium> FOTOZINE_REQUIRE_BROWSER=1 go test ./...` e `node --test test/deskmath.test.mjs` · Vedere l'app: README, «Try it»; con il login finto `FOTOZINE_DEV=<file> go test -count=1 -timeout 30m -run '^TestDev$' .`
- Spec: docs/SPEC.md · Percorso: docs/PERCORSO.md · Aspetto: DESIGN.md · Mockup: docs/mockup/ · Log modelli: docs/log-modelli.md · Ultimo audit: 15/12/2026 · Ultimo tagliando: 27/12/2026 · Prima di una funzione nuova che tocca interfaccia o dati: analisi-intenzioni, percorso B
- Lingua: codice e commenti in inglese; interfaccia in italiano e in inglese; specifica, decisioni e stato in italiano (decisione 10)
- Il repository è pubblico (decisione 12): niente nomi di persone (quello di Lorenzo è ammesso), indirizzi di server o foto non proprie. Il materiale privato (handoff di FrameClub, ricerche) sta nella cartella locale `App FotoZine/` sul Mac mini.

## Regole del codice
- `web/pindot/` è una copia di PindotUI e non si modifica (`pindot_test.go`): ciò che manca si chiede con una issue in f-loren/PindotUI, senza nomi né dettagli interni.
- Colori e misure propri di FotoZine solo in `docs/tokens.json`; `web/tokens.css` si genera da lì (`tokens_test.go`). Il generatore `genera.py` non è nel repository: sta in f-loren/strumento-disegno-app.
- Ogni scritta ha la stessa chiave in `web/i18n/it.json` e `en.json` (`TestLanguages`). Go: `tr`, `trn`; pagine: `{{t "chiave"}}`; browser: `fz.t`, `fz.n`.
- Chi può vedere un numero lo decide `mayView` o `issueFor` (`app.go`); un percorso di foto passa sempre da `albums.valid` (`album.go`).
- Il server di FrameClub lo aggiorna il progetto «FrameClub tecnico», non questo: a ogni versione servono il commit, i cambi a database o impostazioni, che cosa provare.
