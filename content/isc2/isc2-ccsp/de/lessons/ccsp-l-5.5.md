---
id: ccsp-l-5.5
exam: isc2-ccsp
exam_version: Exam outline effective 2026-08-01
objective_ids:
- ccsp-5.5
lang: de
title: Steuerung der Kommunikation mit relevanten Parteien
summary: 'Wie die Sicherheitskommunikation im Cloud-Betrieb gesteuert wird: Kommunikation mit Herstellern und Anbietern, Kunden, Partnern, Aufsichtsbehörden
  und weiteren Stakeholdern vor, während und nach Vorfällen mit klaren Kanälen, Zeitplänen und Inhalten.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
  title: NIST SP 800-61 Rev. 3, Incident Response Recommendations
  checked: 2026-11-24
  expect:
  - incident response
- url: https://commission.europa.eu/law/law-topic/data-protection_en
  title: Data protection (European Commission)
  checked: 2026-11-24
  expect:
  - data protection
- url: https://www.iso.org/standard/27001
  title: ISO/IEC 27001
  checked: 2026-11-24
  expect:
  - '27001'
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
Ein SaaS-Anbieter für Zahnarztpraxen erleidet einen Ransomware-Angriff auf einen unterstützenden Dienst. Innerhalb einer Stunde rufen Praxen an, der Support des Cloud-Anbieters bittet um Details, ein Journalist schreibt dem CEO eine E-Mail, die 72-Stunden-Frist der Datenschutzbehörde läuft möglicherweise bereits und die Cyber-Versicherung verlangt eine Meldung, bevor forensische Dienstleister beauftragt werden dürfen. Die Kommunikation am ersten Tag verläuft schlecht: Verschiedene Mitarbeitende geben den Praxen unterschiedliche Auskünfte, und ein Tweet eines Entwicklers wird in der Presse zitiert. Der Security Manager soll einen Kommunikationsplan für die Zukunft erstellen.
:::

## Was Sie wissen müssen

### Wer die relevanten Parteien sind

| Partei | Informationsbedarf | Typischer Kanal |
|---|---|---|
| Kunden | Auswirkungen auf Dienst und Daten, empfohlene Maßnahmen, Updates | Statusseite, E-Mail, Account Manager |
| Cloud-Anbieter und Hersteller | Technische Details zur Unterstützung, Abstimmung bei geteilten Verantwortlichkeiten | Support-Fälle, Technical Account Manager, Sicherheitskontakte |
| Partner | Auswirkungen auf Integrationen und gemeinsam genutzte Daten | Partner Manager, vereinbarte Sicherheitskontakte |
| Aufsichtsbehörden | Vorgeschriebene Meldungen mit erforderlichen Inhalten und Fristen | Offizielle Formulare und Portale |
| Strafverfolgungsbehörden | Informationen für strafrechtliche Ermittlungen | Über die Rechtsabteilung |
| Versicherer | Meldung gemäß Policenbedingungen, Freigabe von Dienstleistern | Makler- oder Versicherer-Hotline |
| Mitarbeitende | Was passiert ist, was gesagt werden darf und was nicht | Interne Kanäle |
| Medien und Öffentlichkeit | Zutreffende Stellungnahmen | Ausschließlich Kommunikationsteam |

### Kommunikation vor Vorfällen

- **Kontaktlisten** für alle Parteien, gespeichert außerhalb der Systeme, die ausfallen können.
- **Verträge und SLAs** mit Meldepflichten in beide Richtungen (Anbieter an Kunde, Kunde an eigene Kunden).
- **Vorlagen** für häufige Situationen, geprüft durch die Rechtsabteilung.
- **Rollen**: Wer extern sprechen darf (Sprecher), wer Meldungen freigibt und wer sich um Aufsichtsbehörden kümmert.
- **Übungen**, die auch die Kommunikation einschließen.

### Kommunikation während Vorfällen

- Kommunizieren Sie **frühzeitig, präzise und konsistent**: was bekannt ist, was noch nicht bekannt ist, was unternommen wird, was Kunden tun sollten und wann das nächste Update folgt.
- Nutzen Sie eine **zentrale Informationsquelle (Single Source of Truth)** (Statusseite oder Vorfallsseite) und halten Sie sie aktuell.
- Vermeiden Sie Spekulationen und Schuldzuweisungen; legen Sie keine Details offen, die Angreifern helfen oder Ermittlungen gefährden.
- Stimmen Sie sich bei gemeinsamen Vorfällen mit den Anbietern ab und wahren Sie die Vertraulichkeit anderer Mandanten.
- Halten Sie **gesetzliche Fristen** ein: So verlangt beispielsweise die DSGVO die Meldung einer Verletzung des Schutzes personenbezogener Daten an die Aufsichtsbehörde binnen 72 Stunden nach Bekanntwerden, sofern kein Risiko unwahrscheinlich ist, sowie die unverzügliche Benachrichtigung betroffener Personen bei hohem Risiko. Branchenbezogene und nationale Vorschriften sehen weitere Fristen vor.

### Nach Vorfällen

Veröffentlichen Sie eine für die Zielgruppe geeignete Nachbetrachtung, verfolgen Sie gegebene Zusagen nach, aktualisieren Sie Verträge und Vorlagen und übernehmen Sie Erkenntnisse (Lessons Learned) in den Plan.

### Kommunikation im Normalbetrieb

Kommunikation gehört auch zum Tagesgeschäft: Änderungs- und Wartungsmitteilungen an Kunden, Veröffentlichung von Schwachstellen und Sicherheitshinweisen, Transparenzberichte sowie Abstimmung mit Herstellern zu bevorstehenden Änderungen und End-of-Life-Terminen.

### Kommunikation mit Anbietern im Normalbetrieb

Der Großteil der Kommunikation mit Anbietern findet außerhalb von Vorfällen statt: Support-Fälle, Hinweise zum Dienstzustand, Änderungs- und Abkündigungsmitteilungen, Account Reviews und Vertragsverlängerungen. Benennen Sie für jede Anbieterbeziehung verantwortliche Personen, die Hinweise lesen, an Reviews teilnehmen und Probleme eskalieren. Abonnieren Sie mit den Sicherheits- und Betriebsteams die Sicherheitsbulletins der Anbieter. Folgen Sie bei gemeinsamen Vorfällen (etwa einem Anbieterausfall, der viele Kunden betrifft) den offiziellen Statuskanälen des Anbieters, verlassen Sie sich nicht auf Gerüchte und informieren Sie gleichzeitig Ihre eigenen Kunden über die Auswirkungen auf Ihre Dienste.

## So funktioniert es in der Praxis

Der Kommunikationsplan des Managers:

1. **Rollen**: Incident Commander (Betrieb), Kommunikationsleitung (Marketingdirektion), Leitung Recht, Kundenleitung (Support-Leitung), Ansprechperson für Aufsichtsbehörden (Datenschutzbeauftragter). Ausschließlich Kommunikationsleitung und CEO sprechen mit Medien.
2. **Statusseite**, gehostet bei einem separaten Anbieter, bei schwerwiegenden Vorfällen alle 30 Minuten aktualisiert.
3. **Vorlagen** für Erstmitteilung, Update und Abschluss mit Platzhaltern für Auswirkungen, Maßnahmen und den Zeitpunkt des nächsten Updates.
4. **Regulatorische Matrix**: DSGVO-Aufsichtsbehörde innerhalb von 72 Stunden, Vorschriften der Gesundheitsbehörden für Patientendaten der Praxen, unverzügliche Benachrichtigung der Praxen (als Verantwortliche), damit diese ihren eigenen Pflichten nachkommen können.
5. **Abstimmung mit dem Anbieter**: Sicherheitskontakt und Support-Plan des Cloud-Anbieters auf der Kontaktliste; der Vertrag legt gegenseitige Meldefristen fest.
6. **Social-Media-Richtlinie**: Mitarbeitende veröffentlichen keine Beiträge über Vorfälle; alle externen Aussagen laufen über die Kommunikationsleitung.
7. **Übungen**: zweimal jährlich, einschließlich simulierter Presseanfragen und einer Übung zur Behördenmeldung.

Vorlage für eine erste Kundenmitteilung:

```
Betreff: Dienststörung bei der Terminplanung: Update 1 (10:30 UTC)
Was ist passiert: Um 08:40 UTC haben wir einen Sicherheitsvorfall festgestellt, der einen unterstützenden Dienst betrifft.
Auswirkungen: Die Terminplanung ist nicht verfügbar. Bisher liegen uns keine Hinweise auf einen Zugriff auf Patientendaten vor; wir untersuchen dies weiter.
Was wir tun: Der betroffene Dienst ist isoliert; externe Experten unterstützen uns.
Was Sie tun sollten: Nutzen Sie den gestern versendeten Offline-Export des Terminplans und antworten Sie nicht auf E-Mails, die nach Zugangsdaten fragen.
Nächstes Update: 12:00 UTC auf status.example-dental.com
```

### Rollen von Verantwortlichem und Auftragsverarbeiter in der Kommunikation

Erleidet ein Anbieter (Auftragsverarbeiter) eine Datenschutzverletzung, die personenbezogene Daten von Kunden betrifft, muss er seine Kunden (Verantwortliche) unverzüglich informieren, damit diese ihren eigenen Meldepflichten nachkommen können. Verträge sollten Fristen sowie die vom Auftragsverarbeiter bereitzustellenden Informationen festlegen.

:::predict Nachweis prüfen: Ein Vorfall bei einem Cloud-Dienst betrifft eine gemeinsam genutzte Plattform, doch nur ein Mandant hat eine mögliche Offenlegung bestätigt. Der Anbieter hat eine technische Statusmeldung, und beim Kunden gibt es eine eigene Datenschutzkontaktperson. Wer sollte als Nächstes was mitteilen?

Die Vorfallkoordination sollte mit dem Anbieter, der Sicherheitsleitung des Kunden, der Datenschutzkontaktperson und dem Rechtsteam bestätigte Fakten und den Zeitpunkt der nächsten Aktualisierung abstimmen. Der Anbieter kann Umfang des Plattformfehlers und Stand der Eindämmung melden. Der Kunde entscheidet anhand der bestätigten Auswirkungen auf seinen Mandanten über seine eigenen Pflichten und genehmigten Mitteilungen. Technische Erkenntnisse, Unsicherheiten und offene Entscheidungen getrennt halten. Solange die Prüfung der Nachweise noch läuft, nicht versprechen, dass keine Daten betroffen waren. Für jede Mitteilung die verantwortliche Person und Zielgruppe festhalten. Ein mit Zeitstempeln versehenes Entscheidungsprotokoll führen, damit spätere Aktualisierungen neu bestätigte Fakten von früheren Schätzungen unterscheiden können. Kann der Anbieter den Umfang für den Mandanten noch nicht bestimmen, angeben, welche Nachweise geprüft werden und wann der Kunde das Ergebnis erhält. So hat jede Partei einen klaren nächsten Schritt, ohne eine offene Frage als beantwortet darzustellen.
:::

```oca-lab
{
  "id": "ccsp-5-5-incident-communications",
  "type": "branch",
  "title": "Aktualisierungen zum Vorfall abstimmen",
  "start": "facts",
  "nodes": {
    "facts": {
      "prompt": "Ein Anbieter bestätigt einen Plattformfehler, während die Auswirkungen auf Mandanten noch geprüft werden. Was gehört in die erste Mitteilung an den Kunden?",
      "choices": [
        {
          "label": "Mitteilen, dass keine Kundendaten betroffen waren.",
          "verdict": "avoid",
          "outcome": "Die Mitteilung enthält eine unbelegte Zusicherung.",
          "explain": "Die Auswirkungen auf den Mandanten werden noch geprüft."
        },
        {
          "label": "Bestätigte Fakten zur Plattform, bekannte Unsicherheiten, verantwortliche Person und Zeitpunkt der nächsten Aktualisierung.",
          "verdict": "best",
          "outcome": "Der Kunde erhält eine klar eingegrenzte und hilfreiche Aktualisierung.",
          "explain": "Eine klare Benennung von Unsicherheiten verhindert, dass ungeprüfte Auswirkungen als Fakten erscheinen.",
          "next": "audience"
        }
      ]
    },
    "audience": {
      "prompt": "Die Datenschutzkontaktperson fragt, ob dieselbe technische Mitteilung an alle Zielgruppen gesendet werden kann. Was ist der richtige nächste Schritt?",
      "choices": [
        {
          "label": "Sie unverändert für Kunden, Aufsichtsbehörden und interne Teams wiederverwenden.",
          "verdict": "avoid",
          "outcome": "Dabei können unterschiedliche Entscheidungen und Pflichten übersehen werden.",
          "explain": "Jede Zielgruppe benötigt genehmigte und relevante Informationen."
        },
        {
          "label": "Zielgruppengerechte Mitteilungen mit den verantwortlichen Personen aus Recht und Datenschutz abstimmen.",
          "verdict": "best",
          "outcome": "Die Mitteilungen durchlaufen den richtigen Genehmigungsweg.",
          "explain": "Die Verantwortlichen können Umfang, Pflichten und Zeitplan prüfen."
        }
      ]
    }
  }
}
```

:::warning Häufige Fehler
- **Widersprüchliche Aussagen verschiedener Mitarbeitender.** Das Vertrauen bricht zusammen. Nutzen Sie eine zentrale Informationsquelle und freigegebene Sprecher.
- **Abwarten bis zur vollständigen Aufklärung vor jeder Äußerung.** Kunden erfahren es zuerst von anderen. Kommunizieren Sie frühzeitig, was bekannt ist.
- **Versäumen gesetzlicher Fristen.** Es drohen Bußgelder und Reputationsschäden. Führen Sie eine regulatorische Matrix.
- **Kontaktlisten nur in betroffenen Systemen gespeichert.** Niemand kann darauf zugreifen. Halten Sie Offline-Kopien bereit.
- **Zu viele technische Details öffentlich teilen.** Angreifer profitieren davon. Teilen Sie, was Kunden benötigen.
- **Keine Nachverfolgung nach dem Vorfall.** Zusagen geraten in Vergessenheit. Erfassen und schließen Sie offene Punkte.
- **Keine verantwortliche Person für Anbieterhinweise.** Wichtige Änderungen und Sicherheitsbulletins bleiben ungelesen. Benennen Sie je Anbieter eine zuständige Person.
- **Zusagen zu Zeitplänen, die nicht haltbar sind.** Verpasste Termine schaden dem Vertrauen. Nennen Sie realistische Update-Zeiten.
:::

:::exam-lens Prüfungsschwerpunkt
- Relevante Parteien und ihren Informationsbedarf identifizieren: Kunden, Anbieter, Hersteller, Partner, Aufsichtsbehörden.
- Kommunikation vor, während und nach Vorfällen mit Rollen, Kanälen und Vorlagen planen.
- Meldepflichten erfüllen, einschließlich der Pflichten von Verantwortlichen und Auftragsverarbeitern.
- Mit Anbietern und Herstellern bei geteilten Verantwortlichkeiten zusammenarbeiten.
:::

## Zusammenfassung

- Unterschiedliche Parteien benötigen unterschiedliche Informationen über verschiedene Kanäle.
- Bereiten Sie Kontakte, Rollen, Vorlagen und Vertragsbedingungen im Voraus vor.
- Kommunizieren Sie während Vorfällen frühzeitig, präzise, konsistent und planmäßig.
- Behördliche Meldungen unterliegen strengen inhaltlichen Vorgaben und Fristen.
- Schließen Sie den Kreislauf durch Kommunikation nach dem Vorfall und Lessons Learned.
- Benennen Sie Verantwortliche für Anbieterbeziehungen und folgen Sie bei gemeinsamen Vorfällen offiziellen Statuskanälen.
- Bewahren Sie Kontaktlisten offline auf.
