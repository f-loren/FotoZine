# Stato

## Consegna 2026-12-29 (thread «Aggiornare FotoZine a PindotUI 2026.12.14»)
- Stato: la 0.1 è costruita (PR 1-57). L'interfaccia è su PindotUI 2026.12.14 (PR 58, unita il 29/12). La prova in Safari ha trovato le didascalie di «Scegli le foto» che salgono sulle foto stringendo la finestra: la correzione è nella PR successiva, da unire prima di installare. Sul server del gruppo gira 605b433 (23/12); la versione con PindotUI è da installare, senza impostazioni nuove né cambi al database.
- Checklist:
  - [x] Copia della 2026.12.14 e adattamenti: miniature della libreria in «Scegli le foto», comandi in riga nell'ispettore, foto mancante in rosa → `go test ./...` e `deskmath` verdi, schermate prima e dopo a 1280×800
- Da provare:
  - [ ] Safari col mouse vero (trascinamenti, passaggio sopra le foto, barra spaziatrice col puntatore); Firefox, telefono vero
  - [ ] Stampa piegata di un libretto: pagine in ordine e allineate (Lorenzo; i PDF sono nei file del progetto, `fotozine/prima-fetta/`)
  - [ ] In due sul server vero, anche i gesti nuovi (sostituisci foto, Ripeti); lettore di schermo
  - [ ] Safari nella Home: pizzico, dissolvenza, trascinamento con spazio; «Scarica» in Esporta (chiede un permesso)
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
- Prossimo passo: l'«unisci» di Lorenzo sulla correzione, poi l'installazione (FrameClub tecnico) e le prove qui sopra
