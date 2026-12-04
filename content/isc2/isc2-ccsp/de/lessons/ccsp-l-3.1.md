---
id: ccsp-l-3.1
exam: isc2-ccsp
lang: de
title: "Komponenten der Cloud-Infrastruktur und -Plattform"
summary: "Die Komponenten der Cloud-Infrastruktur und ihre Sicherheit: physische Umgebung, Netzwerk und Kommunikation, Compute, Virtualisierung, Speicher und die Management-Ebene sowie die Aufteilung der Verantwortung."
---

## Szenario

Die interne Revision einer Regionalbank bittet das Cloud-Team, die Infrastruktur hinter der neuen Cloud-Kernbankenplattform zu beschreiben: wo sich die physischen Server befinden, wie Netzwerke getrennt sind, was die Workloads ausführt, wer die Hypervisoren kontrolliert, wo Daten gespeichert werden und wie die Cloud-Konsole und APIs geschützt sind. Das Team kennt die genutzten Dienste im Detail, hat die Schichten jedoch noch nie durchgängig beschrieben. Die Cloud-Security-Leitung erstellt eine schichtweise Beschreibung mit Sicherheitskontrollen und Verantwortlichkeiten.

## Was Sie wissen müssen

### Physische Umgebung

Rechenzentren, Stromversorgung, Kühlung, physischer Zutritt und Hardware werden in der Public Cloud vom Provider betrieben. Kunden verlassen sich auf Nachweise des Providers (SOC 2, ISO/IEC 27001) und Verträge für physische Sicherheit, Standort und Datenträgervernichtung. In Private Clouds betreibt die Organisation diese selbst.

### Netzwerk und Kommunikation

Cloud-Netzwerke sind softwaredefiniert auf dem physischen Netzwerk des Providers aufgebaut. Komponenten: virtuelle Netzwerke und Subnetze, Routing, Gateways zum Internet und zu On-Premises-Umgebungen, Load Balancer, Firewalls und Security Groups, DNS sowie private Konnektivität. Sicherheitskontrollen umfassen Segmentierung, Filterung, Verschlüsselung während der Übertragung, DDoS-Schutz am Provider-Edge und die Protokollierung von Flows. Der Provider isoliert Mandanten auf der Netzwerkschicht; der Kunde konfiguriert seine eigenen virtuellen Netzwerke.

### Compute

Compute umfasst virtuelle Maschinen, Container, Serverless-Funktionen und spezialisierte Hardware (GPUs). Sicherheitsaspekte: gehärtete Images, Patching (Kunde bei IaaS, Provider bei PaaS und Serverless-Plattformen), Secure Boot und Integritätsmessung, Workload-Identität und Laufzeitschutz.

### Virtualisierung

Der **Hypervisor** (Typ 1, direkt auf Bare-Metal ausgeführt, in Public Clouds) trennt Mandanten voneinander. Zu den Risiken zählen Hypervisor-Schwachstellen, VM Escape und Seitenkanalangriffe. Provider härten Hypervisoren, minimieren ihre Angriffsfläche und nutzen Hardware-Isolierungsfunktionen; Kunden verlassen sich auf Assurance-Berichte und wählen für hochsensible Workloads gegebenenfalls Dedicated Hosts oder Confidential Computing. Container fügen eine weitere Schicht hinzu und teilen sich einen Host-Kernel, sodass die Container-Isolierung schwächer ist als die VM-Isolierung, sofern kein zusätzliches Sandboxing eingesetzt wird.

### Speicher

Speicherdienste (Block, Object, File, Datenbanken) legen Daten über viele Geräte verteilt mit Replikation und Dispersion ab. Sicherheitskontrollen: Verschlüsselung im Ruhezustand, Zugriffskontrolle, Protokollierung, Versionierung und Backups sowie Standorteinstellungen. Provider übernehmen die physischen Datenträger und deren sichere Vernichtung.

### Management-Ebene

Die **Management-Ebene** ist die Gesamtheit der Konsolen, APIs und Tools zur Erstellung und Konfiguration von Cloud-Ressourcen. Sie bildet die mächtigste Angriffsfläche in der Cloud: Wer Zugriff auf die Management-Ebene hat, kann alles erstellen, ändern oder löschen. Kontrollen: starke Authentifizierung mit MFA, Rollen nach dem Prinzip der minimalen Rechtevergabe, separate administrative Konten, eingeschränkter API-Zugriff (Conditional Access, Netzwerkbeschränkungen), Protokollierung aller Verwaltungsaktionen, Alarmierung bei sensitiven Änderungen sowie Break-Glass-Verfahren.

### Verantwortung nach Schicht

| Schicht | IaaS | PaaS | SaaS |
|---|---|---|---|
| Physisch | Provider | Provider | Provider |
| Netzwerk (zugrunde liegend) | Provider | Provider | Provider |
| Konfiguration virtueller Netzwerke | Kunde | Geteilt | Provider |
| Compute-Betriebssystem | Kunde | Provider | Provider |
| Virtualisierung | Provider | Provider | Provider |
| Speicherdienst | Provider | Provider | Provider |
| Speicherkonfiguration und Daten | Kunde | Kunde | Kunde (Daten und Einstellungen) |
| Zugriff auf die Management-Ebene | Kunde (eigene Konten) | Kunde | Kunde (Admin-Konten) |

### Fragen für jede Schicht

Stellen Sie bei der Prüfung eines Cloud-Dienstes auf jeder Schicht dieselben Fragen: Wer betreibt sie, welche Nachweise belegen ihre Sicherheit, was muss der Kunde konfigurieren, wie werden Änderungen angekündigt, wie werden Vorfälle erkannt und gemeldet und welche Protokolle kann der Kunde einsehen? Für die physische Schicht und die Virtualisierungsschicht stammen die Antworten meist aus den Assurance-Berichten und dem Vertrag des Providers. Für Netzwerk, Compute, Speicher und Management-Ebene trägt in der Regel der Kunde die Verantwortung für die Konfiguration und muss dies mit eigenen Nachweisen belegen. Diese einheitliche Struktur über alle Dienste hinweg sorgt für ein konsistentes Gesamtbild und erleichtert Prüfern die Nachvollziehbarkeit.

### Infrastructure as Code über alle Schichten hinweg

Die Definition von Netzwerken, Compute, Speichereinstellungen und Zugriffsrichtlinien in Code (Terraform, Provider-Templates) ermöglicht reproduzierbare Konfigurationen, Peer-Reviews bei Änderungen und eine lückenlose Historie, was sowohl Sicherheit als auch Audits unterstützt. Policy-as-Code-Prüfungen in Pipelines erkennen unsichere Einstellungen zudem, bevor sie die Produktion erreichen.

## So funktioniert es in der Praxis

Die Schichtbeschreibung der Leitung für das Audit:

1. **Physisch**: Provider-Regionen A und B im selben Land; die ISO/IEC 27001- und SOC 2 Type II-Berichte des Providers decken beide Regionen ab; der Vertrag regelt Datenstandort und Datenträgervernichtung.
2. **Netzwerk**: Hub-and-Spoke-Konfiguration virtueller Netzwerke; Kernbanken-Subnetze nur aus der Anwendungsschicht erreichbar; private Konnektivität zum Rechenzentrum der Bank; Internet-Exposition nur über eine Web Application Firewall und einen Load Balancer; Flow-Logs werden ein Jahr lang aufbewahrt.
3. **Compute**: Managed Kubernetes mit gehärteten Node-Images, die wöchentlich ersetzt werden; Secure Boot aktiviert; Workload-Identitäten für Pods.
4. **Virtualisierung**: vom Provider verwaltete Hypervisoren; für die Karten-HSM-Integration dedizierte Hardware aus dem HSM-Dienst des Providers.
5. **Speicher**: Managed Database mit kundenseitig verwalteten Schlüsseln; Object Storage für Kontoauszüge mit Versionierung und Object Lock; Backups in einem separaten Konto.
6. **Management-Ebene**: SSO mit Phishing-resistenter MFA, Just-in-Time-Admin-Rollen mit Genehmigung, Conditional Access zur Beschränkung von Admin-Anmeldungen auf verwaltete Geräte, Protokollierung aller Management-API-Aufrufe im zentralen Log-Konto, Alarme bei Änderungen an IAM- und Netzwerkrichtlinien.

Der Prüfungsausschuss erhält ein einseitiges Diagramm und eine Verantwortungstabelle mit Verweisen auf die Provider-Berichte für die vom Provider betriebenen Schichten.

### Warum die Management-Ebene besondere Aufmerksamkeit erfordert

Viele Cloud-Sicherheitsvorfälle beginnen nicht mit dem Ausnutzen einer Infrastruktur-Schwachstelle, sondern mit gestohlenen Zugangsdaten, die gegen die Management-Ebene eingesetzt werden. Ein einziges kompromittiertes Administratorkonto kann die Protokollierung deaktivieren, Daten kopieren und Backups löschen. Behandeln Sie den Zugriff auf die Management-Ebene wie die Schlüssel zum Rechenzentrum: wenige Berechtigte, starke Authentifizierung, zeitlich begrenzte Rechteerweiterung und vollständige Protokollierung.

## Häufige Fehler

- **Annahme, der Provider sichere Ihre virtuelle Netzwerkkonfiguration.** Kunden konfigurieren ihre eigenen Netzwerke in IaaS selbst.
- **Schwacher Schutz der Management-Ebene.** Ein einziger gestohlener Admin-Zugang kompromittiert alles. Nutzen Sie MFA, JIT und Protokollierung.
- **Container als starke Isolierung betrachten.** Sie teilen sich einen Kernel. Härten Sie sie und nutzen Sie bei Bedarf Sandboxing.
- **Provider-Nachweise für physische Schichten ignorieren.** Fordern und lesen Sie die Berichte für Ihre genutzten Regionen.
- **Ungepatchte IaaS-Images.** Der Kunde patcht das Betriebssystem in IaaS. Automatisieren Sie Image-Aktualisierungen.
- **Kein Schichtdiagramm.** Prüfer und Incident-Responder erkennen Abhängigkeiten sonst nicht. Dokumentieren Sie den Stack.

## Prüfungsschwerpunkt

- Beschreiben der Komponenten für physische Umgebung, Netzwerk, Compute, Virtualisierung, Speicher und Management-Ebene.
- Identifizieren von Sicherheitskontrollen und Bedrohungen für jede Komponente.
- Zuordnen der Verantwortlichkeiten pro Schicht für IaaS, PaaS und SaaS.
- Erläutern, warum die Management-Ebene den stärksten Schutz benötigt.

## Zusammenfassung

- Cloud-Infrastruktur umfasst physische, Netzwerk-, Compute-, Virtualisierungs-, Speicher- und Management-Schichten.
- Provider sichern die unteren Schichten; Kunden verlassen sich auf Assurance-Nachweise und konfigurieren die oberen Schichten.
- Hypervisoren isolieren Mandanten; Container isolieren weniger stark.
- Die Management-Ebene steuert alles und ist ein Hauptziel für Angreifer.
- Dokumentieren Sie Schichten und Verantwortlichkeiten für Audits und Incident Response.
