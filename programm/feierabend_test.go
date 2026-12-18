package main

import (
	"strings"
	"testing"
)

// Feierabend-Meldung mit Vorsprung: Tagessoll noch offen, Woche schon voll – und umgekehrt.
func TestSollStand(t *testing.T) {
	jetzt := um("16:00")
	a := &App{geholtAm: jetzt}
	neu := func(heute, saldo int) *Status {
		s := &Status{Zustand: "da", HeuteMinuten: heute, BlockMinuten: 30, SollHeute: 480, WocheSaldo: saldo,
			Abschnitte: []Zeitraum{{"08:00", "12:00"}, {"12:30", ""}}}
		s.Regeln.MaxBlock, s.Regeln.MaxTag = 360, 600
		return s
	}

	zeilen, ziele := a.sollStand(neu(420, 60), jetzt)
	if strings.Join(zeilen, "|") != "Tagessoll 8:00 Std.: noch 1:00 Std. → ab 17:00 Uhr|Woche bis heute: 0:00 Std. Vorsprung" || len(ziele) != 1 {
		t.Errorf("Vorsprung: %q %v", zeilen, ziele)
	}

	zeilen, ziele = a.sollStand(neu(480, -90), jetzt)
	if strings.Join(zeilen, "|") != "Tagessoll 8:00 Std.: erfüllt (+0:00 Std.)|Woche bis heute: noch 1:30 Std. → ab 17:45 Uhr" || len(ziele) != 1 || ziele[0].name != "Wochensoll voll" {
		t.Errorf("Rückstand: %q %v", zeilen, ziele)
	}

	// Montag: keine Wochenzeile.
	if zeilen, _ := a.sollStand(neu(480, 0), jetzt); len(zeilen) != 1 {
		t.Errorf("Montag: %q", zeilen)
	}

	// Später-Auswahl: zuerst Wochensoll, dann insgesamt 8:30/9/9:30/10 Std. (8 Std. sind erreicht, 45 Min. Pause fällig ab 9 Std.).
	w := a.feierabendWahlen(neu(480, -90), jetzt, ziele)
	var texte []string
	for _, x := range w {
		texte = append(texte, x.text)
	}
	if strings.Join(texte, "|") != "Erneut melden, wenn das Wochensoll voll ist (ab 17:45 Uhr)|"+
		"Erneut melden bei insgesamt 8:30 Std. heute (ab 16:30 Uhr)|Erneut melden bei insgesamt 9 Std. heute (ab 17:00 Uhr)|"+
		"Erneut melden bei insgesamt 9:30 Std. heute (ab 17:45 Uhr)|Erneut melden bei insgesamt 10 Std. heute (ab 18:15 Uhr)" {
		t.Errorf("Auswahl:\n%s", strings.Join(texte, "\n"))
	}
	t.Log("\n" + feierabendText(480, "Dein Tagessoll von 8:00 Std. ist erreicht.", zeilen))
}
