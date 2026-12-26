---
id: ccsp-l-4.2
exam: isc2-ccsp
exam_version: Exam outline effective 2026-08-01
objective_ids:
- ccsp-4.2
lang: de
title: Der sichere Softwareentwicklungslebenszyklus (Secure SDLC)
summary: 'Wie der sichere SDLC funktioniert: geschäftliche und Sicherheitsanforderungen, Phasen von Planung und Entwurf über Codierung, Tests,
  Deployment und Wartung, Wasserfall gegenüber agilen und DevOps-Methoden sowie die Einordnung von Sicherheitsaktivitäten.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/218/final
  title: NIST SP 800-218, Secure Software Development Framework
  checked: 2026-11-24
  expect:
  - secure software development framework
- url: https://owasp.org/www-project-application-security-verification-standard/
  title: OWASP ASVS
  checked: 2026-11-24
  expect:
  - asvs
- url: https://owasp.org/www-community/Threat_Modeling
  title: OWASP Threat Modeling
  checked: 2026-11-24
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
Eine Behörde des öffentlichen Sektors beauftragt einen externen Auftragnehmer mit einem Bürgerportal, während das eigene Team interne Cloud-Dienste in Zwei-Wochen-Sprints entwickelt. Der Rechnungshof fragt nach, wie Sicherheit bei beiden Vorhaben in die Softwareentwicklung integriert wird. Der bestehende Standard der Behörde für sichere Entwicklung ist zehn Jahre alt und geht von einem Wasserfallprojekt mit einem einzigen Sicherheitstest vor dem Go-Live aus. Der Cloud-Security-Manager muss einen sicheren SDLC beschreiben, der sowohl für beauftragte als auch für agile Entwicklung funktioniert.
:::

## Was Sie wissen müssen

### Geschäftliche und Sicherheitsanforderungen

Sicherheit beginnt bei den Anforderungen. Geschäftliche Anforderungen (was das System für Benutzer leisten muss) gehen einher mit **Sicherheitsanforderungen**: Authentifizierungsstärke, Autorisierungsregeln, Datenschutz, Protokollierung, Verfügbarkeit, Privatsphäre und Compliance. Quellen sind Risikobewertungen, Vorschriften, Datenklassifizierung und Standards wie **OWASP ASVS**, der Verifizierungsanforderungen auf drei Stufen (von Basis bis hoher Assurance) definiert. Anforderungen müssen testbar sein.

### SDLC-Phasen und Sicherheitsaktivitäten

| Phase | Sicherheitsaktivitäten |
|---|---|
| Planung und Anforderungen | Sicherheits- und Datenschutzanforderungen, Risikobewertung, Compliance-Vorgaben |
| Entwurf | Bedrohungsmodellierung, Überprüfung der Sicherheitsarchitektur, Auswahl von Sicherheitskontrollen und -mustern |
| Entwicklung (Codierung) | Sichere Programmierstandards, Peer-Review, statische Analyse, Abhängigkeitsprüfungen, Secret-Scanning |
| Testen | Sicherheitstestfälle, dynamisches Testen, Penetrationstests, Missbrauchsfälle (Abuse Cases) |
| Deployment | Sichere Konfiguration, Infrastructure-as-Code-Prüfungen, signierte Artefakte, Freigabe-Gates |
| Betrieb und Wartung | Monitoring, Schwachstellenmanagement, Patching, Incident Response |
| Außerbetriebnahme | Datenlöschung, Stilllegung von Ressourcen und Zugangsdaten |

Das **Secure Software Development Framework (SSDF)** von NIST gliedert Praktiken in: Organisation vorbereiten, Software schützen, gut abgesicherte Software erstellen und auf Schwachstellen reagieren.

### Methodiken

- **Wasserfall**: sequenzielle Phasen; Sicherheitsprüfungen finden an Phasenübergängen (Phase Gates) statt. Klare Dokumentation, langsames Feedback.
- **Agil**: iterative Sprints; Sicherheitsarbeit muss in jede Iteration passen: Security Stories, Definition of Done inklusive Sicherheitsprüfungen, Bedrohungsmodellierung neuer Funktionen.
- **DevOps und DevSecOps**: Continuous Integration und Continuous Delivery; Sicherheit in Pipelines automatisiert (SAST, SCA, Secret-Scanning, IaC-Prüfungen, DAST im Staging) mit schnellem Feedback sowie Sicherheit im Betrieb.

Sicherheit sollte **nach links verlagert (Shift Left)** werden (früher im Lebenszyklus, wo Behebungen günstiger sind), ohne spätere Prüfungen wie Penetrationstests und Produktionsmonitoring aufzugeben.

### Beauftragte Entwicklung

Nehmen Sie bei ausgelagerter Entwicklung Sicherheit in Verträge auf: erforderliche Standards (ASVS-Stufe, sichere Programmierung), Nachweise (Testberichte, Scan-Ergebnisse), Fristen für die Behebung von Schwachstellen, Recht auf eigene Tests, Eigentum an Code und Secrets sowie sichere Übergabe.

### Sicherheit in jedem agilen Termin

Agile Teams können Sicherheit integrieren, ohne langsamer zu werden, indem sie sie an bestehende Termine anknüpfen:

- **Backlog Refinement**: Ergänzen Sie Sicherheits-Akzeptanzkriterien bei Stories, die Authentifizierung, Zahlungen, personenbezogene Daten oder externe Integrationen berühren; erstellen Sie Security Stories aus Befunden der Bedrohungsmodellierung.
- **Sprint Planning**: Reservieren Sie Kapazität für Sicherheitsbehebungen mit Fristen, genau wie für Fehler.
- **Daily Stand-up**: Sprechen Sie Sicherheitsblocker wie jeden anderen Blocker an.
- **Review und Demo**: Demonstrieren Sie Sicherheitsverhalten (zum Beispiel, dass ein nicht autorisierter Benutzer einen 403-Fehler erhält).
- **Retrospektive**: Besprechen Sie Sicherheitsbefunde und wie sich diese Fehlerklasse beim nächsten Mal verhindern lässt.

Die Release-Planung für regulierte Systeme benötigt möglicherweise weiterhin eine formale Sicherheitsfreigabe, aber die Nachweise (Scan-Ergebnisse, Testergebnisse, Aktualisierungen des Bedrohungsmodells) werden automatisch während der Sprints gesammelt statt in einer separaten Phase am Ende.

### Wahl der Prüftiefe

Nicht jede Anwendung benötigt dieselbe Tiefe. Nutzen Sie Datenklassifizierung und Exposition, um die Stufe festzulegen: Ein internes Tool mit internen Daten benötigt eventuell Basisprüfungen und Peer-Review; eine öffentliche Zahlungsanwendung mit Restricted-Daten benötigt ASVS-Stufe 2 oder 3, Bedrohungsmodellierung, Penetrationstests und eine formale Freigabe. Die Dokumentation dieser Zuordnung vermeidet Diskussionen bei jedem Projekt und zeigt Prüfern einen risikobasierten Ansatz.

### Wartung endet nie

Nach dem Go-Live geht die Sicherheitsarbeit weiter: Abhängigkeiten benötigen Updates, neue Schwachstellen werden bekannt, Konfigurationen weichen ab (Drift) und neue Funktionen verändern das Bedrohungsmodell. Planen Sie Budget für die Wartung ein und weisen Sie jeder Anwendung in Produktion eine verantwortliche Person zu, einschließlich eines Plans für ihre spätere Stilllegung.

## So funktioniert es in der Praxis

Der aktualisierte sichere SDLC der Behörde:

1. **Anforderungen**: Jedes Projekt wählt anhand der Datenklassifizierung eine ASVS-Stufe (Stufe 2 für das Bürgerportal); Sicherheitsanforderungen werden als User Stories mit Akzeptanzkriterien formuliert.
2. **Entwurf**: Workshop zur Bedrohungsmodellierung für jeden neuen Dienst und für größere Funktionen; Prüfung der Sicherheitsarchitektur bei Systemen mit Internet-Exposition.
3. **Agile Teams**: Die Definition of Done umfasst bestandene SAST-, Abhängigkeits- und Secret-Scans, Peer-Review mit einer Sicherheitscheckliste sowie ein aktualisiertes Bedrohungsmodell, wenn sich der Datenfluss ändert.
4. **Auftragnehmer**: Der Vertrag verlangt die Einhaltung von ASVS-Stufe 2, monatliche Scan-Berichte, die Behebung kritischer Schwachstellen innerhalb von 7 Tagen sowie einen unabhängigen Penetrationstest vor dem Go-Live, bezahlt von der Behörde.
5. **Betrieb**: Schwachstellenmanagement mit Behebungs-SLAs; Incident-Response-Playbooks für das Portal.

Eine Security User Story:

```
Als Bürgerin oder Bürger möchte ich, dass meine Sitzung nach Inaktivität endet,
damit jemand, der einen gemeinsam genutzten Computer verwendet, nicht auf meine Datensätze zugreifen kann.
Akzeptanzkriterien:
- Sitzung läuft nach 15 Minuten Inaktivität und absolut nach 8 Stunden ab.
- Abgelaufene Sitzungen erfordern eine vollständige erneute Authentifizierung mit MFA.
- Abmeldung macht die Sitzung serverseitig ungültig.
(ASVS 2 Anforderungen an das Sitzungsmanagement)
```

### Kosten später Behebungen

Fehler, die im Entwurf gefunden werden, lassen sich weitaus günstiger beheben als Fehler, die in der Produktion entdeckt werden, wo Notfall-Releases, Datenbereinigung und mitunter Benachrichtigungen über Datenschutzverletzungen nötig sind. Das ist der Business Case für frühzeitige Investitionen in Bedrohungsmodellierung und automatisierte Prüfungen.

:::predict Die Behörde arbeitet in zweiwöchigen Sprints, ihr Auftragnehmer unterliegt jedoch weiterhin einem zehn Jahre alten Wasserfallstandard. Welche Nachweise sollte die Behörde bei der Freigabe verlangen?
Verlangen Sie Nachweise aus dem gesamten Entwicklungsverlauf: genehmigte Sicherheitsanforderungen mit prüfbaren Abnahmekriterien, ein aktuelles Bedrohungsmodell für geänderte Datenflüsse, Ergebnisse der Peer-Reviews und der Pipeline für Code, Abhängigkeiten, Geheimnisse und Infrastruktur sowie Sicherheitstestergebnisse für das ausgewählte ASVS-Niveau. Der Auftragnehmer sollte die vereinbarten Scanberichte und den Stand der Behebung vorlegen. Die Behörde behält ihren unabhängigen Test vor der Freigabe und die formelle Genehmigung des öffentlichen Portals bei. Ein Abschlussbericht kann fehlende Nachweise zu Entwurf oder Betrieb nicht ersetzen. Die Behörde sollte außerdem sicherstellen, dass kritische Befunde behoben oder vom zuständigen Risikoverantwortlichen formell akzeptiert wurden und dass der Betrieb vor der Bereitstellung eine verantwortliche Person, Überwachung und einen Plan zur Reaktion auf Schwachstellen hat. So erhalten iterativ arbeitende Teams einen Freigabenachweis, ohne vorzugeben, ihre Arbeit sei in aufeinanderfolgenden Phasen erfolgt.
:::

:::warning Häufige Fehler
- **Sicherheit erst am Ende.** Späte Befunde verzögern den Start oder werden unbehoben akzeptiert. Bauen Sie Sicherheit ab den Anforderungen ein.
- **Nicht testbare Sicherheitsanforderungen.** "Muss sicher sein" lässt sich nicht überprüfen. Nutzen Sie konkrete Anforderungen wie ASVS-Punkte.
- **Agil ohne Sicherheit in der Definition of Done.** Sicherheitsschulden häufen sich an.
- **Verträge schweigen zu Sicherheit.** Auftragnehmer liefern ohne Nachweise. Legen Sie Standards und Nachweise fest.
- **Nur Shift Left.** Produktionsmonitoring und Penetrationstests bleiben weiterhin erforderlich.
- **Außerbetriebnahme vergessen.** Alte Dienste behalten Zugangsdaten und Daten. Legen Sie sie ordnungsgemäß still.

- **Gleiche Prüftiefe für jede Anwendung.** Tools mit niedrigem Risiko erhalten schwere Prozesse und solche mit hohem Risiko zu wenig. Legen Sie die Stufe nach Klassifizierung und Exposition fest.
:::

:::exam-lens Prüfungsschwerpunkt
- Übersetzen geschäftlicher Anforderungen in testbare Sicherheitsanforderungen unter Nutzung von Standards wie ASVS.
- Einordnen von Sicherheitsaktivitäten in jede SDLC-Phase.
- Vergleichen von Wasserfall-, agilen und DevOps-Ansätzen und Anpassen der Sicherheit an jeden Ansatz.
- Anwenden von Anforderungen an einen sicheren SDLC auf beauftragte Entwicklung.
:::

## Zusammenfassung

- Sicherheitsanforderungen beginnen mit geschäftlichen Anforderungen und Risiken.
- Jede SDLC-Phase hat Sicherheitsaktivitäten, von der Bedrohungsmodellierung bis zur Stilllegung.
- Das SSDF strukturiert Praktiken für sichere Softwareentwicklung.
- Agil und DevOps benötigen Sicherheit in jeder Iteration und jeder Pipeline.
- Verträge müssen Sicherheitsstandards und Nachweise von Lieferanten verlangen.
- Binden Sie Sicherheit an agile Termine und legen Sie die Prüftiefe anhand von Datenklassifizierung und Exposition fest.
- Planen Sie Budget für Wartung ein und benennen Sie für jede Produktionsanwendung eine verantwortliche Person.
