---
id: ccsp-l-4.3
exam: isc2-ccsp
lang: de
title: "Anwendung des sicheren SDLC in der Cloud: Bedrohungsmodellierung, sichere Programmierung und Konfigurationsmanagement"
summary: "Wie der sichere SDLC auf Cloud-Anwendungen angewendet wird: cloudspezifische Risiken, Bedrohungsmodellierung mit STRIDE, DREAD, ATASM und PASTA, Vermeidung häufiger Schwachstellen, Standards für sichere Programmierung wie ASVS und SAFECode sowie Software-Konfigurationsmanagement und Versionierung."
---

## Szenario

Ein Healthcare-Startup entwickelt eine Telemedizin-Plattform in einer Public Cloud: Videoanrufe, Rezepte und Patientenakten. Vor der ersten Zeile Produktionscode möchte die Sicherheitsleitung, dass das Team die cloudspezifischen Risiken versteht, eine Bedrohungsmodellierung durchführt, sich auf Standards für sichere Programmierung einigt und ein Konfigurationsmanagement einrichtet, damit jede Änderung nachvollziehbar bleibt. Die Entwickler fragen, welche Methode zur Bedrohungsmodellierung verwendet werden soll und wie viel Prozess ausreichend ist.

## Was Sie wissen müssen

### Zu berücksichtigende cloudspezifische Risiken

Der Prüfungsleitfaden hebt Risiken hervor, die für die Cloud-Entwicklung gelten:

- **Probleme geteilter Technologien**: Schwachstellen in gemeinsam genutzter Infrastruktur (Hypervisoren, CPUs, Multi-Tenant-Dienste) können die Isolierung beeinträchtigen.
- **CSP-Insider-Bedrohungen**: Personal des Providers mit privilegiertem Zugriff.
- **Mangelnde Sichtbarkeit und Kontrolle**: Kunden können nicht alle Schichten einsehen oder steuern; Protokollierung und Assurance sind auf das beschränkt, was der Provider anbietet.
- **Rechtliche und Jurisdiktionsfragen**: Datenstandort, ausländische Zugriffsgesetze, grenzüberschreitende Datenübermittlungen.
- Weitere: Exposition der Management-Ebene, Fehlkonfiguration, API-Missbrauch, Abhängigkeit von Diensten des Providers.

### Methoden der Bedrohungsmodellierung

| Methode | Was sie ist | Einsatz |
|---|---|---|
| STRIDE | Bedrohungskategorien: Spoofing, Tampering, Repudiation, Information Disclosure, Denial of Service, Elevation of Privilege | Systematisches Finden von Bedrohungen je Komponente oder Datenfluss |
| DREAD | Bewertungsmodell: Damage, Reproducibility, Exploitability, Affected Users, Discoverability | Priorisierung von Bedrohungen (subjektiv, heute seltener verwendet) |
| ATASM | Architecture, Threats, Attack Surfaces, Mitigations | Strukturierter Durchgang von der Architektur zu den Gegenmaßnahmen |
| PASTA | Process for Attack Simulation and Threat Analysis, eine siebenstufige risikozentrierte Methode | Geschäftsausgerichtete, angreiferfokussierte Analyse für kritische Systeme |

Ein praxisnaher Ansatz: Zeichnen Sie ein Datenflussdiagramm mit Vertrauensgrenzen, wenden Sie STRIDE auf jedes Element und jeden Fluss an, bewerten Sie Bedrohungen mit einer einfachen Skala aus Wahrscheinlichkeit und Auswirkung und halten Sie Gegenmaßnahmen sowie Verantwortliche fest. Nutzen Sie PASTA für Systeme, bei denen geschäftliche Auswirkungen und Angreifersimulation den Aufwand rechtfertigen.

### Vermeidung häufiger Schwachstellen

Nutzen Sie sichere Frameworks und Bibliotheken (parametrisierte Abfragen, Output-Encoding, CSRF-Schutz), validieren Sie Eingaben, erzwingen Sie Autorisierung bei jeder Anfrage auf dem Server, verwalten Sie Sitzungen sicher, behandeln Sie Fehler ohne Preisgabe von Details und halten Sie Abhängigkeiten aktuell. Ordnen Sie diese den Kategorien von OWASP Top 10 und API Top 10 zu.

### Standards für sichere Programmierung

- **OWASP ASVS** liefert Verifizierungsanforderungen, die als Programmier- und Review-Standards nutzbar sind.
- **SAFECode** (Software Assurance Forum for Excellence in Code) veröffentlicht grundlegende Praktiken für sichere Softwareentwicklung aus der Branchenpraxis.
- Sprachspezifische Leitfäden und Linter setzen Regeln automatisch durch.

### Software-Konfigurationsmanagement und Versionierung

**Software-Konfigurationsmanagement (CM)** verfolgt und steuert Änderungen an Code, Konfiguration und Infrastrukturdefinitionen:

- Sämtlicher Code und alle Infrastrukturdefinitionen in der **Versionskontrolle** mit geschützten Branches und Reviews.
- **Semantische Versionierung** von Releases; Tags verknüpfen Deployments mit dem exakten Code.
- **Reproduzierbarkeit von Builds** und **Signierung von Artefakten**.
- Konfigurationsbaselines und Änderungsprotokolle; Umgebungskonfiguration als Code gespeichert, Secrets in einem Vault.
- Nachvollziehbarkeit von der Anforderung über den Commit und das Release bis zum Deployment.

### Leichtgewichtige Bedrohungsmodellierung in der Praxis

Teams meiden Bedrohungsmodellierung oft, weil sie sich lange Workshops und dicke Dokumente vorstellen. Eine leichtgewichtige Variante passt für die meisten Features in eine Stunde: Zeichnen Sie den Datenfluss auf ein Whiteboard, markieren Sie die Vertrauensgrenzen, stellen Sie die vier Fragen (Was bauen wir? Was kann schiefgehen? Was tun wir dagegen? Haben wir gute Arbeit geleistet?), wenden Sie STRIDE dort an, wo der Fluss eine Grenze überschreitet, und erfassen Sie drei bis zehn Maßnahmen als Backlog-Einträge. Legen Sie Diagramm und Maßnahmen direkt beim Code ab, damit die nächste Änderung darauf aufbaut.

## So funktioniert es in der Praxis

Der Ansatz des Startups:

1. **Datenflussdiagramm** der Plattform: mobile App, API-Gateway, Videodienst (Drittanbieter), Rezeptdienst, Datenbank für Patientenakten, Apothekenintegration, Admin-Portal; Vertrauensgrenzen zwischen Internet, Cloud-Mandant, Drittanbieter-Videoprovider und Apotheken.
2. **STRIDE-Workshop** (halber Tag) liefert 38 Bedrohungen; Beispiele:

| Element | STRIDE | Bedrohung | Gegenmaßnahme |
|---|---|---|---|
| API-Gateway | Spoofing | Gestohlene Tokens werden von Angreifern genutzt | Kurzlebige Tokens, Gerätebindung, Anomalieerkennung |
| Rezeptdienst | Tampering | Veränderte Dosierung bei der Übertragung an die Apotheke | Signierte Rezepte, Mutual TLS |
| Patientenakten-DB | Information Disclosure | Admin mit breitem Zugriff liest Akten | Feldverschlüsselung, JIT-Zugriff, Audit |
| Admin-Portal | Elevation of Privilege | Support-Rolle eskaliert zum Admin | Getrennte Rollen, Genehmigungsworkflow |
| Audit-Logs | Repudiation | Arzt bestreitet das Ausstellen eines Rezepts | Signierte Audit-Ereignisse, starke Authentifizierung |
| Videodienst | Denial of Service | Ausfall des Providers | Fallback auf Telefonanruf, Status-Monitoring |

3. **Cloudspezifische Risiken**: Akten in einer Region im Inland gespeichert; kundenseitig verwaltete Schlüssel zur Reduzierung von Provider-Insider-Risiken; Audit-Berichte des Providers geprüft; Protokolle zur besseren Sichtbarkeit in das eigene Konto des Startups exportiert.
4. **Programmierstandards**: ASVS-Stufe 2 als Review-Checkliste; Linter und SAST in der Pipeline.
5. **Konfigurationsmanagement**: Monorepo mit geschütztem Main-Branch, zwei Reviewer für sicherheitskritische Pfade, signierte Container-Images, Terraform für die gesamte Infrastruktur, Release-Tags verknüpft mit Tickets.

### Wann das Bedrohungsmodell aktualisiert werden muss

Aktualisieren Sie das Bedrohungsmodell, wenn sich Datenflüsse ändern, neue Integrationen hinzukommen, sich Vertrauensgrenzen verschieben (ein neuer Drittanbieter, eine neue Region) oder nach Vorfällen. Halten Sie es kurz und lebendig statt lang und veraltet.

## Häufige Fehler

- **Bedrohungsmodellierung nur einmal, ganz am Anfang.** Systeme verändern sich. Aktualisieren Sie bei größeren Änderungen.
- **Cloudspezifische Risiken ignorieren.** Jurisdiktion, Provider-Insider und Sichtbarkeitslücken erfordern ausdrückliche Entscheidungen.
- **Eine aufwendige Methode für alles wählen.** Nutzen Sie STRIDE für die meisten Systeme; behalten Sie PASTA kritischen Systemen vor.
- **Clientseitige Autorisierung.** Angreifer umgehen sie. Autorisieren Sie auf dem Server.
- **Nicht nachverfolgte Konfiguration.** Änderungen lassen sich weder nachvollziehen noch zurückrollen. Halten Sie alles in der Versionskontrolle.
- **Unsignierte Artefakte.** Manipulierte Builds können ausgerollt werden. Signieren und verifizieren Sie.

- **Bedrohungsmodelle an Orten abgelegt, wo niemand hinschaut.** Ein Dokument in einem vergessenen Ordner hilft niemandem. Bewahren Sie das Modell beim Code auf und prüfen Sie es in Design-Diskussionen.
- **Gegenmaßnahmen ohne Verantwortliche.** Bedrohungen werden aufgelistet, aber nie behoben. Machen Sie Gegenmaßnahmen zu Backlog-Einträgen mit Verantwortlichen.

## Prüfungsschwerpunkt

- Identifizieren cloudspezifischer Risiken: geteilte Technologien, CSP-Insider, mangelnde Sichtbarkeit und Kontrolle, rechtliche und Jurisdiktionsfragen.
- Angemessenes Anwenden von STRIDE, DREAD, ATASM und PASTA.
- Vermeiden häufiger Schwachstellen durch Standards für sichere Programmierung wie ASVS und SAFECode.
- Nutzen von Software-Konfigurationsmanagement und Versionierung zur Nachvollziehbarkeit.

## Zusammenfassung

- Cloud-Entwicklung bringt zusätzliche Risiken rund um geteilte Technologien, Provider-Insider, Sichtbarkeit und Jurisdiktion.
- Bedrohungsmodellierung deckt Bedrohungen früh auf; STRIDE ist der praktische Standard.
- Standards für sichere Programmierung und automatisierte Prüfungen verhindern häufige Schwachstellen.
- Konfigurationsmanagement macht jede Änderung nachvollziehbar und umkehrbar.
- Halten Sie Bedrohungsmodelle und Standards aktuell, während sich Systeme weiterentwickeln.
- Nutzen Sie leichtgewichtige, einstündige Bedrohungsmodelle für die meisten Features und legen Sie sie direkt beim Code ab.
