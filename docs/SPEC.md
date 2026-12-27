Specifica del 14/12/2026, aggiornata con le decisioni prese dopo (l'ultima che tocca il comportamento è la 56). I numeri fra parentesi sono le decisioni di `docs/INTENZIONI.md`, l'unico registro: qui se ne cita il numero, non il testo. **Proposta** vuol dire scelta fatta da Claude, che vale finché Lorenzo non dice altro.

Altri documenti che questa specifica dà per letti: `docs/PERCORSO.md` (passi e schermate), `DESIGN.md` (aspetto e misure dell'interfaccia), i mockup approvati in `docs/mockup/aspetto-scelto-2026-12-14/` e la prova guidata in `docs/prova-guidata/` (33), che mostra come funziona la scrivania. Dove dicono cose diverse vale quest'ordine: questa specifica, poi la prova guidata, poi i mockup, poi il percorso. Per esempio la schermata «Doppie pagine» del percorso è diventata la striscia delle pagine della scrivania, e le «caselle» del percorso e dei mockup vengono dalla decisione 26, superata dalla 29.

## 1. Obiettivo e perimetro

- **Cosa fa.** Un'app web per fare in gruppo una fanzine fotografica A5 e stamparla come libretto: fogli A4 piegati e spillati a casa, oppure pagine in ordine per la copisteria (23).
- **Destinazione.** La 0.1 deve bastare a fare il primo numero vero di FrameClub, dalle foto al libretto stampato (6, 34).
- **Chi la usa.** I membri di un gruppo fotografico, sul server del gruppo, con il login del club (4). Una installazione serve un gruppo solo (proposta).
- **Carico.** 5-10 persone, pochi numeri all'anno, 8-24 pagine e 12-40 foto per numero, al massimo 3-4 persone insieme sullo stesso numero. Le uniche cose pesanti sono le anteprime degli originali (una volta per foto) e il PDF finale.
- **Dove.** Un computer con un browser recente. Le schermate sono disegnate a 1280 × 800 (`DESIGN.md`, Layout); la scrivania si adatta alla finestra fino a 600 × 320 px, anche quando il browser è ingrandito, e sotto un avviso chiede una finestra più grande (52). Il telefono no: da lì FotoZine dice di aprirla dal computer (41).
- **Fuori dalla 0.1.** Ciò che la Destinazione di INTENZIONI mette nella 0.2, nella 0.3 e «più avanti», e il Fuori perimetro (34). In più, proposte: riordinare le doppie pagine trascinandole; condividere un numero personale con una persona sola (nella 0.1 lo si passa al gruppo intero); ingrandire una foto dentro la sua cornice.

## 2. Flusso

Il percorso intero è in `docs/PERCORSO.md`. In breve:

1. **Numeri.** Si entra con il login del club. Si vedono i numeri del gruppo, ognuno con le pagine e quante persone ci sono dentro ora, e a parte i propri numeri personali (20, 22).
2. **Nuovo numero.** Una schermata sola: nome, pagine, chi ci lavora (il gruppo o solo io), album da cui prendere le foto (15, 30). Si riapre dopo dalla barra come «Impostazioni del numero» (sezione 3, «Impostazioni dopo»).
3. **Scegli le foto.** Le foto degli album scelti, album per album. Un clic mette una foto sul tavolo del numero, un altro la toglie (14, 25).
4. **Impagina.** La scrivania: si trascinano foto e testi dal tavolo sulla doppia pagina, liberi, con guide e calamita (29).
5. **Esporta.** Prima ciò che non va, poi «A casa» o «In copisteria»; il PDF va nella cartella «Fanzine» (18, 23).

La barra in alto porta da un passo all'altro (Scegli le foto · Impagina · Esporta), in qualsiasi ordine.

## 3. Il numero

### Formato
- Pagina A5 verticale, 148 × 210 mm. Doppia pagina 296 × 210 mm, con la piega a 148 mm.
- Pagine: 8, 12, 16, 20 o 24, cioè multipli di 4, perché ogni foglio A4 porta quattro pagine.
- Pagina 1 è la copertina, pagina n il retro. La prima doppia della striscia è «Copertina e retro», come sul foglio esterno: retro a sinistra, copertina a destra. Poi vengono 2-3, 4-5 e così via fino a (n−2)-(n−1). La doppia centrale è quella con le pagine n/2 e n/2+1.
- Intorno a ogni pagina 3 mm di abbondanza; dentro il taglio 10 mm di margine sicuro (mockup, 33).

### Impostazioni dopo
Una schermata sola, «Impostazioni del numero», come «Nuovo numero» (30, 51). Si apre dal pulsante accanto al nome nella barra di Scegli le foto, Impagina ed Esporta, e salvando si torna lì. Si salva tutto o niente, e solo ciò che la persona ha cambiato: una schermata rimasta aperta non riporta indietro quello che un altro ha salvato nel frattempo.
- Il nome si cambia sempre. Il titolo in copertina resta com'è, perché è un testo della pagina.
- **Pagine.** Per ogni 4 pagine in più, due doppie vuote entrano prima della doppia del colophon. Per ogni 4 in meno escono le due doppie prima di quella del colophon, solo se sono vuote; se non lo sono, FotoZine dice quali svuotare. Le foto restano sul tavolo.
- **Chi ci lavora.** Da «Solo io» si passa a «Il gruppo» (come «Passa al gruppo», qui sotto); da «Il gruppo» non si torna indietro.
- **Album.** Se ne aggiungono quando si vuole. Un album con foto già nelle pagine non si toglie: FotoZine dice in quali pagine stanno. Le sue foto solo sul tavolo escono con lui.

### Del gruppo o personale
- Un numero del gruppo lo vedono e lo cambiano tutti i membri, alla pari, e chiunque lo esporta (28).
- Un numero personale lo vede solo chi lo fa (22). Il comando «Passa al gruppo» lo fa diventare del gruppo; non si torna indietro (proposta).
- **Eliminare un numero (53).** Sulla scheda del numero, in «I tuoi numeri», c'è «Elimina». Un numero del gruppo lo elimina chiunque del gruppo; uno personale solo chi lo ha fatto. Non c'è conferma: il numero va nel Cestino e l'avviso in basso offre «Annulla». Il Cestino sta in fondo a «I tuoi numeri», con i giorni che restano e «Rimetti»; lo vede e lo usa chi poteva eliminare il numero. Dopo 30 giorni il numero si cancella davvero; le foto negli album e i PDF già esportati restano. Un numero nel Cestino non si apre e non si esporta, e chi ha la scrivania aperta trova «Numero non trovato» con un modo per tornare all'elenco.

### «Finita»
- Su ogni doppia pagina chiunque mette e toglie «Finita». È un promemoria per il gruppo e non blocca niente (35).

## 4. Le foto

### Da dove arrivano
- Dalla cartella degli album del gruppo, in sola lettura: un album è una sua sottocartella (25). FotoZine non scrive mai in quella cartella e non copia gli originali; tiene solo le anteprime e i dati del numero (17).
- Legge JPEG, PNG e TIFF, anche a 16 bit. Gli altri file li salta senza fermarsi.
- Vede solo la cartella degli album condivisi, mai gli archivi personali dei membri.
- In ogni album FrameClub mette un `album.json` con l'elenco delle foto, l'autore e i cuori (16, 44): `{"foto": [{"id": 123, "file": "123.jpg", "autore": "Anna Rossi", "cuori": 4}]}`. FotoZine lo legge a ogni apertura (lo rilegge solo se è cambiato) e non lo scrive mai. Un album senza `album.json`, o con uno illeggibile, si legge come prima, dalla sola cartella.

### Ordine e autore
- Le foto di un album si vedono in ordine di cuori, dal più votato (14); a pari cuori, e senza `album.json`, per data di scatto, letta dalla foto; se manca, per data del file (38).
- L'autore è chi ha scattato, non chi ha caricato (16). FotoZine lo legge da `album.json`, poi dal nome del file, dove FrameClub lo scriveva prima dell'elenco, poi dal campo autore dei dati della foto; se manca, lo si sceglie a mano, una volta per file, e vale in tutti i numeri (39). Il formato del nome del file lo dice FrameClub. FotoZine non ha l'elenco dei membri: si sceglie fra le persone che sono già entrate in FotoZine, oppure si scrive un nome (proposta).
- La data di un album (per il colophon) è il mese e l'anno della foto più vecchia per data di scatto; se nessuna foto ce l'ha, la data della cartella (proposta).

### Anteprime
- Al primo uso di una foto FotoZine ne fa un'anteprima (lato lungo 2000 px) e una miniatura (400 px), e si segna i pixel veri dell'originale, che servono al semaforo. Se il file cambia (dimensione o data), le rifà (proposta).

### Il tavolo
- È l'insieme delle foto scelte per il numero. Accanto a ogni foto c'è quante volte è usata nelle pagine.
- Togliere dal tavolo una foto già usata: FotoZine dice in quante pagine sta e la toglie anche da lì; Annulla la rimette (proposta).
- In «Scegli le foto» una foto si guarda in grande (56): con la lente sulla miniatura, o con la barra spaziatrice sopra la foto (con la tastiera, sulla foto che ha il fuoco). Le frecce passano alla precedente e alla successiva, un pulsante la mette sul tavolo o la toglie, Esc o spazio chiude. Il clic e Invio continuano a sceglierla.

### Foto che spariscono
- Se un file usato nel numero non è più nella cartella, al suo posto sulla pagina c'è un segnaposto «Foto mancante» con il nome del file, e Esporta lo elenca.

## 5. La scrivania

La disposizione è quella della prova guidata (33), con le misure di `DESIGN.md`: doppia pagina al centro, tavolo e modelli a sinistra, ispettore a destra, striscia delle pagine e strumenti in basso su una riga, una riga di suggerimento che dice il gesto successivo.

### Oggetti sulla pagina
Ci sono tre tipi di oggetti. Posizione e misure sono in millimetri, a partire dall'angolo in alto a sinistra della doppia pagina. Un oggetto può stare a cavallo della piega e arrivare fino al bordo dell'abbondanza.

- **Foto.** Una cornice (x, y, larghezza, altezza) e il punto della foto che sta al centro della cornice. La foto riempie sempre la cornice alla misura più piccola che la copre tutta: non si deforma mai e, se la cornice ha proporzioni diverse, si ritaglia (29, Fuori perimetro). Con un doppio clic, o con Invio sulla foto già scelta, si sposta la foto dentro la cornice, trascinandola o con le frecce; nell'ispettore quattro pulsanti la spostano di 2 mm per volta (51). Esc finisce. «Porta al vivo» allarga la cornice fino all'abbondanza della sua pagina; «Rimetti la foto intera» riporta la cornice alle proporzioni della foto.
- **Testo.** x, y, larghezza (l'altezza segue il testo), carattere, misura, colore e il testo stesso (sezione 6).
- **Colophon.** Un testo che FotoZine scrive da sola (sezione 6).

L'ultimo oggetto messo sta sopra gli altri; «Porta sopra» e «Porta sotto» mettono la scelta sopra o sotto tutto il resto (56).

L'ispettore mostra posizione e misure dell'oggetto scelto (x, y, larghezza, altezza) in millimetri con un decimale, e si possono scrivere (proposta: il mockup mostra larghezza e altezza).

### Vista (52)
- La doppia pagina riempie lo spazio della scrivania. Lo zoom va da 25% a 400%, dove 100% è la misura sulla carta: pulsanti in basso, ⌘ con +, − e 0 (tutta la doppia), pizzico sul trackpad attorno al puntatore. Ingrandita si scorre, o si trascina tenendo premuta la barra spaziatrice. Ognuno ha la sua vista: gli altri non la vedono cambiare e non si salva.
- Un testo che a schermo sarebbe più piccolo di 17 px si scrive da vicino: la vista si avvicina da sola e alla fine torna dov'era, salvo che intanto non sia stata cambiata a mano.
- I pannelli di sinistra e di destra si chiudono e si riaprono; sotto i 1100 px di larghezza partono chiusi e se ne apre uno alla volta.

### Gesti
Come nella prova guidata:
- una foto trascinata dal tavolo cade dove la si lascia, larga 70 mm se orizzontale e 50 mm se verticale;
- clic sceglie, ⇧ o ⌘ aggiunge alla scelta, un rettangolo tirato sul vuoto sceglie più oggetti;
- si sposta trascinando, si allarga dagli angoli e dai lati;
- le frecce spostano di 1 mm, con ⇧ di 10 mm; Canc toglie dalla pagina; ⌘Z annulla il proprio ultimo gesto.

Aggiunti il 23/12 (56). Su Windows e Linux Ctrl al posto di ⌘.
- ⇧⌘Z (anche Ctrl+Y) ripete l'ultimo gesto annullato, con un pulsante accanto ad Annulla. Un gesto nuovo svuota l'elenco da ripetere.
- ⌘D duplica la scelta; ⌘C e ⌘V la copiano e incollano, anche su un'altra doppia pagina. Sulla stessa doppia la copia cade 5 mm più in là, su un'altra nello stesso posto. Il colophon e le foto mancanti non si copiano. Non si incolla una foto che intanto è stata tolta dal tavolo.
- «Sostituisci foto»: il pulsante, poi un clic sulla foto nuova nel tavolo. La cornice resta com'è, la foto nuova sta al centro; Esc lascia quella di prima. Trascinare dal tavolo continua ad aggiungere una foto sopra.
- Il tasto destro (o il tasto menu della tastiera) apre i comandi: sull'oggetto Duplica, Copia, Incolla, sopra, sotto, per una foto Sostituisci, al vivo e foto intera, Togli; sul vuoto, Incolla.
- Pag su e Pag giù passano alla doppia pagina prima e dopo.

### Calamita
- Quando un bordo o il centro di ciò che si sposta arriva a meno di 6 pixel dello schermo da una linea, ci si aggancia. Le linee sono: bordi della pagina, margini sicuri, centro di ogni pagina, piega, bordi e centri degli altri oggetti.
- Mentre aggancia compare una linea viola con una scritta, per esempio «agganciata al margine».
- Queste linee sono la «griglia» della decisione 29: nella 0.1 non c'è un'altra griglia a quadretti, e la calamita è sempre accesa (proposta). Le frecce non agganciano, così si può mettere un oggetto anche a un millimetro da una linea.

### Modelli
Quattro, come nella prova guidata:
- **Una foto con margine:** una foto per pagina, dentro i margini.
- **Una foto al vivo:** a destra una foto fino all'abbondanza, a sinistra una didascalia.
- **Due foto:** a sinistra due foto una sopra l'altra, a destra una foto con margine.
- **Testo:** a sinistra un titolo e un testo, a destra una foto con margine.

Un modello sostituisce ciò che c'è sulla doppia, tranne i testi messi da FotoZine (titolo di copertina e colophon). Prende dal tavolo le foto meno usate; a parità, nell'ordine del tavolo. Se sul tavolo ci sono meno foto dei posti, riempie solo i posti che può. Dopo, tutto si sposta liberamente (29); Annulla riporta la doppia com'era.

### Annulla e salvataggio
- Ogni gesto si salva da solo sul server: non c'è un pulsante Salva, e si riapre dove si era.
- Annulla toglie i propri gesti, mai quelli degli altri, fino agli ultimi 50 della finestra aperta; restano dopo «Mi ricollego…», e ricaricando la pagina si ricomincia (proposta).
- Ripeti rifà ciò che si è annullato, con le stesse regole: se un altro ha cambiato quell'oggetto intanto, non ripete e dice chi (56).
- Un gesto può toccare più oggetti (un modello, più oggetti spostati insieme, una foto tolta dal tavolo e dalle pagine). Si annulla tutto o niente: se un altro ha cambiato anche uno solo di quegli oggetti dopo, FotoZine non annulla e dice chi l'ha cambiato.
- Scrivere un testo diventa un gesto solo quando si esce dal testo.

### Semaforo della risoluzione
- I punti per pollice di una foto sono il più piccolo fra due numeri: i pixel di larghezza dell'originale divisi per i pollici di larghezza a cui la foto è stampata, e lo stesso in altezza (1 pollice = 25,4 mm).
- Verde «Si stampa bene» da 240 ppi in su; giallo «Al limite» da 150 a 239; rosso «Troppo grande per questa foto» sotto 150 (prova guidata, 33).
- Il valore si vede sulla foto scelta e nell'ispettore. Le foto gialle e rosse finiscono nell'elenco di Esporta.

### Guide di stampa
- Accese all'apertura; un interruttore le spegne (36). Mostrano abbondanza, margine sicuro e piega, con le scritte. Non escono mai nel PDF.

### Striscia delle pagine
- Tutte le doppie in fila, con copertina e retro al loro posto, la centrale e il colophon segnati, il segno di «Finita», un avviso dove c'è qualcosa da sistemare e le iniziali di chi c'è. Un clic apre la doppia.

## 6. I testi

- **Caratteri.** Due: Newsreader, con grazie, e Instrument Sans, senza grazie (prova guidata, 27). Tutti e due hanno la licenza OFL: i file stanno nel repository e si incorporano nel PDF.
- **Aspetto del testo.** Nero o bianco, per poter scrivere sopra una foto scura; allineato a sinistra; interlinea 1,3 volte la misura. Da 20 pt in su il testo è un titolo e ha peso 500, sotto i 20 pt 400: il peso non si sceglie (45).
- **Misure.** Tre misure pronte, Didascalia 9 pt, Testo 11 pt e Titolo 30 pt (prova guidata, 33), e un campo per scrivere qualsiasi misura da 7 a 120 pt: sotto i 7 punti stampati non si leggono (45).
- **Dove.** Ovunque sulla pagina; si aggancia come le foto (27). Si scrive con un doppio clic, direttamente sulla pagina.
- **Testi messi da FotoZine.** Alla creazione: il nome del numero come titolo in copertina, il colophon sulla pagina n−1. Si spostano e si cambiano come gli altri.
- **Colophon.** «Foto di» e gli autori delle foto usate nelle pagine, ognuno una volta, in ordine alfabetico; gli album con mese e anno; una riga libera, che si scrive dalla scrivania scegliendo il colophon, fino a 200 caratteri (50). Si aggiorna da solo quando cambiano le foto. È scritto nella lingua di chi ha creato il numero (proposta).

## 7. Lavorare insieme dal vivo

- **Chi c'è.** In alto le iniziali di chi ha aperto il numero; nella striscia, la doppia su cui sta ognuno. Nell'elenco dei numeri, quante persone ci sono ora (21).
- **Cursori.** Sulla stessa doppia si vedono i cursori degli altri, con l'iniziale. Ciò che un altro sta spostando, allargando o ritagliando si vede muovere prima che lo lasci (47).
- **Modifiche.** Ogni gesto arriva agli altri entro un secondo. Se due cambiano lo stesso oggetto, vale l'ultimo gesto arrivato al server (proposta della lettura critica).
- **Due persone sullo stesso testo.** Chi scrive un testo lo tiene finché non esce: gli altri lo vedono cambiare e leggono chi sta scrivendo, ma non ci scrivono nello stesso momento (37). Finché lo tiene, gli altri non lo spostano, non lo ridimensionano e non lo tolgono, e un modello lo lascia dov'è (48). Se chi scrive chiude la finestra o perde il collegamento, il testo si libera, al più tardi dopo 35 secondi.
- **Collegamento perso.** Il server conferma ogni gesto. Se il browser dice che la rete è caduta, o se per 30 secondi non arriva niente dal server, la scrivania mostra «Mi ricollego…» e non accetta gesti finché il collegamento non torna; poi ricarica il numero dal server. I gesti mai confermati non si rifanno da soli: FotoZine dice quanti sono, così nessun gesto va perso senza che lo si sappia (proposta).
- Un numero personale ha la stessa scrivania, senza presenze.

## 8. Esporta

- **In alto la scelta.** «A casa» o «In copisteria», poi ciò che non va: così il comando non sta dopo un elenco lungo (51).
- **Ciò che non va.** Foto gialle e rosse con i loro ppi, pagine vuote, testi che escono dal margine sicuro, foto mancanti, foto senza autore. Una pagina è vuota se non ha nessun oggetto; il retro e la pagina 2, l'interno della copertina, possono restare vuoti senza avviso (proposta). Quando non c'è niente da sistemare, una riga lo dice. Ogni riga ha «Vai alla pagina», che apre la doppia con l'oggetto scelto. L'elenco non blocca: chiunque esporta comunque (28).
- **A casa.** Il libretto su n/4 fogli A4 orizzontali, due pagine A5 per facciata, nell'ordine per piegare e spillare; si stampa fronte-retro voltando sul lato corto. Le pagine sono già al formato finale, senza abbondanza. Con 16 pagine: foglio 1 davanti 16 | 1, dietro 2 | 15; foglio 4 davanti 10 | 7, dietro 8 | 9 (mockup di Esporta).
- **In copisteria.** Le n pagine A5 in ordine, ognuna con 3 mm di abbondanza per lato e i segni di taglio. Dal lato della piega l'abbondanza è bianca, tranne dove un oggetto passa sopra la piega e continua sull'altra pagina (proposta; si controlla con la copisteria alla prima prova di stampa).
- **Dove va.** Nella cartella «Fanzine» (18), e si scarica anche dal browser. Il nome dice numero, tipo, data e ora, per esempio «Numero 1 · Di notte – a casa – 2026-12-14 18.05.pdf»: un'esportazione nuova non cancella le precedenti (proposta).
- **Avviso fisso.** Stampare dal PDF, mai dalla finestra del browser (Fuori perimetro).
- **Foto nel PDF.** Ritagliate alla cornice, ridotte a 300 ppi alla misura di stampa se ne hanno di più, in sRGB (proposta; che file vuole la copisteria è nella Nebbia).

## 9. Accesso e lingue

- **Login.** Quello del club, con OIDC (4): FotoZine non ha account suoi. Nome e iniziali arrivano dal login. Entra chi il login del club fa entrare (proposta).
- **Lingue.** Italiano e inglese dal primo giorno (10). Tutte le scritte dell'interfaccia stanno in due file, uno per lingua. Si parte dalla lingua del browser e si cambia dal menu.

## 10. Architettura

### La scelta che conta: chi tiene il numero

```
 browser A ──┐  gesti, cursori, presenze  ┌── browser B
             └────►  server FotoZine  ◄────┘
                     (Go, un programma solo:
                      decide, salva, rigira)
           ┌──────────┬─────────┴───────┬────────────────┐
        SQLite     anteprime      cartella album    cartella «Fanzine»
       (numeri)   (si rifanno)    (sola lettura)        (PDF)
```

- Il server tiene il numero ed è l'unico che decide (21; proposta della lettura critica). Il numero sta in un database SQLite; il server è scritto in Go (19).
- Ogni gesto è un messaggio piccolo («sposta l'oggetto 12 a x, y»), mandato con una richiesta normale; le altre finestre lo ricevono su una connessione che il server tiene aperta (Server-Sent Events, 49). Il server controlla le regole (pagine a multipli di 4, foto mai deformate, copertina al suo posto), salva, dà all'oggetto una versione nuova e rigira il gesto alle altre finestre aperte sullo stesso numero.
- La versione di ogni oggetto serve all'Annulla per sapere se dopo il proprio gesto ne è arrivato uno di un altro.
- Cursori e presenze passano dal server ma non si salvano; ogni finestra manda il cursore al massimo 10 volte al secondo.
- Il server manda un segnale ogni 10 secondi. Tiene viva la connessione, perché il collegamento al server di FrameClub chiude quelle silenziose dopo 100 secondi, e fa accorgere il browser entro 30 secondi se la connessione è caduta.
- Nel browser le pagine sono disegnate in HTML con misure in millimetri e JavaScript semplice, senza librerie di disegno, come nella prova guidata.
- Perché non tenere tutto il numero in Yjs, come fa Doory: il server non saprebbe più leggerlo da solo, e per il PDF e i controlli servirebbe una copia di Yjs in Go o un programma in un altro linguaggio accanto.

### Come nasce il PDF (40)
- Il server disegna ogni pagina con lo stesso codice della scrivania, in un Chromium senza finestra, alla misura esatta della pagina e senza margini di stampante. Così il testo va a capo sulle stesse parole sullo schermo e sulla carta.
- Le foto gli arrivano già ritagliate e ridotte dal server (sezione 8), anche quando l'originale è un TIFF, che Chromium non legge.
- Il libretto lo compone la pagina di esportazione, due pagine A5 diritte per facciata A4 (42); pdfcpu, una libreria in Go, segna abbondanza e taglio nel PDF della copisteria. I caratteri sono istanze fisse (43).
- Le prove della prima fetta lo confermano; se non regge, le pagine si compongono con una libreria in Go.

### Dati (schizzo: la forma esatta si scrive con il codice)
- **numero:** nome, pagine, lingua, del gruppo o di chi, album scelti, chi l'ha creato e quando.
- **foto del tavolo:** numero, percorso del file nella cartella.
- **autore scelto a mano:** per file, valido in tutti i numeri.
- **doppia:** numero, posizione, «Finita».
- **oggetto:** doppia, tipo, x, y, larghezza, altezza in mm, ordine; per una foto il file e il punto al centro, per un testo testo, carattere, misura e colore; versione, chi l'ha cambiato per ultimo e quando.
- **anteprime:** per file (percorso, dimensione, data) i pixel veri, l'anteprima e la miniatura.

### Installazione
- Un programma Go in un container sul server del gruppo. Si configurano la cartella degli album (sola lettura), la cartella «Fanzine», la cartella dei dati (database e anteprime) e il login del club. Indirizzi e chiavi non entrano mai nel repository.

## 11. Versioni e criteri di accettazione

### Ordine di costruzione della 0.1 (proposta)
1. **Prima fetta** (passo 4 del piano): un numero scritto a mano nel database, con qualche foto vera della cartella, diventa i due PDF. Qui si fanno le tre prove qui sotto e si conferma il motore dei PDF (40).
2. Login, Numeri, Nuovo numero, Scegli le foto e tavolo.
3. Scrivania per una persona: oggetti, calamita, semaforo, testi, modelli, Annulla, salvataggio.
4. Lavoro dal vivo.
5. Esporta con i controlli, colophon, «Finita», numeri personali, inglese.

### Prove della prima fetta
- Anteprima di un TIFF vero a 16 bit da una scansione: quanto ci mette e se i colori tornano.
- PDF di 24 pagine con 40 foto: quanto ci mette sul server del gruppo.
- Libretto stampato a casa fronte-retro, piegato e spillato: se le pagine tornano in ordine e allineate.

### Criteri di accettazione della 0.1
Ogni criterio è un'azione e ciò che si deve vedere.

1. Senza il login del club FotoZine non mostra niente. Dopo il login c'è «I tuoi numeri», con i numeri del gruppo e, a parte, i propri.
2. Un numero personale di una persona non compare a un'altra, neanche aprendo il suo indirizzo: si legge «Numero non trovato».
3. In Nuovo numero le pagine si scelgono solo fra 8, 12, 16, 20 e 24. Un numero di 16 pagine ha 8 doppie: «Copertina e retro», 2-3, 4-5, 6-7, 8-9 segnata come centrale, 10-11, 12-13, 14-15.
4. Un clic su una foto la mette sul tavolo, un altro la toglie. Una foto messa su due pagine porta scritto «usata 2 volte».
5. Una foto di 1200 × 800 pixel, con la larghezza scritta nell'ispettore a 148 mm, mostra 206 ppi, gialla; a 100 mm mostra 305 ppi, verde. Una foto di 600 × 400 pixel a 148 mm mostra 103 ppi, rossa.
6. Allargando una cornice solo in larghezza, un cerchio fotografato resta un cerchio, sulla pagina e nel PDF.
7. Il bordo sinistro di una foto portato a meno di 6 pixel dal margine sicuro della pagina destra si aggancia, compare la linea viola «agganciata al margine» e l'ispettore dice x = 158,0 mm (148 della piega più 10 di margine). Con una freccia x cambia di 1 mm, con ⇧ e una freccia di 10 mm.
8. Il modello «Due foto» su una doppia, con 20 foto sul tavolo, mette le tre foto meno usate; ⌘Z riporta la doppia com'era.
9. Un testo ha le tre misure pronte 9, 11 e 30 pt, un campo per la misura libera (12,5 pt va bene, 6 e 121 no), il colore nero o bianco e i due caratteri. Da 20 pt in su ha peso 500, sotto 400. Nel PDF il testo si seleziona e si copia e il testo bianco è bianco.
10. Con foto di tre autori nelle pagine, il colophon li nomina tutti e tre, una volta. Tolta l'unica foto di uno, il suo nome sparisce dal colophon.
11. Due persone sulla stessa doppia da due computer: quando la prima sposta una foto, sullo schermo della seconda la foto si sposta subito, senza un'attesa che si veda (il registro del server dice meno di un secondo fra gesto e invio); la seconda vede il cursore della prima con l'iniziale. ⌘Z della seconda annulla solo il gesto della seconda. Se la prima cambia una foto dopo la seconda, ⌘Z della seconda su quella foto non annulla e dice chi l'ha cambiata.
12. Chiuso il browser a metà lavoro e riaperto, la doppia è com'era all'ultimo gesto.
13. Spento il Wi-Fi di un computer, entro 30 secondi compare «Mi ricollego…» e la scrivania non accetta gesti. Intanto dall'altro computer si sposta una foto. Riacceso il Wi-Fi, la foto è spostata anche sul primo e la doppia è uguale sui due computer.
14. Una persona mette «Finita» sulla doppia 4-5; l'altra lo vede nella striscia e lo toglie.
15. All'apertura della scrivania le Guide di stampa sono accese; con l'interruttore spariscono. Nessuno dei due PDF le contiene.
16. Esporta «A casa» con 16 pagine: un PDF di 8 facciate A4 orizzontali (297 × 210 mm); la prima porta le pagine 16 e 1. Stampato fronte-retro voltando sul lato corto, piegato e spillato, si legge da 1 a 16 in ordine.
17. Esporta «In copisteria» con 16 pagine: un PDF di 16 pagine; ognuna ha il formato finale 148 × 210 mm, 3 mm di abbondanza per lato e i segni di taglio. Una foto portata al vivo arriva fino al bordo dell'abbondanza.
18. I due PDF compaiono nella cartella «Fanzine» con nome del numero, tipo, data e ora; una seconda esportazione non cancella la prima.
19. In un numero senza altri problemi, con una foto rossa a pagina 7 e la pagina 12 vuota, Esporta mostra due righe, una per pagina; «Vai alla pagina» apre la doppia giusta. Il PDF si esporta lo stesso.
20. Dopo un numero intero, i file della cartella degli album sono identici a prima (stessa impronta SHA-256) e lì non è comparso nessun file nuovo.
21. Rinominato nella cartella un file usato nel numero, la pagina mostra «Foto mancante» e Esporta lo elenca.
22. Con il browser in inglese sono in inglese tutte le scritte dell'interfaccia (non i testi dentro le pagine) in Numeri, Nuovo numero, Scegli le foto, scrivania con il suo ispettore, Esporta e nei messaggi di questa specifica («Mi ricollego…», «Foto mancante», «Numero non trovato»). Cambiata la lingua dal menu, tornano in italiano.
23. Un testo di cinque righe va a capo sulle stesse parole sullo schermo e nel PDF (40).
24. Tempi (proposta, da confermare con le prove della prima fetta): il PDF di 24 pagine con 40 foto esce in meno di 2 minuti; l'anteprima di un TIFF da 100 MB è pronta in meno di 15 secondi, la prima volta.
25. Eliminare un numero (53): «Elimina» lo toglie dall'elenco e «Annulla» lo rimette com'era; nel Cestino resta 30 giorni, poi spariscono tutte le sue righe e nessun file negli album o nella cartella «Fanzine»; un numero personale di un altro risponde «Numero non trovato» e non compare nel Cestino.

### Dopo la 0.1
La 0.2, la 0.3 e il «più avanti» sono nella Destinazione di `docs/INTENZIONI.md` (34). Si specificano quando la 0.1 ha fatto il primo numero.

## 12. Aperte e fonti

### Decise il 14/12
Le cinque domande di questa sezione sono diventate le decisioni 37-41: testo scritto da una persona alla volta, foto in ordine di data di scatto, autore dal nome del file o dai dati della foto, PDF disegnato dallo stesso codice della scrivania, solo computer. Ragioni e alternative sono in `docs/INTENZIONI.md`.

### Ancora aperte in INTENZIONI
- Che file vuole la copisteria e se la stampante di casa fa il fronte-retro da sola (Nebbia): si scopre alla prima prova di stampa.
- Le altre voci della Nebbia non toccano la 0.1.

### Fonti
- pdfcpu, comando `booklet` (letta il 14/12/2026, https://pdfcpu.io/generate/booklet): con n=2 mette due pagine su una facciata («A5 on A4»), da stampare fronte-retro, piegare a metà e spillare.
- Valori della scrivania (ppi del semaforo, misure del testo, margine, abbondanza, calamita, gesti): `docs/prova-guidata/sorgenti/prova.js`, approvata con la decisione 33.
- Schermate e testi: `docs/mockup/aspetto-scelto-2026-12-14/` e `docs/PERCORSO.md`. Aspetto e misure dell'interfaccia: `DESIGN.md`.
