# Intenzioni di FotoZine

Registro unico delle decisioni del progetto. La specifica (`docs/SPEC.md`) cita i numeri di questa tabella. Una decisione non si corregge sul posto: se cambia, si aggiunge una riga nuova con «supera n» e nella vecchia si scrive «superata da m».

## Idea di partenza

Parole di Lorenzo del 14/12/2026, riordinate e non riscritte.

- «quindi non esistono software per fanzine da prendere e riadattare?»
- «no ok allora facciamo noi l'app per fanzine, che dici nuovo progetto?»
- «ok ma potrebbe essere pubblicato?» … «per aiutare altri fotografi?»
- Su un programma esistente come base: «no evitiamo», poi «facciamo da 0».
- «francamente vorrei fare la fanzine con il nostro programma e usare doory per instagram o altre cose»

In una frase (lettura di Claude, da confermare): un piccolo gruppo di fotografi mette insieme le foto di tutti in una fanzine A5 di 8-24 pagine e la stampa da sé su fogli A4 piegati e spillati. Oggi gli editor generici non hanno la doppia pagina né il libretto pronto da stampare, e il libretto va rifatto a mano con altri programmi.

## Destinazione

Quando l'analisi è finita esistono la specifica della prima versione (`docs/SPEC.md`) e i mockup approvati da Lorenzo (decisione 3). La prima versione deve bastare a fare il primo numero vero di FrameClub, dalle foto al libretto stampato (decisione 6).

Ciò che non serve a quel numero aspetta una versione successiva. Il taglio qui sotto è la proposta della lettura critica del 14/12, già adattata alle decisioni 25-28: Lorenzo lo ha approvato davanti ai mockup (decisione 34).

- **0.1, il primo numero di FrameClub.** Login del club; numeri condivisi e personali (20, 22). Foto dalla cartella degli album (25); tavolo delle foto del numero, con quante volte è usata ogni foto. A5 verticale, da 8 a 24 pagine a multipli di 4, copertina e retro al loro posto. Foto e testi liberi sulla pagina, con guide e calamita; qualche modello come punto di partenza (29). Foto mai deformate, con il semaforo della risoluzione alla misura di stampa. Vista di tutte le doppie pagine, con la piega e la doppia pagina centrale segnate. Dal vivo: cambi subito, chi c'è, cursori, Annulla per ognuno (21). Testi secondo la 27. Esporta: libretto A4 per casa e pagine in ordine con abbondanza per copisteria e lettura, nella cartella «Fanzine» (18, 23). Italiano e inglese (10).
- **0.2, dopo il primo numero.** Cuori ed elenco di FrameClub (14, 16), appena FrameClub li ha; se arrivano prima salgono nella 0.1. Foglio di prova del fronte-retro, bozza a risparmio d'inchiostro, copertina esportata a parte. Commenti su una doppia pagina; anteprima da sfogliare con la piega.
- **0.3.** Altri formati (A5 orizzontale, quadrato, foglio unico da 8 pagine), stili pronti, più modelli. Caricamento diretto, per i gruppi che non hanno una cartella sul server.
- **Più avanti.** Uso da soli nel browser senza account; stampa Risograph; correzione dello scorrimento delle pagine interne; aiuti per le foto scure; barra del ritmo.

## Decisioni

| n | data | tema | decisione | nota |
|---|---|---|---|---|
| 1 | 2026-12-14 | Base | L'app si scrive da zero. | Non si parte da Fotobuch né da Immich Book. |
| 2 | 2026-12-14 | Forma | App a sé e open source, con un progetto suo. FrameClub è il primo gruppo che la usa. | Lorenzo: «per aiutare altri fotografi?» |
| 3 | 2026-12-14 | Prima tappa | Finisce con specifica e mockup approvati. Il codice viene dopo. | |
| 4 | 2026-12-14 | Prima versione | È per FrameClub: sta sul server del gruppo e si entra con il login del club (OIDC). | L'uso da soli nel browser, senza account, non è nella prima versione. |
| 5 | 2026-12-14 | Tempi | Nessuna data da rispettare. | |
| 6 | 2026-12-14 | Primo numero | Il primo numero della fanzine di FrameClub si fa con quest'app, non con Doory. Doory resta per Instagram e altre cose. | La prima versione deve bastare a fare un numero vero. |
| 7 | 2026-12-14 | Nome | FotoZine. | Il 14/12 su GitHub nessun repository aveva questo nome. |
| 8 | 2026-12-14 | Licenza | AGPL-3.0. | Chi la modifica e la offre come servizio pubblica le modifiche. |
| 9 | 2026-12-14 | Repository | Nell'account personale di Lorenzo, privato. Lo rende pubblico lui quando la prima versione funziona. | Superata da 12. |
| 10 | 2026-12-14 | Lingua | Codice e commenti in inglese. Interfaccia in italiano e in inglese. Specifica, decisioni e stato in italiano. | |
| 11 | 2026-12-14 | Aspetto | Un aspetto proprio, scelto davanti ai mockup fra due o tre direzioni, più la Tela di FrameClub. | Risposta di Lorenzo: «b, + tela di a». Superata da 13. |
| 12 | 2026-12-14 | Repository | Nell'account personale di Lorenzo, pubblico da subito. | Supera 9. Lorenzo: «voglio farla pubblica». |
| 13 | 2026-12-14 | Aspetto | Si sceglie davanti ai mockup fra quattro proposte, una delle quali è la Tela di FrameClub. | Supera 11. Lorenzo: «vorrei 4 proposte tra cui la tela di A». |
| 14 | 2026-12-14 | Scelta delle foto | Le foto di un numero le sceglie a mano chi impagina, dentro FotoZine, guardandole in ordine di cuori. Niente «prime N» né soglia. | I cuori si mettono in FrameClub: liberi, senza scadenza, visibili con i nomi, mai sulle proprie foto. Lorenzo: «mai fatto, si deciderà sul server tramite like». |
| 15 | 2026-12-14 | Numero | Un numero prende le foto da uno o più album (temi o uscite), scelti quando lo si crea. | |
| 16 | 2026-12-14 | Foto in arrivo | FotoZine legge da FrameClub un elenco per album: foto, autore, cuori, file originale. Lo legge dentro il server, con una chiave condivisa. | La forma precisa dell'elenco si scrive con il codice. L'autore può essere diverso da chi ha caricato la foto. |
| 17 | 2026-12-14 | File | A FotoZine arriva l'originale intero, anche TIFF. Anteprime, risoluzione di stampa e semaforo della qualità li fa FotoZine. | |
| 18 | 2026-12-14 | PDF finiti | Vanno in una cartella condivisa «Fanzine», che l'archivio di FrameClub mostra. | Il percorso si fissa all'installazione. |
| 19 | 2026-12-14 | Linguaggio | Il server di FotoZine si scrive in Go, come FrameClub. | Lorenzo: «fotozine la stiamo facendo in go giusto?». Database, motore dei PDF e parte nel browser si decidono con la lettura critica. |
| 20 | 2026-12-14 | Chi lavora | A un progetto condiviso lavorano tutti. Una persona può anche portare avanti cose sue, personali, sullo stesso server. | Lorenzo: «tutti nei progetti condivisi ma una persona può anche portare avanti delle sue cose personali sul server». |
| 21 | 2026-12-14 | Lavoro in gruppo | A un numero condiviso si lavora tutti dal vivo: ognuno vede subito le modifiche e i cursori degli altri sulla stessa pagina, come in Doory. | Scelta di Lorenzo fra tre opzioni. È la parte più lunga da costruire e decide l'architettura. |
| 22 | 2026-12-14 | Progetti personali | Un progetto personale lo vede solo chi lo fa. Può condividerlo o spostarlo nel gruppo quando vuole. | Scelta di Lorenzo per tutte le cose personali sul server di FrameClub, riportata dal progetto FrameClub. |
| 23 | 2026-12-14 | Stampa | Un numero si stampa a casa o in copisteria. L'esportazione deve servire tutte e due. | Lorenzo: «Casa/copisteria». |
| 24 | 2026-12-14 | Destinazione e taglio | Il taglio a versioni proposto con la lettura critica Lorenzo lo giudica davanti ai mockup. Fino ad allora taglio e Fuori perimetro restano proposte. | Domanda 1 della lettura critica, «con il taglio che trovi nel file». Lorenzo: «mockup». |
| 25 | 2026-12-14 | Foto senza FrameClub | Finché FrameClub non ha cuori ed elenco (14, 16), FotoZine legge le foto dalla cartella degli album condivisi sul server, in sola lettura, senza copiarle. Cuori ed elenco si aggiungono quando ci sono. | Domanda 2, risposta a. |
| 26 | 2026-12-14 | Forma della pagina | Nella prima versione le pagine si fanno con modelli a caselle: la foto si sposta e si ingrandisce dentro la sua casella. Una modalità libera, per poche pagine, arriva in una versione successiva. | Domanda 3, risposta c. Superata da 29. |
| 27 | 2026-12-14 | Testi | Nella prima versione: titolo e numero in copertina, colophon fatto da FotoZine con autori e date, didascalie brevi, una pagina di testo libero. In più si scelgono i caratteri e il testo si mette in qualsiasi punto, anche fuori dalle caselle. L'esperienza deve restare molto guidata. | Domanda 4. Lorenzo: «c ma deve essere molto guidata l'esperienza». Come si guida: fra le Aperte. |
| 28 | 2026-12-14 | Chi decide sul numero | In un numero condiviso sono tutti uguali: chiunque cambia tutto ed esporta, senza curatore. In un progetto personale decide chi lo fa. | Domanda 5. Lorenzo: «a (ovviamente per i progetti personali si è da soli quindi se stessi decide cosa fare)». Coerente con 22. |
| 29 | 2026-12-14 | Forma della pagina | Nella prima versione foto e testi si mettono liberi sulla pagina: si spostano e si ridimensionano ovunque, con guide e calamita della griglia. I modelli a caselle restano solo come punti di partenza. | Supera 26. Lorenzo: «il core dell'app sarà la libertà e la capacità di avere un ambiente grafico visivo per spostare ed impaginare le fotografie /scritte, appena queste sono state selezionate»; poi «Sì, liberi da subito». |
| 30 | 2026-12-14 | Impostazioni del numero | Nome, pagine, chi ci lavora e album si scelgono in una sola schermata; scelte le foto, si va subito alla scrivania. | Lorenzo sulla prova guidata: «tutte queste impostazioni possono essere fatte in una sola schermata». |
| 31 | 2026-12-14 | Aspetto | La Tela di FrameClub, con il contrasto più morbido della proposta «Mostra»: fondo meno bianco, testo e superfici meno staccati. | Scelta davanti ai mockup fra quattro proposte (13). Lorenzo: «allora dico tela di frameclub, con il contrasto ridotto di Mostra». |
| 32 | 2026-12-14 | Regole dell'aspetto | Le regole della Tela che FotoZine usa (colori, caratteri, misure) entrano nel repository pubblico come DESIGN.md di FotoZine. Le parti solo di FrameClub restano fuori. | In parte supera 12 per la Tela: il codice open source le mostrerebbe comunque. Scelta di Lorenzo su una domanda a opzioni. |
| 33 | 2026-12-14 | Mockup | Mockup e prova guidata approvati: aspetto, schermate e scrivania libera come in `docs/mockup/aspetto-scelto-2026-12-14/` e `docs/prova-guidata/`. | Lorenzo: «ok approvo». Chiude i mockup della prima tappa (3); resta la specifica. |
| 34 | 2026-12-14 | Destinazione e taglio | Il taglio a versioni di Destinazione e il Fuori perimetro sono quelli proposti, compreso il lavoro dal vivo nella 0.1. | Supera la sospensione della 24. Lorenzo: «ok approvo», davanti ai mockup nell'aspetto scelto e alla prova guidata, che lo mostravano così. |
| 35 | 2026-12-14 | Lucchetto | Nessun lucchetto vero: nella striscia delle pagine c'è un promemoria «Finita» che chiunque mette e toglie. | Coerente con 28. Lorenzo: «ok approvo», davanti ai mockup nell'aspetto scelto e alla prova guidata, che lo mostravano così. |
| 36 | 2026-12-14 | Guide di stampa | La scrivania si apre con le Guide di stampa accese; un interruttore le spegne. | Lorenzo: «ok approvo», davanti ai mockup nell'aspetto scelto e alla prova guidata, che lo mostravano così. |
| 37 | 2026-12-14 | Testi in due | Un testo lo scrive una persona alla volta: chi scrive lo tiene finché non esce; gli altri lo vedono cambiare e leggono chi sta scrivendo. Niente Yjs. | Domanda 1 della SPEC, risposta a. Precisa la 21 per i testi: sono corti e scriverci in due è raro; Yjs si può aggiungere dopo. Lorenzo: «1. a 2. a 3. a 4. a 5. a». |
| 38 | 2026-12-14 | Ordine delle foto | Finché non ci sono i cuori, le foto di un album si vedono per data di scatto, letta dalla foto; se manca, per data del file. | Domanda 2, risposta a: un'uscita si rilegge nell'ordine in cui è stata fatta. Con i cuori vale la 14. |
| 39 | 2026-12-14 | Autore | Finché ci sono solo le cartelle (25), FotoZine legge l'autore dal nome del file, dove FrameClub lo scrive, o dai dati della foto; se manca, lo si sceglie a mano, una volta per file, e vale in tutti i numeri. | Domanda 3, risposta a. Il formato del nome del file lo dice FrameClub. |
| 40 | 2026-12-14 | Motore dei PDF | Il server disegna ogni pagina con lo stesso codice della scrivania, in un Chromium senza finestra; pdfcpu mette le pagine nell'ordine del libretto. Le prove della prima fetta lo confermano; se non regge, le pagine si compongono con una libreria in Go. | Domanda 4, risposta a: il testo va a capo sulle stesse parole sullo schermo e sulla carta. Costa qualche centinaio di MB sul server. |
| 41 | 2026-12-14 | Telefono | La 0.1 si usa solo dal computer: dal telefono FotoZine dice di aprirla dal computer. | Domanda 5, risposta a: il primo numero si fa dal computer; sfogliare dal telefono arriva con l'anteprima della 0.2. |
| 42 | 2026-12-14 | Libretto a casa | Il libretto lo compone la pagina di esportazione stessa, in Chromium: facce A4 orizzontali con due pagine diritte, da stampare fronte-retro voltando sul lato corto. pdfcpu resta per segnare abbondanza e taglio (TrimBox, BleedBox) nel PDF della copisteria. | Precisa la 40. Prima fetta: `pdfcpu booklet` gira le pagine di 90° o, sul davanti, di 180°, e vuole un'altra impostazione della stampante. Lorenzo: «si alle tue decisioni». |
| 43 | 2026-12-14 | Caratteri nel PDF | Le pagine usano istanze fisse dei caratteri (Newsreader con ottica 11 e 30, Instrument Sans), sullo schermo e nel PDF. | Chromium mette i caratteri variabili nel PDF come Type 3, che le copisterie digeriscono male. Lorenzo: «si alle tue decisioni». |
| 44 | 2026-12-15 | Elenco di FrameClub | FrameClub mette in ogni album, nella cartella in sola lettura, un `album.json` con file, autore e cuori di ogni foto; FotoZine ne prende l'autore prima del nome del file e ordina le foto per cuori. | Precisa la 16: niente indirizzo con chiave condivisa. Scelta di Lorenzo del 15/12 nel progetto di FrameClub (contratto in `server/docs/FOTOZINE.md` del suo repository). |
| 45 | 2026-12-15 | Aspetto del testo | Un testo ha un colore, nero o bianco, e una misura libera da 7 a 120 pt; Didascalia 9, Testo 11 e Titolo 30 restano come misure pronte. Da 20 pt in su il testo è un titolo: peso 500 e forme dei caratteri per le misure grandi; sotto i 20 pt il peso è 400. Il peso non si sceglie. | Lorenzo, 15/12: «si e si» al testo bianco e al Titolo 500; «metti dimensione libera e preset da te consigliati» e «vai». Supera la proposta della SPEC 6 sulle tre misure fisse. Sotto i 7 pt stampato non si legge. I caratteri restano istanze fisse (43): aggiunte Newsreader 30 a peso 500 e Instrument Sans 500, Newsreader 30 a 400 tolto perché non serve più. |
| 46 | 2026-12-15 | Eliminare un numero | Un numero si elimina dalla sua scheda in «I tuoi numeri», dopo una conferma che dice cosa si perde. Uno del gruppo lo elimina chiunque del gruppo; uno personale solo chi lo ha fatto. Si cancellano le righe del numero (pagine, tavolo, album scelti, elenco dei PDF); le foto negli album e i PDF già esportati restano. Niente «Annulla»: la conferma è la protezione. | Lorenzo, 15/12, sul Dell: «non posso eliminare una zine fatta». Regole sul chi decise da lui lo stesso giorno. Supera la proposta della SPEC 3 («solo un numero personale») e toglie dal Fuori dalla 0.1 il cancellare un numero del gruppo. Un cestino per recuperarlo resta fuori dalla 0.1. Superata da 53. |
| 47 | 2026-12-22 | Trascinare dal vivo | Mentre uno sposta, allarga o ritaglia una foto, gli altri la vedono muoversi; si salva quando la lascia. | Precisa la 21. Lorenzo: «1. a». Viaggia insieme al cursore. |
| 48 | 2026-12-22 | Testo tenuto | Mentre uno scrive un testo, gli altri lo vedono cambiare ma non lo spostano, non lo ridimensionano e non lo tolgono; un modello lo lascia dov'è. | Precisa la 37. Lorenzo: «2. a». |
| 49 | 2026-12-22 | Come arrivano le modifiche | Il server avvisa le finestre con gli eventi del server (Server-Sent Events) e le finestre rispondono con richieste normali, senza WebSocket e senza librerie. | Scelta tecnica di Claude, detta a Lorenzo nel piano: supera la «proposta» WebSocket della SPEC 10. Da provare sul server vero. |
| 50 | 2026-12-22 | Riga libera del colophon | Si scrive dalla scrivania: si sceglie il colophon e il campo «La tua riga» è nel pannello a destra, con la pagina che cambia mentre si scrive. Una riga sola, fino a 200 caratteri (misura scelta da Claude). Il resto del colophon lo scrive FotoZine. (Lorenzo: «Nella scrivania».) |
| 51 | 2026-12-22 | Adeguamento agli standard | Prima si correggono gli sbagli trovati dallo studio del 22/12: «Impostazioni del numero» come dice la SPEC, la foto nella cornice anche da tastiera e con i pulsanti, i contorni dei comandi, l'ordine di Esporta, la spunta al posto del lucchetto. La scrivania con la pagina più grande e lo zoom passa prima da un mockup. | Lorenzo ha scelto «Correzioni e mockup scrivania». Passo di 2 mm dei pulsanti scelto da Claude. |
| 52 | 2026-12-22 | La scrivania con la pagina più grande | Zoom da 25% a 400% (100% = grande come sulla carta), pannelli che si chiudono, pagine e strumenti in una riga sola in basso, pannello del testo più corto, scelte accese col contorno invece del fondo nero, scrivania aperta anche con il browser ingrandito (sotto 600 × 320 px l'avviso). Annulla è la sola freccia. | Lorenzo, 22/12, davanti al mockup `docs/mockup/scrivania-2026-12-22/`: «no lascia solo la freccia, vai avanti». Supera «nella 0.1 non c'è uno zoom» e il limite di 1100 × 650 px. |
| 53 | 2026-12-23 | Cestino | Come nella Home: «Elimina» sposta subito il numero nel Cestino, senza conferma, e l'avviso offre «Annulla». Il Cestino sta in fondo a «I tuoi numeri»; dopo 30 giorni il numero si cancella davvero. Lo rimette chi poteva eliminarlo. | Lorenzo, 23/12: «1. b». Supera 46. |
| 54 | 2026-12-23 | Menu | Un menu solo sotto le iniziali, uguale in tutte le schermate, scrivania ed Esporta comprese: nome, lingua, «Esci». | Dal piano approvato il 23/12. |
| 55 | 2026-12-23 | Ritocchi | L'album scelto è bianco col contorno, i campi di testo fuori dalla scrivania sono alti 44 px, il passaggio fra le schermate è morbido (fermo con il movimento ridotto). | Lorenzo, 23/12: «3. a». |
| 56 | 2026-12-23 | I gesti che mancavano | Ripeti, duplica e copia/incolla, porta sopra e sotto, sostituisci foto, menu del tasto destro, Pag su e giù sulla scrivania; la foto in grande in «Scegli le foto» (SPEC 4 e 5). Sostituisci è un pulsante e poi un clic sul tavolo: trascinare una foto su un'altra continua a sovrapporre. La foto in grande si apre con la lente o con la barra spaziatrice: il clic continua a scegliere. | Lorenzo, 23/12: «1. a», «3. a» in chat e «a» nel thread. |
| 57 | 2026-12-23 | Misure in un elenco unico | Colori e misure dell'interfaccia stanno in `docs/tokens.json`, da cui si genera `web/tokens.css`; il passaggio non cambia niente di ciò che si vede. La pagina stampata resta fuori (decisione 27). | Lorenzo, 23/12: «2. a». |
| 58 | 2026-12-25 | L'interfaccia con PindotUI | Tutte le schermate, scrivania compresa, usano i pezzi di PindotUI (copia di `web/pindot/`, mai modificata) con l'aspetto «compatto»: testo 16, colori e grigi della libreria. I pannelli della scrivania tengono le misure di prima; pagine, righelli, maniglie, guide, pannelli, passi 1-2-3 e foto in grande restano di FotoZine ma con i nomi di colori e misure della libreria. Cambia rispetto a prima: le superfici sono bianche (cade «il bianco solo alla carta»), gli avvisi brevi durano quanto dice la libreria. Supera l'aspetto della decisione 31 dove i due differiscono. | Richiesta arrivata dal progetto PindotUI con l'ok di Lorenzo il 24/12; aspetto «B. Compatta», «pannelli con la misura di oggi». |

## Alternative scartate

| alternativa | perché no | decisione |
|---|---|---|
| Partire da Fotobuch o da Immich Book | Progetti minuscoli. Lorenzo: «no evitiamo». | 1 |
| Tenere la fanzine dentro l'app di FrameClub | Lorenzo la vuole pubblicabile, «per aiutare altri fotografi». | 2 |
| Fare il primo numero con Doory | Non ha la doppia pagina né il libretto da stampare. Lorenzo vuole farlo con il programma nostro. | 6 |
| Licenza MIT | Permette versioni chiuse. | 8 |
| Repository nell'organizzazione FrameClub | Lorenzo ha scelto il suo account. FrameClub è il primo gruppo che la usa (decisione 2). | 9 |
| Repository privato fino alla prima versione che funziona | Lorenzo: «voglio farla pubblica». | 12 |
| Codice in italiano come FrameClub | Altri fotografi devono poterci mettere le mani. | 10 |
| Solo la Tela di FrameClub come aspetto | Lorenzo vuole scegliere fra quattro proposte, Tela compresa. | 13 |
| Ognuno una doppia pagina alla volta, bloccata per gli altri | Lorenzo ha scelto il lavoro dal vivo. | 21 |
| Uno alla volta su tutto il numero | Lorenzo ha scelto il lavoro dal vivo. | 21 |
| Caricare le foto dal browser dentro FotoZine, per FrameClub | Fuori casa il collegamento al server accetta al massimo 100 MB per richiesta e una scansione TIFF li supera; le foto verrebbero copiate due volte. Per i gruppi senza cartella sul server il caricamento diretto resta proposto più avanti. | 25 |
| Aspettare che FrameClub abbia cuori ed elenco | L'app nuova di FrameClub non ha ancora codice: FotoZine resterebbe ferma. | 25 |
| Modelli a caselle nella prima versione, modalità libera dopo | Lorenzo vuole la libertà al centro dell'app da subito. | 29 |
| Solo modelli a caselle, senza modalità libera | Lorenzo vuole anche una modalità libera per poche pagine, dopo. | 26 |
| Testi minimi (solo copertina e colophon) o un carattere solo in due misure | Lorenzo vuole scegliere i caratteri e mettere il testo anche fuori dalle caselle. | 27 |
| Un curatore per numero, che chiude le doppie pagine finite ed esporta | Lorenzo vuole tutti uguali nei numeri condivisi. | 28 |
| Per stampare serve l'ok di ognuno dentro l'app | Lorenzo vuole tutti uguali nei numeri condivisi. | 28 |
| Scrivere in due nello stesso testo, con Yjs | Testi corti, caso raro: una libreria e un formato in più per poco. Si può aggiungere dopo. | 37 |
| Foto in ordine di autore o di nome del file | L'ordine di scatto segue l'uscita come è andata. | 38 |
| Autore sempre scelto a mano, o cartelle per autore in FrameClub | Lavoro a mano per ogni foto, o un cambio chiesto a FrameClub, quando il nome del file e i dati della foto lo danno già quasi sempre. | 39 |
| Typst accanto al server per comporre le pagine | Un programma in più, e un secondo modo di disegnare le pagine diverso dallo schermo. La riserva è una libreria in Go. | 40 |
| Sfogliare o impaginare dal telefono nella 0.1 | Non serve al primo numero; sfogliare arriva con l'anteprima della 0.2. | 41 |

## Aperte

- **Come si guida il testo (decisione 27).** Chiusa dai mockup approvati (33): due caratteri, tre misure pronte, aggancio come le foto; i dettagli sono nella SPEC, sezione 6.
- **Come restano allineati i browser nel lavoro dal vivo (decisione 21).** Il testo lo decide la 37; le 47-49 il resto; server che decide, gesti piccoli, vince l'ultimo gesto, cursori che non si salvano e pagine in HTML in millimetri sono nella SPEC, sezioni 7 e 10.
- **Le proposte della SPEC.** Le scelte che la SPEC marca «proposta» valgono finché Lorenzo non dice altro.

## Nebbia

Decisioni che si vedono arrivare ma che oggi non si possono formulare con precisione.

- L'uso da soli nel browser, senza server e senza account, che la ricerca indica come richiesta dei fotografi. Non è nella prima versione (decisione 4). Con il numero sul server, le regole del numero scritte in Go potrebbero un giorno girare anche nel browser, ma va provato.
- Se le regole d'aspetto di FrameClub (niente richiami alla pellicola o alla carta) valgono anche per un'app pubblica: si vede davanti ai mockup, con la decisione 13.
- Dove vivranno le foto nell'app nuova di FrameClub. Se lascia le cartelle, l'elenco (16) diventa l'unica strada per FrameClub e la cartella (25) resta la strada degli altri gruppi.
- La scrivania libera (29): quanto aiutano guide, calamita e modelli di partenza a evitare pagine affollate, e quanto allunga il lavoro dal vivo (21), che la lettura critica stimava da settimane a mesi con le foto libere.
- Che file vuole la copisteria e se la stampante di casa fa il fronte-retro da sola: si scopre alla prima prova di stampa.

## Fuori perimetro

Proposta della lettura critica, approvata da Lorenzo davanti ai mockup (decisione 34).

- Immagini, testi o impaginazioni generati dall'AI.
- Stampa dalla finestra del browser, che sposta la pagina di qualche millimetro.
- Cornici, sfondi decorativi e clip-art.
- Foto deformate.
- Brossure e dorsi.
