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

## Aperte

- **Aspetto (decisione 13).** Quale delle quattro proposte: si sceglie davanti ai mockup.
- **Le idee raccolte prima dell'avvio non sono ancora decisioni** e passano dalla lettura critica: doppie pagine, pagine a multipli di 4, copertina e retro fissi, 6-8 modelli di pagina, foto intere salvo «al vivo», contatore degli usi di ogni foto, semaforo della risoluzione alla misura di stampa, interruttore «Guide di stampa», vista di tutte le doppie pagine con lucchetto sulle pagine approvate, un pulsante Esporta con due PDF (da leggere e libretto A4 da stampare).
- **Motore dei PDF.** Nelle note di avvio: Typst e pdfcpu. Da confermare con la decisione d'architettura.

## Nebbia

Decisioni che si vedono arrivare ma che oggi non si possono formulare con precisione.

- Come FrameClub passa le foto all'app e riceve il PDF finito. L'app nuova di FrameClub non esiste ancora e non è deciso dove staranno le sue foto.
- L'uso da soli nel browser, senza server e senza account, che la ricerca indica come richiesta dei fotografi. Non è nella prima versione (decisione 4); resta da capire quanto condiziona l'architettura.
- Se le regole d'aspetto di FrameClub (niente richiami alla pellicola o alla carta) valgono anche per un'app pubblica.

## Fuori perimetro

Ancora vuoto: si riempie con la lettura critica.
