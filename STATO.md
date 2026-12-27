# Stato

## Consegna 2026-12-27 (thread «Mettere in ordine il progetto FotoZine»)
- Stato: la 0.1 è costruita e tutta su `main` (PR 1-55): login, numeri, scelta delle foto, scrivania in più persone, Esporta, cestino, interfaccia con PindotUI 2026.12.7. Sul server del gruppo gira 605b433 (23/12); la versione con PindotUI (PR 52 e 54) è da installare, senza impostazioni nuove né cambi al database.
- Checklist:
  - [x] Tagliando del 27/12 → `CLAUDE.md`, README, SPEC e PRODUCT corretti; consegne del 14-25/12 in `_archivio/STATO-2026-12.md`
- Da provare:
  - [ ] Stampa piegata di un libretto: pagine in ordine e allineate (Lorenzo; i PDF sono nei file del progetto, `fotozine/prima-fetta/`)
  - [ ] In due sul server vero, anche i gesti nuovi (sostituisci foto, Ripeti); telefono vero; lettore di schermo; Firefox
  - [ ] Safari nella Home: pizzico, dissolvenza, trascinamento con spazio; «Scarica» in Esporta (chiede un permesso)
  - [ ] Tempi dei PDF sul server del gruppo
  - [ ] Segnalati prima di PindotUI, da riguardare: a 390 px in «Nuovo numero» il riepilogo copriva i riquadri 20 e 24; in «Scegli le foto» il nome cambiato in un'altra scheda non si aggiorna
- Difetti noti:
  - Dopo «Esci», tornando indietro la scrivania ed Esporta rientrano se il login del club è ancora aperto (da decidere)
  - Maiusc+F10 non apre il menu di un oggetto in Safari (Ctrl+Invio sì)
  - `TestTags` e `TestPublishLongNameAndMode` falliscono sul Mac, passano nel cloud; `TestChooseBrowser` fallisce a volte
  - Ripeti di un «Duplica» e Annulla di un «Togli» si rifiutano se un altro ha preso lo stesso numero interno: serve cambiare il database
  - `.impeccable/design.json` è di prima di PindotUI: rigenerarlo con `/impeccable document`
- Già verificato (non rileggere): online non c'è una scansione libera a 16 bit con profilo → prova dei colori già fatta (PR 21); `pdfcpu booklet` gira le pagine → il libretto lo compone Chromium (42)
- Decisioni nuove: nessuna (l'ultima è la 58 in `docs/INTENZIONI.md`)
- Proposte aperte (in attesa del sì): aggiornare PindotUI alla 2026.12.11, saltando la 2026.12.10; correggere «Esci»; se un altro sostituisce la foto che ho spostato, ⌘Z tiene la foto nuova ma non annulla lo spostamento: va bene così?
- Rami aperti: «Installare FotoZine sul Mac», per ora solo un piano
- Prossimo passo: le risposte di Lorenzo alle proposte, poi l'installazione e le prove qui sopra
