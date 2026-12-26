---
id: ccsp-l-1.1
exam: isc2-ccsp
exam_version: Exam outline effective 2026-08-01
objective_ids:
- ccsp-1.1
lang: de
title: 'Konzepte des Cloud Computing: Definitionen, Rollen und wesentliche Merkmale'
summary: 'Das Vokabular der Cloud-Sicherheit: die Definitionen von Cloud Computing nach NIST und ISO/IEC, die Rollen von Kunde, Anbieter, Partner,
  Broker und Regulierungsbehörde, die wesentlichen Merkmale sowie die zugrunde liegenden Basistechnologien.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/145/final
  title: NIST SP 800-145, The NIST Definition of Cloud Computing
  checked: 2026-11-24
  expect:
  - cloud computing
- url: https://www.iso.org/standard/82758.html
  title: 'ISO/IEC 22123-1:2023, Cloud computing: Vocabulary (replaces ISO/IEC 17788:2014)'
  checked: 2026-11-27
  expect:
  - '22123'
- url: https://csrc.nist.gov/pubs/sp/800/146/final
  title: NIST SP 800-146, Cloud Computing Synopsis and Recommendations
  checked: 2026-11-24
  expect:
  - cloud computing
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
Der Vorstand einer Krankenhausgruppe genehmigt einen „Wechsel in die Cloud“ und bittet den neuen Cloud-Sicherheitsmanager um eine Unterrichtung. Im ersten Gespräch bezeichnet der CFO den Colocation-Vertrag als „unsere Private Cloud“, der CIO meint, die Gehaltsabrechnung als SaaS sei „eigentlich keine Cloud“, weil die Personalabteilung sie verwaltet, und die Rechtsabteilung fragt, wer bei einem Sicherheitsvorfall beim Cloud-Anbieter haftet. Der Sicherheitsmanager erkennt, dass der Vorstand zuerst ein gemeinsames Vokabular benötigt, bevor eine Risikodiskussion überhaupt sinnvoll ist. CCSP-Fragen setzen genau dieses Vokabular voraus, meist auf Basis von NIST SP 800-145 und ISO/IEC 17788, und prüfen, ob Sie es auf Situationen wie diese anwenden können. ISO/IEC 17788:2014 wurde zurückgezogen und durch ISO/IEC 22123-1:2023 (Vokabular) sowie ISO/IEC 22123-2:2023 (Konzepte) ersetzt; ältere Lernmaterialien verweisen jedoch weiterhin auf 17788.
:::

## Was Sie wissen müssen

### Definitionen

**NIST SP 800-145** definiert Cloud Computing als ein Modell für den allgegenwärtigen, bequemen und bedarfsgerechten Netzwerkzugriff auf einen gemeinsam genutzten Pool konfigurierbarer Computerressourcen, die sich schnell und mit minimalem Verwaltungsaufwand oder minimaler Interaktion mit dem Dienstanbieter bereitstellen und freigeben lassen. **ISO/IEC 17788** liefert ein internationales Vokabular mit ähnlicher Bedeutung und ergänzt Begriffe, die in den ISO/IEC-Cloud-Standards verwendet werden. Ein Colocation-Vertrag, bei dem das Unternehmen Racks anmietet und eigene Server betreibt, ist Hosting und keine Cloud: Es fehlen bedarfsgerechter Self-Service, Ressourcen-Pooling und gemessene Dienste.

### Wesentliche Merkmale

| Merkmal | Bedeutung | Sicherheitsauswirkung |
|---|---|---|
| On-Demand Self-Service | Kunden stellen Ressourcen ohne menschliche Interaktion mit dem Anbieter bereit | Jeder mit Zugangsdaten kann Ressourcen erstellen: Identität und Schutzplanken sind entscheidend |
| Broad Network Access | Dienste sind über das Netzwerk von vielen Gerätetypen aus erreichbar | Starke Authentifizierung und Verschlüsselung bei der Übertragung |
| Resource Pooling und Mandantenfähigkeit | Anbieterressourcen bedienen viele Kunden | Die Trennung zwischen Mandanten muss vertrauenswürdig sein und überprüft werden |
| Rapid Elasticity und Skalierbarkeit | Kapazität wächst und schrumpft schnell | Sicherheitskontrollen müssen ebenfalls skalieren; das Inventar ändert sich ständig |
| Measured Service | Die Nutzung wird gemessen und abgerechnet | Abrechnungsdaten können Missbrauch aufdecken; Kosten sind ein Risikosignal |

ISO/IEC 17788 führt **Mandantenfähigkeit (Multi-Tenancy)** ausdrücklich als Merkmal auf, weshalb CCSP-Materialien sie als wesentlich behandeln.

### Rollen

- **Cloud Service Customer (CSC)**: die Organisation, die Cloud-Dienste nutzt und für ihre Daten rechenschaftspflichtig bleibt.
- **Cloud Service Provider (CSP)**: stellt Dienste bereit.
- **Cloud Service Partner**: unterstützt eine der Parteien, etwa ein Auditor, ein Systemintegrator oder ein Cloud-Entwickler.
- **Cloud Service Broker**: vermittelt zwischen Kunden und Anbietern, indem er Dienste bündelt oder anpasst.
- **Regulierungsbehörde (Regulator)**: legt Regeln für den Umgang mit Daten und Diensten fest und setzt sie durch.

Die Rechenschaftspflicht für den Datenschutz verbleibt beim Kunden (häufig als Verantwortlicher), selbst wenn der Anbieter die Daten verarbeitet.

### Basistechnologien

Cloud-Dienste basieren auf **Virtualisierung** (Hypervisoren und Container, die Hardware gemeinsam nutzen), **Storage** (Objekt-, Block- und Dateisysteme, die über Hardware verteilt sind), **Netzwerken** (Software-Defined Networks, die Mandanten isolieren), **Datenbanken** als Dienst und **Orchestrierung** (automatisierte Bereitstellung und Verwaltung über APIs). Jede Schicht hat ihre eigene Angriffsfläche: Hypervisor-Escape, fehlkonfigurierter Speicher, schwache Netzwerkisolierung, exponierte Verwaltungs-APIs.

### Die Sichtweise des Managers

CCSP-Fragen werden häufig aus der Perspektive eines Sicherheitsmanagers gestellt, der das Unternehmen berät. Wenn eine Frage danach fragt, was „zuerst“ oder „am besten“ zu tun ist, bevorzugen Sie die Antwort, die zunächst Verständnis und Rechenschaftspflicht herstellt (Definitionen, Rollen, Zuständigkeit, Anforderungen), bevor ein bestimmtes Tool eingesetzt wird. Ein Vorstand, der nicht versteht, wer rechenschaftspflichtig ist, wird nicht die richtigen Kontrollen finanzieren.

## So funktioniert es in der Praxis

Der Sicherheitsmanager erstellt ein einseitiges Glossar für den Vorstand und wendet es auf die bestehende Systemlandschaft an:

| System | Cloud? | Dienstkategorie | Warum |
|---|---|---|---|
| Colocation-Racks | Nein | Hosting | Kein Self-Service, kein Pooling von Anbieterressourcen, feste Kapazität |
| Gehaltsabrechnungs-SaaS | Ja | SaaS | Der Anbieter betreibt die Anwendung; HR konfiguriert sie |
| Neue Analyseplattform bei einem Hyperscaler | Ja | IaaS und PaaS | Self-Service, elastisch, gemessen |
| Interner VMware-Cluster mit Self-Service-Portal | Teilweise | Private Cloud, sofern Self-Service und Messung geboten werden | Die Merkmale entscheiden, nicht das Etikett |

Für jeden Cloud-Dienst benennt die Übersicht die Rollen: Das Krankenhaus ist Kunde und Verantwortlicher, der SaaS-Hersteller ist Anbieter, der Integrator für die Analyseplattform ist Partner und die nationale Gesundheitsdatenschutzbehörde ist Regulierungsbehörde. Auf die Frage der Rechtsabteilung gibt es eine klare Antwort: Der Anbieter ist für die von ihm betriebenen Kontrollen verantwortlich, aber das Krankenhaus bleibt gegenüber Patienten und Regulierungsbehörden für den Schutz der Daten rechenschaftspflichtig. Deshalb sind Verträge, Nachweisberichte und eigene Kontrollen des Krankenhauses gleichermaßen wichtig.

### Warum das Vokabular für die Sicherheit wichtig ist

Sicherheitsanforderungen knüpfen an diese Begriffe an. Ein Vertrag, der einen Hosting-Vertrag als „Cloud“ bezeichnet, lässt möglicherweise Kontrollen aus, die echte mandantenfähige Dienste benötigen, etwa Zusicherungen zur Mandantenisolierung. Umgekehrt kann ein SaaS-Dienst, der als „keine Cloud“ gilt, der Lieferanten-Risikoprüfung entgehen. Klare Definitionen erleichtern zudem Audits: Auditoren ordnen Kontrollen den Rollen zu, und eine falsch benannte Rolle führt zu Lücken, für die sich niemand zuständig fühlt.

### Merkmale als Risikofragen

Jedes wesentliche Merkmal liefert konkrete Fragen für eine Risikoprüfung. Self-Service: Wer darf Ressourcen erstellen, und was verhindert unsichere Konfigurationen? Broad Network Access: Von welchen Netzen und Geräten aus darf der Dienst genutzt werden? Pooling: Welche Nachweise belegen die Isolierung der Mandanten? Elastizität: Hält das Monitoring Schritt, wenn sich die Umgebung an einem Tag verdoppelt? Measured Service: Würde es jemand bemerken, wenn ein Angreifer das Konto zum Krypto-Mining nutzt? Auf diese Weise wird aus einer Definition eine Checkliste, die der Vorstand versteht.

:::predict Das Krankenhaus bezeichnet seine fest zugewiesenen Colocation-Racks als Private Cloud. Welche Nachweise würden diese Einstufung ändern?

Die Bezeichnung allein reicht nicht aus. Prüfen Sie, ob Benutzer gemeinsam genutzte Ressourcen bei Bedarf selbst bereitstellen können, ob die Kapazität schnell skaliert und ob die Nutzung gemessen wird. Mietet das Krankenhaus lediglich feste Racks und installieren Mitarbeitende jeden Server nach einer manuellen Anfrage, ist der Dienst als Hosting einzustufen. Ergänzt eine interne Plattform Self-Service, gemeinsame Ressourcennutzung, Elastizität und Messung, ist dieser Dienst anhand der Cloud-Definition zu beurteilen. So bleibt auch die Rollenverteilung präzise: Das Krankenhaus bleibt Kunde und für seine Informationen verantwortlich, während der Betreiber der Einrichtung für die von ihm betriebenen Kontrollen zuständig ist. Erfassen Sie die Nachweise und die Dienstgrenze, bevor Sie cloudbezogene Prüfungsfragen anwenden.
:::

:::warning Häufige Fehler
- **Hosting oder Virtualisierung als „Cloud“ bezeichnen.** Ohne die wesentlichen Merkmale greifen weder die cloud-spezifischen Kontrollen noch die Vorteile.
- **SaaS als außerhalb des Sicherheitsbereichs behandeln.** SaaS speichert Unternehmensdaten; es erfordert eine Lieferantenprüfung und Konfigurationskontrollen.
- **Annehmen, der Anbieter sei für Kundendaten rechenschaftspflichtig.** Der Kunde bleibt gegenüber Regulierungsbehörden und betroffenen Personen rechenschaftspflichtig.
- **Die Rollen von Partner und Broker ignorieren.** Integratoren und Broker können über privilegierte Zugriffe verfügen und benötigen Verträge sowie Aufsicht.
- **Das Risiko der Mandantenfähigkeit übersehen.** Gemeinsam genutzte Infrastruktur erfordert Vertrauen in die Isolierung, gestützt auf belastbare Nachweise.
- **Die Basistechnologien vergessen.** Jede Schicht (Hypervisor, Speicher, Netzwerk, Orchestrierung) birgt eigene Bedrohungen.
:::

:::exam-lens Prüfungsschwerpunkt
- Die Definitionen von NIST SP 800-145 und ISO/IEC 17788 anwenden, um zu entscheiden, ob ein Dienst Cloud ist.
- Cloud-Rollen benennen und erkennen, wer für Daten rechenschaftspflichtig bleibt.
- Jedes wesentliche Merkmal und seine Sicherheitsauswirkungen erklären.
- Die Basistechnologien und ihre Angriffsflächen erkennen.
:::

## Zusammenfassung

- Cloud Computing bedeutet bedarfsgerechte, über das Netzwerk zugängliche, gepoolte, elastische und gemessene Ressourcen.
- Kunden, Anbieter, Partner, Broker und Regulierungsbehörden haben klar abgegrenzte Rollen; Kunden bleiben für ihre Daten rechenschaftspflichtig.
- Mandantenfähigkeit steht im Zentrum der Cloud und ihrer Risiken.
- Virtualisierung, Speicher, Netzwerke, Datenbanken und Orchestrierung sind die abzusichernden Basistechnologien.
- Gemeinsame Definitionen machen Risikodiskussionen und Verträge präzise.
