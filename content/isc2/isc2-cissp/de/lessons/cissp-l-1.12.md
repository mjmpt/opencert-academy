---
id: cissp-l-1.12
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-1.12
lang: de
title: 'Sicherheitsbewusstsein, Ausbildung und Training: Methoden, Inhalte und Erfolgsmessung'
summary: Der Unterschied zwischen Awareness, Training und Ausbildung, wie Sie ein Programm aufbauen und wie Sie feststellen, ob es wirkt.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/50/r1/final
  title: SP 800-50 Rev. 1, Building a Cybersecurity and Privacy Learning Program (NIST)
  checked: 2026-11-23
  expect:
  - learning program
- url: https://csrc.nist.gov/glossary/term/phishing
  title: Phishing, glossary (NIST CSRC)
  checked: 2026-11-23
  expect:
  - phishing
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Szenario
Ein Fertigungsunternehmen erlitt einen Zahlungsbetrug, nachdem ein Buchhalter einer überzeugenden E-Mail gefolgt war, die scheinbar vom CEO stammte. Das Unternehmen führt bereits jährlich einen 45-minütigen Onlinekurs durch, den alle durchklicken. Die Abschlussquote liegt bei 98 Prozent, und die Klickrate bei Phishing-Tests beträgt noch immer 22 Prozent. Die Finanzleitung möchte wissen, warum die Schulung versagt hat und was geändert werden muss. Der Sicherheitsmanager soll ein Programm vorschlagen, das Awareness, Ausbildung und Training unterscheidet, auf Rollen abzielt, Messungen einsetzt und Verhalten verändert, nicht nur Abschlusslisten füllt.
:::

## Was Sie wissen müssen

### Drei verwandte Aktivitäten

NIST SP 800-50 trennt sie nach ihrem Zweck.

| Aktivität | Zweck | Zielgruppe | Beispiel |
|---|---|---|---|
| Awareness (Sicherheitsbewusstsein) | Aufmerksamkeit lenken und Menschen für Sicherheit sensibilisieren | Alle | Plakate, kurze Videos, Phishing-Hinweise |
| Training | Konkrete Fertigkeiten für eine Aufgabe vermitteln | Rollengruppen | Kurs zu sicherer Programmierung für Entwickler, Protokollanalyse für Analysten |
| Education (Ausbildung) | Tiefes, breites Fachwissen und berufliche Weiterentwicklung aufbauen | Sicherheitsfachkräfte | Hochschulkurs, Vorbereitung auf Zertifizierungen |

Awareness sagt: „Das ist wichtig.“ Training sagt: „So erfüllen Sie Ihren Teil.“ Ausbildung schafft die Expertise für Entwurf und Bewertung.

### Lebenszyklus des Programms

1. **Entwerfen (Design)**: Ziele an Risiken und Richtlinien knüpfen, Zielgruppen bestimmen, Methoden und Budget festlegen.
2. **Entwickeln (Develop)**: Inhalte erstellen, die zu den Rollen sowie zu Werkzeugen und Kultur der Organisation passen.
3. **Umsetzen (Implement)**: Termine planen, Führungskräften eine sichtbare Rolle geben, Logistik organisieren.
4. **Bewerten und verbessern (Evaluate and improve)**: Ergebnisse messen und Inhalte anpassen.

Unterstützung und Budget durch die obere Führungsebene sind die erste Voraussetzung. Ein Programm ohne Rückhalt der Leitung wird ignoriert.

### Segmentierung der Zielgruppen

| Gruppe | Bedarf |
|---|---|
| Alle Mitarbeitenden | Phishing, Passwörter und MFA, sicherer Umgang mit Daten, Meldeweg, physische Sicherheit, mobiles Arbeiten |
| Neueinstellungen | Einführung vor dem ersten Zugriff, Nutzungsrichtlinien, Ansprechpersonen |
| Führungskräfte | Pflicht zur Durchsetzung von Richtlinien, Freigabe von Zugriffen, Erkennen von Anzeichen für Innentäter |
| Geschäftsleitung | Gezielte Angriffe (Whaling), Entscheidungspflichten, Rollen bei Vorfällen |
| IT und Administratoren | Sichere Konfiguration, Umgang mit privilegierten Konten |
| Entwickelnde | Sichere Programmierung, häufige Schwachstellenklassen, Bedrohungsmodellierung |
| Kundenservice und Finanzen | Social Engineering, Zahlungsprüfung, Vorwand-Anrufe (Pretexting) |
| Auftragnehmer und Lieferanten | Geltende Richtlinien und Meldewege |
| Sicherheitsteam | Fortgeschrittene Fertigkeiten, Werkzeugschulungen, Zertifizierungen |

### Methoden

- Präsenz- oder virtuelle Schulungen und Workshops unter Leitung einer Lehrkraft.
- Kurze E-Learning-Module und Microlearning.
- Simulationen wie Phishing-Tests, Tabletop-Übungen und Capture-the-Flag-Veranstaltungen.
- Plakate, Newsletter, Intranetseiten, kurze Mittagsgespräche.
- Gamification und Anerkennung für gutes Verhalten, etwa für das Melden einer verdächtigen Nachricht.
- Just-in-Time-Hinweise, etwa ein Warnbanner bei externen E-Mails oder eine Erinnerung beim Hochladen einer Datei.
- Kultur und Vorbildfunktion der Führung: Führungskräfte, die Regeln einhalten, überzeugen mehr als jeder Kurs.

### Wichtige Themeninhalte

Social Engineering und Phishing in allen Formen (E-Mail, SMS, Sprache, Deepfake-Audio oder -Video), Passworthygiene und MFA, sicherer Einsatz von Cloud und privaten Geräten, Umgang mit sensiblen Daten, physische Sicherheitsgewohnheiten (Tailgating, Clean Desk), rasches Melden von Vorfällen, Datenschutzpflichten sowie Risiken generativer KI-Werkzeuge, wenn Mitarbeitende Unternehmensdaten dort einfügen. Inhalte sollten aktualisiert werden, wenn sich die Bedrohungslage verändert.

### Messung der Wirksamkeit

Abschlusszahlen zeigen Aktivität, nicht Verhalten. Bessere Kennzahlen sind:

- Klickrate bei Phishing-Simulationen und, noch wichtiger, die Meldequote.
- Zeit von der verdächtigen E-Mail bis zur Meldung.
- Anzahl realer Vorfälle durch menschliches Versagen im Zeitverlauf.
- Anzahl von Richtlinienverstößen und Wiederholungstätern.
- Wissenstests vor und nach dem Training.
- Umfrageergebnisse zu Sicherheitskultur und Handlungssicherheit.
- Anfragen beim Helpdesk zu Sicherheitsfragen.

Legen Sie Ausgangswerte und Ziele fest. Vergleichen Sie Gruppen. Nutzen Sie Ergebnisse zur Verbesserung der Inhalte, nicht nur zur Bestrafung einzelner Personen.

### Ethische und rechtliche Aspekte

Simulationen sollten fair sein und Tricks vermeiden, die Mitarbeitende verärgern, etwa gefälschte Bonusangebote in einer Krise. Schulungsnachweise können Sorgfaltspflichten (Due Care) sowie die Einhaltung gesetzlicher und vertraglicher Vorgaben belegen. Mitarbeitende müssen darüber informiert werden, dass das Programm existiert und was es misst.

### Verstärkung und Kultur

Menschen brauchen einen einfachen, schuldfreien Weg, Fehler zu melden. Eine Melde-Schaltfläche im E-Mail-Programm und eine Dankesantwort fördern frühe Meldungen. Wiederholte kurze Impulse wirken besser als ein jährlicher Vortrag.

## So funktioniert es in der Praxis

### Neugestaltung des Programms beim Fertigungsunternehmen

1. **Ausgangswert**: aktuelle Klickrate (22 Prozent), Meldequote (4 Prozent) und Zeit bis zur ersten Meldung (3 Stunden) messen.
2. **Segmentierung**: Finanzabteilung und Assistenz der Geschäftsleitung erhalten monatliche Kurzsitzungen zu Zahlungsbetrug und Business Email Compromise. Entwickelnde erhalten vierteljährlich ein Labor für sichere Programmierung. Alle Mitarbeitenden bekommen jeden Monat fünfminütige Module.
3. **Prozessänderung**: Jede Änderung einer Zahlungsanweisung erfordert einen Rückruf an eine bekannte Nummer. Das Training erklärt die Regel, und die Regel selbst blockiert den Betrug selbst dann, wenn jemand getäuscht wird.
4. **Werkzeuge**: Melde-Schaltfläche, Banner für externe E-Mails und automatische E-Mail-Filterung ergänzen.
5. **Messung**: jedes Quartal messen und an den Lenkungsausschuss berichten.

Ein Quartals-Dashboard kann wie folgt aussehen.

| Kennzahl | Ausgangswert | Q1 | Q2 | Ziel |
|---|---|---|---|---|
| Phishing-Klickrate | 22% | 15% | 9% | unter 8% |
| Meldequote bei simuliertem Phishing | 4% | 18% | 33% | über 40% |
| Median der Zeit bis zur Meldung | 3 h | 50 min | 20 min | unter 15 min |
| Per Rückruf geprüfte Zahlungsänderungen | nicht erfasst | 71% | 96% | 100% |
| Meldungen realer verdächtiger Mails durch Personal | 12 pro Monat | 40 | 75 | steigend |

Eine steigende Zahl an Meldungen ist eine gute Nachricht, weil sie zeigt, dass Menschen aufmerksam sind und Hinweise geben.

### Checkliste für eine Phishing-Simulation

```
- Ziel und Zielgruppe festlegen; Personalabteilung und Rechtsabteilung informieren
- Realistische, abwechslungsreiche Köder nutzen; erniedrigende oder ausbeuterische Themen meiden
- Beim Klick sofort einen kurzen Lernmoment bereitstellen
- Keine Einzelnamen veröffentlichen; wiederholtes riskantes Verhalten zuerst über Coaching eskalieren
- Gruppenergebnisse berichten; Inhalte für die schwächsten Themen anpassen
```

### Inhalte aktuell halten

Wenn eine neue Betrugsform auftaucht (etwa ein KI-Stimmklon-Anruf), ergänzen Sie einen kurzen Warnhinweis und aktualisieren die Module. Verknüpfen Sie Schulungen mit realen Vorfällen, ohne Namen zu nennen.

:::predict Nachweis: 98 Prozent haben den jährlichen Kurs abgeschlossen. Mitarbeitende im Finanzbereich folgen dennoch überzeugenden Nachrichten zu Zahlungsänderungen, und die simulierte Klickrate liegt weiterhin bei 22 Prozent. Was sollte die Sicherheitsleitung ändern und messen?
Die Leitung sollte Ausgangswerte beibehalten, den Finanzbereich mit kurzen, rollenspezifischen Übungen ansprechen und einen Prozess zur Zahlungsprüfung stärken, zum Beispiel einen Rückruf über eine zuvor bekannte Telefonnummer. Neben dem Abschluss sollte das Programm das Meldeverhalten, die Meldezeit, bestätigte Zahlungsänderungen und tatsächliche Vorfalltrends messen. Eine hohe Abschlussquote zeigt, dass Personen den Kurs beendet haben. Sie zeigt nicht, dass sie unter Druck ein sicheres Verfahren anwenden können. Die Anleitung sollte das Melden erleichtern und einzelne Personen nicht öffentlich beschämen. Wenn der Prozess selbst zulässt, dass eine einzige Nachricht Zahlungsdaten ändert, kann eine Schulung allein Betrug nicht zuverlässig verhindern. Die Verbindung von Verhaltensunterstützung und einer betrieblichen Prüfung schafft eine messbare Hürde, auch wenn eine Person getäuscht wird. Die Leitung sollte die Ergebnisse vierteljährlich mit der Finanzführung besprechen und Beispiele anpassen, wenn sich Zahlungsabläufe oder Meldewege ändern.
:::

```oca-lab
{
  "id": "cissp-112-training-branch",
  "type": "branch",
  "title": "Zahlungen sicherer machen",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Der Finanzbereich hat den jährlichen Kurs abgeschlossen, doch Mitarbeitende reagieren weiterhin auf Nachrichten zu Zahlungsänderungen. Worauf sollte die nächste Programmänderung den Schwerpunkt legen?",
      "choices": [
        {
          "label": "Dem Finanzbereich einen Rückrufprozess über eine bekannte Telefonnummer vermitteln und bestätigte Änderungen sowie Meldezeiten messen.",
          "verdict": "best",
          "outcome": "Die Maßnahme verbindet Rollenschulung mit einer messbaren Prozesskontrolle.",
          "explain": "Ein Rückruf über eine bereits gespeicherte Telefonnummer bietet Mitarbeitenden eine unabhängige Möglichkeit, eine Zahlungsänderung zu prüfen. Das Team kann messen, ob sie den Prozess tatsächlich nutzen.",
          "next": "second"
        },
        {
          "label": "Allen Beschäftigten denselben längeren Kurs schicken und nur den Abschluss erfassen.",
          "verdict": "avoid",
          "outcome": "Im Entwurf ist eine wichtige Prüfung noch nicht nachgewiesen.",
          "explain": "Die hohe Teilnahme zeigt bereits, dass Mitarbeitende den Kurs besucht haben. Dasselbe Material zu wiederholen, löst das Problem bei der Zahlungsfreigabe nicht."
        }
      ]
    },
    "second": {
      "prompt": "Bei der nächsten Übung klicken weniger Personen, aber für drei Zahlungsänderungen fehlt ein dokumentierter Rückruf. Was sollte die Programmverantwortung berichten?",
      "choices": [
        {
          "label": "Klickrate und Ausnahmen bei Rückrufen getrennt ausweisen und die versäumten Prüfungen mit dem Finanzbereich besprechen.",
          "verdict": "best",
          "outcome": "Die Auswertung misst sowohl das Erkennen als auch die Zahlungskontrollen.",
          "explain": "Eine niedrigere Klickrate belegt nicht, dass Mitarbeitende Änderungen überprüft haben. Die dokumentierten Ausnahmen zeigen, wo weitere Übung nötig ist."
        },
        {
          "label": "Das Programm allein aufgrund der niedrigeren Klickrate für erfolgreich erklären.",
          "verdict": "avoid",
          "outcome": "Drei ungeprüfte Zahlungsänderungen blieben unbearbeitet.",
          "explain": "Die Klickrate misst eine Reaktion auf eine Nachricht. Im Finanzprozess ist außerdem eine unabhängige Bestätigung nötig, bevor sich Zahlungsdaten ändern."
        }
      ]
    }
  }
}
```

:::warning Häufige Fehler
- **Abschlüsse als Erfolg zählen.** Messen Sie Verhaltensänderungen.
- **Ein Kurs für alle.** Rollenspezifische Inhalte wirken deutlich besser.
- **Strafkultur.** Angst führt zum Verheimlichen von Fehlern. Belohnen Sie Meldungen.
- **Nur jährliche Schulung.** Häufige, kurze Auffrischungen schlagen einen jährlichen Marathon.
- **Schulung statt Prozesskorrektur.** Kontrollen wie Rückrufprüfung und E-Mail-Filterung unterstützen die Menschen.
- **Veraltetes Material.** Bedrohungen wandeln sich, daher müssen Inhalte aktualisiert werden.
:::

:::exam-lens Prüfungsschwerpunkt
- Unterscheiden Sie Awareness, Training und Ausbildung nach Zweck und Zielgruppe.
- Wählen Sie die Methode, die zu einer bestimmten Zielgruppe und einem Ziel passt.
- Erkennen Sie Kennzahlen, die Verhaltensänderungen zeigen, nicht bloße Teilnahme.
- Erkennen Sie Management-Unterstützung, rollenbasierte Inhalte und laufende Verstärkung als Erfolgsfaktoren.
- Wählen Sie Antworten, die Schulung mit Prozess- und technischen Kontrollen verbinden.
:::

## Zusammenfassung

- Awareness weckt Aufmerksamkeit, Training vermittelt Arbeitsfertigkeiten und Ausbildung entwickelt tiefe Expertise.
- Richten Sie Programme an Zielgruppen, Risiken und Richtlinien aus und erneuern Sie sie bei neuen Bedrohungen.
- Nutzen Sie vielfältige Methoden, Simulationen und Just-in-Time-Hinweise.
- Messen Sie Klick- und Meldequoten, Vorfalltrends und Verhalten statt nur Abschlüsse.
- Schaffen Sie eine schuldfreie Meldekultur mit sichtbarer Unterstützung durch die Führung.
- Kombinieren Sie Schulung mit Prozess- und technischen Schutzmaßnahmen.
