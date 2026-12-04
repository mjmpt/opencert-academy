---
id: ccsp-l-1.2
exam: isc2-ccsp
lang: de
title: "Cloud-Referenzarchitektur: Aktivitäten, Dienstkategorien und Bereitstellungsmodelle"
summary: "Wie Cloud-Dienste strukturiert sind: Aktivitäten im Cloud Computing nach Rolle, Fähigkeitstypen, IaaS, PaaS und SaaS, Bereitstellungsmodelle wie Public, Private, Hybrid, Community und Multi-Cloud sowie übergreifende Aspekte wie Portabilität, Interoperabilität und Reversibilität."
---

## Szenario

Ein Logistikunternehmen möchte sein Kundenportal, sein Lagerverwaltungssystem und seine E-Mail-Infrastruktur verlagern. Auf der Folie des CIO steht „alles als Public-Cloud-SaaS“, doch beim Lagerverwaltungssystem handelt es sich um Eigenentwicklung, das Portal verarbeitet regulierte Zolldaten, die im Land bleiben müssen, und ein Wettbewerber aus demselben Branchenverband bietet an, eine „Community Cloud“ für die Zollabwicklung gemeinsam zu nutzen. Der Cloud-Sicherheitsarchitekt muss erklären, welche Dienstkategorien und Bereitstellungsmodelle zu welcher Workload passen und welche Sicherheitsaspekte mit jeder Entscheidung verbunden sind.

## Was Sie wissen müssen

### Aktivitäten im Cloud Computing

Referenzarchitekturen beschreiben, was jede Rolle tut. Der **Kunde** nutzt Dienste, verwaltet seinen Mandanten (Benutzer, Konfiguration, Daten) und steuert die Geschäftsbeziehungen zu Anbietern. Der **Anbieter** stellt den Dienst bereit, betreibt und unterstützt ihn, einschließlich der Sicherheit der von ihm kontrollierten Schichten. **Partner** entwickeln, integrieren oder auditieren. Diese Betrachtung der Aktivitäten klärt in Verträgen und bei der Vorfallsreaktion, wer wofür zuständig ist.

### Fähigkeitstypen und Dienstkategorien

ISO/IEC 17788 beschreibt drei **Fähigkeitstypen (Capability Types)**: Anwendungsfähigkeiten (Nutzung der Anwendungen des Anbieters), Plattformfähigkeiten (Bereitstellung und Ausführung eigener Anwendungen auf Anbieterplattformen) sowie Infrastrukturfähigkeiten (Bereitstellung von Rechenleistung, Speicher und Netzwerk). Diese entsprechen den bekannten **Dienstkategorien**: ISO/IEC 17788:2014 wurde zurückgezogen und durch ISO/IEC 22123-1:2023 (Vokabular) sowie ISO/IEC 22123-2:2023 (Konzepte) ersetzt; ältere Lernmaterialien verweisen jedoch weiterhin auf 17788.

| Kategorie | Kunde verwaltet | Anbieter verwaltet | Beispiel |
|---|---|---|---|
| IaaS | Betriebssystem, Laufzeitumgebung, Anwendungen, Daten, Identitäten, Netzwerkkonfiguration | Hardware, Rechenzentrumsanlagen, Virtualisierung | Virtuelle Maschinen und virtuelle Netzwerke |
| PaaS | Anwendungen, Daten, Identitäten, Konfiguration | Betriebssystem, Laufzeitumgebung, Middleware, Infrastruktur | Verwaltete Datenbanken, Serverless-Funktionen |
| SaaS | Daten, Benutzer, Konfiguration der Anwendung | Alles Übrige | E-Mail, CRM, Gehaltsabrechnung |

Je höher die Kategorie, desto weniger kontrolliert der Kunde und desto stärker hängt er von den Kontrollen und Nachweisen des Anbieters ab.

### Bereitstellungsmodelle

- **Public Cloud**: Dienste, die der breiten Öffentlichkeit auf gemeinsam genutzter Infrastruktur angeboten werden.
- **Private Cloud**: Nutzung durch eine einzelne Organisation, On-Premises oder gehostet.
- **Community Cloud**: gemeinsam genutzt von Organisationen mit gleichen Anforderungen (Regulierung, Auftrag), betrieben durch Mitglieder oder einen Dritten.
- **Hybrid Cloud**: zwei oder mehr miteinander verbundene Modelle, sodass Daten und Anwendungen zwischen ihnen verschoben werden können.
- **Multi-Cloud**: Dienste von mehr als einem Public-Cloud-Anbieter.

### Übergreifende Überlegungen

Der Prüfungsleitfaden nennt Aspekte, die für jede Cloud-Entscheidung gelten. Die am häufigsten geprüften Punkte sind:

- **Interoperabilität**: Dienste und Systeme können zusammenarbeiten und Daten austauschen.
- **Portabilität**: Anwendungen und Daten lassen sich zu einem anderen Anbieter oder zurück On-Premises verlagern.
- **Reversibilität**: Daten können am Vertragsende vom Anbieter abgerufen und entfernt werden, mit bestätigter Löschung.
- **Verfügbarkeit, Ausfallsicherheit und Leistung**: Service-Level und wie sie in SLAs gemessen werden.
- **Sicherheit und Datenschutz**: Kontrollen, Datenstandort und Zugriff.
- **Governance und Prüfbarkeit (Auditability)**: die Möglichkeit des Kunden, zu überwachen und zu verifizieren.
- **Regulierung und Outsourcing**: Verpflichtungen, die an den Daten haften bleiben.
- **Wartung und Versionierung**: wer Upgrades steuert und wie Änderungen angekündigt werden.

### Verwandte Technologien

Der Leitfaden erwartet ein Bewusstsein dafür, wie Data Science, KI und maschinelles Lernen, Blockchain, IoT, Container, Quantencomputing, Edge Computing und Confidential Computing die Cloud-Sicherheit beeinflussen. Beispielsweise schützt **Confidential Computing** Daten während der Verarbeitung durch hardwarebasierte Trusted Execution Environments, was das erforderliche Vertrauen in die Administratoren des Anbieters verringert; **Edge Computing** verlagert die Verarbeitung näher an Endgeräte und erhöht dadurch die Zahl der abzusichernden Standorte.

### Wahl des Bereitstellungsmodells mit Blick auf Governance

Das Bereitstellungsmodell bestimmt auch, wer Sicherheitsentscheidungen treffen kann. In einer Public Cloud legt der Anbieter die Plattformregeln fest, und der Kunde konfiguriert innerhalb dieses Rahmens. In einer Private Cloud kontrolliert die Organisation alles, trägt aber auch die gesamte Betriebslast. In einer Community Cloud müssen sich die Mitglieder auf eine gemeinsame Governance einigen: Änderungssteuerung, Vorfallsbehandlung, Kostenteilung und Aufnahme neuer Mitglieder. In Hybrid- und Multi-Cloud-Designs liegt die größte Schwierigkeit oft darin, Identitäten, Protokollierung und Richtlinien über Umgebungen hinweg konsistent zu halten. Fragen Sie vor der Auswahl, wer Änderungen genehmigt, wer Vorfälle über Systemgrenzen hinweg untersucht und wie Audit-Nachweise in jedem Modell erhoben werden.

## So funktioniert es in der Praxis

Die Empfehlung des Architekten:

| Workload | Kategorie | Bereitstellung | Zentrale Überlegungen |
|---|---|---|---|
| E-Mail | SaaS | Public | Datenstandort, Aufbewahrung, eDiscovery, Kontosicherheit |
| Eigenentwickeltes Lagerverwaltungssystem | IaaS oder PaaS (Container und verwaltete Datenbank) | Public, Region im Inland | Portabilität (Container), vom Kunden verwaltete Härtung |
| Zollportal mit regulierten Daten | PaaS | Community Cloud für die Zollbranche, sofern Vertrag und Nachweise den Anforderungen genügen; sonst Public-Region im Inland | Gemeinsame Governance mit anderen Mitgliedern, Datentrennung, Ausstiegsbedingungen |
| Verbindung zurück ins Rechenzentrum | entfällt | Hybrid | Sichere Konnektivität, konsistente Identität |

Für die Community Cloud listet der Architekt Fragen an den Verband auf: Wer betreibt sie, wie werden Mandanten getrennt, wer darf auditieren, wie scheidet ein Mitglied samt seiner Daten aus und wie werden Vorfälle an alle Mitglieder kommuniziert. Reversibilität wird in jedem Vertrag verankert: Datenexportformate, ein Zeitfenster zum Abruf der Daten sowie eine anschließende zertifizierte Löschung.

### Lock-in und Ausstiegsplanung

Jede Bereitstellungsentscheidung erzeugt eine gewisse Abhängigkeit. Messen Sie diese: Wie viel Code nutzt anbieterspezifische Dienste, wie viele Daten müssten verschoben werden und wie lange würde ein Ausstieg dauern. Reduzieren Sie unnötigen Lock-in durch offene Formate, Container und Infrastructure as Code, akzeptieren Sie ihn aber dort, wo ein verwalteter Dienst klare Sicherheits- oder Kostenvorteile bringt. Dokumentieren Sie für kritische Dienste einen Ausstiegsplan, selbst wenn er nie genutzt wird, da Regulierungsbehörden und Auditoren zunehmend danach verlangen.

## Häufige Fehler

- **SaaS für Eigenentwicklungen wählen.** SaaS ist die Anwendung des Anbieters; eigener Code benötigt IaaS oder PaaS.
- **Eine Community Cloud wie eine Private Cloud behandeln.** Andere Mitglieder nutzen sie mit; Governance und Trennung müssen vereinbart werden.
- **Keine Reversibilitätsklausel vorsehen.** Der Wechsel von einem Anbieter wird langsam und teuer. Legen Sie Ausstiegsbedingungen vor Vertragsabschluss fest.
- **Portabilität im Design ignorieren.** Starke Nutzung proprietärer Dienste erhöht den Lock-in. Treffen Sie diese Entscheidung bewusst.
- **Für jede Kategorie dieselben Kontrollen annehmen.** Verantwortlichkeiten verschieben sich je Kategorie; passen Sie das Kontrollset an.
- **Verwandte Technologien vergessen.** IoT-, Edge- und KI-Workloads schaffen neue Datenflüsse und Angriffsflächen.

## Prüfungsschwerpunkt

- Workloads auf IaaS, PaaS und SaaS sowie auf Public-, Private-, Community-, Hybrid- und Multi-Cloud-Modelle abbilden.
- Aktivitäten von Kunde und Anbieter sowie Kontrollgrenzen je Kategorie erklären.
- Übergreifende Überlegungen anwenden: Interoperabilität, Portabilität, Reversibilität, SLAs, Prüfbarkeit und Regulierung.
- Sicherheitsauswirkungen verwandter Technologien wie Confidential Computing, Edge und Container erkennen.

## Zusammenfassung

- Fähigkeitstypen entsprechen IaaS, PaaS und SaaS, wobei sich die Kontrolle nach oben hin zum Anbieter verschiebt.
- Bereitstellungsmodelle unterscheiden sich darin, wer die Infrastruktur teilt und wie sie gesteuert wird.
- Interoperabilität, Portabilität und Reversibilität schützen die Wechselfreiheit des Kunden.
- Verträge und SLAs müssen Anforderungen an Verfügbarkeit, Sicherheit, Datenschutz und Audits abbilden.
- Neue Technologien verändern die Angriffsfläche und die erforderlichen Kontrollen.
