---
id: cissp-l-1.10
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-1.10
lang: de
title: 'Bedrohungsmodellierung: STRIDE, PASTA, Angriffsbäume und der richtige Zeitpunkt'
summary: Was Bedrohungsmodellierung ist, welche Methoden es gibt und wie eine Designprüfung Bedrohungen in Anforderungen überführt.
origin: ai-draft
sources:
- url: https://cheatsheetseries.owasp.org/cheatsheets/Threat_Modeling_Cheat_Sheet.html
  title: Threat Modeling Cheat Sheet (OWASP)
  checked: 2026-11-23
  expect:
  - threat modeling
  - stride
- url: https://owasp.org/www-community/Threat_Modeling
  title: Threat Modeling (OWASP Community)
  checked: 2026-11-23
  expect:
  - threat modeling
- url: https://csrc.nist.gov/glossary/term/threat_modeling
  title: Threat modeling (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - threat model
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
Ein FinTech-Team steht kurz vor der Entwicklung einer mobilen App, mit der Kundinnen und Kunden Bankkonten verknüpfen und Geld überweisen können. Der Product Owner bittet um eine Sicherheitsprüfung „vor dem Start“. Der Sicherheitsmanager schlägt etwas Früheres vor: einen eintägigen Workshop zur Bedrohungsmodellierung während der Designphase, solange Änderungen an der Architektur noch wenig kosten. Die Entwickler sind skeptisch, weil sie unter Modellierung lange Dokumente verstehen. Der Manager muss zeigen, wie eine kleine, strukturierte Sitzung echte Probleme aufdeckt, eine kurze Liste konkreter Maßnahmen liefert und das Modell aktuell hält.
:::

## Was Sie wissen müssen

### Was Bedrohungsmodellierung ist

Bedrohungsmodellierung (Threat Modeling) ist ein strukturiertes Verfahren, um zu erkennen, was bei einem System schiefgehen kann, zu bewerten, was wichtig ist, und Gegenmaßnahmen zu planen. Sie wirkt am besten frühzeitig, solange Designentscheidungen noch offen sind. Sie ersetzt keine Tests, deckt jedoch Designfehler auf, die Tests häufig übersehen.

Vier Fragen sind weit verbreitet, etwa in Leitlinien von OWASP:

1. Woran arbeiten wir?
2. Was kann schiefgehen?
3. Was tun wir dagegen?
4. Haben wir gut genug gearbeitet?

### Schritt eins: Das System beschreiben

Zeichnen Sie ein Datenflussdiagramm (DFD), das Folgendes zeigt:

- **Externe Entitäten**: Nutzende, Partner, andere Systeme.
- **Prozesse**: Code, der Verarbeitung ausführt.
- **Datenspeicher**: Datenbanken, Dateien, Warteschlangen.
- **Datenflüsse**: Wie Daten sich zwischen ihnen bewegen.
- **Vertrauensgrenzen (Trust Boundaries)**: Linien, an denen sich das Vertrauensniveau ändert, etwa zwischen dem Internet und der Anwendung oder zwischen der Anwendung und der Datenbank. Die meisten Angriffe überschreiten eine Vertrauensgrenze.

Ergänzen Sie Assets (was ein Angreifer haben möchte) und Einstiegspunkte (wo Eingaben eintreten).

### Schritt zwei: Bedrohungen finden

Mehrere Methoden strukturieren die Suche.

| Methode | Idee | Stärke |
|---|---|---|
| STRIDE | Jedes Element durchgehen und nach Spoofing, Tampering, Repudiation, Information disclosure, Denial of service und Elevation of privilege fragen | Einfache Checkliste für Entwickler |
| PASTA | Process for Attack Simulation and Threat Analysis, sieben Stufen von Geschäftszielen bis zur risikozentrierten Analyse | Verknüpft Bedrohungen mit geschäftlichen Auswirkungen |
| DREAD | Bewertungsschema (Damage, Reproducibility, Exploitability, Affected users, Discoverability) | Einfache Punktbewertung, gilt heute als subjektiv und wird seltener genutzt |
| Angriffsbäume (Attack Trees) | Wurzelziel oben, Zweige zeigen Wege dorthin | Zeigt Pfade und die günstigsten Angriffe |
| LINDDUN | Datenschutzorientierte Bedrohungskategorien | Findet Datenschutzbedrohungen |
| VAST | Skaliert Modellierung über große agile Organisationen hinweg | Eignet sich für Automatisierung |

STRIDE lässt sich direkt auf Sicherheitsziele abbilden.

| STRIDE-Bedrohung | Verletzte Eigenschaft | Typische Gegenmaßnahme |
|---|---|---|
| Spoofing (Identitätsfälschung) | Authentifizierung | Starke Authentifizierung, gegenseitiges TLS |
| Tampering (Manipulation) | Integrität | Signaturen, Hashing, Eingabevalidierung, Zugriffskontrollen |
| Repudiation (Abstreitbarkeit) | Nichtabstreitbarkeit | Audit-Protokolle, digitale Signaturen |
| Information disclosure (Offenlegung von Informationen) | Vertraulichkeit | Verschlüsselung, Zugriffskontrolle, Datenminimierung |
| Denial of service (Dienstblockade) | Verfügbarkeit | Ratenbegrenzung, Redundanz, Kontingente |
| Elevation of privilege (Rechteausweitung) | Autorisierung | Prinzip der minimalen Rechte, serverseitige Prüfungen |

### Schritt drei: Maßnahmen festlegen

Wählen Sie für jede glaubwürdige Bedrohung eine Reaktion: mindern, übertragen, vermeiden oder akzeptieren, wie im allgemeinen Risikomanagement. Sortieren Sie nach Risiko und überführen Sie die wichtigsten Punkte in Backlog-Einträge mit Verantwortlichen. Gegenmaßnahmen können Designänderungen, Codeänderungen oder betriebliche Kontrollen sein.

### Schritt vier: Überprüfen

Prüfen Sie, ob Gegenmaßnahmen umgesetzt wurden, testen Sie sie und überarbeiten Sie das Modell, wenn sich das Design ändert. Behandeln Sie das Modell als lebendiges Dokument, das beim Code oder Design abgelegt wird.

### Verwandte Konzepte

- **Angriffsfläche (Attack Surface)**: die Summe aller Einstiegspunkte und exponierten Funktionen. Ihre Verringerung reduziert Bedrohungen.
- **Threat Intelligence** speist die Wahrscheinlichkeitsseite. Zu wissen, welche Akteure Banken angreifen, zeigt, welche Bedrohungen priorisiert werden müssen.
- **Missbrauchsfälle (Abuse Cases)** beschreiben, wie ein böswilliger Nutzer eine Funktion missbrauchen würde, das Gegenstück zu einem Anwendungsfall.
- **Bedrohungsmodellierung für Lieferkette, Cloud und Machine-Learning-Systeme** erweitert dieselben Schritte um zusätzliche Vertrauensgrenzen, etwa Bibliotheken von Drittanbietern oder Quellen für Trainingsdaten.
- **Dekomposition** bedeutet, das System in Teile und Detailstufen zu zerlegen. Beginnen Sie auf hoher Ebene und zoomen Sie in riskante Bereiche hinein.

### Wer teilnimmt

Architekten, Entwickler, Tester, Betrieb und Product Owner. Die Sicherheit moderiert. Die Personen, die das Design entworfen haben, wissen, wo es anfällig ist. Eine kurze, regelmäßige Sitzung mit dem gesamten Team schlägt ein langes Dokument aus der Feder einer einzelnen Person.

## So funktioniert es in der Praxis

### Modellierung der FinTech-App

Elemente und Vertrauensgrenzen werden in einer kurzen Tabelle festgehalten.

| Element | Typ | Überschrittene Grenze |
|---|---|---|
| Mobile App | Prozess, läuft auf dem Nutzergerät | Gerät zum Internet |
| API-Gateway | Prozess | Internet zum Backend |
| Kontoverknüpfungsdienst | Prozess | Backend zur API des Bankpartners |
| Token-Tresor | Datenspeicher | Backend intern |
| Transaktionsbuch | Datenspeicher | Backend intern |

Wenden Sie STRIDE auf den Datenfluss „Mobile App zu API-Gateway zu Kontoverknüpfungsdienst“ an.

| Bedrohung | Befund | Gegenmaßnahme | Priorität |
|---|---|---|---|
| Spoofing | Angreifer spielt ein gestohlenes Sitzungstoken von einem anderen Gerät erneut ab | Tokens an Gerät binden, kurze Lebensdauer, zusätzliche Authentifizierung für Überweisungen | Hoch |
| Tampering | Überweisungsbetrag wird während der Übertragung durch einen bösartigen Proxy verändert | TLS mit Zertifikatsprüfung, serverseitige Neuberechnung | Hoch |
| Repudiation | Nutzende streiten eine Überweisung ab | Signierte Transaktionsbestätigung, unveränderliches Audit-Protokoll | Mittel |
| Information disclosure | Bank-Tokens in App-Protokollen | Tokens niemals protokollieren, Secrets-Scanning in der CI | Hoch |
| Denial of service | Anmelde-Endpunkt wird überflutet | Ratenbegrenzung, Bot-Schutz, Skalierung | Mittel |
| Elevation of privilege | API vertraut einem Rollenfeld vom Client | Server leitet Rolle aus dem Token ab, Test auf Autorisierung auf Objektebene | Hoch |

### Ein einfacher Angriffsbaum

```
Ziel: Geld von einem Opferkonto bewegen
 |-- Zugangsdaten stehlen
 |     |-- Phishing-Seite
 |     |-- Schadsoftware auf dem Gerät
 |-- Sitzung übernehmen
 |     |-- Token aus Protokollen stehlen
 |     |-- Token erneut abspielen
 |-- API missbrauchen
       |-- Konto-ID in Anfrage ändern (Fehler auf Objektebene)
       |-- Überweisungslimit umgehen
```

Der günstigste Zweig für einen Angreifer ist häufig ein Fehler in der API. Das weist darauf hin, die Autorisierung zuerst zu testen.

### Ergebnisse und Nachverfolgung

Dokumentieren Sie jedes akzeptierte Risiko mit einer verantwortlichen Person. Erstellen Sie Tickets für Gegenmaßnahmen. Ergänzen Sie Tests für jede hohe Bedrohung. Überprüfen Sie das Modell bei Designänderungen oder wenn eine neue Funktion eine Vertrauensgrenze berührt. Halten Sie die Sitzung kompakt, etwa zwei Stunden für eine Funktion und einen Tag für ein System.

:::predict Nachweis: Der Entwurf für Mobile Banking umfasst eine externe App, einen Identitätsdienst, eine Zahlungs-API und eine Bankverbindung. Die Zahlungs-API nimmt Anfragen der App an und ändert Kontostände. Welche Entwurfsgrenze erfordert zuerst eine konkrete Prüfmaßnahme?
Das Team sollte die Vertrauensgrenze zwischen App und Zahlungs-API abbilden, die Änderung des Kontostands als Vorgang mit hoher Auswirkung kennzeichnen und prüfen, ob der Server die authentifizierte Identität, die Berechtigung für das konkrete Konto und einen gültigen Transaktionsstatus erzwingt. Das Diagramm sollte zeigen, an welcher Stelle Daten vom Gerät des Kunden in Dienste gelangen, die über entsprechende Befugnisse verfügen. Eine Clientoberfläche kann die nutzende Person führen, aber bei einer Geldüberweisung nicht die letzte Entscheidungsinstanz sein. Halten Sie die erwarteten Prüfungen als Anforderungen fest und weisen Sie ihnen vor der Umsetzung verantwortliche Personen zu. Überarbeiten Sie das Modell, wenn sich der Ablauf oder die Zuständigkeiten der Dienste ändern. Ein Bedrohungsmodell ist hier nützlich, weil es einen konkreten Ablauf in überprüfbare Entwurfsentscheidungen umsetzt, statt nur allgemein zu fordern, die App sicher zu machen.
:::

```oca-lab
{
  "id": "cissp-110-model-branch",
  "type": "branch",
  "title": "Den Ablauf einer Geldüberweisung prüfen",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Der Entwurf zeigt, wie eine mobile App eine Überweisungsanfrage an eine Zahlungs-API sendet. Der Client übermittelt eine Konto-ID und einen Betrag. Was sollte das Team an dieser Vertrauensgrenze prüfen?",
      "choices": [
        {
          "label": "Eine Clientoberfläche genügt, weil sich die nutzende Person bereits angemeldet hat.",
          "verdict": "avoid",
          "outcome": "Im Entwurf ist eine wichtige Prüfung noch nicht nachgewiesen.",
          "explain": "Vom Client übermittelte Daten und Steuerelemente müssen serverseitig geprüft werden."
        },
        {
          "label": "Der Dienst muss die nutzende Person authentifizieren und vor Annahme der Überweisung für das angefragte Konto autorisieren.",
          "verdict": "best",
          "outcome": "Das Modell benennt Prüfungen, die auf dem Dienst ausgeführt werden müssen.",
          "explain": "An dieser Grenze muss der Dienst die Entscheidung erzwingen.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Der Dienst prüft Identität und Kontozugriff. Was sollte das Team als Nächstes dokumentieren?",
      "choices": [
        {
          "label": "Das Modell abschließen, weil die API hinter einer Netzwerkgrenze liegt.",
          "verdict": "avoid",
          "outcome": "Der Geschäftsablauf bleibt ohne dokumentierte Prüfung.",
          "explain": "Eine Netzwerkgrenze ersetzt keine dienstseitige Autorisierung."
        },
        {
          "label": "Die erwarteten Prüfungen für Autorisierung und Transaktionsstatus als Anforderungen mit verantwortlichen Personen dokumentieren.",
          "verdict": "best",
          "outcome": "Das Modell wird umsetzbar und überprüfbar.",
          "explain": "Verantwortliche Personen können die Entwurfsentscheidungen umsetzen und prüfen."
        }
      ]
    }
  }
}
```

:::warning Häufige Fehler
- **Zu spät modellieren.** Nach der Veröffentlichung ist eine Änderung des Designs teuer.
- **Auf Werkzeuge und Diagramme statt auf Bedrohungen fokussieren.** Das Ziel sind Befunde und Maßnahmen.
- **Vertrauensgrenzen weglassen.** Ohne sie fehlt der Analyse die Struktur.
- **Die Entwickler ausschließen.** Sie kennen die tatsächlichen Abläufe.
- **Das Modell nie aktualisieren.** Ein veraltetes Modell vermittelt trügerische Sicherheit.
- **STRIDE-Kategorien als Risikobewertung behandeln.** Sie benennen Bedrohungsarten, nicht den Schweregrad.
:::

:::exam-lens Prüfungsschwerpunkt
- Ordnen Sie eine beschriebene Bedrohung der passenden STRIDE-Kategorie und der verletzten Sicherheitseigenschaft zu.
- Wissen Sie, wofür PASTA, DREAD, Angriffsbäume und LINDDUN eingesetzt werden.
- Platzieren Sie die Bedrohungsmodellierung früh im Design und beschreiben Sie Eingaben sowie Ergebnisse.
- Erkennen Sie Vertrauensgrenzen, Einstiegspunkte und Assets in einem Diagramm.
- Wählen Sie die Gegenmaßnahme, die die Bedrohung bereits im Design behebt, statt einer nachträglich aufgesetzten Lösung.
:::

## Zusammenfassung

- Bedrohungsmodellierung fragt, was wir bauen, was schiefgehen kann, was wir dagegen tun und ob es gereicht hat.
- Datenflussdiagramme mit Vertrauensgrenzen geben Struktur.
- STRIDE, PASTA, Angriffsbäume und weitere Ansätze liefern Methoden zum Auffinden von Bedrohungen.
- Sortieren Sie Bedrohungen nach Risiko und überführen Sie sie in Maßnahmen mit Verantwortlichen.
- Beginnen Sie früh, binden Sie die Entwickelnden ein und halten Sie das Modell aktuell.
- Gegenmaßnahmen ordnen sich der jeweils verletzten Sicherheitseigenschaft zu.
