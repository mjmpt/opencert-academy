---
id: ccsp-l-3.4
exam: isc2-ccsp
exam_version: Exam outline effective 2026-08-01
objective_ids:
- ccsp-3.4
lang: de
title: Planung und Implementierung von Sicherheitskontrollen für Cloud-Infrastruktur
summary: 'Wie Cloud-Infrastrukturkontrollen geplant werden: physischer und Umgebungsschutz für On-Premises-Anteile, System-, Speicher- und Kommunikationsschutz,
  Identifikation, Authentifizierung und Autorisierung in Cloud-Umgebungen sowie Audit-Mechanismen wie Protokollerfassung, Korrelation und Paketmitschnitt.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/53/r5/final
  title: NIST SP 800-53 Rev. 5
  checked: 2026-11-24
  expect:
  - security and privacy controls
- url: https://csrc.nist.gov/pubs/sp/800/210/final
  title: NIST SP 800-210, General Access Control Guidance for Cloud Systems
  checked: 2026-11-24
  expect:
  - access control
- url: https://csrc.nist.gov/pubs/sp/800/63/4/final
  title: NIST SP 800-63-4, Digital Identity Guidelines
  checked: 2026-11-24
  expect:
  - digital identity
- url: https://cloudsecurityalliance.org/research/cloud-controls-matrix
  title: CSA Cloud Controls Matrix
  checked: 2026-11-24
  expect:
  - cloud controls matrix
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
Ein Logistikunternehmen hat seine Cloud-Risikobewertung abgeschlossen und muss die Maßnahmen nun in einen Kontrollplan für seine Hybrid-Umgebung umsetzen: einen On-Premises-Serverraum im Lager, zwei Cloud-Provider und ein SaaS-ERP. Der Prüfer verlangt Kontrollen, die einem Framework zugeordnet sind, das Betriebsteam will wissen, was zuerst umzusetzen ist, und der CFO möchte sehen, dass das Budget in die größten Risiken fließt. Die Cloud-Security-Leitung erstellt den Kontrollplan.
:::

## Was Sie wissen müssen

### Nutzung eines Kontroll-Frameworks

Kontrollkataloge wie **NIST SP 800-53**, **ISO/IEC 27001 Anhang A** und die **CSA Cloud Controls Matrix (CCM)** bieten strukturierte Listen von Kontrollen. Die CCM ist cloudspezifisch und lässt sich auf andere Frameworks abbilden, was Prüfern die Abdeckung über Standards hinweg belegt. Wählen Sie Kontrollen risikobasiert aus und dokumentieren Sie anschließend Umsetzung, Verantwortung (Kunde, Provider, geteilt) und Nachweise.

### Physischer und Umgebungsschutz (On-Premises-Anteile)

Hybride Umgebungen umfassen weiterhin Räume, Schränke und Geräte vor Ort: Serverräume, Netzwerkkomponenten, Standort-Firewalls, Hardware Security Modules. Kontrollen: physische Zutrittskontrolle und Protokollierung, Kameras, Umgebungsüberwachung (Temperatur, Luftfeuchtigkeit, Wasser), USV und Generatoren, Brandbekämpfung sowie sichere Datenträgervernichtung.

### System-, Speicher- und Kommunikationsschutz

- **Systemschutz**: gehärtete Images, Patching, Endpoint- und Workload-Schutz, Secure Boot, Konfigurationsmanagement und Drift-Erkennung.
- **Speicherschutz**: Verschlüsselung im Ruhezustand mit passender Schlüsselinhaberschaft, Zugriffskontrolle, Versionierung und Backups, unveränderlicher Speicher für kritische Daten.
- **Kommunikationsschutz**: durchgängig TLS, private Konnektivität für hybride Verbindungen, Segmentierung mit Security Groups und Firewalls, Web Application Firewalls, DDoS-Schutz, DNS-Sicherheit.

### Identifikation, Authentifizierung und Autorisierung

NIST SP 800-210 bietet Leitlinien zur Zugriffskontrolle für Cloud-Systeme über IaaS, PaaS und SaaS hinweg; NIST SP 800-63 behandelt digitale Identitäten und Authentifizierungs-Assurance.

- **Identifikation**: eindeutige Identitäten für jede Person und jeden Workload; ein einziger maßgeblicher Identity Provider, föderiert mit Cloud-Providern und SaaS.
- **Authentifizierung**: MFA für alle Benutzer, Phishing-resistente Verfahren (FIDO2-Sicherheitsschlüssel, Plattform-Authentifikatoren) für Administratoren; Workload Identity Federation statt langlebiger Schlüssel.
- **Autorisierung**: rollen- oder attributbasierter Zugriff, Prinzip der minimalen Rechtevergabe, Funktionstrennung, Just-in-Time-Rechteerweiterung, regelmäßige Zugriffsüberprüfungen und automatisierte Deprovisionierung anhand von HR-Ereignissen.

### Audit-Mechanismen

- **Protokollerfassung**: Cloud-Audit-Logs (Management- und Datenebene), Betriebssystem- und Anwendungsprotokolle, Netzwerk-Flow-Logs, SaaS-Audit-Logs, Identitätsprotokolle.
- **Korrelation**: Ein SIEM korreliert Ereignisse über Quellen hinweg und löst Alarme aus (zum Beispiel Anmeldung aus einem neuen Land gefolgt von einer Rollenänderung).
- **Paketmitschnitt (Packet Capture)**: Traffic-Mirroring-Dienste und virtuelle Taps zeichnen Pakete für tiefgehende Untersuchungen auf, wenn nötig; Mitschnitte enthalten sensible Daten und müssen geschützt und nur kurz aufbewahrt werden.
- **Zeitsynchronisation** und Schutz der **Protokollintegrität**.

### Priorisierung

Setzen Sie zuerst Kontrollen um, die die höchsten Risiken senken und dabei kostengünstig und breit wirksam sind: MFA, Blockieren von öffentlichem Speicher, Protokollierung, Prinzip der minimalen Rechtevergabe. Ergänzen Sie danach Tiefe: Segmentierung, erweiterte Erkennung, DLP.

### Kompensierende Kontrollen

Manchmal ist die bevorzugte Kontrolle nicht möglich: Ein Legacy-System unterstützt keine MFA, oder ein SaaS-Dienst unterstützt keine kundenseitig verwalteten Schlüssel. Eine **kompensierende Kontrolle** mindert dasselbe Risiko auf andere Weise: Stellen Sie das Legacy-System hinter ein Gateway, das MFA erzwingt, beschränken Sie den Netzwerkzugriff auf einen Jump Host, ergänzen Sie Monitoring auf ungewöhnliche Nutzung oder begrenzen Sie die im SaaS-Dienst gespeicherten Daten. Dokumentieren Sie, warum die primäre Kontrolle nicht möglich ist, wie die kompensierende Kontrolle das Risiko adressiert, wer sie genehmigt hat und wann sie überprüft wird. Prüfer akzeptieren kompensierende Kontrollen, wenn Begründung und Nachweise nachvollziehbar sind.

### Vererbung von Kontrollen

Kontrollen, die vom Provider betrieben werden, werden vom Kunden **geerbt**: physische Sicherheit, Hypervisor-Patching, Hardware-Entsorgung. Führen Sie sie im Kontrollplan mit der Nachweisquelle (Abschnitt des Provider-Berichts) auf, damit der Plan vollständig ist und Prüfer erkennen, welche Kontrollen der Kunde nicht selbst betreibt.

## So funktioniert es in der Praxis

Der Kontrollplan der Leitung (Auszug):

| Kontrollbereich | Kontrolle | Framework-Zuordnung | Verantwortung | Priorität |
|---|---|---|---|---|
| Identität | SSO mit MFA für alle; FIDO2-Schlüssel für Admins | CCM IAM, 800-53 IA-2 | Kunde | 1 |
| Identität | JIT-Admin-Rollen mit Genehmigung; vierteljährliche Zugriffsüberprüfungen | CCM IAM, 800-53 AC-2, AC-6 | Kunde | 1 |
| Speicher | Öffentlichen Zugriff organisationsweit blockieren; CMEK für Restricted-Daten | CCM DSP, 800-53 SC-28 | Kunde | 1 |
| Protokollierung | Zentrales SIEM mit Cloud-, SaaS- und Identitätsprotokollen; 1 Jahr Aufbewahrung | CCM LOG, 800-53 AU-2, AU-6 | Kunde | 1 |
| Netzwerk | Segmentierte VPCs, WAF für öffentliche Apps, private hybride Links | CCM IVS, 800-53 SC-7 | Kunde (Konfiguration), Provider (Infrastruktur) | 2 |
| Systeme | Gehärtete Images, wöchentliche Rebuilds, Workload-Schutz-Agenten | CCM TVM, 800-53 CM-6, SI-2 | Kunde | 2 |
| Physisch (Lagerraum) | Ausweiszutritt, Kamera, Temperatur- und Wassersensoren, USV | 800-53 PE | Kunde | 2 |
| Paketmitschnitt | Traffic Mirroring bei Bedarf für Untersuchungen, 7 Tage Aufbewahrung | 800-53 AU, IR | Kunde | 3 |
| Provider physisch | Rechenzentrumskontrollen | Provider-Berichte | Provider | Nachweis jährlich |

Beispiel einer Korrelationsregel:

```
Regel: risky-admin-activity
Auslöser: Anmeldung aus neuem Land oder von nicht verwaltetem Gerät
  UND innerhalb von 30 Minuten: Änderung der Rollenzuweisung ODER Änderung der Protokollierungskonfiguration
Schweregrad: hoch
Reaktion: Bereitschaftsdienst alarmieren, Sitzung über Identity Provider sperren, Vorfall eröffnen
```

Jede Kontrolle hat eine verantwortliche Person, ein Umsetzungsdatum und einen Nachweis (Konfigurationsexporte; Screenshots werden zugunsten automatisierter Berichte vermieden).

### Messung der Kontrollwirksamkeit

Kontrollen müssen überprüft und nicht nur eingeführt werden: Prozentsatz der Benutzer mit Phishing-resistenter MFA, Anzahl von Befunden zu öffentlichem Speicher, mittlere Zeit bis zum Entzug von Zugriffsrechten bei Austritten, Abdeckung der Protokollquellen und Reaktionszeiten auf Alarme. Berichten Sie diese Kennzahlen an den Risikoausschuss, damit der Kontrollplan eine echte Risikominderung belegt.

### Praxisbeispiel: Kontrollnachweise

Ein Kontrollplan wird dann nützlich, wenn für jede Anforderung eine umsetzungsverantwortliche Person und eine Nachweisquelle festgelegt sind. Bei einer Kontrolle privilegierter Zugriffe könnten die Nachweise etwa die genehmigte Rollendefinition, die aktuelle Mitgliedschaft, Genehmigungsprotokolle für Berechtigungserhöhungen und das Ergebnis einer regelmäßigen Prüfung umfassen. Ein Richtliniendokument allein belegt nicht, dass die Konfiguration der Produktionsumgebung dieser Richtlinie entspricht. Das Team legt außerdem fest, was bei einem Kontrollversagen geschieht, wer die Warnmeldung erhält und wie schnell der Zugriff entzogen wird. Für vom Anbieter übernommene Kontrollen sind Nachweise erforderlich, die den geprüften Dienst und Zeitraum abdecken. Bei gemeinsam verantworteten Kontrollen muss die Aufgabenteilung eindeutig sein: Der Anbieter kann die Plattformfunktion betreiben, während der Kunde die Richtlinie für seinen Mandanten konfiguriert. Kennzahlen sollten Abdeckung und Betrieb messen, etwa den Anteil privilegierter Benutzerkonten, die für das vorgeschriebene Authentifizierungsverfahren registriert sind, sowie die Zeit bis zum Entzug des Zugriffs einer ausgeschiedenen Arbeitskraft. Stichproben sollten risikobasiert und reproduzierbar sein. Feststellungen werden mit Verantwortlichen und Terminen als nachzuverfolgende Behebungsmaßnahmen erfasst. Bei der nächsten Prüfung wird anhand von Nachweisen bestätigt, dass sie abgeschlossen sind.

:::predict Ein Prüfungsdashboard meldet eine vollständige Abdeckung privilegierter Konten, doch vorübergehende Supportkonten fehlen im Verzeichnis. Was sollte die Kontrollverantwortliche prüfen?
Gleichen Sie die Zuweisungen privilegierter Rollen mit den Listen der Support- und Notfallkonten ab. Prüfen Sie für jede ausgelassene Identität die Nachweise zu Genehmigung, Authentifizierung und Ablaufzeitpunkt. Berechnen Sie die Abdeckung anhand des vollständigen Bestands neu und planen Sie eine Folgeprüfung, nachdem die fehlenden Konten aufgenommen oder deaktiviert wurden.
:::

:::warning Häufige Fehler
- **Kontrollen ohne Framework-Zuordnung.** Audits werden zu endlosen Diskussionen. Ordnen Sie Kontrollen Standards zu.
- **Geteilte Identitäten und langlebige Schlüssel.** Nachvollziehbarkeit und Sicherheit leiden. Nutzen Sie eindeutige, föderierte Identitäten ohne statische Schlüssel.
- **Protokollierung ohne Korrelation.** Signale bleiben isoliert. Nutzen Sie ein SIEM mit Korrelationsregeln.
- **Unbefristete Aufbewahrung von Paketmitschnitten.** Sie enthalten sensible Daten. Bewahren Sie sie nur kurz auf und schützen Sie sie.
- **On-Premises-Anteile hybrider Umgebungen vergessen.** Ein schwacher Serverraum untergräbt Cloud-Kontrollen. Beziehen Sie sie ein.
- **Kontrollen eingeführt, aber nie gemessen.** Lücken bleiben unbemerkt. Verfolgen Sie Wirksamkeitskennzahlen.
:::

:::exam-lens Prüfungsschwerpunkt
- Planen physischer und Umgebungskontrollen für On-Premises-Anteile von Cloud-Umgebungen.
- Implementieren von System-, Speicher- und Kommunikationsschutz.
- Entwerfen von Identifikation, Authentifizierung und Autorisierung für Cloud-Umgebungen.
- Nutzen von Audit-Mechanismen: Protokollerfassung, Korrelation, Paketmitschnitt.
- Zuordnen von Kontrollen zu Frameworks und Priorisieren nach Risiko.
:::

## Zusammenfassung

- Wählen Sie Kontrollen risikobasiert aus Frameworks wie NIST SP 800-53, ISO/IEC 27001 und der CSA CCM aus.
- Schützen Sie Systeme, Speicher und Kommunikation auf jeder Schicht, die der Kunde kontrolliert.
- Starke Identität, Authentifizierung und Autorisierung haben oberste Priorität.
- Erfassen, korrelieren und schützen Sie Protokolle; zeichnen Sie Pakete nur bei Bedarf auf.
- Messen Sie die Kontrollwirksamkeit und berichten Sie darüber.
