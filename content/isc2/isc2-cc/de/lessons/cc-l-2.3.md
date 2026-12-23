---
id: cc-l-2.3
exam: isc2-cc
exam_version: exam outline effective 2026-09-01
objective_ids:
- cc-2.3
lang: de
title: 'Sicherheitsbewusstsein: Mitarbeitende schulen, Bedrohungen zu erkennen und zu melden'
summary: Warum Menschen sowohl Ziel als auch Verteidigungslinie sind, welche Social-Engineering-Techniken Angreifer nutzen (Phishing, Vishing, Pretexting, Tailgating und KI-generierte Fälschungen) und wie man ein Awareness-Programm aufbaut, das Verhalten ändert und messbar macht.
sources:
- url: https://csrc.nist.gov/pubs/sp/800/50/r1/final
  title: SP 800-50 Rev. 1, Building a Cybersecurity and Privacy Learning Program (NIST)
  checked: 2026-11-24
  expect:
  - learning program
- url: https://csrc.nist.gov/glossary/term/social_engineering
  title: Social engineering (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - social engineering
- url: https://csrc.nist.gov/glossary/term/phishing
  title: Phishing (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - phishing
---

:::brief Deepfake-Anruf zielt auf eine Freigabe im Finanzbereich
Eine Buchhaltungsmitarbeiterin eines Architekturbüros erhält einen Anruf von jemandem, der genau wie der geschäftsführende Partner klingt. Die Stimme erklärt, ein Kundenabschluss finde noch heute statt, und bittet um eine dringende Überweisung von 48.000 Euro auf ein neues Lieferantenkonto, „die Unterlagen folgen später“. Die Mitarbeiterin veranlasst die Zahlung. Die Stimme wurde mit einem KI-Werkzeug aus einem Konferenzvideo erzeugt. Das Büro verfügt über Virenschutz, eine Firewall und MFA, doch niemand hatte dem Personal erklärt, dass eine vertraute Stimme gefälscht sein kann. Die Partner bitten die IT-Sicherheitsleitung, ein Awareness-Programm aufzubauen, das diesen Vorfall verhindert hätte.
:::

## Security Awareness so gestalten, dass sich Verhalten ändert

### Warum Sicherheitsbewusstsein wichtig ist

Viele Angriffe überwinden keine Technik. Sie verleiten einen Menschen zu einer Handlung: auf einen Link klicken, ein Passwort preisgeben, einen Anhang öffnen, Geld überweisen oder eine Tür aufhalten. **Social Engineering** ist der Einsatz von Täuschung, um Menschen dazu zu bringen, Informationen oder Zugang preiszugeben. Technische Kontrollen senken das Risiko, aber Menschen treffen täglich die letzten Entscheidungen. Geschulte Mitarbeitende werden zu einer Erkennungsebene: Sie bemerken und melden, was Werkzeuge übersehen.

### Häufige Social-Engineering-Techniken

- **Phishing**: betrügerische Nachrichten, meist per E-Mail, die eine vertrauenswürdige Quelle vortäuschen, um Zugangsdaten, Geld oder Schadsoftware auf ein Gerät zu bringen.
- **Spear Phishing**: zielgerichtetes Phishing gegen eine bestimmte Person oder Gruppe, das persönliche Details nutzt, um glaubwürdig zu wirken.
- **Whaling**: Spear Phishing, das sich gezielt an leitende Führungskräfte richtet.
- **Business Email Compromise (BEC)**: Angreifer geben sich als Führungskraft oder Lieferant aus oder übernehmen deren E-Mail-Konto, um Zahlungen oder Daten anzufordern.
- **Smishing**: Phishing über SMS oder Messenger-Apps.
- **Vishing**: Sprach-Phishing per Telefon, inzwischen einschließlich **KI-Stimmenklonen**.
- **Pretexting**: Erfinden einer glaubwürdigen Geschichte, etwa „Ich bin von der IT und muss Ihr Konto überprüfen“.
- **Baiting**: Auslegen infizierter USB-Sticks oder Anbieten kostenloser Downloads.
- **Tailgating / Piggybacking**: einer berechtigten Person durch eine gesicherte Tür folgen.
- **Deepfakes**: KI-generierte Videos oder Audioaufnahmen, die eine echte Person nachahmen.

### Die psychologischen Druckmittel

Angreifer nutzen Emotionen und Druck, um kritisches Nachdenken auszuschalten:

- **Dringlichkeit**: „Das muss innerhalb der nächsten Stunde erledigt sein.“
- **Autorität**: „Die Geschäftsführung braucht das.“
- **Angst**: „Ihr Konto wird gesperrt.“
- **Knappheit oder Belohnung**: „Nur heute“, „Sie haben gewonnen“.
- **Vertrautheit und Vertrauen**: ein bekannter Name, ein Logo oder eine Stimme.
- **Geheimhaltung**: „Sagen Sie noch niemandem etwas davon.“

Mitarbeitenden beizubringen, diese Druckmittel zu erkennen, wirkt besser als eine bloße Liste gefälschter Beispiel-E-Mails.

### Awareness, Training und Education

NIST beschreibt ein Lernkontinuum aus drei Stufen:

- **Awareness (Sensibilisierung)**: kurze, regelmäßige Impulse, die Sicherheit für alle im Bewusstsein halten, wie Poster, Newsletter, kurze Videos und Erinnerungen.
- **Training (Schulung)**: vermittelt konkrete Fähigkeiten für eine Rolle, etwa wie Finanzpersonal Änderungen von Bankverbindungen prüft oder wie Entwickler sicheren Code schreiben.
- **Education (Aus- und Weiterbildung)**: tiefere, längerfristige Qualifizierung für Sicherheitsfachkräfte, wie Kurse und Zertifizierungen.

Ein gutes Programm kombiniert alle drei Elemente passend zu den jeweiligen Rollen.

### Aufbau des Programms

1. **Unterstützung der Leitung sichern** und das Programm in einer Richtlinie verankern.
2. **Bedarf ermitteln**: welche Rollen welchen Bedrohungen ausgesetzt sind (Finanzen trifft häufig BEC; der Empfang begegnet Pretexting und Tailgating).
3. **Inhalte vermitteln** in kurzen, regelmäßigen Einheiten, als Einarbeitung für neue Mitarbeitende und als jährliche Auffrischung.
4. **Simulationen durchführen**, etwa Phishing-Tests, um das richtige Verhalten sicher zu üben.
5. **Melden einfach machen**: eine Schaltfläche „Phishing melden“, eine klare Telefonnummer und eine Kultur ohne Schuldzuweisungen, damit Fehler schnell gemeldet werden.
6. **Messen und verbessern.**

### Wirksamkeit messen

Aussagekräftige Kennzahlen sind:

- **Klickrate** bei simuliertem Phishing (sollte im Laufe der Zeit sinken).
- **Melderate**: Anteil der Mitarbeitenden, die simuliertes und echtes Phishing melden (sollte steigen; oft aussagekräftiger als die Klickrate).
- **Zeit bis zur Meldung** einer echten Phishing-E-Mail.
- **Abschlussquoten** der Schulungen nach Abteilung.
- Anzahl realer Vorfälle durch Social Engineering.

### Verfahren, die Menschen unterstützen

Awareness wirkt am besten in Verbindung mit einfachen Verfahren, die Mitarbeitenden einen sicheren Weg geben, Nein zu sagen. Die wichtigste Regel im Zahlungsverkehr lautet: **Prüfen Sie jede Änderung einer Bankverbindung und jede dringende Zahlungsanforderung über einen zweiten, bekannten Kanal**, etwa durch Rückruf unter einer im Lieferantenstamm gespeicherten Nummer, niemals unter einer in der Nachricht genannten Nummer.

### Physisches Social Engineering

Nicht jeder Angriff erfolgt über einen Bildschirm. Angreifer geben sich als Paketboten, Reinigungskräfte oder Handwerker aus, um in ein Gebäude zu gelangen, schauen beim Eingeben eines Passworts über die Schulter (**Shoulder Surfing**) oder durchsuchen Papiermüll nach Unterlagen (**Dumpster Diving**). Besucherverfahren, Ausweise, Clean-Desk-Richtlinien und Aktenvernichter bilden hier die Gegenmaßnahmen.

## Schuldzuweisungsfreie Meldung von Phishing und AI-Ködern fördern

Das Programm der Sicherheitsleitung:

```text
Alle Mitarbeitenden (vierteljährlich): 10-Minuten-Modul zu Social-Engineering-Hebeln;
  monatlicher Einseiter mit Tipps; Poster an Druckern und Türen
Finanzen (rollenspezifisches Training):
  - Verfahren für Zahlungsänderungen: Rückruf über bekannte Nummer, zweite Freigabe
    bei neuen Zahlungsempfängern oder Beträgen > 5.000 EUR
  - Schulung zu BEC sowie KI-Stimmen- und Videofälschungen mit Demonstration
Empfang: Besucheranmeldung, kein Tailgating, unbekannte Personen höflich ansprechen
Simulationen: monatliche Phishing-Tests mit wechselnder Schwierigkeit; ein
  Vishing-Test pro Quartal für den Finanzbereich
Meldung: Schaltfläche „Report phishing“ im E-Mail-Client; Hotline; keine Schuldzuweisungen
Kennzahlen an die Partner pro Quartal: Klickrate, Melderate, Zeit bis zur Meldung
```

### Die ersten Monate

Die erste Phishing-Simulation ergibt eine Klickrate von 21 % und eine Melderate von 9 %. Nach drei Monaten mit kurzen Modulen und direktem Feedback für Personen, die geklickt haben, sinkt die Klickrate auf 6 % und die Melderate steigt auf 48 %. Im vierten Monat trifft eine echte BEC-E-Mail ein, die um Änderung der Bankverbindung eines Lieferanten bittet. Die Mitarbeiterin ruft den Lieferanten unter der hinterlegten Nummer an, die Anfrage wird als Fälschung entlarvt und die E-Mail wird innerhalb von zehn Minuten gemeldet.

### Kultur statt Schuldzuweisung

Als ein Architekt einräumt, auf einen echten Phishing-Link geklickt zu haben, bedankt sich die Sicherheitsleitung für die schnelle Meldung. Das Kontopasswort wird zurückgesetzt und das Gerät innerhalb einer Stunde überprüft. Schuldzuweisungen führen dazu, dass Menschen Fehler verbergen, was Angreifern mehr Zeit verschafft.

:::predict Warum sollten schnelle Meldungen verdächtiger Nachrichten auch bei Fehlalarm gelobt werden?
Eine schuldzuweisungsfreie Meldekultur verkürzt die Erkennungszeit und verhindert, dass Angst echte Angriffe verbirgt.
:::

:::warning Strafende Schulungen vermeiden, die Meldungen unterdrücken
- **Nur einmal im Jahr schulen und sonst nichts tun.** Kurze, häufige Erinnerungen sind wirksamer.
- **Nur Klickraten messen** und das Meldeverhalten ignorieren.
- **Mitarbeitende bloßstellen**, die bei Simulationen Fehler machen, was die Meldebereitschaft senkt.
- **Kein Prüfverfahren** für Zahlungs- oder Datenanforderungen festlegen.
- **Annehmen, dass eine vertraute Stimme oder ein Gesicht ein Beweis ist**, obwohl Deepfakes existieren.
:::

:::exam-lens Wirksame Awareness-Maßnahmen von Einmal-Präsentationen trennen
- Social-Engineering-Techniken erkennen: Phishing, Spear Phishing, Whaling, Vishing, Smishing, Pretexting, Baiting und Tailgating.
- Psychologische Druckmittel wie Dringlichkeit und Autorität erkennen.
- Awareness, Training und Education voneinander abgrenzen.
- Beschreiben, wie ein Awareness-Programm aufgebaut und gemessen wird.

Wichtige Erkenntnisse:

- Social Engineering manipuliert Menschen; geschulte Mitarbeitende bilden eine zusätzliche Erkennungsebene.
- Angreifer nutzen Dringlichkeit, Autorität, Angst und Vertrautheit.
- Awareness richtet sich an alle, Training ist rollenbasiert und Education geht in die Tiefe.
- Simulationen, einfache Meldewege und eine Kultur ohne Schuldzuweisungen fördern sichere Gewohnheiten.
- Messen Sie Klickrate, Melderate sowie Zeit bis zur Meldung und prüfen Sie Anfragen über einen zweiten Kanal.
:::
