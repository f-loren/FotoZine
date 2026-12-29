---
name: FotoZine
description: Impaginare in gruppo la fanzine di un gruppo fotografico; aspetto «Tela», contrasto morbido
# Solo ciò che è di FotoZine. Colori, caratteri, corpi, angoli e pezzi comuni sono quelli di PindotUI
# (web/pindot/tema.css e pindot.css, aspetto compatto): qui non si ripetono.
colors:
  carta: "#ffffff"
  linea-forte: "#cfcac0"
  contorno-comando: "#857f74"
  guida: "#5856d6"
  guida-testo: "#4644b8"
  avviso-velo: "#f5ead3"
  avviso-testo: "#6d4800"
  semaforo-ok: "#2f9e44"
  semaforo-limite: "#e09b00"
  semaforo-no: "#d92d20"
  persona-1: "#c2410c"
  persona-2: "#6d28d9"
  persona-3: "#0f766e"
  puntini-buio: "#2c2c2e"
typography:
  titolo-pannello:
    fontFamily: "Jost, system-ui, sans-serif"
    fontSize: "17px"
    fontWeight: 500
    lineHeight: 1.3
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
  laterale: "20px"
spacing:
  bordo: "12px"
  margine: "48px"
components:
  campo-scrivania:
    height: "40px"
  pagina-fanzine:
    backgroundColor: "{colors.carta}"
    rounded: "{rounded.pagina}"
---

# Design System: FotoZine

Aspetto scelto da Lorenzo il 14/12/2026 (decisione 31): la **Tela**, la grafica dell'app di FrameClub, con il contrasto più morbido della proposta «Mostra». Dal 25/12/2026 (decisione 58) l'interfaccia è fatta con i pezzi di **PindotUI**, la libreria che porta la Tela, con l'aspetto «compatto»: colori, grigi, caratteri, pulsanti, campi, barra, menu, finestre e avvisi sono i suoi (`web/pindot/`, copia che non si modifica; `docs/PEZZI.md` del repository `f-loren/pindotui`). Le regole di FotoZine stanno qui (decisione 32); le parti che riguardano solo FrameClub restano fuori. Mockup di riferimento: `docs/mockup/aspetto-scelto-2026-12-14/` (sei schermate, sorgenti in `sorgenti/`, rifatte con `python3 build.py ../index.html`).

**Da regolare.** Misure della tabella «Classi» e della griglia sono i valori di partenza: Lorenzo li regola con il pulsante «Misure» sopra i mockup (`pannello.js`); il `tokens.json` che ne esce si porta in `docs/tokens.json` e i numeri cambiati tornano qui.

**Un elenco solo** (decisione 57). I valori che sono solo di FotoZine stanno in `docs/tokens.json` (quelli comuni sono di PindotUI e non si ripetono); `web/tokens.css` ne è la copia in variabili CSS, con i nomi delle classi qui sotto (`--pulsante-altezza`, `--campo-angolo`, ...), e ogni schermata la carica per prima. Si cambia il `tokens.json` e si rigenera il CSS con `genera.py docs/tokens.json --css web/tokens.css`, poi il conto con `misura.py web --token docs/tokens.json` (tutti e due in `f-loren/strumento-disegno-app`). Nei fogli di stile non si scrivono colori a mano; le misure scritte a mano rimaste (pezzi unici e valori fuori scala) si possono solo ridurre: lo controlla `tokens_test.go`. La pagina stampata (`web/page.css`) sta fuori.

## Overview
**Creative North Star: «La tela a luce morbida»**

Una superficie grigio chiaro a puntini su cui stanno appoggiati gli oggetti del lavoro: le pagine della fanzine, le foto, le schede. I comandi galleggiano sopra, in pillole e pannelli chiari con un velo sfocato. Il resto è neutro: un carattere, un inchiostro quasi nero, grigi caldi, un solo giallo per il comando principale. Il colore vivo sta nelle foto.

Fondo, superfici e ombre sono quelli di PindotUI. La pagina della fanzine resta l'oggetto più in vista: è bianca, grande, con la sua ombra, su un fondo appena grigio. I pannelli della scrivania (libreria, ispettore, striscia) tengono le misure di prima.

Fondo scuro (`buio` con puntini `puntini-buio`) solo per guardare in grande: l'anteprima di una doppia pagina alla volta.

Rifiutati da Lorenzo per FrameClub: ogni richiamo alla fotografia a pellicola (pellicola, provino, matita rossa, carta da stampa, stampe storte), oggetti inclinati, nomi simpatici. Con la Tela valgono anche qui; che valgano per un'app pubblica è ancora fra la Nebbia di `docs/INTENZIONI.md` e si conferma con la specifica.

**Key Characteristics:**
- Il fondo a puntini di PindotUI, superfici bianche con ombra morbida, mai bordi spessi.
- Barra, pannelli e striscia delle pagine galleggiano a 12 px dai bordi.
- Un solo giallo, solo per il comando principale.
- Jost in due pesi: quello del testo di PindotUI (350 nella compatta), 500 per ciò che va in risalto.
- Ciò che non si stampa (guide, piega, calamita) è viola.

## Colors
Neutri, un giallo e il rosso degli errori vengono da PindotUI (`--colore-*` di `web/pindot/tema.css`); di FotoZine restano il viola delle guide, gli stati e i colori delle persone. Il colore vivo è delle foto.

### Primary
- **Giallo** (`--colore-giallo`): solo il comando principale della schermata («Crea il numero», «Aggiungi un testo», «Esporta il PDF»).

### Secondary
- **Guida** (#5856d6): tutto ciò che sulla scrivania aiuta ma non va in stampa: abbondanza, margine sicuro, piega, linee della calamita. Per le scritte sulle guide **Guida testo** (#4644b8, 7:1 sulla carta).

### Neutral
- Fondo, superfici, campi, comandi secondari, separatori, inchiostro e testo secondario: PindotUI.
- **Carta** (`--colore-carta`, #ffffff): le pagine della fanzine e i fogli A4 dell'esportazione.
- **Linea forte** (#cfcac0): contorni tratteggiati («Nuovo numero»). **Contorno di un comando** (#857f74, almeno 3:1 sulle superfici): cerchi delle spunte vuote, scelta delle pagine.

### Stati
- **Avviso** (#9a5b00) su **Avviso velo** (#f5ead3) con **Avviso testo** (#6d4800): una cosa da sistemare che non blocca (foto al limite, pagine da riempire).
- **Errore** (#b3261e): un campo sbagliato.
- **Semaforo della risoluzione**: punti `semaforo-ok` (#2f9e44), `semaforo-limite` (#e09b00), `semaforo-no` (#d92d20), sempre con una parola o un numero accanto («180 ppi», «Al limite»): il colore da solo non dice niente.
- **Persone** (`persona-1` #c2410c, `persona-2` #6d28d9, `persona-3` #0f766e, altre da aggiungere con lo stesso peso): cursore e iniziale di chi lavora dal vivo nello stesso numero (decisione 21). Chi usa l'app è sempre `inchiostro` («Tu»).

**The One Yellow Rule.** In una schermata c'è al massimo un comando giallo. Gli altri sono secondari.

**The Purple Guide Rule.** Il viola segna solo ciò che non si stampa. Una cosa viola sulla pagina non uscirà nel PDF.

## Typography
**Jost**, dai file di PindotUI (niente caratteri da servizi esterni). Corpi dell'aspetto compatto: testo 16, secondario 15, didascalia 14. Niente corsivo nell'interfaccia.

I caratteri **dentro la pagina** sono contenuto, non interfaccia: chi impagina li sceglie da un elenco corto (decisione 27; nei mockup un carattere con grazie e uno senza). L'interfaccia non li usa, e loro non usano Jost per forza.

Di FotoZine: **titolo di pannello** (500, 17px: «Foto», «Testo», «Sul tavolo»), **piccolo** (400, 13px: conteggi, aiuti sotto un pannello), **segno** (500, 12px: scritte sulle guide, numeri sulle miniature, mai per frasi), **campo grande** (400, 22px: solo il nome del numero).

## Layout
- **Gradini degli spazi**: 4, 8, 12, 20 (unità 4, gradini ×1 ×2 ×3 ×5); dentro un controllo piccolo è ammesso un passo di 2. In uso ci sono anche 16, 24, 32 e 48 (interno di pannelli e schede, margini).
- **Scrivania** (la schermata di lavoro): barra in alto; libreria delle foto a sinistra larga 230 px (`--griglia-barra`); ispettore a destra largo 268 px; in basso una riga sola alta 56 px, con la striscia delle pagine e, a destra, gli strumenti (Annulla con la sola freccia, Guide di stampa, zoom, Finita); tutti a 12 px dai bordi e fra loro. La doppia pagina prende tutto il posto che resta (decisione 52). I due pannelli si chiudono, e al loro posto resta una pillola che li riapre.
- **Schermate che guidano**: margine ai lati 48 px (`--griglia-margine`), titolo e introduzione in alto, comando principale in basso a destra. Nuovo numero: due colonne, 520 px e il resto, 48 px fra loro. Esporta: il resto e 380 px.
- **Larghezza**: si disegna a 1280 × 800 (un computer portatile). Sotto i 1100 px di larghezza i pannelli della scrivania partono chiusi e se ne apre uno alla volta; sotto gli 800 px stanno sopra la pagina; sotto i 600 × 320 px la scrivania chiede una finestra più grande. Così resta aperta anche con il browser ingrandito al 200%; il telefono non c'è nella 0.1 (`docs/SPEC.md`, sezione 1; decisione 41).

## Elevation & Depth, Shapes, Classi
Ombre, angoli e misure dei pezzi comuni sono di PindotUI (col mouse: pulsante 32, piccolo 28, principale 36, campo 32, anche sulla scrivania; scheda 20; foglio 26). Di FotoZine: angolo della pagina 4 px (solo agli angoli esterni della doppia), pannelli della scrivania 20 px, campo del nome del numero 56 px; i pannelli galleggianti usano la superficie al 90% con sfocatura 20 px, piena con «trasparenza ridotta».

## Components
- **Barra galleggiante** (PindotUI): a sinistra Indietro con il nome del numero (sulla scrivania anche la doppia aperta); al centro Impostazioni, i passi (Scegli le foto · Impagina · Esporta) e il comando che porta avanti; a destra le persone presenti. Se il nome è lungo, i comandi vanno a destra.
- **Comandi**: i `btn` di PindotUI (`pri`, `ib`, `piccolo`, `ampio`, `passo`). Scelta accesa (`aria-pressed`): fondo chiaro e contorno scuro, mai un riempimento nero (decisione 52).
- **Comandi dell'ispettore**: in riga senza fondo, con icona e parola (`comandi` di PindotUI).
- **Foto da scegliere**: le `miniature` di PindotUI in 3:2; la scelta ha contorno e spunta in alto a sinistra, «usata N volte» in basso.
- **Zoom**: in un comando `tasto` meno, la percentuale (100% = grande come sulla carta), più, «Adatta».
- **Opzione grande** (Il gruppo / Solo io, A casa / In copisteria, gli album): scheda con icona su `tasto`, titolo e una riga di spiegazione, spunta tonda in alto a destra; scelta = contorno `inchiostro` da 2 px.
- **Libreria delle foto**: miniature 3:2 in due colonne, con il numero di cuori su un fondo nero al 66%; trascinate sulla pagina dove si vuole.
- **Doppia pagina sulla scrivania**: due pagine `carta` accostate, piega al centro. Con le Guide di stampa: abbondanza 3 mm e margine sicuro tratteggiati, piega a linea piena, scritte `segno` in `guida-testo`.
- **Cosa scelta sulla pagina**: contorno `inchiostro` da 1,5 px e otto maniglie bianche da 9 px. La calamita mostra la linea `guida` e un'etichetta piena («allineata», «agganciato al margine»).
- **Semaforo**: sulla foto una pillola bianca con il punto e i ppi; nell'ispettore una riga su `avviso-velo` che dice che cosa fare.
- **Cursore di un'altra persona**: freccia e iniziale nel colore della persona; la sua iniziale anche sulla doppia pagina nella striscia.
- **Striscia delle pagine**: tutte le doppie pagine come nel libretto, a due a due, con il numero delle pagine accanto; il nome intero («8-9, centrale») nel suggerimento del puntatore; la doppia aperta contornata in `inchiostro`; in un tondo in alto a destra la spunta di «Finita» (niente lucchetto: non blocca niente, decisione 35) o l'avviso.
- **Menu del tasto destro** (56): il menu di PindotUI, con la scorciatoia a destra della riga e i gruppi divisi da un filo; i comandi che ora non si possono fare restano, spenti.
- **Foto in grande** (56): a tutta finestra su fondo scuro `#161617`, la foto intera; in alto il conto e Chiudi, frecce ai lati, sotto autore, data e il comando giallo per il tavolo.
- **Avviso breve**: quello di PindotUI, con la freccia ↶ quando l'azione si può disfare; dura quanto dice la libreria e sta sopra la striscia delle pagine. Il suggerimento della scrivania (di FotoZine) si fa da parte mentre c'è un avviso, e dopo 7 secondi lascia libera la pagina.
- **Menu sotto le iniziali**: il menu di PindotUI con nome, lingua (IT / EN) ed «Esci», uguale in tutte le schermate (decisione 54); si chiude con Esc o cliccando fuori.
- **Cestino**: in fondo a «I tuoi numeri», solo se non è vuoto; una riga per numero con nome, chi e quando, giorni che restano e «Rimetti» (decisione 53).
- **Passaggio fra schermate**: dissolvenza di 160 ms, spenta con il movimento ridotto (decisione 55).

## Do's and Don'ts
### Do:
- **Do** tenere un solo comando giallo per schermata.
- **Do** prendere i pezzi comuni da PindotUI: un pezzo che manca si propone nel suo repository, non si rifà qui.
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
Quello dei pezzi è di PindotUI. Di FotoZine: curva `cubic-bezier(.23,1,.32,1)`; foglio dal basso `cubic-bezier(.32,.72,0,1)` in 400 ms. Schermata nuova: dissolvenza con scala da 0,985 in 300 ms. Pressione 160 ms. Sulla scrivania nessuna animazione mentre si trascina: la foto segue il puntatore, la calamita scatta senza transizione. Con «movimento ridotto» restano solo le dissolvenze.

## Differenze volute dal mockup
Per il resto la fonte è il mockup `docs/mockup/aspetto-scelto-2026-12-14/`.
- Dal 22/12 (decisione 51): contorno dei comandi più scuro, spunta al posto del lucchetto, in Esporta la scelta di dove si stampa prima dell'elenco delle cose da sistemare.
- Dal 22/12 (decisione 52): la scrivania segue `docs/mockup/scrivania-2026-12-22/`.
