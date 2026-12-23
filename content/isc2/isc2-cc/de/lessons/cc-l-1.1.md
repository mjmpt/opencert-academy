---
id: cc-l-1.1
exam: isc2-cc
exam_version: "exam outline effective 2026-09-01"
objective_ids: [cc-1.1]
lang: de
title: 'Konzepte der Cybersicherheit: CIA-Triade, Authentifizierung, Nichtabstreitbarkeit und Datenschutz'
summary: Die Ziele, denen jede Sicherheitskontrolle dient (Vertraulichkeit, Integrität, Verfügbarkeit), wie Authentifizierung und Nichtabstreitbarkeit Handlungen an Personen binden und wie Datenschutz begrenzt, welche personenbezogenen Daten eine Organisation vorhalten sollte.
sources:
  - url: https://csrc.nist.gov/glossary/term/confidentiality
    title: "Confidentiality (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["authorized restrictions"]
  - url: https://csrc.nist.gov/glossary/term/integrity
    title: "Integrity (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["improper information modification"]
  - url: https://csrc.nist.gov/glossary/term/availability
    title: "Availability (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["timely and reliable access"]
  - url: https://csrc.nist.gov/glossary/term/non_repudiation
    title: "Non-repudiation (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["non-repudiation"]
  - url: https://csrc.nist.gov/glossary/term/multi_factor_authentication
    title: "Multi-factor authentication (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["multi-factor authentication"]
---

:::brief Vorfall im Gehaltsportal zeigt Lücken bei CIA und Non-Repudiation
Eine Zahnarztpraxis ruft ihren externen IT-Dienstleister dreimal in einer Woche an. Am Montag hat eine Empfangskraft eine Patientenliste per E-Mail an die falsche Adresse geschickt. Am Mittwoch hat jemand den Preis einer Behandlung im Abrechnungssystem geändert, und niemand kann sagen, wer es war. Am Freitag war das Terminbuchungssystem vier Stunden lang nicht erreichbar, weil sein einziger Server ausgefallen ist. Die Praxisinhaberin stellt dem Dienstleister eine berechtigte Frage: „Sind das drei getrennte Probleme oder eines?“ Die Antwort des Dienstleisters lautet: beides. Jeder Anruf betrifft ein anderes Sicherheitsziel, das verletzt wurde, und jedes erfordert eine andere Art von Lösung.
:::

## CIA-Triade, Authentication, Non-Repudiation und Datenschutz einordnen

### Die CIA-Triade

Fast jede Sicherheitsentscheidung dient einem oder mehreren von drei Zielen, die oft als **CIA-Triade** (Confidentiality, Integrity, Availability) bezeichnet werden.

- **Vertraulichkeit (Confidentiality)**: Informationen werden nur Personen, Prozessen oder Geräten offengelegt, die zu deren Einsicht berechtigt sind. NIST beschreibt dies als die Wahrung autorisierter Beschränkungen für Zugriff und Offenlegung. Die E-Mail vom Montag verletzte die Vertraulichkeit. Typische Kontrollen: Verschlüsselung, Zugriffssteuerungslisten (Access Control Lists, ACLs), Datenklassifizierungen, das Need-to-know-Prinzip und Mitarbeiterschulungen.
- **Integrität (Integrity)**: Informationen und Systeme werden vor unbefugter Änderung oder Zerstörung geschützt, und Änderungen sind erkennbar. Die Preisänderung vom Mittwoch verletzte die Integrität. Typische Kontrollen: Berechtigungen, Änderungsgenehmigungen, Audit-Protokolle, Hashes und digitale Signaturen sowie Eingabevalidierung.
- **Verfügbarkeit (Availability)**: Berechtigte Benutzer haben zeitnahen und zuverlässigen Zugriff auf Informationen und Systeme, wenn sie diese benötigen. Der Ausfall vom Freitag verletzte die Verfügbarkeit. Typische Kontrollen: Redundanz, Backups, Kapazitätsplanung, Patching und Schutz vor Denial-of-Service-Angriffen.

Sicherheitsarbeit ist eine Abwägung. Jede Datei hinter drei Genehmigungsstufen zu sperren schützt die Vertraulichkeit, beeinträchtigt aber die Verfügbarkeit. Alles offen zu lassen ist bequem, gefährdet aber Vertraulichkeit und Integrität. Das richtige Gleichgewicht hängt vom Wert der Informationen und der Risikotoleranz der Organisation ab.

### Authentifizierung, Autorisierung und Nachvollziehbarkeit

Vier eng verwandte Konzepte treten häufig gemeinsam auf.

- **Identifizierung (Identification)** ist eine Behauptung: „Ich bin der Benutzer jsilva.“
- **Authentifizierung (Authentication)** beweist diese Behauptung. Faktoren fallen in drei Kategorien: etwas, das Sie **wissen** (Passwort, PIN), etwas, das Sie **besitzen** (Smartphone-App, Hardware-Token, Smartcard) und etwas, das Sie **sind** (Fingerabdruck, Gesicht, Stimme).
- **Autorisierung (Authorization)** legt fest, was eine authentifizierte Identität tun darf, zum Beispiel Patientenakten lesen, aber keine Preise ändern.
- **Nachvollziehbarkeit (Accounting oder Auditing)** protokolliert, was die Identität getan hat, damit Handlungen später überprüft werden können.

### Multi-Faktor-Authentifizierung

**Multi-Faktor-Authentifizierung (MFA)** verwendet mindestens **zwei verschiedene Faktortypen**. Ein Passwort plus ein Einmalcode aus einer Smartphone-App ist MFA. Ein Passwort plus eine Sicherheitsfrage ist weiterhin nur ein einziger Faktortyp, da beide zu den Dingen gehören, die Sie wissen. MFA blockiert die meisten Angriffe, die auf gestohlenen oder erratenen Passwörtern beruhen, und ist daher eine der wirksamsten Kontrollen, die eine kleine Organisation aktivieren kann.

### Nichtabstreitbarkeit

**Nichtabstreitbarkeit (Non-repudiation)** bedeutet, dass eine Person eine ausgeführte Handlung, etwa das Senden einer Nachricht oder die Genehmigung einer Zahlung, nicht glaubhaft abstreiten kann. Sie erfordert zwei Dinge: eine **starke Authentifizierung**, die die Handlung an eine einzelne Person bindet, und eine **Aufzeichnung, die nicht unbemerkt verändert werden kann**, wie etwa eine digitale Signatur oder ein geschütztes Audit-Protokoll. Gemeinsam genutzte Konten zerstören die Nichtabstreitbarkeit, weil jede von mehreren Personen gehandelt haben könnte. Hätte das Abrechnungssystem personengebundene Konten und benutzerbezogene Änderungsprotokolle verwendet, wäre die Frage vom Mittwoch in wenigen Minuten beantwortet gewesen.

### Datenschutz

**Datenschutz (Privacy)** ist das Recht von Einzelpersonen zu kontrollieren, wie ihre personenbezogenen Daten erhoben, verwendet, weitergegeben und aufbewahrt werden. Sicherheit und Datenschutz überschneiden sich, sind aber nicht identisch:

- Sicherheit schützt Daten vor unbefugtem Zugriff, unbefugter Änderung oder Verlust.
- Datenschutz entscheidet darüber, **welche personenbezogenen Daten überhaupt erhoben werden sollten, zu welchem Zweck und für wie lange**.

Gesetze wie die EU-Datenschutz-Grundverordnung (DSGVO / GDPR) sowie viele nationale und regionale Gesetze legen Regeln für personenbezogene Daten fest: nur das Erforderliche erheben (Datenminimierung), Betroffene darüber informieren, was mit den Daten geschieht, Daten nicht länger als nötig speichern und sie angemessen schützen. Eine Praxis, die „sicherheitshalber“ vollständige Bankverbindungen von Patienten speichert, hat ein Datenschutzproblem, selbst wenn die Datenbank gut abgesichert ist.

### KI und die Triade

Der Prüfungsleitfaden 2026 verteilt KI-Themen über alle Bereiche. Dieselben drei Ziele gelten auch für KI-Systeme:

- Ein Chatbot, der bei geschickter Fragestellung Datensätze eines anderen Kunden preisgibt, verletzt die **Vertraulichkeit**.
- Ein Trainingsdatensatz, den ein Angreifer manipuliert hat, sodass das Modell falsche Antworten liefert, verletzt die **Integrität**.
- Ein Modell-Endpunkt, der mit rechenintensiven Anfragen überflutet wird, bis er nicht mehr reagiert, verletzt die **Verfügbarkeit**.

```oca-walkthrough
{
  "id": "cc-l-1-1-cia-assurance-flow",
  "mode": "flow",
  "platform": "ISC2 Security Principles",
  "title": "Zentrale Schutzziele entlang einer Transaktion",
  "caption": "Confidentiality, Integrity, Availability und Non-Repudiation schützen unterschiedliche Aspekte einer Anfrage.",
  "trademark": "Veranschaulichendes Diagramm gemäß dem ISC2 Certified in Cybersecurity (CC) Exam Outline. ISC2 und Certified in Cybersecurity sind Marken von ISC2, Inc. OpenCert Academy steht in keiner Verbindung zu ISC2.",
  "nodes": [
    {
      "id": "auth",
      "label": "Authentication",
      "sub": "Identität prüfen"
    },
    {
      "id": "conf",
      "label": "Confidentiality",
      "sub": "Offenlegung verhindern"
    },
    {
      "id": "integ",
      "label": "Integrity",
      "sub": "Manipulation verhindern"
    },
    {
      "id": "avail",
      "label": "Availability",
      "sub": "Dienst nutzbar halten"
    },
    {
      "id": "nonrep",
      "label": "Non-Repudiation",
      "sub": "Nachweisbarkeit"
    }
  ],
  "steps": [
    {
      "label": "1. Anrufer authentifizieren",
      "note": "Vor dem Zugriff prüfen, ob Benutzer oder Dienst wirklich sind, wer sie vorgeben.",
      "activeNodes": [
        "auth"
      ]
    },
    {
      "label": "2. Vertraulichkeit schützen",
      "note": "Verschlüsselung und Zugriffskontrollen verhindern unbefugtes Lesen sensibler Daten.",
      "activeNodes": [
        "conf"
      ]
    },
    {
      "label": "3. Integrität prüfen",
      "note": "Hashes, Signaturen oder Prüfsummen erkennen unbefugte Änderungen an Daten.",
      "activeNodes": [
        "integ"
      ]
    },
    {
      "label": "4. Verfügbarkeit sichern",
      "note": "Autorisierte Benutzer müssen den Dienst bei Bedarf zuverlässig erreichen.",
      "activeNodes": [
        "avail"
      ]
    },
    {
      "label": "5. Non-Repudiation sichern",
      "note": "Signierte Protokolle oder digitale Signaturen belegen Handlungen nachvollziehbar.",
      "activeNodes": [
        "nonrep"
      ]
    }
  ]
}
```

## Schutzziele bei der Vorfallanalyse anwenden

Der Dienstleister erstellt einen einseitigen Plan für die Praxis und ordnet die Maßnahmen nach Zielen:

```text
Vertraulichkeit (E-Mail vom Montag)
  - E-Mail-Client warnt beim Versand außerhalb der Praxis-Domain
  - Patientenlisten werden nur über das sichere Nachrichtensystem der Praxissoftware versendet
  - 30-minütige Schulung zum Umgang mit Patientendaten
Integrität (Preisänderung vom Mittwoch)
  - Personengebundene Konten für alle Mitarbeitenden; gemeinsames „Empfang“-Konto entfernt
  - Preisänderungen erfordern eine Freigabe durch die Praxisleitung und werden mit Benutzer und Zeitstempel protokolliert
Verfügbarkeit (Ausfall vom Freitag)
  - Zweiter Server oder Cloud-gehostetes Buchungssystem mit Failover
  - Nächtliche Backups, die monatlich durch Wiederherstellung auf einem Testsystem geprüft werden
Authentifizierung
  - MFA für E-Mail und Praxisverwaltungssystem
Datenschutz
  - Prüfung, welche Patientenfelder gespeichert werden; Erfassung nicht benötigter Bankdaten einstellen
```

### Jede Kontrolle einem Ziel zuordnen

Als die Inhaberin fragt, warum MFA auf der Liste steht, verknüpft der Dienstleister sie mit der Triade. MFA schützt die Vertraulichkeit, weil ein gestohlenes Passwort allein keinen Zugang mehr zu E-Mails verschafft. Sie unterstützt zudem Integrität und Nichtabstreitbarkeit, weil jede Handlung an eine verifizierte Person gebunden ist. Neben jeder Kontrolle im Plan steht mindestens ein Ziel. Eine Kontrolle, die keinem Ziel dient, verursacht Kosten ohne Nutzen.

### Messen, ob die Maßnahmen wirken

Nach drei Monaten zieht der Dienstleister Bilanz: Es wurden keine fehlgeleiteten Patienten-E-Mails gemeldet, jede Preisänderung weist im Protokoll eine freigebende Person aus, und das Buchungssystem hat einen Test überstanden, bei dem der Hauptserver abgeschaltet wurde. Für jedes Ziel gibt es nun Nachweise, nicht nur eine Richtlinie.

### Ergebnisse mit einer kleinen Stichprobe verifizieren

Die Praxis sollte jedes Schutzziel mit passenden Nachweisen überprüfen. Für die Vertraulichkeit kann die Administration eine kleine Stichprobe ausgehender Patientenlisten prüfen und bestätigen, dass der freigegebene sichere Kanal verwendet wurde. Für die Integrität werden ausgewählte Preisänderungen mit der Freigabe der Praxisleitung und dem zugehörigen Benutzerkonto im Audit-Protokoll abgeglichen. Für die Verfügbarkeit werden das Ergebnis eines geplanten Wiederherstellungstests und der Zugriff des Personals nach einem geplanten Failover-Test festgehalten. Solche Prüfungen beweisen nicht, dass jedes Ereignis sicher war. Sie zeigen, ob die Kontrollen auf dem geprüften Pfad funktionieren.

Die prüfende Person dokumentiert Prüfgegenstand, Datum, Ergebnis und Kontrollverantwortliche. Zeigt ein Protokoll ein gemeinsam genutztes Konto, kann die Praxis eine Handlung nicht zuverlässig einer Person zuordnen, auch wenn ein Benutzername aufgezeichnet wurde. Scheitert eine Wiederherstellung, ist das ein belegtes Verfügbarkeitsproblem und kann als Korrekturmaßnahme erfasst werden. Die Datenschutzprüfung ist davon getrennt: Erfassen Sie die tatsächlich erforderlichen Patientenfelder, entfernen Sie Felder ohne genehmigten Zweck und legen Sie für die übrigen eine Aufbewahrungsfrist fest. Der Nachweis ermöglicht eine spätere Überprüfung, ohne zusätzliche Patientendaten nur zum Beleg einer vorhandenen Kontrolle zu sammeln.

:::predict Ein Angreifer verändert einen signierten Rechnungsbetrag, ohne ihn unlesbar zu machen oder das System lahmzulegen. Welches Schutzziel ist zuerst verletzt?
Die Integrität ist verletzt, da Daten unbefugt verändert wurden. Authentication und Non-Repudiation helfen anschließend festzustellen, wer die Änderung vorgenommen hat.
:::

:::warning Vertraulichkeit nicht mit Datenschutz oder Integrität verwechseln
- **Annehmen, dass Verschlüsselung allein die Integrität schützt.** Verschlüsselung schützt in erster Linie die Vertraulichkeit. Hashes und Signaturen erkennen Änderungen.
- **Zwei Passwörter als MFA bezeichnen.** Die Faktoren müssen aus unterschiedlichen Kategorien stammen.
- **Authentifizierung mit Nichtabstreitbarkeit verwechseln.** Nichtabstreitbarkeit erfordert zusätzlich eine vertrauenswürdige, manipulationssichere Aufzeichnung.
- **Datenschutz einfach als Sicherheit behandeln.** Datenschutz fragt auch, ob die Daten überhaupt erhoben werden sollten.
- **Verfügbarkeit ignorieren**, weil sie wie ein reines Betriebsthema wirkt. Ein Ausfall ist ebenfalls ein Sicherheitsvorfall.
:::

:::exam-lens Grundlegende Sicherheitskonzepte am Symptom unterscheiden
- Einen Vorfall oder eine Kontrolle nach Vertraulichkeit, Integrität oder Verfügbarkeit einordnen.
- Identifizierung, Authentifizierung, Autorisierung und Nachvollziehbarkeit unterscheiden.
- Echte MFA erkennen und erklären, warum sie unterschiedliche Faktortypen verwendet.
- Erklären, was Nichtabstreitbarkeit benötigt und warum gemeinsam genutzte Konten sie zerstören.
- Datenschutz als Kontrolle über personenbezogene Daten einschließlich Datenminimierung erklären.

Wichtige Erkenntnisse:

- Vertraulichkeit, Integrität und Verfügbarkeit sind die drei zentralen Sicherheitsziele.
- Authentifizierung beweist die Identität mit Faktoren aus den Bereichen Wissen, Besitz oder Inhärenz.
- MFA kombiniert mindestens zwei verschiedene Faktortypen.
- Nichtabstreitbarkeit erfordert starke Authentifizierung plus eine manipulationssichere Aufzeichnung.
- Datenschutz regelt, welche personenbezogenen Daten zu welchem Zweck und für wie lange erhoben werden.
:::
