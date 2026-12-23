---
name: FotoZine
description: Impaginare in gruppo la fanzine di un gruppo fotografico; aspetto «Tela», contrasto morbido
colors:
  tela: "#eeece7"
  puntini: "#d9d5cc"
  superficie: "#fbfaf7"
  carta: "#ffffff"
  velo: "#f1efea"
  tasto: "#e8e5de"
  linea: "#e2ded5"
  linea-forte: "#cfcac0"
  contorno-comando: "#857f74"
  inchiostro: "#1c1b19"
  grigio-caldo: "#5d5952"
  giallo: "#ffd60a"
  giallo-sopra: "#ffdf3d"
  guida: "#5856d6"
  guida-testo: "#4644b8"
  avviso: "#9a5b00"
  avviso-velo: "#f5ead3"
  avviso-testo: "#6d4800"
  errore: "#b3261e"
  semaforo-ok: "#2f9e44"
  semaforo-limite: "#e09b00"
  semaforo-no: "#d92d20"
  persona-1: "#c2410c"
  persona-2: "#6d28d9"
  persona-3: "#0f766e"
  buio: "#161617"
  puntini-buio: "#2c2c2e"
typography:
  titolo-schermata:
    fontFamily: "Jost, system-ui, sans-serif"
    fontSize: "30px"
    fontWeight: 500
    lineHeight: 1.15
  titolo:
    fontFamily: "Jost, system-ui, sans-serif"
    fontSize: "19px"
    fontWeight: 500
    lineHeight: 1.2
  titolo-pannello:
    fontFamily: "Jost, system-ui, sans-serif"
    fontSize: "17px"
    fontWeight: 500
    lineHeight: 1.3
  introduzione:
    fontFamily: "Jost, system-ui, sans-serif"
    fontSize: "17px"
    fontWeight: 400
    lineHeight: 1.45
  testo:
    fontFamily: "Jost, system-ui, sans-serif"
    fontSize: "15px"
    fontWeight: 400
    lineHeight: 1.4
  comando:
    fontFamily: "Jost, system-ui, sans-serif"
    fontSize: "15px"
    fontWeight: 500
    lineHeight: 1
  comando-grande:
    fontFamily: "Jost, system-ui, sans-serif"
    fontSize: "16px"
    fontWeight: 500
    lineHeight: 1
  secondario:
    fontFamily: "Jost, system-ui, sans-serif"
    fontSize: "14px"
    fontWeight: 400
    lineHeight: 1.4
  piccolo:
    fontFamily: "Jost, system-ui, sans-serif"
    fontSize: "13px"
    fontWeight: 400
    lineHeight: 1.3
  segno:
    fontFamily: "Jost, system-ui, sans-serif"
    fontSize: "12px"
    fontWeight: 500
    lineHeight: 1
  campo-grande:
    fontFamily: "Jost, system-ui, sans-serif"
    fontSize: "22px"
    fontWeight: 400
    lineHeight: 1.2
rounded:
  pagina: "4px"
  miniatura: "10px"
  campo: "12px"
  riga: "12px"
  pulsante: "18px"
  pulsante-grande: "22px"
  barra: "23px"
  scheda: "20px"
  pannello: "20px"
  foglio: "26px"
spacing:
  minimo: "4px"
  piccolo: "8px"
  medio: "12px"
  grande: "20px"
  margine: "48px"
components:
  comando-principale:
    backgroundColor: "{colors.giallo}"
    textColor: "{colors.inchiostro}"
    typography: "{typography.comando}"
    rounded: "{rounded.pulsante}"
    height: "36px"
    padding: "0 14px"
  comando-principale-sopra:
    backgroundColor: "{colors.giallo-sopra}"
  comando:
    backgroundColor: "{colors.tasto}"
    textColor: "{colors.inchiostro}"
    typography: "{typography.comando}"
    rounded: "{rounded.pulsante}"
    height: "36px"
    padding: "0 14px"
  scelta:
    backgroundColor: "{colors.tasto}"
    textColor: "{colors.inchiostro}"
    rounded: "{rounded.pulsante}"
    height: "32px"
    padding: "0 12px"
  scelta-attiva:
    backgroundColor: "{colors.inchiostro}"
    textColor: "{colors.superficie}"
  campo:
    backgroundColor: "{colors.velo}"
    textColor: "{colors.inchiostro}"
    rounded: "{rounded.campo}"
    height: "40px"
    padding: "0 12px"
  scheda:
    backgroundColor: "{colors.superficie}"
    rounded: "{rounded.scheda}"
    padding: "16px"
  pannello:
    backgroundColor: "{colors.superficie}"
    rounded: "{rounded.pannello}"
    padding: "16px"
  pagina-fanzine:
    backgroundColor: "{colors.carta}"
    rounded: "{rounded.pagina}"
---

# Design System: FotoZine

Aspetto scelto da Lorenzo il 14/12/2026 (decisione 31): la **Tela**, la grafica dell'app di FrameClub, con il contrasto più morbido della proposta «Mostra». Le regole della Tela che FotoZine usa stanno qui (decisione 32); le parti che riguardano solo FrameClub restano fuori. Mockup di riferimento: `docs/mockup/aspetto-scelto-2026-12-14/` (sei schermate, sorgenti in `sorgenti/`, rifatte con `python3 build.py ../index.html`).

**Da regolare.** Misure della tabella «Classi» e della griglia sono i valori di partenza: Lorenzo li regola con il pulsante «Misure» sopra i mockup (`pannello.js`); il `tokens.json` che ne esce si porta in `docs/tokens.json` e i numeri cambiati tornano qui.

**Un elenco solo** (decisione 57). Colori, ombre, corpi, spazi, classi, durate e livelli stanno in `docs/tokens.json`; `web/tokens.css` ne è la copia in variabili CSS, con i nomi delle classi qui sotto (`--pulsante-altezza`, `--campo-angolo`, ...), e ogni schermata la carica per prima. Si cambia il `tokens.json` e si rigenera il CSS con `genera.py docs/tokens.json --css web/tokens.css`, poi il conto con `misura.py web --token docs/tokens.json` (tutti e due in `f-loren/strumento-disegno-app`). Nei fogli di stile non si scrivono colori a mano; le misure scritte a mano rimaste (pezzi unici e valori fuori scala) si possono solo ridurre: lo controlla `tokens_test.go`. La pagina stampata (`web/page.css`) sta fuori.

## Overview
**Creative North Star: «La tela a luce morbida»**

Una superficie grigio chiaro a puntini su cui stanno appoggiati gli oggetti del lavoro: le pagine della fanzine, le foto, le schede. I comandi galleggiano sopra, in pillole e pannelli chiari con un velo sfocato. Il resto è neutro: un carattere, un inchiostro quasi nero, grigi caldi, un solo giallo per il comando principale. Il colore vivo sta nelle foto.

Il contrasto è più morbido di quello della Tela di FrameClub: il fondo non è bianco ma grigio caldo, le superfici sono quasi bianche e le ombre hanno una punta di bruno. Serve a due cose. Si lavora spesso la sera, e uno schermo meno bianco stanca meno. E la pagina della fanzine, l'unica cosa bianca pura, è l'oggetto più luminoso sullo schermo: si vede come verrà stampata.

Fondo scuro (`buio` con puntini `puntini-buio`) solo per guardare in grande: l'anteprima di una doppia pagina alla volta.

Rifiutati da Lorenzo per FrameClub: ogni richiamo alla fotografia a pellicola (pellicola, provino, matita rossa, carta da stampa, stampe storte), oggetti inclinati, nomi simpatici. Con la Tela valgono anche qui; che valgano per un'app pubblica è ancora fra la Nebbia di `docs/INTENZIONI.md` e si conferma con la specifica.

**Key Characteristics:**
- Tela `#eeece7` con puntini da 1 px ogni 24 px.
- Superfici quasi bianche con ombra morbida, mai bordi spessi.
- Barra, pannelli e striscia delle pagine galleggiano a 12 px dai bordi.
- Un solo giallo, solo per il comando principale.
- Jost in due pesi: 400 per il testo, 500 per ciò che va in risalto.
- Ciò che non si stampa (guide, piega, calamita) è viola.

## Colors
Neutri caldi a basso contrasto, un giallo, un viola per le guide; il colore vivo è delle foto.

### Primary
- **Giallo** (#ffd60a): solo il comando principale della schermata («Crea il numero», «Aggiungi un testo», «Esporta il PDF»), con testo `inchiostro` (12:1). Al passaggio `giallo-sopra` (#ffdf3d).

### Secondary
- **Guida** (#5856d6): tutto ciò che sulla scrivania aiuta ma non va in stampa: abbondanza, margine sicuro, piega, linee della calamita. Per le scritte sulle guide **Guida testo** (#4644b8, 7:1 sulla carta).

### Neutral
- **Tela** (#eeece7) con **Puntini** (#d9d5cc): il fondo di ogni schermata.
- **Superficie** (#fbfaf7): schede, pannelli, pillole della barra (al 90% con sfocatura), campi appoggiati sulla tela.
- **Carta** (#ffffff): solo le pagine della fanzine e i fogli A4 dell'esportazione.
- **Velo** (#f1efea): campi e scelte dentro un pannello o una scheda.
- **Tasto** (#e8e5de): comando secondario, scelta non attiva, icone dentro le opzioni.
- **Linea** (#e2ded5): separatori fra le righe. **Linea forte** (#cfcac0): contorni tratteggiati («Nuovo numero»). **Contorno di un comando** (#857f74, almeno 3:1 sulle superfici): filo dei campi, cerchi delle spunte vuote, scelta delle pagine, interruttore spento. Senza, il comando non si distingue dal fondo (WCAG 2.2, 1.4.11).
- **Inchiostro** (#1c1b19): testo, contorno della cosa scelta, scelta attiva (14,6:1 sulla tela).
- **Grigio caldo** (#5d5952): testo secondario (5,9:1 sulla tela, 5,5:1 sul tasto).

### Stati
- **Avviso** (#9a5b00) su **Avviso velo** (#f5ead3) con **Avviso testo** (#6d4800): una cosa da sistemare che non blocca (foto al limite, pagine da riempire).
- **Errore** (#b3261e): un campo sbagliato.
- **Semaforo della risoluzione**: punti `semaforo-ok` (#2f9e44), `semaforo-limite` (#e09b00), `semaforo-no` (#d92d20), sempre con una parola o un numero accanto («180 ppi», «Al limite»): il colore da solo non dice niente.
- **Persone** (`persona-1` #c2410c, `persona-2` #6d28d9, `persona-3` #0f766e, altre da aggiungere con lo stesso peso): cursore e iniziale di chi lavora dal vivo nello stesso numero (decisione 21). Chi usa l'app è sempre `inchiostro` («Tu»).

**The One Yellow Rule.** In una schermata c'è al massimo un comando giallo. Gli altri sono `tasto` o trasparenti.

**The Paper Rule.** Il bianco puro è solo della carta: pagine e fogli. Nessuna superficie dell'interfaccia è #ffffff.

**The Purple Guide Rule.** Il viola segna solo ciò che non si stampa. Una cosa viola sulla pagina non uscirà nel PDF.

## Typography
**Jost** (OFL; nel codice i file `woff2` stanno nel repository, niente caratteri da servizi esterni), poi il carattere del dispositivo. Spaziatura delle lettere 0. Niente corsivo nell'interfaccia.

I caratteri **dentro la pagina** sono contenuto, non interfaccia: chi impagina li sceglie da un elenco corto (decisione 27; nei mockup un carattere con grazie e uno senza). L'interfaccia non li usa, e loro non usano Jost per forza.

### Hierarchy
- **Titolo della schermata** (500, 30px, interlinea 1,15): solo nelle schermate che guidano (Numeri, Nuovo numero, Esporta).
- **Titolo** (500, 19px): nome nella barra, nome di un numero o di un'opzione grande.
- **Titolo di pannello** (500, 17px): «Foto», «Testo», «Sul tavolo, 20 foto».
- **Introduzione** (400, 17px, interlinea 1,45, misura massima 68 caratteri): le due righe sotto il titolo che dicono che cosa fare.
- **Testo** (400, 15px, interlinea 1,4): corpo di base. **Comando** (500, 15px); **comando grande** (500, 16px) solo nel pulsante grande.
- **Secondario** (400, 14px): note, etichette dei campi, righe di stato.
- **Piccolo** (400, 13px): conteggi, nomi dei modelli, aiuti sotto un pannello.
- **Segno** (500, 12px): scritte sulle guide, «allineata», numeri sulle miniature, iniziali. Mai per frasi.
- **Campo grande** (400, 22px): solo il nome del numero.

## Layout
- **Gradini degli spazi**: 4, 8, 12, 20 (unità 4, gradini ×1 ×2 ×3 ×5); dentro un controllo piccolo è ammesso un passo di 2. In uso ci sono anche 16, 24, 32 e 48 (interno di pannelli e schede, margini).
- **Scrivania** (la schermata di lavoro): barra in alto; libreria delle foto a sinistra larga 230 px (`--griglia-barra`); ispettore a destra largo 268 px; in basso una riga sola alta 56 px, con la striscia delle pagine e, a destra, gli strumenti (Annulla con la sola freccia, Guide di stampa, zoom, Finita); tutti a 12 px dai bordi e fra loro. La doppia pagina prende tutto il posto che resta (decisione 52). I due pannelli si chiudono, e al loro posto resta una pillola che li riapre.
- **Schermate che guidano**: margine ai lati 48 px (`--griglia-margine`), titolo e introduzione in alto, comando principale in basso a destra. Nuovo numero: due colonne, 520 px e il resto, 48 px fra loro. Esporta: il resto e 380 px.
- **Larghezza**: si disegna a 1280 × 800 (un computer portatile). Sotto i 1100 px di larghezza i pannelli della scrivania partono chiusi e se ne apre uno alla volta; sotto gli 800 px stanno sopra la pagina; sotto i 600 × 320 px la scrivania chiede una finestra più grande. Così resta aperta anche con il browser ingrandito al 200%; il telefono non c'è nella 0.1 (`docs/SPEC.md`, sezione 1; decisione 41).

## Elevation & Depth
Tre livelli, sempre ombre morbide spostate in basso, con una punta di bruno (`rgba(40,30,20,…)`) invece del nero.
- **Appoggiato** (`0 0 0 1px rgba(40,30,20,.05), 0 1px 2px rgba(40,30,20,.05), 0 8px 24px rgba(40,30,20,.07)`): schede, pagine, opzioni.
- **Galleggiante** (`0 0 0 1px rgba(40,30,20,.06), 0 2px 8px rgba(40,30,20,.07), 0 12px 32px rgba(40,30,20,.09)`): pillole della barra, pannelli, striscia delle pagine; con superficie al 90% e sfocatura 20 px. Con «trasparenza ridotta» diventano piene.
- **Foglio**: galleggiante più `0 30px 80px rgba(40,30,20,.18)`, sopra un velo nero al 18%.

## Shapes
Angoli: pagina 4 px (solo agli angoli esterni della doppia pagina), miniatura di una foto 10 px, campo e riga 12 px, scheda e pannello 20 px, foglio 26 px, comandi a pillola (metà dell'altezza). Un oggetto dentro un altro ha l'angolo più piccolo del contenitore.

## Classi
Da regolare (vedi in cima). Nel codice: `--<classe>-<misura>`.

| Classe | Altezza | Corpo | Angolo | Spazio interno |
|---|---|---|---|---|
| Pulsante (comando) | 36 | 15/500 | 18 | 0 14 |
| Pulsante grande (comando principale di una schermata che guida) | 44 | 16/500 | 22 | 0 20 |
| Tondo (Indietro) | 34 | — | metà | — |
| Scelta (filtri, passi del numero) | 32 | 14 | metà | 0 12 |
| Etichetta («Finita», avvisi sulle pagine) | 24 | 13/500 | metà | 0 8 |
| Campo (sulla scrivania; fuori è 44, decisione 55) | 40 | 15 | 12 | 0 12 |
| Campo grande (nome del numero) | 56 | 22 | 12 | 0 16 |
| Riga di elenco | 56 | 15 | 12 | 0 16 |
| Scheda, opzione | — | 15 | 20 | 16 |
| Pannello galleggiante | — | — | 20 | 16-20 |
| Pillola della barra | 46 | 19/500 | metà | 0 6 |
| Foglio | — | — | 26 | 22 |
| Miniatura di una foto | — | 12/500 | 10 | — |
| Pagina della fanzine | A5, 148:210 | — | 4 | — |

## Components
- **Barra galleggiante**: a sinistra una pillola con Indietro (tondo da 34 px) e il nome del numero; al centro i passi del numero (Scegli le foto · Impagina · Esporta) in una pillola, il passo in corso su `velo` con il numero in un tondo nero, quelli fatti con la spunta; a destra le persone presenti e il comando che porta avanti.
- **Comandi**: principale giallo, secondario `tasto`, in una riga trasparente col testo `inchiostro`. Pressione al 97%, disattivato al 40%.
- **Scelta accesa** (carattere, misura e colore di un testo, Guide di stampa, Finita): fondo `carta` e contorno `inchiostro` da 1,5 px, mai un riempimento nero (decisione 52).
- **Zoom**: in un comando `tasto` meno, la percentuale (100% = grande come sulla carta), più, «Adatta».
- **Opzione grande** (Il gruppo / Solo io, A casa / In copisteria, gli album): scheda con icona su `tasto`, titolo e una riga di spiegazione, spunta tonda in alto a destra; scelta = contorno `inchiostro` da 2 px.
- **Libreria delle foto**: miniature 3:2 in due colonne, con il numero di cuori su un fondo nero al 66%; trascinate sulla pagina dove si vuole.
- **Doppia pagina sulla scrivania**: due pagine `carta` accostate, piega al centro. Con le Guide di stampa: abbondanza 3 mm e margine sicuro tratteggiati, piega a linea piena, scritte `segno` in `guida-testo`.
- **Cosa scelta sulla pagina**: contorno `inchiostro` da 1,5 px e otto maniglie bianche da 9 px. La calamita mostra la linea `guida` e un'etichetta piena («allineata», «agganciato al margine»).
- **Semaforo**: sulla foto una pillola bianca con il punto e i ppi; nell'ispettore una riga su `avviso-velo` che dice che cosa fare.
- **Cursore di un'altra persona**: freccia e iniziale nel colore della persona; la sua iniziale anche sulla doppia pagina nella striscia.
- **Striscia delle pagine**: tutte le doppie pagine come nel libretto, a due a due, con il numero delle pagine accanto; il nome intero («8-9, centrale») nel suggerimento del puntatore; la doppia aperta contornata in `inchiostro`; in un tondo in alto a destra la spunta di «Finita» (niente lucchetto: non blocca niente, decisione 35) o l'avviso.
- **Menu del tasto destro** (56): pannello come i galleggianti, righe con il nome a sinistra e la scorciatoia in piccolo a destra, gruppi divisi da un filo; i comandi che ora non si possono fare restano, spenti. Nessun movimento.
- **Foto in grande** (56): a tutta finestra su fondo scuro `#161617`, la foto intera; in alto il conto e Chiudi, frecce ai lati, sotto autore, data e il comando giallo per il tavolo.
- **Avviso breve**: pillola in basso al centro della pagina, con «Annulla» quando l'azione si può disfare (anche in «I tuoi numeri», dopo «Elimina»: resta 8 secondi, di più se ci si sta sopra). Il suggerimento sta nello stesso posto e dopo 7 secondi lascia libera la pagina.
- **Menu sotto le iniziali**: pannello `carta` con nome, lingua (IT / EN) ed «Esci», uguale in tutte le schermate (decisione 54); si chiude con Esc o cliccando fuori.
- **Cestino**: in fondo a «I tuoi numeri», solo se non è vuoto; una riga per numero con nome, chi e quando, giorni che restano e «Rimetti» (decisione 53).
- **Passaggio fra schermate**: dissolvenza di 160 ms, spenta con il movimento ridotto (decisione 55).

## Do's and Don'ts
### Do:
- **Do** tenere un solo comando giallo per schermata.
- **Do** lasciare il bianco puro alla carta: le superfici sono `superficie` (#fbfaf7).
- **Do** usare per i comandi le parole delle app comuni: «Annulla», «Elimina», «Esporta il PDF», «Anteprima».
- **Do** mettere accanto a ogni punto colorato una parola o un numero.
- **Do** dare a ogni azione che toglie qualcosa un «Annulla» nell'avviso breve.
- **Do** provare ogni schermata a 1280 × 800, con un numero vuoto, con un nome lunghissimo e con 24 pagine.

### Don't:
- **Don't** richiamare la pellicola, il provino, la carta da stampa o la camera oscura, né nell'aspetto né nei nomi.
- **Don't** inclinare oggetti o dare colore alle schede: il colore sta nelle foto.
- **Don't** mettere etichette in maiuscoletto sopra i titoli o numeri di sezione.
- **Don't** usare bordi spessi o una barra colorata su un lato di una scheda.
- **Don't** usare il viola per cose che vanno in stampa, né il giallo per più di un comando.
- **Don't** fare domande una per schermata o moduli lunghi: le scelte stanno in una schermata (decisione 30).

## Movimento
Curva `cubic-bezier(.23,1,.32,1)`; foglio dal basso `cubic-bezier(.32,.72,0,1)` in 400 ms. Schermata nuova: dissolvenza con scala da 0,985 in 300 ms. Pressione 160 ms. Sulla scrivania nessuna animazione mentre si trascina: la foto segue il puntatore, la calamita scatta senza transizione. Con «movimento ridotto» restano solo le dissolvenze.

## Differenze volute dal mockup
Per il resto la fonte è il mockup `docs/mockup/aspetto-scelto-2026-12-14/`.
- Dal 22/12 (decisione 51): contorno dei comandi più scuro, spunta al posto del lucchetto, in Esporta la scelta di dove si stampa prima dell'elenco delle cose da sistemare.
- Dal 22/12 (decisione 52): la scrivania segue `docs/mockup/scrivania-2026-12-22/`.
