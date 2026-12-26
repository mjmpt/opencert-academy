---
id: cissp-l-7.15
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-7.15
lang: de
title: Belange der Personensicherheit und des Schutzes von Mitarbeitenden adressieren
summary: 'Menschen sicher und geschützt halten: Reisesicherheit, Sicherheits- und Schutzschulungen, Notfallmanagement, Bedrohungssysteme und Zwangscodes,
  Gewalt am Arbeitsplatz und Insider-Risiken, wobei der Schutz von Menschenleben stets an erster Stelle steht.'
origin: ai-draft
sources:
- url: https://www.cisa.gov/topics/physical-security
  title: Physical Security (CISA)
  checked: 2026-11-25
  expect:
  - physical security
- url: https://csrc.nist.gov/glossary/term/insider_threat
  title: Insider threat (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - insider threat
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
Ein Energiedienstleistungsunternehmen entsendet Ingenieurinnen und Ingenieure an abgelegene Standorte sowie in Länder mit hoher Kriminalität und strengen Grenzkontrollen. In einem Quartal wird der Laptop einer Ingenieurin bei einer Grenzkontrolle kopiert, einem anderen Ingenieur wird ein Smartphone mit Zugangscodes zu Kundenstandorten gestohlen, und eine Regionalniederlassung erhält nach einem öffentlichen Streit mit einem Auftragnehmer einen Drohanruf. Der CEO beauftragt den CISO und die Leitung für Arbeitssicherheit, ein gemeinsames Programm für den Schutz und die Sicherheit von Menschen im In- und Ausland aufzubauen. Das Leitprinzip ist einfach und absolut: Menschliches Leben und körperliche Unversehrtheit stehen über jedem Sachwert und jedem Datum.
:::

## Was Sie wissen müssen

### Schutz von Menschenleben zuerst

Jede Sicherheitsentscheidung, die Menschen betrifft, beginnt bei der Sicherheit von Leib und Leben. Eine Evakuierung hat Vorrang vor dem Schutz von Vermögenswerten, Türen müssen eine Flucht ermöglichen, und Mitarbeitende dürfen niemals aufgefordert werden, sich zur Rettung von Geräten oder Daten in Gefahr zu begeben. Sicherheitsprogramme unterstützen den Schutz von Menschen: Sie warnen, leiten an und erfassen im Notfall, wer in Sicherheit ist.

### Reisesicherheit

Reisen setzen Mitarbeitende und ihre Geräte Risiken aus, die am Heimatstandort nicht bestehen.

**Vor der Reise**:

- Zielrisiken mithilfe von Reisehinweisen und dem Risikodienst der Organisation prüfen;
- Reisende über lokale Gesetze, Kultur, Gesundheits- und Kriminalitätsrisiken briefen;
- **Leihgeräte** mit minimalen Daten für Hochrisikoziele ausgeben, versehen mit vollständiger Festplattenverschlüsselung und aktuellem Schutz;
- die Reise registrieren, damit die Organisation weiß, wo sich Mitarbeitende aufhalten.

**Während der Reise**:

- Geräte bei sich behalten; nicht im Hotelzimmer zurücklassen;
- in nicht vertrauenswürdigen Netzen ein VPN nutzen; öffentliche Ladeanschlüsse meiden oder Datenblocker-Adapter verwenden;
- beachten, dass Grenzbehörden in manchen Ländern Geräte inspizieren oder kopieren dürfen; nur die wirklich benötigten Daten mitführen;
- Meldeverfahren bei der Reisesicherheitsstelle einhalten.

**Nach der Reise**:

- Geräte von Hochrisikoreisen als potenziell kompromittiert behandeln: Leihgeräte zur Neuinstallation zurückgeben, während der Reise genutzte Passwörter ändern und ungewöhnliche Vorfälle melden.

### Sicherheits- und Schutzschulungen zur Sensibilisierung

Sensibilisierungsprogramme decken neben der Informationssicherheit auch die persönliche Sicherheit ab: wie verdächtiges Verhalten erkannt und gemeldet wird, wie fremde Personen sicher angesprochen werden, was bei einer Evakuierung oder einem Lockdown zu tun ist, wie auf einen Drohanruf reagiert wird und wie man sich in einer Nötigungssituation verhält. Schulungen werden auf Rollen zugeschnitten: Empfangspersonal, Außendienstmitarbeitende, Führungskräfte und Vielreisende haben jeweils eigene Anforderungen.

### Notfallmanagement

Notfallmanagementpläne decken Brände, Unwetter, medizinische Notfälle, akute Bedrohungslagen, Chemieunfälle und weitere Ereignisse ab. Zentrale Elemente:

- **Notfallaktionspläne** für jeden Standort mit Fluchtwegen, Sammelplätzen und Bereichen zum Verbleib im Gebäude (Shelter-in-Place).
- **Rollen**: Etagenhelfer, Ersthelfer, ein Standort-Notfallkoordinator.
- **Personenerfassung**: wer sich auf dem Gelände befindet (Ausweisdaten, Besucherprotokolle) und wer nach einer Evakuierung in Sicherheit ist.
- **Massenbenachrichtigung**: Systeme, die Mitarbeitende per SMS, Anruf, App und Durchsageanlage erreichen.
- **Übungen**: regelmäßige Evakuierungs- und Lockdown-Übungen.
- **Koordination** mit Rettungs- und Sicherheitskräften sowie mit den Plänen für Business Continuity und Krisenmanagement.

### Nötigung (Duress)

**Nötigung (Duress)** liegt vor, wenn eine Person gezwungen wird, gegen ihren Willen zu handeln, etwa durch einen bewaffneten Eindringling, der Zutritt verlangt. Kontrollen:

- **Überfallalarme** (Panikknöpfe) am Empfang, an Kassenpunkten und in sensiblen Bereichen.
- **Zwangscodes (Duress Codes)**: eine alternative PIN oder ein vereinbarter Satz, der nach außen wie Kooperation wirkt, aber still Hilfe anfordert, etwa ein spezieller Code an einem Alarmfeld oder ein Codewort in einem Telefonat.
- Schulung: kooperieren, ruhig und sicher bleiben, still signalisieren, beobachten. Von Mitarbeitenden wird niemals Widerstand erwartet.

### Gewalt am Arbeitsplatz und Insider-Risiken

Bedrohungen können von außen oder von aktuellen oder ehemaligen Mitarbeitenden, Auftragnehmern oder Partnern ausgehen. Ein **Insider-Risiko (Insider Threat)** ist die Gefahr, dass ein Insider autorisierten Zugriff wissentlich oder unwissentlich zum Schaden der Organisation einsetzt. Ein Programm bringt Personalwesen, Sicherheit, Rechtsabteilung und Management zusammen, um Warnsignale zu bewerten und zu reagieren: Bedrohungsbewertungsteams, klare Meldewege, Unterstützung für belastete Mitarbeitende sowie ein sicherer Ablauf bei Kündigungen. Datenschutz und faire Behandlung der Beschäftigten müssen gewahrt bleiben.

### Vergleich zentraler Kontrollen

| Bereich | Wichtigste Kontrollen |
|---|---|
| Reisen | Risikoprüfungen, Leihgeräte, Briefings, Check-ins, Neuinstallation nach der Reise |
| Notfälle | Aktionspläne, Sicherheitshelfer, Massenbenachrichtigung, Übungen, Personenerfassung |
| Nötigung (Duress) | Panikknöpfe, Zwangscodes, Schulung zu Kooperation und stillem Alarm |
| Bedrohungen und Gewalt | Meldewege, Bedrohungsbewertungsteam, Zutrittskontrolle, sichere Kündigungsprozesse |
| Sensibilisierung | Rollenbasierte Schulungen zu persönlichem Schutz und Sicherheit |

### Schutz von Führungskräften

Führungskräfte tragen ein höheres persönliches Risiko, da sie in der Öffentlichkeit stehen und über wertvolle Zugriffsrechte verfügen. Zu den Maßnahmen gehören die Begrenzung öffentlich verfügbarer Angaben zu Reiseplänen und Wohnadressen, sicherer Transport bei Hochrisikoreisen sowie besondere Vorsicht in sozialen Medien.

## So funktioniert es in der Praxis

### Das Programm des Energieunternehmens

```text
Reisen:     Hochrisikoländer -> Leih-Laptop und -Smartphone nur mit Projektdaten;
            Standort-Zugangscodes in einer durch MFA geschützten Mobile-App, nicht in Notizen;
            täglicher Check-in per App; Geräte werden bei Rückkehr neu aufgesetzt
Diebstahl:  gestohlenes Smartphone innerhalb von 1 Stunde per Fernzugriff gelöscht (MDM);
            Codes für aufgeführte Standorte rotiert
Büros:      Panikknöpfe am Empfang; Zwangscode-PIN an Alarmfeldern; Empfangspersonal geschult,
            Drohanrufe mit Checkliste zu protokollieren und die Sicherheit zu alarmieren
Bedrohung:  Bedrohungsbewertungsteam (HR, Sicherheit, Recht) prüft Streit mit Auftragnehmer;
            Auftragnehmerausweis deaktiviert; Empfang erhält Foto und Handlungsanweisung
Notfälle:   Evakuierungs- und Lockdown-Übungen zweimal jährlich; Massenbenachrichtigung
            vierteljährlich getestet; Ausweisdaten zur Personenerfassung genutzt
```

### Umgang mit der Grenzkontrolle

Die Ingenieurin meldet die Kontrolle wie geschult noch am selben Tag. Da sie einen Leih-Laptop mitführte, auf dem sich nur die Unterlagen für diesen Auftrag befanden, bleibt das Risiko gering. Das Gerät wird neu installiert, und die während der Reise genutzten Passwörter werden geändert.

:::predict Eine Ingenieurin ist mit einem Leihgerät unterwegs, das nur Reisedaten enthält. Das Gerät wird an einer Grenze untersucht, und die Reisende berichtet, dass es zeitweise außer Sicht war. Was sollte die Organisation zuerst tun, sobald die Reisende in Sicherheit ist?
Die zuständige Kontaktperson für Reisesicherheit sollte den Vorfall dokumentieren, die Rückgabe des Leihgeräts zur Untersuchung und Neuinstallation veranlassen und der Reisenden helfen, während der Reise verwendete Zugangsdaten zu ändern. Die Organisation sollte prüfen, welche Informationen auf dem Gerät gespeichert waren und ob Konten oder Kundenzugänge gesperrt werden müssen. Sie sollte dem festgelegten Meldeweg und gegebenenfalls der geltenden Rechtsberatung folgen, statt die Reisende aufzufordern, Behörden gegenüberzutreten oder eine technische Untersuchung zu versuchen. Der Reiseplan sollte einen eindeutigen Kontaktweg und eine Möglichkeit enthalten, Zwang, Verlust oder Untersuchung unverzüglich zu melden. Eine spätere Überprüfung kann klären, ob mehr Daten als nötig auf dem Gerät waren und ob die Einweisung die Reisende auf örtliche Anforderungen vorbereitet hat. Die Reaktion schützt zuerst die Person, begrenzt dann eine mögliche Offenlegung und hält die Fakten fest, solange sie noch frisch sind.
:::

:::warning Häufige Fehler
- **Vermögenswerte vor Menschen stellen.** Der Schutz von Menschenleben hat immer Vorrang.
- **Mit voll ausgestatteten Firmen-Laptops in Hochrisikoländer reisen.** Nutzen Sie Leihgeräte mit minimalen Daten.
- **Geräte nach Hochrisikoreisen nicht neu aufsetzen.** Behandeln Sie sie als potenziell kompromittiert.
- **Nötigungskontrollen, die niemand kennt.** Schulen Sie Mitarbeitende und testen Sie die Signale.
- **Übungen, die nie stattfinden.** Im Ernstfall handeln Menschen nach dem, was sie geübt haben.
- **Warnsignale für Gewalt oder Insider-Risiken ignorieren.** Schaffen Sie Meldewege und ein Team, das Meldungen nachgeht.
:::

:::exam-lens Prüfungsschwerpunkt
- Das Prinzip anwenden, dass der Schutz von Menschenleben Vorrang vor dem Schutz von Vermögenswerten hat.
- Reisesicherheitsmaßnahmen vor, während und nach Reisen empfehlen.
- Elemente des Notfallmanagements einschließlich der Personenerfassung beschreiben.
- Überfallalarme und Zwangscodes sowie das richtige Verhalten von Mitarbeitenden erklären.
- Beschreiben, wie Organisationen Gewalt am Arbeitsplatz und Insider-Risiken adressieren.
:::

## Zusammenfassung

- Menschliche Sicherheit hat stets Vorrang vor Vermögenswerten und Daten.
- Reisesicherheit setzt auf Risikoprüfungen, Leihgeräte, Check-ins und Neuinstallation nach der Reise.
- Notfallpläne benötigen Sicherheitshelfer, Fluchtwege, Benachrichtigung, Übungen und Personenerfassung.
- Überfallalarme und Zwangscodes ermöglichen es Mitarbeitenden, bei äußerer Kooperation still Hilfe zu rufen.
- Insider-Risiken und Gewaltbedrohungen erfordern Meldewege und ein Bedrohungsbewertungsteam.
- Rollenbasierte Sensibilisierungsschulungen bereiten Mitarbeitende auf Schutz- und Sicherheitsereignisse vor.
