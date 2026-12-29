# Stato

## Consegna 2026-12-29 (thread «Aggiornare FotoZine a PindotUI 2026.12.14»)
- Stato: la 0.1 è costruita (PR 1-57). L'interfaccia è su PindotUI 2026.12.14 (PR 58 e la correzione 59, unite il 29/12, provate in Safari 27.0.1 anche col mouse). Sul server del gruppo gira 605b433 (23/12); la versione con PindotUI è da installare, senza impostazioni nuove né cambi al database.
- Checklist:
  - [x] Copia della 2026.12.14 e adattamenti: miniature della libreria in «Scegli le foto», comandi in riga nell'ispettore, foto mancante in rosa → `go test ./...` e `deskmath` verdi, schermate prima e dopo a 1280×800
- Da provare:
  - [ ] Firefox, telefono vero; in Safari il file scaricato con «Scarica» (chiede un permesso) e il PDF per la copisteria
  - [ ] Viste una volta sola in Safari, con clic simulati: una foto della scrivania ha seguito il mouse dopo un clic fermo appena caricata la pagina; il primo clic su una foto appena messa l'ha deselezionata
  - [ ] Stampa piegata di un libretto: pagine in ordine e allineate (Lorenzo; i PDF sono nei file del progetto, `fotozine/prima-fetta/`)
  - [ ] In due sul server vero, anche i gesti nuovi (sostituisci foto, Ripeti); lettore di schermo
  - [ ] Safari nella Home: pizzico, dissolvenza, trascinamento con spazio
  - [ ] Tempi dei PDF sul server del gruppo
  - [ ] Segnalati prima di PindotUI, da riguardare: a 390 px in «Nuovo numero» il riepilogo copriva i riquadri 20 e 24; in «Scegli le foto» il nome cambiato in un'altra scheda non si aggiorna
- Difetti noti:
  - Sulla scrivania il riquadro «Foto mancante» è ancora beige, l'avviso in «Scegli le foto» è rosa (da decidere)
  - `TestDev` non passa Chrome all'esportazione: lì il PDF fallisce sempre
  - Dopo «Esci», tornando indietro la scrivania ed Esporta rientrano se il login del club è ancora aperto (da decidere)
  - Maiusc+F10 non apre il menu di un oggetto in Safari (Ctrl+Invio sì)
  - `TestTags` e `TestPublishLongNameAndMode` falliscono sul Mac, passano nel cloud; `TestChooseBrowser` fallisce a volte
  - Ripeti di un «Duplica» e Annulla di un «Togli» si rifiutano se un altro ha preso lo stesso numero interno: serve cambiare il database
  - `.impeccable/design.json` è di prima di PindotUI: rigenerarlo con `/impeccable document`
- Già verificato (non rileggere): online non c'è una scansione libera a 16 bit con profilo → prova dei colori già fatta (PR 21); `pdfcpu booklet` gira le pagine → il libretto lo compone Chromium (42)
- Decisioni nuove: nessuna (l'ultima è la 58 in `docs/INTENZIONI.md`)
- Proposte aperte (in attesa del sì): correggere «Esci»; se un altro sostituisce la foto che ho spostato, ⌘Z tiene la foto nuova ma non annulla lo spostamento: va bene così?
- Rami aperti: «Installare FotoZine sul Mac», per ora solo un piano
- Prossimo passo: l'installazione (FrameClub tecnico, main 399f5c1) e le prove qui sopra
