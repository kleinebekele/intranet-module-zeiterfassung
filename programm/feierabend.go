package main

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/ncruces/zenity"
)

// Feierabend-Erinnerung: zeigt, was zum Tagessoll und zum Wochensoll noch fehlt, und „Später …"
// fragt nach einer Zeit – erneut erinnern oder Gehen automatisch buchen.

// Ziel im Feierabend-Dialog: Tagessoll oder Wochensoll voll.
type sollZiel struct {
	name string // „Tagessoll voll"
	um   time.Time
}

// Zeilen zum Soll: Tagessoll (ohne Vorsprung gerechnet) und Woche (Saldo Mo bis heute).
// Leer bei Schicht laut Dienstplan oder ohne Tagessoll.
func (a *App) sollStand(s *Status, jetzt time.Time) (zeilen []string, ziele []sollZiel) {
	if s.Schicht != nil || s.SollHeute <= 0 {
		return nil, nil
	}
	heute := a.heuteBisher(s, jetzt)

	if rest := s.SollHeute - heute; rest > 0 {
		zeile := "Tagessoll " + dauer(s.SollHeute) + " Std.: noch " + dauer(rest) + " Std."
		if um, ok := a.zielZeit(s, jetzt, s.SollHeute); ok {
			zeile += " → ab " + um.Format("15:04") + " Uhr"
			ziele = append(ziele, sollZiel{"Tagessoll voll", um})
		}
		zeilen = append(zeilen, zeile)
	} else {
		zeilen = append(zeilen, "Tagessoll "+dauer(s.SollHeute)+" Std.: erfüllt (+"+dauer(-rest)+" Std.)")
	}

	// Montags gibt es keine Vortage – die Woche wäre dasselbe wie der Tag.
	if s.WocheSaldo == 0 {
		return zeilen, ziele
	}
	ziel := s.SollHeute - s.WocheSaldo // heute nötig, damit die Woche bis heute aufgeht
	switch rest := ziel - heute; {
	case rest <= 0:
		zeilen = append(zeilen, "Woche bis heute: "+dauer(-rest)+" Std. Vorsprung")
	default:
		zeile := "Woche bis heute: noch " + dauer(rest) + " Std."
		maxTag := s.Regeln.MaxTag
		if maxTag <= 0 {
			maxTag = 600
		}
		if um, ok := a.zielZeit(s, jetzt, ziel); ok && ziel <= maxTag {
			zeile += " → ab " + um.Format("15:04") + " Uhr"
			ziele = append(ziele, sollZiel{"Wochensoll voll", um})
		} else if ziel > maxTag {
			zeile += " (heute nicht mehr in " + dauer(maxTag) + " Std.)"
		}
		zeilen = append(zeilen, zeile)
	}
	return zeilen, ziele
}

// Uhrzeit, zu der das Ziel (Minuten heute) erreicht ist – samt noch fälliger Pflichtpausen.
// Nur eingestempelt und solange das Ziel noch vor einem liegt.
func (a *App) zielZeit(s *Status, jetzt time.Time, ziel int) (time.Time, bool) {
	heute := a.heuteBisher(s, jetzt)
	if s.Zustand != "da" || heute >= ziel {
		return time.Time{}, false
	}
	rest := ziel - heute
	block := s.BlockMinuten + int(jetzt.Sub(a.geholtAm).Minutes())
	return jetzt.Add(time.Duration(rest+nochPflichtpause(s, ziel, rest, block)) * time.Minute), true
}

// Text der Feierabend-Erinnerung.
func feierabendText(heuteMin int, grund string, stand []string) string {
	text := "Du hast heute " + dauer(heuteMin) + " Std. gearbeitet.\n" + grund
	if len(stand) > 0 {
		text += "\n\n" + strings.Join(stand, "\n")
	}
	return text + "\n\nFeierabend? Gehen buchen?"
}

func (a *App) feierabendFolge(text string, ziele []sollZiel) {
	a.folge(false, func() {
		// „Abbrechen" in der Zeitauswahl führt zurück zu dieser Frage.
		for {
			switch a.frage(text, "Gehen", "Später …", "") {
			case antwortWeg:
				return // geschlossen: kommt beim nächsten Takt wieder
			case antwortJa:
				a.stempeln("gehen")
				return
			}
			if a.feierabendSpaeter(ziele) {
				return
			}
		}
	})
}

// Ein Eintrag der „Später …"-Auswahl: erneut melden zu dieser Zeit.
type spaeterWahl struct {
	text string
	um   time.Time
}

// Heutige Gesamtzeiten, bei denen „Später …" erneut melden kann.
var feierabendGesamt = []int{510, 540, 570, 600}

// Zuerst „wenn das Wochensoll voll ist", dann bei insgesamt 8:30/9/9:30/10 Std. heute –
// jeweils mit Uhrzeit (samt noch fälliger Pflichtpausen); schon Erreichtes fällt weg.
func (a *App) feierabendWahlen(s *Status, jetzt time.Time, ziele []sollZiel) []spaeterWahl {
	var wahlen []spaeterWahl
	for _, z := range ziele {
		if z.name == "Wochensoll voll" && z.um.After(jetzt) {
			wahlen = append(wahlen, spaeterWahl{"Wochensoll voll (" + z.um.Format("15:04") + " Uhr)", z.um})
		}
	}
	for _, m := range feierabendGesamt {
		if um, ok := a.zielZeit(s, jetzt, m); ok {
			wahlen = append(wahlen, spaeterWahl{"Insgesamt " + strings.TrimSuffix(dauer(m), ":00") + " Std. heute (" + um.Format("15:04") + " Uhr)", um})
		}
	}
	return wahlen
}

// „Später …": Zeitpunkt wählen; nichts mehr zur Auswahl = in 30 Min. erneut.
// false = „Abbrechen" (zurück zur Feierabend-Frage).
func (a *App) feierabendSpaeter(ziele []sollZiel) bool {
	jetzt := time.Now()
	ruhe := 30 * time.Minute
	if s := a.aktuell(); s != nil {
		if wahlen := a.feierabendWahlen(s, jetzt, ziele); len(wahlen) > 0 {
			texte := make([]string, len(wahlen))
			for n, w := range wahlen {
				texte[n] = w.text
			}
			wahl, err := zenity.List("Wann soll ich mich wieder melden?", texte, zenity.Title(titel), fensterSymbol(), a.kontext(),
				zenity.DefaultItems(texte[0]), zenity.OKLabel("Übernehmen"), zenity.CancelLabel("Abbrechen"))
			if a.abgebrochen() {
				return true
			}
			if err != nil {
				return false
			}
			for _, w := range wahlen {
				if w.text == wahl {
					ruhe = w.um.Sub(jetzt)
				}
			}
		}
	}
	a.ruhe("feierabend", ruhe)
	protokoll(fmt.Sprintf("Erinnerung feierabend in %d Min.", int(math.Ceil(ruhe.Minutes()))))
	return true
}
