---
id: cissp-l-4.2
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-4.2
lang: de
title: Netzwerkkomponenten absichern
summary: Netzwerkhardware sicher betreiben, Übertragungsmedien auswählen und schützen, Netzwerkzugangskontrolle mit 802.1X und Posture-Prüfung,
  Endpunktsicherheit sowie Rolle und Platzierung von Netzwerksicherheitsgeräten.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/glossary/term/network_access_control
  title: Network access control (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - network access control
- url: https://csrc.nist.gov/pubs/sp/800/41/r1/final
  title: SP 800-41 Rev. 1, Guidelines on Firewalls and Firewall Policy (NIST)
  checked: 2026-11-25
  expect:
  - firewall
- url: https://csrc.nist.gov/pubs/sp/800/94/final
  title: SP 800-94, Guide to Intrusion Detection and Prevention Systems (NIST)
  checked: 2026-11-25
  expect:
  - intrusion detection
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
Ein Besucher, der auf ein Meeting wartet, steckt einen Laptop in eine Netzwerkdose im Konferenzraum. Der Laptop erhält sofort eine Adresse im Finanz-VLAN und kann die Buchhaltungsfreigabe durchsuchen. Niemand bemerkt es, bis ein für den jährlichen Test beauftragter Penetrationstester absichtlich dasselbe tut und es als schwerwiegende Feststellung in den Bericht aufnimmt. Der Bericht hält außerdem fest, dass Core-Switches von Benutzer-PCs aus per Telnet verwaltet werden, eine Firewall seit vier Jahren kein Firmware-Update erhalten hat und die Kupferverkabelung zwischen zwei Gebäuden durch einen gemeinsam genutzten öffentlichen Kabelschacht verläuft. Der Netzwerkmanager muss all dies im nächsten Quartal beheben. Diese Lektion behandelt die beteiligten Komponenten und wie jede einzelne abgesichert wird.
:::

## Was Sie wissen müssen

### Hardware sicher betreiben

Netzwerkgeräte sind eigenständige Systeme und brauchen dieselbe Sorgfalt wie Server.

- **Redundante Stromversorgung**: doppelte Netzteile an getrennten Stromkreisen, USV-Schutz und Generatorabsicherung für Core-Geräte.
- **Wartung und Support**: Supportverträge mit Wiederbeschaffungszeiten passend zum Geschäftsbedarf sowie Ersatzteile für kritische Verbindungen.
- **Firmware- und Software-Updates**: Herstellerhinweise verfolgen und nach Zeitplan patchen, mit Notfall-Updates bei kritischen Schwachstellen.
- **Sichere Verwaltung**: Geräte über ein separates **Out-of-Band**- oder dediziertes Verwaltungsnetz verwalten, mit SSH und SNMPv3, zentraler Authentifizierung (AAA mit RADIUS oder TACACS+), namentlichen Konten und Befehlsprotokollierung.
- **Konfigurationsmanagement**: Baseline-Konfigurationen, Backups und Änderungskontrolle.

### Übertragungsmedien

| Medium | Hauptrisiken | Schutzmaßnahmen |
|---|---|---|
| Kupfer-Twisted-Pair | Elektromagnetische Abstrahlung, Abhören, Übersprechen, Störungen | Abgeschirmte Kabel, geschützte Kabelkanäle, kurze Strecken |
| Koaxial | Abhören, Störungen | Physischer Schutz |
| Glasfaser | Schwer unbemerkt abzuhören; Schäden durch Biegen oder Durchtrennen | Geschützte Trassen, redundante Wege |
| Funk / WLAN | Rundfunksignal; jeder in Reichweite kann empfangen | Starke Verschlüsselung, Authentifizierung, Signalplanung |

Glasfaser ist immun gegen elektromagnetische Störungen und deutlich schwerer abzuhören, weshalb sie zwischen Gebäuden sowie auf langen oder sensiblen Strecken die übliche Wahl ist. Jede Verkabelung braucht physischen Schutz: verschlossene Verteilerschränke, geschützte Schächte und Beschriftungen, die dem Personal helfen, ohne Angreifern zu nutzen.

### Netzwerkzugangskontrolle

**Network Access Control (NAC)** entscheidet, ob ein Gerät dem Netzwerk beitreten darf und wo es landet. Es kombiniert typischerweise:

- **Authentifizierung** mit IEEE 802.1X: Der Switch oder Access Point (Authenticator) leitet die Zugangsdaten des Geräts, häufig Zertifikate, an einen RADIUS-Server (Authentication Server) weiter.
- **Posture Assessment**: Der Zustand des Geräts wird geprüft, etwa Patchstand, Festplattenverschlüsselung, laufendes EDR und Firewall-Status.
- **Durchsetzung**: Konforme Geräte erhalten ihr normales VLAN oder ihre Richtlinie; unbekannte Geräte landen in einem Gastnetz; nicht konforme Geräte gelangen bis zur Behebung in ein Quarantäne- bzw. Sanierungsnetz.

NAC kann **Pre-Admission**, bevor das Gerät Zugang erhält, und **Post-Admission** wirken, indem es das Verhalten nach dem Beitritt beobachtet. Geräte, die kein 802.1X beherrschen, wie Drucker oder Kameras, lassen sich per MAC-Adresse mit Profiling zulassen und in ein eingeschränktes Segment legen, da MAC-Adressen leicht zu fälschen sind.

### Endpunktsicherheit

Endpunkte sind die Arbeitsplätze der Benutzer und der Ausgangspunkt der meisten Angriffe. Netzwerksicherheit hängt davon ab, dass sie gehärtet sind: sichere Konfigurations-Baselines, EDR, Host-Firewalls, vollständige Festplattenverschlüsselung, Patching, Anwendungskontrolle und eingeschränkte lokale Adminrechte. NAC-Posture-Prüfungen verknüpfen die Gesundheit der Endpunkte direkt mit dem Netzwerkzugang.

### Netzwerksicherheitsgeräte

| Gerät | Funktion | Typische Platzierung |
|---|---|---|
| Paketfilter-Firewall | Erlaubt oder verweigert nach Adressen, Ports, Protokoll | Router, einfache Grenzen |
| Stateful Firewall | Verfolgt Verbindungen; erlaubt Rückverkehr | Perimeter und zwischen Zonen |
| Application Proxy | Terminiert und inspiziert Anwendungssitzungen | Kontrollierter ausgehender Zugriff |
| Next-Generation Firewall | Ergänzt Anwendungserkennung, Benutzeridentität, IPS | Perimeter und interne Segmentierung |
| Web Application Firewall | Prüft HTTP auf Angriffe wie Injection | Vor Webanwendungen |
| IDS | Erkennt und alarmiert | An Span-Ports oder Taps |
| IPS | Erkennt und blockiert inline | Inline an Grenzen |
| Proxy und Secure Web Gateway | Filtert Webverkehr, setzt Richtlinien durch | Zwischen Benutzern und Internet |
| E-Mail-Sicherheitsgateway | Filtert Spam, Phishing und Malware | Vor Mailservern |
| Load Balancer | Verteilt Last, kann TLS terminieren | Vor Serverpools |
| VPN-Konzentrator | Terminiert Fernzugriffs- und Standorttunnel | Perimeter |

NIST SP 800-41 behandelt Firewall-Typen und -Richtlinien, und NIST SP 800-94 behandelt Intrusion Detection und Prevention. Die Platzierung folgt dem Zonenmodell: Geräte stehen dort, wo Datenverkehr Vertrauensgrenzen überschreitet, etwa zwischen Internet und DMZ, DMZ und internem Netz sowie zwischen internen Zonen.

## So funktioniert es in der Praxis

### Der vierteljährliche Sanierungsplan

```text
Feststellung                                     Behebung
Besucher erhält Finanz-VLAN an jeder Dose        802.1X auf allen Access-Ports; unbekannte Geräte
                                                 -> Gast-VLAN; nicht konforme -> Sanierungs-VLAN;
                                                 Drucker und Kameras -> profiliertes IoT-VLAN
Telnet-Verwaltung von Benutzer-PCs               Telnet deaktivieren; SSH nur aus dem Verwaltungsnetz;
                                                 TACACS+ mit namentlichen Konten und
                                                 Befehlsprotokollierung
Firewall-Firmware vier Jahre alt                 Herstellersupport erneuert; Upgrade im Wartungsfenster;
                                                 vierteljährliche Prüfung von Sicherheitshinweisen
Kupfer zwischen Gebäuden im öffentlichen Schacht  Ersatz durch Glasfaser auf geschützter Trasse;
                                                 zweiter getrennter Weg für Ausfallsicherheit
```

### 802.1X sicher einführen

Das Team beginnt im **Monitor-Modus**: Ports authentifizieren zwar, lassen den Zugriff aber weiterhin zu, während Protokolle zeigen, welche Geräte scheitern würden. Nach zwei Wochen korrigiert das Team Zertifikate und profiliert die Geräte, die sich nicht authentifizieren können, und schaltet dann Gebäude für Gebäude auf Durchsetzung um. Ein Fallback-Gast-VLAN verhindert, dass echte Benutzer während der Umstellung ausgesperrt werden.

:::predict Nachweis: Jeder Anschluss in einem Konferenzraum weist einen Gast-Laptop dem Finanzbereich zu. Die Verwaltung verwendet Telnet von Arbeitsplatzrechnern der Nutzenden, und die kupferbasierte Verbindung zwischen Gebäuden liegt ungeschützt in einem gemeinsam genutzten Kabelkanal. Was sollte die Netzwerkleitung zuerst tun?
Verhindern Sie zuerst, dass Gastanschlüsse unbekannte Geräte in das Finanznetz bringen: Stellen Sie sie auf eingeschränkten Zugriff um und führen Sie 802.1X mit einem überwachten Behebungsweg ein. Beschränken Sie danach die Verwaltung auf ein geschütztes Netzwerk und deaktivieren Sie Telnet. Planen Sie geschützte Glasfaser für die offengelegte Verbindung zwischen den Gebäuden. Prüfen Sie jede Änderung an einer Grenze und halten Sie einen Rückweg für berechtigte Geräte bereit.
:::

### Nachweise für Komponentenkontrollen

Schließen Sie jeden Korrekturpunkt mit Nachweisen von der Komponente und der geschützten Grenze ab. Ein Export der Switchkonfiguration kann zeigen, dass 802.1X aktiviert ist. Ein Testgerät sollte zusätzlich nachweisen, dass es erwartungsgemäß dem Gast- oder Behebungsnetz zugewiesen wird. Ergänzen Sie einen Netzwerkplan für die Verwaltung durch einen Test, der bestätigt, dass ein Arbeitsplatzrechner der Nutzenden administrative Dienste nicht erreichen kann. Firmwareeinträge sollten Gerätemodell, genehmigte Version, Änderungsfenster und Zustandsprüfung nach der Änderung angeben. Bewahren Sie für Übertragungswege den Prüf- oder Installationsnachweis auf, der den geschützten Pfad und jeden behaupteten getrennten Leitungsweg belegt. So wird aus der beabsichtigten Konfiguration ein beobachtbares Verhalten. Planen Sie regelmäßige Prüfungen ein, denn Anschlussprofile, Firewallregeln und Hardwareunterstützung können sich nach Abschluss des ursprünglichen Vorhabens ändern.

:::warning Häufige Fehler
- **Einem Port vertrauen, nur weil er im Gebäude liegt.** Physischer Zugang ist keine Authentifizierung; nutzen Sie NAC.
- **Sich allein auf MAC-Adressen verlassen.** Sie sind leicht zu fälschen; kombinieren Sie sie mit Profiling und eingeschränkten Segmenten.
- **Geräte aus dem Benutzernetz verwalten.** Verwaltungsverkehr benötigt einen eigenen geschützten Pfad.
- **Geräte-Firmware veralten lassen.** Netzwerkgeräte sind häufige Ziele veröffentlichter Exploits.
- **Kupfer für lange oder exponierte Strecken wählen.** Glasfaser widersteht Abhören und Störungen.
- **Ein IDS dort platzieren, wo es den Verkehr nicht sieht.** Planen Sie Taps und Span-Ports an den richtigen Grenzen.
:::

:::exam-lens Prüfungsschwerpunkt
- Erklären Sie, wie NAC 802.1X-Authentifizierung und Posture-Prüfungen zur Einordnung von Geräten nutzt.
- Vergleichen Sie Übertragungsmedien und ihre Sicherheitseigenschaften.
- Beschreiben Sie den sicheren Betrieb von Netzwerkhardware: Stromversorgung, Support, Updates, Verwaltung.
- Ordnen Sie Firewall-Typen, IDS, IPS, WAF und Proxys ihrem Zweck und ihrer Platzierung zu.
:::

## Zusammenfassung

- Netzwerkgeräte benötigen Redundanz, Support, Patching und sichere Out-of-Band-Verwaltung.
- Glasfaser widersteht Abhören und Störungen; Kupfer und Funk brauchen zusätzlichen Schutz.
- NAC verbindet 802.1X-Authentifizierung mit Posture-Prüfungen und weist Geräte nach dem Ergebnis zu.
- Endpunkte sind Teil der Netzwerksicherheit; NAC verknüpft ihren Zustand mit dem Zugang.
- Firewalls, IDS, IPS, WAF, Proxys und Gateways stehen an Vertrauensgrenzen.
- Führen Sie 802.1X zuerst im Monitor-Modus ein und erzwingen Sie anschließend.
