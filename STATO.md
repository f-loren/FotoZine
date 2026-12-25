# Stato

## Consegna 2026-12-25 (thread «Aggiornare FotoZine alla nuova PindotUI») · UNITA
- Stato: `web/pindot/` è la 2026.12.7 (da 2026.12.5); PR 54 unita il 25/12 su «unisci» di Lorenzo (commit a1e1c70), da installare dal FrameClub tecnico.
- Tolte le correzioni dell'app che la libreria rende inutili: icone disegnate in `desk.js`, `app.go` ed `esporta.html`; regole di fuoco, menu e opzioni in `common.css` ed `esporta.css`; parole italiane corrette a mano (ora `window.pindotParole` in `web/i18n.js`, che si carica prima di `pindot.js`).
- Cambia a video: campi e menu più bassi (32 col mouse, anche nei pannelli della scrivania, erano 40), pulsanti 32 e 36, testo più leggero, spento più leggibile, opzioni dentro una scheda, icone nuove.
- Non adottata la testata piena `bar fissa`: `DESIGN.md` vuole la barra che galleggia. Si può adottare se Lorenzo la vuole (sotto i 760 px serve qualche regola dell'app).
- Controlli: prove Go con Chromium e `deskmath` verdi; schermate prima e dopo a 1280, 700 e 390 px, in italiano e in inglese; controllo in contesto pulito, un solo rilievo (il mockup `test/desk-states.html`), corretto.
- Al deploy: nessuna impostazione nuova, il database non cambia.
- Prova in Safari sul Mac mini (25/12, 1440×900, italiano, senza mouse): icone, opzioni nella scheda, anello del fuoco, pannelli della scrivania a posto; creati i due PDF da tastiera (per farlo `TestDev` vuole un Chromium: `FOTOZINE_CHROME`). Maiusc+F10 non apre il menu di un oggetto in Safari (Ctrl+Invio sì); la PR non tocca quell'apertura.
- Prova col mouse (simulato) in Safari su main: menu del tasto destro dieci volte su dieci, voci del menu, trascinamento e ridimensionamento, guide, suggerimento, Annulla, menu delle iniziali: a posto. «Scarica» non completato: Safari chiede il permesso di scaricare da 127.0.0.1 (annullato); l'indirizzo restituisce il PDF giusto.
- Sul Mac `TestTags` e `TestPublishLongNameAndMode` falliscono, anche prima della PR 54; nel cloud passano. Da guardare quando capita.
- Restano aperti: telefono vero, «Esci» + Indietro, Maiusc+F10 in Safari.
- Prossimo passo: l'installazione, quando Lorenzo la chiede a FrameClub tecnico.

## Consegna 2026-12-25 (thread «Portare l'interfaccia di FotoZine su PindotUI») · UNITA
- Stato: PR 52 unita il 25/12 su «unisci» di Lorenzo (commit 3c8c206), da installare dal FrameClub tecnico. Tutte le schermate, scrivania compresa, usano PindotUI 2026.12.5 con l'aspetto compatto (decisione 58). `web/pindot/` è la copia della libreria e non si modifica: lo controlla `pindot_test.go`.
- Nasce da: «Riscrivere l'interfaccia con PindotUI»
- Checklist:
  - [x] Copia della libreria, tema, pagine, Esporta, scrivania
  - [x] Prove Go con Chromium e `deskmath` verdi; prove del browser allineate ai pezzi nuovi
  - [x] Controllo in contesto pulito: 4 rilievi (parole italiane sulle pagine inglesi, passo corrente cliccabile, fuoco del menu su una voce spenta, nome del menu delle iniziali), corretti senza un secondo giro
  - [x] Seconda passata (25/12, chiesta da Lorenzo): campi con unità della scrivania (`fld-u`), colonna dei fogli in Esporta (`pannello`) e avviso al telefono (`messaggio`) sono pezzi della libreria; con nomi lunghissimi, album vuoti e numeri da 24 pagine a 1280 e 800 px niente esce dalla pagina; corretti «Senza autore» che andava a capo male e le schede dei numeri strette al telefono. Non riviste in contesto pulito (solo stile e marcatura, prove verdi)
  - [x] «Unisci» di Lorenzo; commit e prove passati al coordinatore per FrameClub tecnico; mancanze della libreria nella issue 1 di f-loren/PindotUI
  - [x] Prova in Safari sul Mac mini (dati finti, anche col mouse): gesti della scrivania, menu, avvisi, anello del fuoco a posto; corretti i tre difetti estetici trovati. Non provati: PDF, telefono vero, tasto destro tenuto premuto, suggerimento al passaggio sopra i pulsanti
  - [ ] Lorenzo: una decina di tasti destri su una foto e un clic sul vuoto col suo mouse (col mouse simulato, se Safari perde un rilascio, il menu trattiene i clic: `desk.js`, `setPointerCapture` in `openMenu`)
- Già verificato (non rileggere): `docs/PEZZI.md` di PindotUI → pezzi usati come descritti
- Decisioni nuove: 58 in `docs/INTENZIONI.md`
- Proposte aperte (in attesa del sì): nessuna
- Cambia a video rispetto a prima: superfici bianche; avvisi brevi con la durata della libreria; comandi della barra al centro (a destra se il nome è lungo); «Pagine» in scelte piccole; righe dei menu più alte.
- Da fare quando capita: `.impeccable/design.json` è quello di prima della libreria (rigenerarlo con `impeccable document`); `TestChooseBrowser` fallisce a volte, anche su `main` prima di questo lavoro.
- Al deploy: nessuna impostazione nuova, il database non cambia.
- Da decidere a parte: dopo «Esci», tornando indietro più volte, scrivania ed Esporta rientrano se l'accesso del club è ancora aperto (anche su `main`: vanno al login invece che a «Sei uscito»).
- Prossimo passo: dopo l'installazione, il controllo del tasto destro qui sopra e le prove non fatte.

## Consegna 2026-12-23 (stesso thread, misure in un elenco unico) · UNITA
- Stato: colori e misure in `docs/tokens.json`, `web/tokens.css` generato e caricato da tutte le schermate (decisione 57). Niente cambia a video. PR 50 unita il 23/12 su «unisci» di Lorenzo (commit 4e2ad57), da installare dal FrameClub tecnico.
- Lo studio di adeguamento è chiuso: ogni punto è su `main` (PR 42, 44, 46, 47, 49, 50).
- Prossimo passo: nessuno per lo studio; restano le prove non fatte (Safari per gesti e misure, telefono vero, lettore di schermo, due persone).
- Checklist:
  - [x] Elenco, CSS generato e nomi nuovi delle variabili (`--colore-*`, `--corpo-*`, `--ombra-*`)
  - [x] Confronto dei valori risolti, prima e dopo: 2155 righe di stile, nessuna diversa. 26 schermate in Chromium: uguali salvo il rumore di fondo (pochi punti sulla scrivania, presente anche senza modifiche)
  - [x] `tokens_test.go`: `tokens.css` uguale all'elenco, niente colori a mano, misure a mano solo in calo, nessuna variabile mancante
  - [x] `.impeccable/design.json` rigenerato
  - [x] Controllo in contesto pulito: un difetto (sui browser non recenti sarebbe sparito il velo dietro le finestre) e tre buchi nelle prove, corretti e provati con errori messi apposta. Le correzioni non hanno avuto un secondo giro
- Restano scritte a mano le misure fuori scala (6, 10, 14...) e quelle di un pezzo solo: metterle in scala cambierebbe l'aspetto. `web/page.css` e i font del contenuto restano fuori.
- `genera.py` non è nel repository (FotoZine è pubblico): si lancia da `f-loren/strumento-disegno-app`.
- Non provati: Safari, telefono vero.
- Al deploy: nessuna impostazione nuova, il database non cambia.

## Consegna 2026-12-23 (thread «Chiudere gli ultimi punti dello studio») · UNITA
- Stato: cestino, menu unico e tre ritocchi (decisioni 53-55): PR 46 unita il 23/12 su «unisci» di Lorenzo (commit 98222c2). Unita anche la PR 49 (barra spaziatrice sulla foto in grande), main d5731d3.
- Checklist:
  - [x] Cestino di 30 giorni con «Annulla» (`trash.go`, `app_test.go`)
  - [x] Menu sotto le iniziali in tutte le schermate (`web/menu.js`, `web/common.css`)
  - [x] Album scelto col contorno, campi 44, passaggio fra schermate
  - [x] Prove Go con Chromium, `deskmath`; controllo in contesto pulito: 2 rilievi corretti e coperti da prove, senza un secondo giro
  - [x] I due difetti di «Nuovo numero» a 360/390 px erano già corretti su `main` (PR 42)
- Prossimo passo: le misure in un elenco unico, consegna qui sopra.
- Provato in Safari 27 sul Mac mini (prima del riallineamento): corretti «Indietro» dopo «Esci» (in Chromium andava anche in ciclo sul login) e due salti fra le schermate. Allineata a `main` con la PR 47; il menu sotto le iniziali aveva la stessa classe del menu del tasto destro.
- Non rivisto: le correzioni nate dopo il secondo controllo (rinvio a «Sei uscito», redirect al login non conservati, classe del menu), coperte da prove.
- `TestChooseBrowser` fallisce a volte anche su `main` (spazio dopo aver spostato il puntatore): detto al thread dei gesti.
- Aperto: «Esci» chiude FotoZine, non il login del club; se quello è ancora aperto si rientra senza password (c'era già).
- Non provati: telefono vero, lettore di schermo, cornice vera della Home.
- Al deploy: nessuna impostazione nuova; il database prende una tabella nuova (`issue_trash`), creata da sola.

## Consegna 2026-12-23 (thread «Aggiungere i gesti mancanti alla scrivania») · UNITA
- Stato: PR 47 unita il 23/12 su «unisci» di Lorenzo (commit 52cd7c9), da installare dal FrameClub tecnico. Decisione 56.
- Checklist:
  - [x] Scrivania: Ripeti, Duplica, copia e incolla, Porta sopra e sotto, Sostituisci foto, menu del tasto destro, Pag su e giù (`web/desk.js`, `web/deskmath.js`, `desk.go`)
  - [x] «Scegli le foto»: foto in grande con la lente o la barra spaziatrice (`web/app.js`, `web/app.html`, `web/app.css`)
  - [x] Prove Go, prove in Chromium (scrivania e «Scegli le foto»), `deskmath`
  - [x] Controllo in contesto pulito: 5 rilievi; corretti 4 (Annulla rimanda solo ciò che il gesto ha cambiato; copie che non si impilano al bordo; spazio sui pulsanti del visore; tasti con Ctrl, Alt, ⌘ lasciati al browser). Le correzioni non hanno avuto un secondo giro
- Aperti: (a) Ripeti di un «Duplica» (come Annulla di un «Togli») si rifiuta se intanto un altro ha aggiunto un oggetto che ha preso lo stesso numero interno: per toglierlo serve cambiare il database; (b) il server controlla l'album di una foto aggiunta solo quando la rimette Annulla o quando la si sostituisce (c'era già).
- Si accavalla con la PR 46 (cestino e menu unico, decisioni 53-55): toccano `web/desk.js`, `desk.go` e le lingue. Chi si unisce per seconda va riallineata.
- Non provati: Safari, telefono vero, lettore di schermo, i gesti nuovi con due persone insieme.
- Al deploy: nessuna impostazione nuova, il database non cambia.
- Prossimo passo: dopo l'unione della PR 46, rigenerare `.impeccable/design.json` con `/impeccable document`; DESIGN.md non si accorcia (Lorenzo «ok», 23/12).

## Consegna 2026-12-22 (thread «Studiare l'adeguamento agli standard», seconda parte) · UNITA
- Stato: la scrivania del mockup approvato (decisione 52) è su `main`: PR 44 unita il 22/12 su «unisci» di Lorenzo (commit 0a65065).
- Checklist:
  - [x] Zoom, spostamento della vista e testo scritto da vicino (`web/desk.js`, «layout of the stage» e «the view»); pannelli che si chiudono; riga unica in basso (`#foot`)
  - [x] Pannello del testo corto, scelte col contorno, scrivania aperta anche con il browser ingrandito (`web/desk.css`)
  - [x] Prove della scrivania in Chromium con i casi nuovi (zoom, pannelli, 720 × 450, 1340 × 689), prove Go, `deskmath`
  - [x] SPEC 5 «Vista», DESIGN.md, decisione 52, mockup archiviato in `docs/mockup/scrivania-2026-12-22/`, contratto `test/desk-states.html`
  - [x] Controllo in contesto pulito: 8 rilievi (nessuno perdeva dati) corretti e coperti da prove; le correzioni non hanno avuto un secondo giro
  - [x] Messaggio per FrameClub tecnico affidato al coordinatore
- Prossimo passo, in un thread nuovo: i gesti che mancano secondo lo studio (ripeti, duplica, sostituisci foto, sopra e sotto), dopo l'ok di Lorenzo.
- Non provati: Safari (il pizzico lì usa eventi suoi), telefono vero, lettore di schermo, cornice vera della Home.
- Al deploy: nessuna impostazione nuova, il database non cambia.

## Consegna 2026-12-22 (thread «Studiare l'adeguamento agli standard») · UNITA
- Stato: PR 42 unita il 22/12 su «unisci» di Lorenzo (commit 0b047d9): correzioni dello studio (decisione 51). Mockup della scrivania: https://claude.ai/artifact/F3Qtb8awNGX6hmayioHSvb, approvato il 22/12.
- Checklist:
  - [x] «Impostazioni del numero» (`settings.go`, `settings_test.go`): nome, pagine, passaggio al gruppo, album; tutto o niente
  - [x] Foto dentro la cornice da tastiera (Invio, frecce, Esc) e con quattro pulsanti da 2 mm (`web/desk.js`)
  - [x] Contorni dei comandi a 3:1, spunta per «Finita», titoli delle finestre, pagina «non c'è», Esporta con la scelta in alto, schermate basse e strette
  - [x] Prove Go, prove della scrivania in Chromium, `deskmath`; controllo in contesto pulito: 7 rilievi corretti e coperti da prove dove il danno era vero (una schermata vecchia toglieva album e foto di un altro); le correzioni non hanno avuto un secondo giro
  - [x] Mockup della scrivania con la pagina più grande e lo zoom: approvato, vedi la consegna sopra
- Non provati: Safari, telefono vero, lettore di schermo, cornice vera della Home.
- Al deploy: nessuna impostazione nuova, il database non cambia.

## Consegna 2026-12-22 (thread «Chiudere le piccole cose aperte») · UNITA
- Stato: PR 38 unita il 22/12 su «unisci» di Lorenzo (commit dfcd841). Le quattro cose rimaste aperte sono fatte. `go test ./...` verde con Chromium, `node --test test/deskmath.test.mjs` verde (18 su 18). Riallineato a `main` dopo la PR 36.
- Checklist:
  - [x] Telefono: la barra in alto e il piede di «Nuovo numero» vanno a capo (`web/app.css`); visti a 360 e 390 in italiano e inglese
  - [x] La prova `inverse` conosce il colore del testo (era vecchia la prova, non l'app)
  - [x] Dopo il login si torna alla pagina chiesta (`?torna=`, solo pagine di FotoZine: `backPage` in `login.go`), anche nella cornice della Home; prima «Scegli le foto» e «Nuovo numero» davano un errore invece del login
  - [x] Riga libera del colophon (decisione 50): campo `free` dell'oggetto colophon (`desk.go`), textarea nel pannello (`web/desk.js`), `withFree` in `web/deskmath.js`
  - [x] Controllo in contesto pulito: un rilievo (nella cornice si tornava all'elenco), corretto
- Riallineato con il lavoro dal vivo (PR 36): la riga si vede scrivere nelle altre finestre, mentre uno la scrive il colophon è tenuto come un testo (48), spostarlo non rimanda la riga.
- L'adattamento al lavoro dal vivo è venuto dopo il controllo: non rivisto, coperto da una prova a due finestre in `test/desk.e2e.mjs`.
- Non provato su un telefono vero né nella cornice con la Home.
- Al deploy: FrameClub porta FotoZine in `server/club/compose.yaml` al commit di unione (vale anche per la PR 36). Il database non cambia.
- Prossimo passo: messaggio per FrameClub tecnico (compose.yaml da 48d64c6 a dfcd841, PR 36, 38 e 39) dato a Lorenzo il 22/12; dopo l'installazione, prova in due dal Mac mini e dal MacBook Air.

## Consegna 2026-12-22 (thread «Aggiungere il lavoro dal vivo insieme») · UNITA
- Stato: passo 4 su `main`: PR 36 unita il 22/12 su «unisci» di Lorenzo (commit 965639f). `go test ./...` verde con Chromium (`FOTOZINE_CHROME=… FOTOZINE_REQUIRE_BROWSER=1`), `go vet` pulito.
- Nasce da: Lorenzo, 22/12, «Ok procediamo con quello che ci manca»; scelte nel thread: «1. a» (la foto si vede muovere mentre la si trascina), «2. a» (un testo in scrittura non si sposta né si toglie).
- Checklist:
  - [x] `live.go`: chi è aperto su quale numero, colori, testo tenuto; rotte GET e POST `/api/numero/{id}/dal-vivo` (Server-Sent Events e richieste normali, decisione 49)
  - [x] `desk.go`: ogni gesto salvato arriva alle altre finestre; 409 se l'oggetto è tenuto da un'altra; `app.go`: quante persone nell'elenco dei numeri, avviso di numero eliminato o cambiato
  - [x] `web/live.js` e `web/desk.js`: presenze, cursori, trascinamento dal vivo, testo tenuto, ricollegamento con il conto dei gesti persi
  - [x] Prove: `live_test.go`, prove a due finestre in `test/desk.e2e.mjs` (criteri 11 e 13, decisioni 37, 47, 48)
  - [x] Revisione in contesto pulito: 4 casi in cui un gesto si perdeva in silenzio, corretti e coperti da prove (le correzioni non hanno avuto un secondo giro: «non rivisto»)
  - [x] Decisioni 47-49, SPEC 7 e 10
- Scorciatoie: tre colori per le persone, dal quarto si ripetono; la presenza sta in memoria del server (un riavvio la rifà da sola); il nome nel cartellino «sta scrivendo» si accorcia a 20 lettere.
- Già verificato: `node --test test/deskmath.test.mjs` ha 1 prova che fallisce (`color: undefined`) anche su `main`: non è di questa PR.
- Da verificare sul server vero: che il tunnel non trattenga gli eventi (i cursori devono muoversi subito), e Safari con due computer. Non provati Firefox e Safari.
- Al deploy: FrameClub porta FotoZine in `server/club/compose.yaml` da 48d64c6 a 965639f o dopo (nessuna impostazione nuova, nessuna migrazione).
- Prossimo passo: messaggio per FrameClub tecnico dato a Lorenzo il 22/12; dopo l'installazione, prova in due dal Mac mini e dal MacBook Air.

## Consegna 2026-12-20 (thread «Cornice FrameClub») · RAMO `claude/cornice-frameclub`, senza PR
- Stato: FotoZine si può aprire nella cornice della Home. `go test ./...` verde (prove nuove in `cornice_test.go`).
- Impostazione nuova di `fotozine serve`: `FOTOZINE_CORNICE` (facoltativa): origine https senza percorso della Home, es. `https://home.frameclubfirenze.org`. Vuota = come prima (`frame-ancestors 'none'`); piena = `frame-ancestors 'self' <origine>` nelle pagine e in Esporta. Un valore sbagliato ferma l'avvio.
- Accesso dentro la cornice: `/accesso` con `Sec-Fetch-Dest: iframe` dà una pagina con il pulsante «Entra con FrameClub», che apre `/accesso?finestra=1` in una finestrella; al ritorno la finestrella avvisa la cornice (`BroadcastChannel`) e si chiude, la cornice ricarica `/`. File: `web/cornice.js`, `web/finestra.js`.
- Non fatto: FotoZine non ha un collegamento «torna a FrameClub», quindi non c'era nulla da nascondere nella cornice. Non provato in un browser vero con la Home e Pocket ID.

## Consegna 2026-12-15 (thread «Aggiungere l'eliminazione di un numero») · CHIUSA
- Stato: PR 33 unita il 15/12 su «unisci» di Lorenzo (commit 80fd055). `go test ./...` verde con Chromium (`FOTOZINE_CHROME=… FOTOZINE_REQUIRE_BROWSER=1`).
- Nasce da: Lorenzo sul Dell, 15/12: «non posso eliminare una zine fatta» (messaggio da FrameClub tecnico)
- Checklist:
  - [x] `app.go` `deleteIssue` (GET chiede, POST con `confirm=1` cancella in una transazione: export_file, tray, issue_album, object, spread, desk_rev, issue), rotta `/numero/{id}/elimina`; chi può: `issueFor` (gruppo: tutti i membri; personale: solo `owner`, gli altri 404)
  - [x] Scheda del numero: «Elimina» accanto ad «Apri» (`web/app.html`, la scheda non è più un solo link), dialogo `#elimina` riempito da `web/app.js`; senza script la stessa domanda come pagina
  - [x] Parole in italiano e inglese (`delete.*`); scrivania: «Numero non trovato» ora ha il pulsante «Torna ai numeri» (`showGone` in `web/desk.js`)
  - [x] Prova `TestDeleteIssue` (gruppo cancellato da un altro, personale protetto, album e PDF intatti, 404 dopo); schede viste a 1280, 390 e 360
  - [x] SPEC 3 e criterio 25, Fuori dalla 0.1, decisione 46
  - [x] Revisione in contesto pulito (tre revisori, un verificatore): corretti gli id che si riusavano dopo l'eliminazione (tabella `issue_gone`: un numero nuovo non prende l'id di uno eliminato, così una pagina rimasta aperta non agisce sul numero sbagliato), il doppio invio, il nome nascosto dei pulsanti che allargava la pagina con nomi lunghi senza spazi, e tre prove mancanti (numero personale, inglese, errore a metà)
- Scorciatoie: nessun «Annulla» (si cancella davvero; un cestino resta fuori dalla 0.1); nessun avviso «numero eliminato» dopo la cancellazione; un PDF in corso di esportazione mentre il numero sparisce dà errore e lascia il file nella cartella «Fanzine».
- Già verificato: `node --test test/deskmath.test.mjs` ha 1 prova che fallisce (`inverse: create, remove and edit…`, `color: undefined`) anche su `main` b4423bd: non è di questa PR.
- Al deploy: FrameClub porta FotoZine in `server/club/compose.yaml` a 80fd055 o dopo. Il database esistente prende da solo la tabella `issue_gone` (nessuna migrazione).
- Prossimo passo: dopo l'«unisci», il passo 4 (lavoro dal vivo); restano aperte la «riga libera» del colophon e il ritorno alla pagina di prima dopo il login.

## Consegna 2026-12-15 (thread «Aggiungere testo bianco e Titolo 500») · CHIUSA
- Stato: PR 31 unita il 15/12 su «unisci» di Lorenzo (commit 36bced1). `go test ./...` verde (scrivania nel browser, PDF in Chromium).
- Nasce da: le «proposte» della SPEC 6 (testo bianco, Titolo 500, misure) accettate da Lorenzo il 15/12 («si e si», «metti dimensione libera e preset da te consigliati», «vai»)
- Checklist:
  - [x] Decisione 45 (`docs/INTENZIONI.md`) e SPEC 6, criterio 9 aggiornati
  - [x] Caratteri: `Newsreader-30-500.woff2` e `InstrumentSans-500.woff2` (istanze fisse a peso 500 dalle sorgenti variabili di Google Fonts, stessi caratteri latini degli altri); `Newsreader-30.woff2` a 400 tolto
  - [x] Dati: `object.color` ('black' o 'white'), `size` da 7 a 120 (`store.go`); `desk.go` valida e salva, i modelli scrivono nero
  - [x] Pagina e PDF (`web/page.js|css`): da `TITLE_PT` = 20 pt classe `title` (peso 500, Newsreader a ottica 30), classe `white`
  - [x] Scrivania: campo «Misura libera» in pt con i tre preset, bottoni Nero/Bianco, parole in italiano e inglese
  - [x] Prove: `TestTextColour` (testo bianco più chiaro del nero nel PDF, testo selezionabile), prova 9 e «suggerimenti» della scrivania nel browser, casi in `desk_test.go`
- Dati: il vincolo sulle misure cambia, un database di prova fatto prima va rifatto (nessuno è in uso).
- Scorciatoie: il peso non si sceglie (da 20 pt in su è 500); fra 11 e 20 pt Newsreader resta a ottica 11; il colofone resta nero; i nomi interni dei due file a 500 dicono ancora «Regular» (i file sono giusti, cambia solo l'etichetta).
- Prossimo passo: dopo l'unione, il passo 4 (lavoro dal vivo); restano aperte la «riga libera» del colophon e il ritorno alla pagina di prima dopo il login.

## Consegna 2026-12-15 (thread «Adeguare FotoZine all'album.json di FrameClub») · CHIUSA
- Stato: PR 28 unita il 15/12 su «unisci tutto» di Lorenzo (commit 4df2503). `go test ./...` verde.
- Nasce da: risposta di FrameClub sull'installazione (contratto in `server/docs/FOTOZINE.md` del repository FrameClub, decisione 44)
- Checklist:
  - [x] `album.go`: `albums.listed` legge `album.json` di un album (rilettura solo se cambia, oltre 8 MB o rotto = nessun elenco); `list` mette autore e cuori sulle foto e le ordina per cuori, poi data, poi nome
  - [x] `colophon.go`: `authorOf` guarda prima `album.json` (colophon, controlli di Esporta, autore a mano bloccato se l'elenco lo dice)
  - [x] Prova `TestAlbumJSON` (ordine, autore, rilettura dopo una correzione, file rotto)
  - [x] Unione (PR 28)
- Non fatto: il numero dei cuori non si vede in Scegli le foto, solo l'ordine; l'`id` di FrameClub non si usa (i file si chiamano già `<id>.<estensione>`).
- Prossimo passo: dopo l'unione, FrameClub aggiorna il commit fisso di FotoZine nel suo `compose.yaml`.

## Consegna 2026-12-15 (thread «Fare l'audit del codice di FotoZine») · CHIUSA
- Stato: PR 25 unita da Claude il 15/12 su «merge e chiudi» di Lorenzo; PR 22, 23, 24 chiuse senza unirle. Era il ramo `claude/project-thread-ourduq`, PR che contiene le PR 22, 23 e 24 unite e i dieci punti dell'audit del 15/12 corretti (rapporto nella cartella del progetto, `fotozine/audit/`). Unirla chiude anche la 22, la 23 e la 24. `go test .` verde con Chromium (`FOTOZINE_CHROME=… FOTOZINE_REQUIRE_BROWSER=1`), `node --test test/deskmath.test.mjs` verde.
- Nasce da: «Fare l'audit del codice di FotoZine»
- Checklist:
  - [x] 1 Unione: 22 e 24 compilano insieme (`photoExt`, `maxPixels` una volta sola), `main.go` con `serve` e `desk`
  - [x] 2 Scrivania: un numero personale di un altro non esiste (`run` in `desk.go`); prova `TestDeskPersonalIssue`
  - [x] 3-4 Nuovo numero: titolo di copertina e colophon a pagina n−1 nascono con `auto = 1`, un modello li lascia; la scrivania mostra il colophon come il PDF e spostarlo non tocca la riga libera
  - [x] 5 Autori a mano: una sola regola (`saveAuthor` in `colophon.go`) per Scegli le foto ed Esporta, una volta per file, mai sopra nome del file o Artist
  - [x] 6 Foto girate: si riducono e poi si girano (prima 1,8 s e 190 MB per una foto da 24 MP)
  - [x] 7 Scrivania in italiano e inglese: parole in `web/i18n/*.json`, `desk-it.js` tolto, conflitti nella lingua della richiesta
  - [x] 8-9 Collegamento: scrivania ed Esporta in `routes()` dietro il login, indirizzi in italiano (`/numero/{id}/scrivania`, `/numero/{id}/esporta`, `/api/numero/{id}/…`), una sola anteprima (`/anteprima`), una sola cartella di file (`/web/`), Scegli le foto porta a Impagina ed Esporta, «Vai alla pagina» apre la doppia giusta (`?spread=&object=`)
  - [x] 10 Sessioni: nel database solo l'impronta sha256 del cookie
  - [x] Revisione in contesto pulito: corretti la regola di sicurezza della pagina che spostava riquadri e guide della scrivania (ora le prove nel browser girano con le stesse intestazioni del server, e falliscono senza la correzione) e l'accesso senza login (le pagine mandano al login, le API dicono 401, la scrivania e Esporta vanno al login quando la sessione scade)
  - [x] Revisione ponytail-review da un sotto-agente senza contesto: un rilievo, corretto (la data di un album per il colophon rileggeva ogni foto a ogni apertura della scrivania: ora usa le date già lette, una sola regola in `albums.date`)
  - [x] Prova del giro intero: `TestWholeRound` (login, numero personale, foto, modello, colophon, Esporta, PDF in Fanzine, nessun altro lo vede)
- Impostazioni nuove di `fotozine serve`: `FOTOZINE_FANZINE` (obbligatoria, la cartella dei PDF), `FOTOZINE_CHROME` (facoltativa, predefinita `chromium`).
- Dati: `object` ha `"by"` e `auto` e c'è `desk_rev` nello schema unico (`store.go`); le aggiunte con `ensureColumn` sono tolte. Un database di prova fatto prima di questa PR va rifatto (nessuno è in uso).
- Scorciatoie dichiarate nuove: il colophon sulla scrivania segue le foto al ricaricamento della pagina, non a ogni gesto. Le anteprime servono ogni foto dentro la cartella degli album (regola della scrivania), anche fuori dagli album del numero.
- Aperto, per Lorenzo: la «riga libera» del colophon (SPEC 6) non si scrive da nessuna parte: né la scrivania né Esporta hanno il campo. Dopo il login si torna a «I tuoi numeri», non alla pagina di prima.
- Da sapere per il server: senza `TZ=Europe/Rome` nel contenitore, nomi dei PDF e «cambiato oggi» usano l'ora UTC.
- Prossimo passo: il passo 4 (lavoro dal vivo).

## Consegna 2026-12-14 (thread «Codice: esporta, colophon e lingue») · IN CORSO
- Stato: ramo `claude/project-thread-xhl7gf`, PR in arrivo, costruita sopra la PR 22 (login): va unita dopo di lei. `go test .` verde (Chromium e pdftotext nel cloud). Parti del passo 5 che non dipendono dalla scrivania, su un numero scritto a mano nel database. Criteri SPEC coperti: 10, 18, 19, 21, 22 (schermata Esporta e messaggi del server), 24 (tempi già della prima fetta).
- Nasce da: «Esportare i primi PDF di FotoZine»
- Checklist:
  - [x] Esporta con i controlli (`checks.go`): foto al limite (150-239 ppi) o rosse (sotto 150), pagine vuote (esclusi retro e pagina 2), testi fuori dal margine sicuro, foto mancanti, foto senza autore; una riga per oggetto, mai bloccante. Servizio in `exportsvc.go`, pagina in `web/esporta.html|css|js` (aspetto di DESIGN.md, mockup 06)
  - [x] PDF A casa e In copisteria separati, scritti prima in una cartella di lavoro e poi collegati in «Fanzine» con `os.Link`: un'esportazione non sostituisce mai un'altra, nemmeno due insieme; scarico dal browser solo dei PDF scritti da quel numero (tabella `export_file`)
  - [x] Colophon (`colophon.go`): «Foto di …» con gli autori delle foto sulle pagine in ordine alfabetico, album con mese e anno della foto più vecchia, riga libera; nella lingua del numero. Autore come la 39 e come il thread login: nome nel file («Anna Rossi 12.jpg»), poi campo Artist, poi a mano (tabella `author`). Letture dei dati della foto: solo `exif.go` (`readTags`) del thread login, il mio `meta.go` è tolto; la data dell'album per il colophon: data di scatto più vecchia, poi il giorno scritto nel nome della cartella, poi la data della cartella; senza cartella niente data
  - [x] Lingue: `i18n.go` e `web/i18n/it.json`, `en.json` (stesse chiavi, un test lo controlla); il thread login ci ha costruito sopra `lang.go` e `web/i18n.js`
  - [x] Foto mancante nel PDF: riquadro grigio con «Foto mancante» e il nome del file (`web/page.js`, `drawObject`: se `o.missing`); la scrivania può usare lo stesso
  - [ ] Collegare al server vero quando c'è (vedi sotto)
- Aggiunte al modello dati condiviso (gli altri due thread non si scontrino): `issue.lang` ('it'|'en'); `object.kind` accetta 'colophon' (il testo è la riga libera in `body`; il resto lo scrive `writeColophons` al disegno o alla stampa); tabelle `author` (file → nome, per tutti i numeri) ed `export_file`; `object.ID`, `issue.ID`, `object.Missing`, `object.Label`. `photoSize()` è estratta da `prepPhotos`; `exporter.exportKinds` fa una sola delle due uscite (`export` le fa entrambe, come prima).
- Per chi collega il server: `exportService{DB, Album, Fanzine, Chrome, Authorize}`, `Routes(mux)` (`/issues/{id}/export`, `/api/issues/{id}/export/{checks,files/..}`, `POST /api/issues/{id}/export` con `{"kind":"home"|"shop"}`, `PUT /api/issues/{id}/authors`) e `staticHandler()` montato su `/web/`. `Authorize` è obbligatorio (nil = panic all'avvio): va con `s.mayView`. I percorsi delle altre schermate (`/issues/{id}/photos`, `/issues/{id}/desk?spread=&object=`) in `ROUTES` di `esporta.js` sono ipotesi. `esporta.js` ha un suo `t()` da sostituire con `fz.t` di `web/i18n.js`. `createIssue` ora scrive `lang` (pickLang). Chi crea un numero deve ancora mettere, alla pagina n−1, un oggetto 'colophon' (x 10, y 20, 128 × 60, serif 9, body vuoto). Le rotte del thread login sono in italiano (`/numero/{id}/foto`): la pagina Esporta andrà su `/numero/{id}/esporta`; `staticHandler()` non serve più, `/web/` c'è già in `routes()`. Unione già fatta con il ramo del thread login (`store.go`, i due JSON dei testi, `orientation`); nel PUT degli autori manca ancora la regola «una volta per file» di `setAuthor`.
- Revisione in contesto pulito (5 revisori, ciascuno con un controllore che cercava di smentirlo), corretto: nome di PDF troppo lungo che bloccava l'esportazione (ora tagliato a 120 byte e un errore se la cartella lo rifiuta), PDF scritti con permessi 0600, album senza cartella che stampava «gennaio 1», foto che non si apre (ora una riga nella lista), nome dell'autore con caratteri invisibili, testo scritto nel campo autore perso a ogni ridisegno, esporta senza attesa annunciata, lingua del browser fissata dal primo accesso, file binario nel repository.
- Già verificato (non rileggere): Chromium del cloud con locale POSIX dà «download» come nome di un file il cui `filename*` ha un trattino lungo (con `LANG=C.UTF-8` il nome è giusto): non è un difetto del server; schermata provata a 1280×800, 1100, 640 (zoom 200 %), con 24 pagine, nomi di 120 caratteri e file di 100 caratteri, in inglese, con movimento ridotto, nessun errore in console.
- Decisioni nuove: nessuna. Proposte aperte (in attesa del sì): (1) nel testo «Il PDF va nella cartella «Fanzine» del gruppo e si scarica anche da qui» ho tolto il nome FrameClub del mockup, perché l'app è pubblica; (2) gli album del colophon sono quelli delle foto messe sulle pagine, finché il numero non porta i suoi album; (3) nella riga «foto senza autore» c'è un campo per scrivere il nome sul posto, perché senza non si saprebbe dove farlo; (4) il nome di un numero non ha un limite di lunghezza nel database: nei nomi dei PDF e nella barra lo taglio a 80 caratteri, meglio un limite in Nuovo numero.
- Prossimo passo: unire la PR 22 e poi questa (Lorenzo scrive «unisci»), poi collegare `exportService` al server e passare le chiavi di `esporta.js` a `fz.t`.

## Consegna 2026-12-14 (thread «Codice: login, numeri e scelta delle foto») · CHIUSA
- Stato: ramo `claude/project-thread-lcup6s`, passo 2 dell'ordine di costruzione (SPEC, sezione 11): login del club, I tuoi numeri, Nuovo numero, Scegli le foto e tavolo. Riparte dal ramo `claude/project-thread-1ox3ys` del thread su Opus (interrotto), di cui ha tenuto il codice dietro le quinte e tolto il file binario `fotozine`. Arrivato su `main` con la PR 23 (che conteneva il ramo); la PR 22 si è chiusa da sola.
- Nasce da: «Costruire login e scelta delle foto di FotoZine» (interrotto)
- Checklist:
  - [x] Pagine in `web/app.html`, `web/app.css`, `web/app.js` (aspetto di DESIGN.md e dei mockup approvati); `go test .` con finto login del club (OIDC con PKCE), criteri 1-4 e 20, e la parte del 21 che sta sul tavolo («Foto mancante»)
  - [x] Autore (39): dal nome del file «Anna Rossi 12.jpg» (così li scrive FrameClub dopo il voto, `home/foto.go` `svelaNomi`), poi dal campo Artist della foto, poi a mano una volta per file (tabella `author`)
  - [x] Lingue: struttura sotto
  - [x] Screenshot a 1280×800 (italiano e inglese), zoom 200 %, 390 px, tastiera, e giro con i dati del caso peggiore (break-ui)
  - [x] Revisione in contesto pulito: cinque revisori (sicurezza, correttezza e dati, aderenza a SPEC e disegno, interfaccia e lingue, prove) e un controllore per ciascuno che cercava di smentire. Corretto: foto che dichiara miliardi di pixel (`maxPixels`, rifiutata), ritorno dal login dopo un riavvio (rifaceva `discover`), riga di log con ritorni a capo, autore scelto a mano riscrivibile da chiunque, data dell'album tirata indietro da uno screenshot senza data di scatto, togliere dal tavolo una foto già tolta da un altro (ora non è un errore), fuoco della tastiera invisibile su pagine/album/foto scelte, fuoco perso dopo ogni clic sulla foto, nomi accessibili di finestre e foto, avviso «apri dal computer» sotto 700 px (SPEC 1, decisione 41). Prove nuove in `review_test.go` (percorsi fuori cartella con file vero, stessa foto in due numeri, sessione scaduta e uscita, flag dei cookie, foto enorme, orientamento, data album) con mutazioni per controllare che falliscano davvero.
  - [ ] «Unisci» di Lorenzo
- Decisioni di Lorenzo su questo passo (14/12): 1a Impagina ed Esporta restano spenti nella barra finché non c'è la scrivania; 2a il nome del numero diventa il titolo in copertina già alla creazione; 3b le lingue dal primo giorno.
- **Lingue (per chi scrive altre pagine).** Una sola struttura, nata nel thread «esporta, colophon e lingue» (`i18n.go`, `web/i18n/it.json`, `en.json`, segnaposto `{nome}`) e completata qui (`lang.go`, `web/i18n.js`).
  - File: `web/i18n/it.json` e `en.json`, chiavi piatte con punto (`issues.title`); stesse chiavi nei due, stessi segnaposto. Un conteggio ha due chiavi, `chiave.one` e `chiave.other`, con `{n}`.
  - Pagine (`web/*.html`): `{{t "chiave"}}`, `{{t "chiave" "nome" "valore"}}`, `{{tn "chiave" n}}`, `{{lang}}`, `{{otherLang}}`. Una serie di pagine per lingua, scelta da `s.page(w, r, code, name, data)`.
  - Go: `tr(lang, "chiave", "nome", "valore")`, `trn(lang, "chiave", n)`, `dateIn`, `dateShortIn`, `changedIn`; la lingua della richiesta è `pickLang(r)`, quella di un numero (colophon, nomi dei PDF) la scegli tu. Errori: `s.fail(w, r, codice, "err.chiave")`, `s.error(w, r, err)`.
  - Browser: `web/i18n.js` dà `await fz.ready; fz.t("chiave", {nome: valore}); fz.n("chiave", n)`; la lingua è `<html lang>`.
  - Menu: `POST /lingua` (campo `lang`) tiene la scelta in un cookie e torna alla pagina di prima; il pulsante sta nel riquadro della persona (`web/app.html`, modello `person`).
  - `TestLanguages` controlla che i due file abbiano le stesse chiavi e segnaposto e che ogni chiave usata in pagine, Go e script esista. Prefissi miei: `common`, `issues`, `new`, `choose`, `author`, `remove`, `out`, `err`, `date`, `changed`, `*_n`, `monthshort`.
- **Dati: cosa ho aggiunto** (per non scontrarci con scrivania ed esporta). Tabelle `issue_album`, `tray` (le foto del tavolo, per numero), `author` (file, name: uguale a quella del thread esporta), `person`, `session`; in `issue` le colonne `owner` (NULL = del gruppo, altrimenti l'`sub` del login), `created_by`, `created_at`, `changed_at`. Ho cambiato `object` solo nel vincolo: nessuna colonna nuova. Alla creazione del numero nascono le doppie e un testo (il nome) sul lato destro della doppia 0, a x 158 y 20 larga 128 mm, Newsreader 30.
- **Per le altre pagine:** `s.who(r)` dà chi è entrato; `s.mayView(r, id)` dice se può vedere il numero (`errNoLogin`, `errNoIssue`: quest'ultimo anche per un numero personale di un altro); `s.issueFor(w, r, me)` fa lo stesso e risponde al browser. Le foto si leggono da `albums` (`list`, `photo`, `valid`, `thumbnail`): `valid(file)` è il solo varco per i percorsi e dice false per una foto sparita (criterio 21).
- **Scorciatoie dichiarate** (commenti `shortcut:` nel codice): niente Annulla per il tavolo; un autore a mano non si cambia più (se serve, va chiesto a chi tiene il server); un nome di file con spazio come «DSC 0012.jpg» si legge come autore; salvare un autore ricarica la pagina (perde la posizione); niente conteggio «N persone ci lavorano ora»; album e pagine di un numero non si cambiano dopo la creazione («Tutto si può cambiare anche dopo» arriva con le impostazioni del numero); «Sta in N pagine» conta gli oggetti foto.
- **Non rivisto / limiti noti:** `exif.go` e `meta.go` (thread esporta) leggono le stesse cose: dopo l'unione della PR di quel thread va tenuto uno solo; `album.go` e `exif.go` possono dare conflitti di unione con quel ramo. Peso di una foto: oltre 300 milioni di pixel è rifiutata.
- Prossimo passo: la scrivania (passo 3) usa `s.who`, `s.issueFor` e `albums`.
## Consegna 2026-12-14 (thread «Codice: scrivania per una persona»)
- Stato: PR 24 unita il 15/12 (ramo `claude/project-thread-0i91y3`): scrivania per una persona (passo 3 della SPEC, sezione 11). `go test .` completo verde (con Chromium: `FOTOZINE_CHROME=… FOTOZINE_REQUIRE_BROWSER=1`), `node --test` verde.
- Nasce da: «Scrivere la specifica di FotoZine 0.1»
- Checklist:
  - [x] Server `desk.go`: rotte `/numero/{id}/scrivania`, `/s/…` (file di `web/`), `/api/numero/{id}`, `/api/numero/{id}/gesto` (un gesto = una transazione: tutto o niente, 409 se un altro ha cambiato l'oggetto), `/api/numero/{id}/modello`, `/anteprima?f=…&n=2000|400`; sottocomando `fotozine desk -db -album -data -listen` (senza login: `who` fisso «Tu»). Contratto in testa a `desk.go`.
  - [x] Pagina `web/desk.js`, `deskmath.js`, `desk-it.js`, `desk.css`, `desk.html`: gesti, calamita (6 px), semaforo, guide di stampa accese, quattro modelli, testi (9/11/30 pt, due caratteri), Annulla (50 gesti, tutto o niente), salvataggio a ogni gesto, striscia con «Finita», ispettore con x, y, larghezza, altezza. Le pagine si disegnano con `drawObject` di `page.js`, lo stesso codice del PDF (40). Ogni cambiamento passa da `apply(changes)`: il lavoro dal vivo (passo 4) lo userà per le modifiche che arrivano dal server.
  - [x] Prove: `desk_test.go` (server), `test/deskmath.test.mjs`, `test/desk.e2e.mjs` + `desk_e2e_test.go` (45 prove nel browser, con confronto schermo-PDF per i criteri 6, 9, 15, 23). Criteri coperti: 5-9, 12, 14, 15, 23.
  - [x] Revisione indipendente in tre (specifica, interfaccia, codice) con verifica: 37 rilievi, tutti corretti tranne quelli sotto; un controllo in contesto pulito ha trovato altri 5, corretti i 3 principali.
  - [ ] Lavoro dal vivo (passo 4): presenze, cursori, «Mi ricollego…», modifiche degli altri; per ora c'è solo un avviso fisso quando il server non risponde.
  - [ ] Prova a mano di Lorenzo davanti alla pagina viva (`go run . desk -db x.db -album <cartella> -data <cartella>`, poi l'indirizzo che stampa).
- Cosa hanno aggiunto al modello dei dati (gli altri thread non si scontrino): colonne `by` e `auto` in `object` (con `ensureColumn`, `store.go` non toccato); tabelle `tray(issue_id, file, added)` (stessa forma di quella del passo 2) e `desk_rev(issue_id, rev)`; `changed_at` scritto come secondi Unix solo se la colonna esiste. Il CHECK di `object.kind` ammette solo `photo` e `text`: per il colophon del passo 5 serve una migrazione; la pagina disegna come testo ogni tipo sconosciuto con `body`.
- Per chi unisce con il passo 2: `main.go` ha il sottocomando `desk` (7 righe); `deskAPI.who` è il gancio del login (il passo 2 lo avvolge con la sessione); le anteprime usano `reducePhoto` di `export.go` (se il passo 2 lo rinomina in `writeReduced`, adeguare `reduceFn` in `desk.go`); i file di Jost in `web/fonts/` sono identici a quelli del passo 2. Le scritte stanno in `web/desk-it.js`: il thread delle lingue aggiunge l'inglese.
- Non fatto, decisioni per Lorenzo: (1) testo bianco: la SPEC dice «nero o bianco» ma serve un campo colore in `store.go` e in `export.go`, di altri thread; (2) il Titolo a 30 pt ha peso 400 e non 500: SPEC e prova guidata dicono cose diverse, e Newsreader-30 è un'istanza a 400; (3) «quando» è cambiato un oggetto non si salva. Limiti noti: le due anteprime (400 e 2000 px) decodificano due volte l'originale; un testo scritto mentre cade la rete può andare perso (c'è l'avviso); solo Chromium provato, niente tocco.
- Già verificato (non rileggere): comportamento di riferimento = `docs/prova-guidata/sorgenti/prova.js`; screenshot degli stati in `fotozine/scrivania/aspetto/` e della pagina viva in `fotozine/scrivania/pagina/` (cartella file del progetto).
- Decisioni nuove: nessuna; scelte di Claude da confermare: clic sul tavolo mette la foto larga 88 mm (orizzontale) o 65 mm (verticale), il trascinamento 70 e 50; i gesti normali non mandano la versione (vale l'ultimo gesto, SPEC 7), solo l'Annulla.
- Prossimo passo: il passo 4 (lavoro dal vivo) in un thread nuovo.

## Consegna 2026-12-14 (thread «Esportare i primi PDF di FotoZine») · CHIUSA
- Stato: ramo `claude/project-thread-jxpafi`, PR 20 aperta con il primo codice (Go 1.26). Un numero scritto a mano nel database (`prova/numero.sql`, 16 pagine) diventa i due PDF; `go test .` lo verifica. La PR aspetta l'«unisci» di Lorenzo.
- Nasce da: «Scrivere la specifica di FotoZine 0.1»
- Checklist:
  - [x] Disegno delle pagine in `web/page.js` e `web/page.css` (servirà anche alla scrivania), Chromium senza finestra stampa `web/export.html` → criteri 16, 17 e 23 della SPEC coperti dai test
  - [x] A casa: facce A4 orizzontali 16|1, 2|15 … 8|9, fronte-retro sul lato corto; il libretto lo compone la pagina stessa, non `pdfcpu booklet` (gira le pagine di un quarto o di mezzo giro e vuole un'altra impostazione della stampante) → da registrare come precisazione della 40
  - [x] In copisteria: 16 pagine 168 × 230 mm (148 × 210 + 3 mm di abbondanza + 7 mm per i segni di taglio), TrimBox e BleedBox scritti da pdfcpu; abbondanza bianca dal lato della piega tranne dove un oggetto la passa
  - [x] Caratteri: istanze fisse di Newsreader (ottica 11 e 30) e Instrument Sans, perché Chromium fa dei caratteri variabili dei Type 3, che le copisterie digeriscono male
  - [x] Prova dei tempi (cloud, 4 processori): TIFF 16 bit da 133 MB ridotto in 1,5 s; 24 pagine, 40 foto da 24 MP e una scansione in 13 s (obiettivo: meno di 2 minuti)
  - [x] Prova dei colori (thread «Provare i colori delle scansioni in FotoZine», PR 21): nessuna scansione libera a 16 bit con profilo trovata online, quindi la master FSA 1a35377 della Library of Congress (pubblico dominio) salvata a 16 bit in Adobe RGB con profilo CC0 (saucecontrol/Compact-ICC-Profiles). Il codice ignorava il profilo: saturazione media 0,34 invece di 0,51. Adesso il profilo (TIFF o JPEG, solo RGB) passa nel JPEG ridotto e Chromium lo scrive nel PDF come ICCBased: scarto dal riferimento 0,9 % (prima 4 %). Test `TestColourProfile` con un ritaglio in `testdata/`. Prima e dopo: `fotozine/prova-colori/prima-e-dopo.jpg` nella cartella file del progetto
  - [ ] Prova di stampa piegata: Lorenzo stampa `/mnt/project-files/fotozine/prima-fetta/` (cartella file del progetto) e dice se le pagine tornano in ordine e allineate
  - [ ] Tempi sul server del gruppo, quando c'è
- Già verificato (non rileggere): scansioni libere cercate il 14/12 → le master TIFF delle diapositive a colori FSA della Library of Congress (es. `tile.loc.gov/storage-services/master/pnp/fsac/1a35000/1a35300/1a35377u.tif`, 200 MB, pubblico dominio) sono a 8 bit senza profilo; il gatto a 16 bit della image-bank di ImageMagick (CC-BY, sunsite2.icm.edu.pl) ha solo la scheda, il file non c'è più; Wikimedia Commons risponde 429 dal cloud; un PDF con molti fogli perde il ritaglio delle foto in Chromium senza `contain: strict` sul foglio (test in `export_test.go`); pdfcpu `booklet` n=2 con A4 fa fogli verticali con le pagine girate di 90°, con A4L le facciate davanti girate di 180°.
- Decisioni nuove: 42 (libretto composto da Chromium, precisa la 40) e 43 (caratteri in istanze fisse), «si alle tue decisioni».
- Proposte aperte (in attesa del sì): in CLAUDE.md «Stack: Go 1.26 + pagine web · Test: `go test .` · Vedere l'app: Playwright nel cloud» e togliere «Fase attuale: specifica e mockup, niente codice» e i «(da scrivere)».
- Prossimo passo: dopo l'«unisci» e la prova di stampa, passo 2 dell'ordine di costruzione (login, Numeri, Nuovo numero, Scegli le foto e tavolo) da un thread nuovo.

## Consegna 2026-12-14 (thread «Scrivere la specifica di FotoZine 0.1»)
- Stato: ramo main, niente codice dell'app. Specifica della 0.1 scritta e chiusa con le decisioni 37-41: la prima tappa (specifica e mockup approvati, decisione 3) è finita.
- Nasce da: «Scrivere il DESIGN.md di FotoZine»
- Checklist:
  - [x] docs/SPEC.md (analisi-intenzioni, passo 6): perimetro, flusso, numero, foto, scrivania, testi, dal vivo, Esporta, accesso, architettura, ordine di costruzione, 24 criteri di accettazione, domande 1-5
  - [x] Rilettura a occhi freschi: un lettore nuovo con i soli file ha capito la SPEC; le sue dieci domande sono diventate precisazioni marcate «proposta» (modelli, Annulla con più oggetti, ispettore con x e y, pagina vuota, abbondanza alla piega, collegamento perso, impostazioni dopo)
  - [x] Risposte di Lorenzo («1. a 2. a 3. a 4. a 5. a») → decisioni 37-41 in docs/INTENZIONI.md; SPEC, Aperte e DESIGN.md allineati
  - [ ] Passo 4, prima fetta di codice (SPEC, sezione 11, con le tre prove): da un thread nuovo, quando Lorenzo dice di partire
- Già verificato (non rileggere): pdfcpu `booklet` n=2 fa A5 su A4 fronte-retro da piegare e spillare (pdfcpu.io/generate/booklet, 14/12); valori della scrivania presi da `docs/prova-guidata/sorgenti/prova.js` (ppi 240/150, testi 9/11/30 pt, margine 10 mm, abbondanza 3 mm, calamita 6 px); caratteri della pagina Newsreader e Instrument Sans; i file degli album di FrameClub, dopo il voto, portano il nome dell'autore (base della domanda 3).
- Decisioni nuove: 37-41 (testo una persona alla volta, foto per data di scatto, autore dal nome del file o dai dati della foto, PDF da Chromium senza finestra più pdfcpu, solo computer). Nella SPEC le altre scelte di Claude sono marcate «proposta».
- Proposte aperte (in attesa del sì): in CLAUDE.md togliere «(da scrivere)» accanto a docs/SPEC.md e docs/PERCORSO.md e aggiungere «Stack: Go + pagine web · Vedere l'app: Playwright nel cloud»; le altre della consegna qui sotto.
- Prossimo passo: la prima fetta di codice da un thread nuovo (fase 3, skill programmare): un numero scritto a mano diventa i due PDF, con le prove del TIFF a 16 bit, dei tempi e della stampa piegata.

## Consegna 2026-12-14 (thread «Scrivere il DESIGN.md di FotoZine»)
- Stato: ramo main, niente codice dell'app. Passo 3 del piano chiuso: aspetto in DESIGN.md, mockup e prova guidata approvati da Lorenzo («ok approvo»).
- Nasce da: «Disegnare i mockup di FotoZine»
- Checklist:
  - [x] DESIGN.md nella radice: Tela con il contrasto di «Mostra» (31, 32), classi e griglia «da regolare»; sidecar `.impeccable/design.json`; PRODUCT.md allineato (PR 14)
  - [x] Mockup nell'aspetto scelto: docs/mockup/aspetto-scelto-2026-12-14/ (`sorgenti/build.py ../index.html`, `pannello.js` per le misure); artefatto https://claude.ai/artifact/GahXVUGDurWhk5K2HCZc6W
  - [x] Nota del Cervello e diario 2026-12 aggiornati da una sessione sul Mac mini (PR 15)
  - [x] Approvazione di Lorenzo → decisioni 33-36: mockup approvati, taglio della 0.1 e Fuori perimetro come proposti, promemoria «Finita», Guide di stampa accese all'apertura
  - [ ] Misure regolate col pulsante «Misure»: Lorenzo non l'ha usato; restano i valori di partenza, «da regolare» in DESIGN.md
  - [ ] docs/SPEC.md e rilettura a occhi freschi (analisi-intenzioni), poi passo 4, prima fetta di codice
- Già verificato (non rileggere): regole della Tela di FrameClub → in DESIGN.md quelle che FotoZine usa; `.L-tela` e `.L-mostra` dei mockup del 14/12 → valori di partenza in DESIGN.md.
- Decisioni nuove: 33-36 in docs/INTENZIONI.md. «ok approvo» letto come sì alle proposte che mockup e prova mostravano (dal vivo nella 0.1, «Finita», Guide accese).
- Proposte aperte (in attesa del sì): in CLAUDE.md togliere «(da scrivere)» accanto a docs/PERCORSO.md e aggiungere «Stack: Go + pagine web · Vedere l'app: Playwright nel cloud»; i rifiuti della Tela (pellicola, carta, oggetti storti) per FotoZine pubblica (Nebbia di INTENZIONI); le proposte dentro la prova guidata (consegna qui sotto).
- Prossimo passo: docs/SPEC.md, da un thread nuovo.

## Consegna 2026-12-14 (thread «Rifare la prova guidata di FotoZine»)
- Stato: ramo main, niente codice dell'app. Prova guidata rifatta e pubblicata; si aspetta il giudizio di Lorenzo.
- Nasce da: «Scrivere il DESIGN.md di FotoZine»
- Checklist:
  - [x] Prova guidata nuova (disegnare-app, direzione-visiva, impeccable) in docs/prova-guidata/: sorgenti in `sorgenti/`, `python3 sorgenti/build.py` scrive `index.html` con `fotozine.css` e `pannello.js` dei mockup nell'aspetto scelto. I cinque passi del PERCORSO.md senza ramo in una finestra sola (1280×800, scalata allo schermo): Numeri, Nuovo numero in una schermata, Scegli le foto, scrivania, Esporta. La scrivania funziona: foto trascinate dal tavolo, spostate e allargate, ritagliate senza deformarle, calamita con linee viola, testi, modelli, semaforo dei ppi, Guide di stampa, striscia delle pagine, una persona dal vivo sulle 4-5, Annulla e tastiera; Esporta calcola che cosa sistemare e mostra i fogli del libretto. Pubblicata sopra https://claude.ai/artifact/V8zWyt5C8nSxjHAU2YHaNQ (versione 1797263978-ca75). Nomi delle persone inventati.
  - [x] Controllo: giro completo in Chromium a 1440×900, dodici catture, nessun errore in console, Jost e Newsreader caricati.
  - [x] Giudizio di Lorenzo sulla prova → buona; mockup approvati (decisione 33)
  - [ ] Dal thread «Scrivere il DESIGN.md di FotoZine»: tre domande (taglio della 0.1, lucchetto, Guide di stampa all'apertura), misure col pulsante «Misure», docs/SPEC.md
- Già verificato (non rileggere): la prova generica dello strumento (`build.py --percorso`) disegna le schermate come moduli, ed è quella che Lorenzo ha bocciato → per FotoZine la prova si costruisce sui mockup veri.
- Decisioni nuove: nessuna. Proposte dentro la prova, da confermare: suggerimento in basso sulla scrivania che dice il gesto dopo; testi a 9, 11 e 30 punti; semaforo verde da 240 ppi, giallo da 150.
- Proposte aperte (in attesa del sì): quelle della consegna qui sotto.
- Prossimo passo: giudizio di Lorenzo sulla prova; le correzioni si fanno nei sorgenti e si ripubblica sopra lo stesso artefatto.

## Consegna 2026-12-14 (thread «Disegnare i mockup di FotoZine»)
- Stato: ramo main, niente codice. Passo 3 del piano: mockup fatti, aspetto scelto (decisione 31: Tela con il contrasto morbido di «Mostra»).
- Nasce da: «Disegnare percorso e mockup di FotoZine»
- Checklist:
  - [x] Giudizi di Lorenzo sulla prova guidata («non mi sento guidato»; «tutte queste impostazioni possono essere fatte in una sola schermata, il core dell'app sarà la libertà») → decisioni 29 (foto e testi liberi già nella 0.1, supera la 26) e 30 (impostazioni in una schermata) in docs/INTENZIONI.md; docs/PERCORSO.md allineato (schermata «Nuovo numero» unica, scrivania libera).
  - [x] PRODUCT.md (riassunto per le skill di grafica, rimanda alle decisioni)
  - [x] Mockup, sei schermate (Numeri, Nuovo numero, Scegli le foto, Scrivania con foto, Scrivania con testo, Esporta) in quattro aspetti: Blu di stampa, Banco scuro, Mostra, Tela di FrameClub. Tavola con la Tela (privata): https://claude.ai/artifact/8R837wmJVHkzvF6GwRchU2; copia e sorgenti in `fotozine/mockup-2026-12-14/` nella cartella file del progetto (`sorgenti/build.py` rifà tutto). Nel repository, pubblico, solo i tre aspetti senza Tela: docs/mockup/aspetto-2026-12-14/index.html. Controllo: screenshot a 1280×800, nessun elemento fuori schermata, caratteri caricati.
  - [x] Aspetto → decisione 31
  - [ ] Ancora da Lorenzo, davanti ai mockup: taglio della 0.1 e Fuori perimetro (24); lucchetto (promemoria «Finita» nella striscia delle pagine, 28); Guide di stampa accese o spente all'apertura
  - [ ] Story map e prova guidata da rifare dal PERCORSO.md nuovo (skill disegnare-app)
  - [ ] DESIGN.md dell'aspetto scelto, poi docs/SPEC.md e rilettura a occhi freschi
  - [ ] Passo 4, prima fetta di codice, solo dopo specifica e mockup approvati
- Già verificato (non rileggere): regole della Tela = `server/docs/frameclub/DESIGN.md` nel repository FrameClub (privato), stessa fonte della cartella sul Mac → valori nella tavola; Lorenzo per FrameClub ha scartato pellicola, provini, matita rossa e carta → nessuno dei tre aspetti nuovi li usa.
- Decisioni nuove: 29, 30, 31 e 32 in docs/INTENZIONI.md
- Proposte aperte (in attesa del sì): in CLAUDE.md togliere «(da scrivere)» accanto a docs/PERCORSO.md.
- Da fare sul Mac mini: aggiornare la nota del Cervello `Progetti/App Fanzine.md` con decisioni 24-30, percorso e mockup (da questo thread non c'era la cartella).
- Prossimo passo, da un thread nuovo: DESIGN.md della Tela per FotoZine con il contrasto di «Mostra» (valori di partenza: `.L-tela` e `.L-mostra` in `sorgenti/looks.css` dei mockup; skill direzione-visiva e impeccable), mockup rifatti in quell'aspetto, poi prova guidata dal PERCORSO.md nuovo. Il DESIGN.md va nel repository (decisione 32, CLAUDE.md già aggiornato); fonte delle regole: `server/docs/frameclub/DESIGN.md` nel repository FrameClub, senza le parti solo di FrameClub.

## Consegna 2026-12-14 (thread «Disegnare percorso e mockup di FotoZine»)
- Stato: ramo main, niente codice. Passo 3 del piano: percorso scritto, mockup da fare.
- Nasce da: «Registrare le risposte della lettura critica»
- Checklist:
  - [x] docs/PERCORSO.md (skill disegnare-app): 12 passi da «Entra con il login del club» a «In copisteria», 7 schermate, 15 decisioni citate; story map con zero avvisi. Story map e prova guidata pubblicate come artefatti privati: https://claude.ai/artifact/JtpsAWvLaxQRgLeCkywXsB e https://claude.ai/artifact/V8zWyt5C8nSxjHAU2YHaNQ (si rifanno con `python3 strumento-disegno-app/sorgenti/build.py --percorso docs/PERCORSO.md`)
  - [~] Parere di Lorenzo sul percorso. Prima prova guidata: «non mi sento guidato, e quelle spunte che vgliono dire?» → schermate rifatte come domande, una per schermata, con due righe che dicono che cosa fare (PR 10). Si aspetta il suo giudizio sulla versione nuova; restano le sette righe «aperto».
  - [ ] Passo 3, mockup in quattro proposte d'aspetto (decisione 13), dalle schermate del percorso. Devono mostrare: testo libero accanto alle foto nelle caselle e come si guida (27), lucchetto sì o no (28), interruttore «Guide di stampa». Davanti ai mockup Lorenzo giudica taglio e Fuori perimetro (24). Regole della Tela sul Mac mini in `App FotoZine/da-frameclub-tecnico/tela/`.
  - [ ] docs/SPEC.md e rilettura a occhi freschi, dopo i mockup
  - [ ] Passo 4, prima fetta di codice, solo dopo specifica e mockup approvati
- Già verificato (non rileggere): decisioni 1-28 e Aperte di docs/INTENZIONI.md → tutte riportate nel percorso; risposte dell'intervista (memoria del progetto) → righe «dici».
- Decisioni nuove: nessuna. Nel percorso sono proposte, non decisioni: ordine delle foto senza cuori, controllo prima di esportare, Guide di stampa, misura minima del testo.
- Proposte aperte (in attesa del sì): in CLAUDE.md togliere «(da scrivere)» accanto a docs/PERCORSO.md.
- Prossimo passo: mockup, da un thread nuovo (questo si chiude per contesto): skill direzione-visiva, impeccable, frontend-design, partendo dalle schermate di docs/PERCORSO.md.

## Consegna 2026-12-14 (thread «Registrare le risposte della lettura critica»)
- Stato: ramo main, niente codice. Passo 2 del piano: risposte di Lorenzo alla lettura critica registrate.
- Nasce da: «Lettura critica di FotoZine»
- Checklist:
  - [x] Risposte alle cinque domande → decisioni 24-28 in docs/INTENZIONI.md, con Destinazione (taglio a versioni proposto), Alternative scartate, Aperte, Nebbia e Fuori perimetro aggiornati
  - [ ] docs/PERCORSO.md e story map (disegnare-app; risposte dell'intervista nella memoria del progetto), poi docs/SPEC.md e rilettura a occhi freschi
  - [ ] Passo 3, mockup in quattro proposte d'aspetto (decisione 13). Devono mostrare anche: testo libero accanto alle foto nelle caselle e come si guida (27), lucchetto sì o no (28), «Guide di stampa». Davanti ai mockup Lorenzo giudica taglio e Fuori perimetro (24).
  - [ ] Passo 4, prima fetta di codice, solo dopo specifica e mockup approvati
- Già verificato (non rileggere): lettura critica `fotozine/lettura-critica-2026-12-14.md` nella cartella file del progetto → tutto ciò che serve è ora in docs/INTENZIONI.md (decisioni, taglio, Aperte); riaprirla solo per un dettaglio o per le fonti.
- Decisioni nuove: 24-28 in docs/INTENZIONI.md
- Proposte aperte (in attesa del sì): architettura del lavoro dal vivo e motore dei PDF (Aperte di docs/INTENZIONI.md); si confermano con la specifica.
- Prossimo passo: docs/PERCORSO.md, da un thread nuovo (questo si chiude per contesto): skill disegnare-app, partendo da questa consegna, da docs/INTENZIONI.md e dalle risposte dell'intervista nella memoria del progetto.

## Consegna 2026-12-14 (thread «Lettura critica di FotoZine»)
- Stato: ramo main, niente codice. Passo 2 del piano, lettura critica fatta; si aspettano le risposte di Lorenzo.
- Nasce da: «Pianificare i primi passi dell'app»
- Checklist:
  - [x] Lettura critica (analisi-intenzioni, percorso A, punto 2) → `fotozine/lettura-critica-2026-12-14.md` nella cartella file del progetto «App Fanzine» (privata: cita server e materiale di FrameClub). Dentro: parole elastiche, ciò che manca, architettura del lavoro dal vivo, taglio a versioni, cinque domande, nebbia.
  - [~] Risposte di Lorenzo alle cinque domande (destinazione e taglio; foto dalla cartella degli album finché FrameClub non ha cuori ed elenco; modelli a caselle o foto libere; testi; curatore del numero) → da registrare come decisioni 24 e seguenti, con Destinazione, Alternative scartate, Fuori perimetro e Nebbia di docs/INTENZIONI.md.
  - [ ] docs/PERCORSO.md e story map (disegnare-app; risposte dell'intervista nella memoria del progetto), poi docs/SPEC.md e rilettura a occhi freschi
  - [ ] Passo 3, mockup in quattro proposte d'aspetto (decisione 13)
  - [ ] Passo 4, prima fetta di codice, solo dopo specifica e mockup approvati
- Già verificato (non rileggere): ricerca Gemini del 12/12 e del 14/12, lavagna di Home nel repository FrameClub (stato sul server, avviso alle pagine aperte, Yjs solo per il testo), documentazione di pdfcpu booklet → sintesi nella lettura critica.
- Decisioni nuove: nessuna finché Lorenzo non risponde.
- Proposte aperte (in attesa del sì): le cinque domande e il taglio a versioni della lettura critica; architettura proposta: il server Go tiene il numero, ogni gesto è una richiesta che il server gira subito alle pagine aperte, vince l'ultimo gesto casella per casella, Yjs solo per il testo, PDF dal server con pdfcpu.
- Prossimo passo: registrare le risposte. Se arrivano dopo più di un'ora, da un thread nuovo che parte da qui e dalla lettura critica.

## Consegna 2026-12-14 (thread «Pianificare i primi passi dell'app»)
- Stato: ramo main, niente codice. Piano in quattro passi approvato da Lorenzo: 1 avvio, 2 analisi delle intenzioni, 3 flusso e mockup, 4 prima fetta di codice. Il passo 1 è chiuso, il 2 è a metà.
- Checklist:
  - [x] Passo 1, avvio → repository pubblico, licenza, CLAUDE.md, decisioni 1-13 in docs/INTENZIONI.md
  - [~] Passo 2, analisi delle intenzioni → intervista sul flusso fatta per quattro domande (scelta delle foto, chi lavora, lavoro dal vivo, stampa): decisioni 14-23. Si riprende dalla lettura critica (skill analisi-intenzioni, percorso A, punto 2): una risposta sola con parole elastiche, ciò che manca, la decisione d'architettura, taglio a versioni, al massimo cinque domande con opzioni, nebbia. Le domande dell'intervista non fatte (chi dà l'ok alla stampa, quali testi ci sono, l'ultima cosa che Lorenzo ha impaginato da sé) entrano lì.
  - [ ] Passo 2, docs/PERCORSO.md e story map (skill disegnare-app), poi docs/SPEC.md e rilettura a occhi freschi
  - [ ] Passo 3, mockup delle schermate chiave in quattro proposte d'aspetto, Tela di FrameClub compresa (decisione 13)
  - [ ] Passo 4, prima fetta di codice: foto dentro, un modello di doppia pagina, libretto A4 esportato. Solo dopo specifica e mockup approvati.
- Già verificato (non rileggere): nota di avvio, handoff di FrameClub, confronto degli strumenti, appunti su Doory, regole della Tela, risposta sui cuori → decisioni 1-23, Aperte e Nebbia di docs/INTENZIONI.md. Non ancora lette: le due ricerche sui bisogni dei fotografi (12/12 intera; 14/12 solo l'inizio e la sintesi nella nota di avvio). Servono alla lettura critica e vanno lette a pezzi.
- Decisioni nuove: 1-23 in docs/INTENZIONI.md
- Proposte aperte (in attesa del sì): nessuna
- Rami aperti: nessuno
- Prossimo passo: thread nuovo per la lettura critica. Le sue prime due domande sono già fra le Aperte: come si fa il lavoro dal vivo (decisione 21) e da dove arrivano le foto se FrameClub non c'è o non è pronto.
