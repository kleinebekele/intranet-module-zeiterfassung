# Zeiterfassung – PC-Programm (Windows)

Kleines Programm im Infobereich (neben der Uhr). Es **misst nichts**: Es fragt beim Windows-Start
„Arbeitszeit beginnen?“, erinnert an Pause (vor 6 Std. am Stück), Feierabend (Schichtende laut Dienstplan,
sonst Tagessoll, sonst Ende der Kernzeit) und die Höchstarbeitszeit – gebucht wird nur, was man anklickt.

- **Einrichten:** Im Intranet unter „Meine Zeiten → PC-Programm“ herunterladen, „Gerät verbinden“, den
  Verbindungscode beim ersten Start einfügen. Das Programm kopiert sich nach `%LOCALAPPDATA%\Programs\Zeiterfassung`
  und trägt sich in den Autostart des Benutzers ein (abschaltbar im Menü). Keine Adminrechte nötig.
- **Weg vom Rechner** (gesperrt, Ruhezustand, abgemeldet, aus): Das Programm merkt sich nur den Beginn (lokal,
  `lebenszeichen.txt` jede Minute, `abwesend-seit.txt` beim Sperren) und bucht nichts. Beim Zurückkommen:
  unter 15 Min. nichts (bleibt Arbeitszeit), ab 15 Min. „War das eine Pause?“ (Ja → Pause rückwirkend), ab 2 Std.
  „Arbeitsende um …?“. War der Rechner aus bzw. neu gestartet (Windows-Updates), bleibt es bis 30 Min. Arbeitszeit.
  Bleibt die Abwesenheit Arbeitszeit, obwohl inzwischen eine Pause Pflicht war, fragt das Programm nach deren
  Beginn und trägt die fehlende Mindestpause ein (ohne Angabe ab Beginn der Abwesenheit).
  Rechner über Nacht aus, ohne zu gehen: Am nächsten Morgen wird „Gehen“ zum Zeitpunkt des Ausschaltens eingetragen
  und das Programm meldet Uhrzeit und Tagessumme.
  Solange gesperrt, keine Erinnerungen. „Beenden“ über das Menü fragt nach „Gehen“.
- **Gehen in …** (Rechtsklick): Gehen in 5/10/15/20/30/45/60 Min. vormerken – der Plan liegt im Intranet, gebucht wird
  dort zur gewählten Zeit, auch wenn der Rechner dann gesperrt oder aus ist (später entdeckt: zur geplanten Zeit
  nachgetragen). Bis dahin steht „Gehen um … geplant“ im Menü (mit „aufheben“, auch unter „Meine Zeiten“), die
  Feierabend-Erinnerung schweigt. Beginnen/Gehen von Hand hebt den Plan auf.
- **Startfrage:** „Ja, beginnen …“ (ebenso Menü „Beginnen …“) fragt nach dem Beginn – jetzt oder vor 1–15 Minuten (nie vor das letzte Gehen).
- **Pause:** Fenster mit 15/30/45/60 Min. und – bei gekoppeltem Teams – Statusnachricht. Nach der gewählten Dauer
  fragt das Programm nur „Pause beenden?“; ohne Antwort bleibt es Pause (nichts wird automatisch gebucht).
  Das Pausenende (auch aus Statusvorlagen) und der Ablauf einer Statusvorlage mit Rückfrage liegen im Intranet und
  überstehen Neustarts und Gerätewechsel; `pause-bis.txt` ist nur der Zwischenspeicher ohne Netz.
- **Tagesübersicht** (Mouseover am Uhr-Symbol und vollständig im Rechtsklick-Menü): heutige Abschnitte mit Dauer,
  Pausen dazwischen (unter 15 Min. „zu kurz“), nächste fällige Pause (6 Std. am Stück, 30 Min. ab 6 Std., 45 Min. ab
  9 Std.) und Feierabend. Der Mouseover zeigt nur 63 Zeichen: Summe, nächste Pause, Feierabend.
  Woche (Saldo Mo bis gestern): Ein Vorsprung verschiebt „Feierabend ab …“ nach vorn (auch die Erinnerung). Fehlt
  noch Zeit, steht darunter „Wochensoll ab …“ – nicht, wenn man dafür über 10 Std. am Tag käme.
- **Feierabend-Erinnerung:** zeigt „Tagessoll: noch … → ab …“ (ohne Vorsprung gerechnet) und „Woche bis heute:
  noch … → ab …“ bzw. den Vorsprung. „Später …“ fragt, wann sie sich wieder meldet: wenn das Wochensoll voll ist
  oder bei insgesamt 8:30/9/9:30/10 Std. heute, jeweils mit Uhrzeit (Abbrechen = zurück zur Frage).
  Fehlen der Woche weniger als 30 Min. über das Tagessoll hinaus, meldet sie sich erst mit vollem Wochensoll.
- **Aufwachen aus dem Ruhezustand:** Sieht die Sperrprüfung den Sperrbildschirm vor dem Minutentakt, beginnt die
  Abwesenheit trotzdem beim letzten Lebenszeichen – sonst blieb morgens die Startfrage aus (bis 1.16).
- **Pausenpflicht (6 Std. am Stück):** Warnung 15 Min. vorher, erneut 5 Min. vorher; reagiert niemand, trägt das
  Programm die Pause an der Grenze selbst ein und meldet das (nur „OK“). Beendet wird sie nur per Klick.
- **Immer nur ein Fenster:** Weitere Meldungen warten, bis das offene Fenster beantwortet ist; Menüpunkte melden
  „erst das offene Fenster beantworten“. Ausnahme Pausenpflicht: Jede Stufe schließt alle offenen Fenster (auch
  Folgefenster wie „Wie lange machst du Pause?“); was dabei geschlossen wurde, fragt das Programm danach erneut.
  Alle Fenster liegen „immer oben“, nehmen aber nicht die Tastatur weg (das verhindert Windows ohnehin).
- **Statusvorlagen:** Rechtsklick → „Statusvorlagen“ zeigt die eigenen Vorlagen aus dem Intranet (Meine Zeiten → Teams):
  Teams-Status + Text für 5 Min. oder 15–300 Min., danach automatisch zurück oder nach Rückfrage; optional zugleich Pause buchen.
  „Teams wieder auf Verfügbar“ beendet eine Vorlage vorzeitig. „Neue Statusvorlage …“ legt eine Vorlage in sechs
  kleinen Fenstern an (Name, Dauer, Teams-Status, Text, Rückkehr, Pause) und speichert sie im Intranet.
  Bei abgelaufener Vorlage bzw. Pause: „Erneut erinnern …“ in 5/10/15/20/30/45/60 Min.
- **Höchstarbeitszeit (10 Std.):** Fenster „Feierabend (Gehen buchen)“ oder „Pause vergessen“ – dann Dauer (15–300 Min.)
  und Beginn wählen, die Pause wird nachgetragen und es geht weiter.
- **Teams:** Ist Teams unter „Meine Zeiten“ gekoppelt, fragt das Programm bei einem Wechsel auf „Offline“ (während
  eingestempelt) nach dem Arbeitsende und beim Wechsel zurück auf online nach dem Arbeitsbeginn.
- **Protokoll:** `%APPDATA%\Zeiterfassung\protokoll.txt` (Fehlersuche).
- **Automatisches Update:** Das Intranet meldet im Status die neueste Version (aus `resources/programm/version.json`).
  Ist sie neuer, lädt das Programm sie still nach, prüft die SHA-256-Prüfsumme, benennt die laufende Datei in
  `Zeiterfassung.alt.exe` um, setzt die neue ein und startet neu (`--nach-update`, ohne Startfragen).

**Neue Version veröffentlichen:** Nummer in `VERSION` erhöhen, `.\bauen.ps1` (Go nötig) – schreibt
`resources/programm/Zeiterfassung.exe` und `version.json`. Beides committen, Modul taggen, deployen: Die Programme
aktualisieren sich innerhalb von 5 Minuten selbst. Schnittstelle: siehe README des Moduls („PC-Programm“).

Nicht signiert: Windows SmartScreen fragt beim ersten Start nach („Weitere Informationen → Trotzdem ausführen“).
