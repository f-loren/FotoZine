-- A test issue written by hand: 16 pages, photos from prova/ (made by the tests).
-- Every page carries its number in the outer bottom corner, to check the folded booklet.
INSERT INTO issue (id, name, pages) VALUES (1, 'Numero di prova', 16);
WITH RECURSIVE s(pos) AS (SELECT 0 UNION ALL SELECT pos + 1 FROM s WHERE pos < 7)
INSERT INTO spread (issue_id, pos) SELECT 1, pos FROM s;

-- Page numbers. Page 1 is the right half of spread 0, page 16 the left half.
WITH RECURSIVE p(n) AS (SELECT 1 UNION ALL SELECT n + 1 FROM p WHERE n < 16)
INSERT INTO object (spread_id, kind, x, y, w, h, z, body, font, size)
SELECT (SELECT id FROM spread WHERE issue_id = 1 AND pos = CASE WHEN n IN (1, 16) THEN 0 ELSE n / 2 END),
       'text',
       CASE WHEN n = 1 OR (n % 2 = 1 AND n <> 16) THEN 266 ELSE 10 END,
       182, 22, 16, 10, n, 'sans', 30
FROM p;

-- Cover: photo to the bleed on three sides, the fold side stays at the fold. Title over it.
INSERT INTO object (spread_id, kind, x, y, w, h, file, fx, fy) VALUES
  ((SELECT id FROM spread WHERE pos = 0), 'photo', 148, -3, 151, 216, 'verticale.jpg', 0.5, 0.5);
INSERT INTO object (spread_id, kind, x, y, w, h, z, body, font, size) VALUES
  ((SELECT id FROM spread WHERE pos = 0), 'text', 158, 20, 128, 30, 5, 'Numero di prova', 'serif', 30),
  ((SELECT id FROM spread WHERE pos = 0), 'text', 10, 20, 128, 20, 5, 'Retro: la pagina 16.', 'serif', 11);

-- 2-3: the 16-bit TIFF with a circle in a wide frame (the circle must stay round).
INSERT INTO object (spread_id, kind, x, y, w, h, file, fx, fy) VALUES
  ((SELECT id FROM spread WHERE pos = 1), 'photo', 158, 40, 128, 60, 'scansione-16bit.tif', 0.5, 0.5);
INSERT INTO object (spread_id, kind, x, y, w, h, body, font, size) VALUES
  ((SELECT id FROM spread WHERE pos = 1), 'text', 20, 40, 108, 80,
   'Un testo di cinque righe, per vedere se va a capo sulle stesse parole sullo schermo e nel PDF. Newsreader a 11 punti, interlinea 1,3, colore quasi nero come sulla scrivania.', 'serif', 11),
  ((SELECT id FROM spread WHERE pos = 1), 'text', 158, 104, 128, 10, 'Didascalia a 9 punti in Instrument Sans.', 'sans', 9);

-- 4-5 and 6-7: one photo per page inside the safe margin.
INSERT INTO object (spread_id, kind, x, y, w, h, file, fx, fy) VALUES
  ((SELECT id FROM spread WHERE pos = 2), 'photo', 10, 10, 128, 160, 'verticale.jpg', 0.5, 0.3),
  ((SELECT id FROM spread WHERE pos = 2), 'photo', 158, 30, 128, 85, 'orizzontale.png', 0.5, 0.5),
  ((SELECT id FROM spread WHERE pos = 3), 'photo', 10, 30, 128, 85, 'orizzontale.png', 0.2, 0.5),
  ((SELECT id FROM spread WHERE pos = 3), 'photo', 158, 10, 128, 160, 'scansione-16bit.tif', 0.7, 0.5);

-- 8-9, the centre spread: one photo across the fold, to the bleed top and bottom.
INSERT INTO object (spread_id, kind, x, y, w, h, file, fx, fy) VALUES
  ((SELECT id FROM spread WHERE pos = 4), 'photo', 20, -3, 256, 150, 'orizzontale.png', 0.5, 0.5);

-- 10-11 empty but for the numbers; 12-13: right page to the bleed; 14-15: a caption.
INSERT INTO object (spread_id, kind, x, y, w, h, file, fx, fy) VALUES
  ((SELECT id FROM spread WHERE pos = 6), 'photo', 148, -3, 151, 216, 'scansione-16bit.tif', 0.5, 0.5);
INSERT INTO object (spread_id, kind, x, y, w, h, body, font, size) VALUES
  ((SELECT id FROM spread WHERE pos = 7), 'text', 158, 20, 128, 40, 'Colophon di prova: foto finte, fatte dai test.', 'serif', 11);
