# Intenzioni di FotoZine

Registro unico delle decisioni del progetto. La specifica (`docs/SPEC.md`, da scrivere) cita i numeri di questa tabella. Una decisione non si corregge sul posto: se cambia, si aggiunge una riga nuova con «supera n» e nella vecchia si scrive «superata da m».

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

Proposta di Claude, da confermare con la lettura critica: ciò che non serve a quel numero aspetta una versione successiva.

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

## Aperte

- **Aspetto (decisione 13).** Quale delle quattro proposte: si sceglie davanti ai mockup.
- **Le idee raccolte prima dell'avvio non sono ancora decisioni** e passano dalla lettura critica: doppie pagine, pagine a multipli di 4, copertina e retro fissi, 6-8 modelli di pagina, foto intere salvo «al vivo», contatore degli usi di ogni foto, semaforo della risoluzione alla misura di stampa, interruttore «Guide di stampa», vista di tutte le doppie pagine con lucchetto sulle pagine approvate, un pulsante Esporta con due PDF (da leggere e libretto A4 da stampare).
- **Motore dei PDF.** Nelle note di avvio: Typst e pdfcpu. Da confermare con la decisione d'architettura.
- **Come si fa il lavoro dal vivo (decisione 21).** È la decisione d'architettura che conta: che cosa tiene allineati i browser, come parlano col server, che cosa succede se due persone toccano la stessa foto, come funziona Annulla per ognuno. Da proporre con la lettura critica.
- **Da dove arrivano le foto se FrameClub non c'è o non è pronto.** Cuori ed elenco (decisioni 14 e 16) vivono nell'app nuova di FrameClub, che non ha ancora codice, e un altro gruppo FrameClub non ce l'ha. a) Caricamento diretto in FotoZine come seconda strada. b) Solo l'elenco, in un formato documentato che qualunque server può esporre. c) FotoZine aspetta FrameClub. Da decidere con la lettura critica.

## Nebbia

Decisioni che si vedono arrivare ma che oggi non si possono formulare con precisione.

- L'uso da soli nel browser, senza server e senza account, che la ricerca indica come richiesta dei fotografi. Non è nella prima versione (decisione 4); resta da capire quanto condiziona l'architettura.
- Se le regole d'aspetto di FrameClub (niente richiami alla pellicola o alla carta) valgono anche per un'app pubblica.

## Fuori perimetro

Ancora vuoto: si riempie con la lettura critica.
