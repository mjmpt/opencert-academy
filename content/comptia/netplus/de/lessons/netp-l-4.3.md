---
id: netp-l-4.3
exam: netplus
lang: de
title: "Netzwerksicherheitsfunktionen und Abwehrtechniken"
summary: "Wie Sie Netzwerkabwehrmaßnahmen umsetzen: Gerätehärtung, ACLs und Firewall-Regeln, NAC und 802.1X, Port Security, Screened Subnets, IDS und IPS, Inhaltsfilterung, VPN- und WLAN-Sicherheit sowie sichere Verwaltung."
---

## Szenario

Eine Arztpraxisgruppe mit vier Standorten hat eine Risikobewertung mit einer Reihe von Mängeln abgeschlossen: Switches nutzen noch Standardpasswörter und betreiben ungenutzte Dienste, jedes an eine Wanddose angeschlossene Gerät erhält Netzzugriff, der öffentliche Patientenportal-Server steht im internen Netz, es gibt keine Angriffserkennung, und Mitarbeitende können jede Website aufrufen. Der IT-Dienstleister muss diese Befunde in konkrete Abwehrmaßnahmen umsetzen, ohne den Praxisbetrieb zu stören.

## Was Sie wissen müssen

### Gerätehärtung

- Ändern Sie **Standardzugangsdaten**, nutzen Sie persönliche Konten mit zentralem AAA (RADIUS oder TACACS+) und erzwingen Sie starke Passwörter sowie MFA, wo unterstützt.
- **Ungenutzte Dienste und Ports deaktivieren**: Telnet, HTTP-Verwaltung, nicht benötigte Protokolle; ungenutzte Switch-Ports abschalten und einem ungenutzten VLAN zuweisen.
- **Firmware patchen** und Sicherheitshinweise der Hersteller verfolgen.
- **Sichere Protokolle** einsetzen: SSH, HTTPS, SNMPv3, SFTP.
- Ein **Login-Banner**, Sitzungs-Timeouts und zentrale Protokollierung einrichten.
- Eine **gehärtete Basiskonfiguration (Baseline)** pflegen und Geräte regelmäßig dagegen abgleichen.

### Access Control Lists und Firewall-Regeln

Eine **ACL** ist eine geordnete Liste von Permit- und Deny-Anweisungen, die auf eine Schnittstelle oder ein VLAN angewendet wird. Regeln werden von oben nach unten geprüft, der erste Treffer gewinnt, und ein **implizites Deny** am Ende verwirft alles, was nicht erlaubt wurde. Firewalls ergänzen **Stateful Inspection** (sie verfolgen Verbindungen und lassen Antworten automatisch zu), Anwendungserkennung in **Next-Generation Firewalls (NGFW)**, Benutzeridentität und Bedrohungsfeeds. Schreiben Sie Regeln von spezifisch nach allgemein, dokumentieren Sie den Zweck jeder Regel und überprüfen Sie sie regelmäßig.

### Network Access Control

**NAC** prüft Geräte und Benutzer, bevor Netzzugriff gewährt wird:

- **IEEE 802.1X** portbasierte Zugriffskontrolle: Der **Supplicant** (Gerät) authentifiziert sich gegenüber dem **Authenticator** (Switch oder AP), der die Zugangsdaten an einen **Authentication Server** (RADIUS) weiterleitet. Bis zum Erfolg der Authentifizierung lässt der Port nur Authentifizierungsverkehr durch.
- **MAC Authentication Bypass (MAB)** für Geräte ohne 802.1X-Unterstützung (Drucker, manche Medizingeräte), jedoch mit Vorsicht, da MAC-Adressen gefälscht werden können.
- **Posture Assessment** prüft Patch-Stand, Virenschutz und Verschlüsselung und kann nicht konforme Geräte in ein Quarantäne-VLAN verschieben.
- **Port Security** begrenzt, wie viele und welche MAC-Adressen einen Port nutzen dürfen.

### Zonen und Screened Subnets

Ein **Screened Subnet** (früher DMZ genannt) nimmt Dienste auf, die aus dem Internet erreichbar sein müssen, etwa ein Webportal oder Mail-Gateway, und liegt zwischen Außennetz und internem Netz. Firewall-Regeln erlauben dem Internet nur den Zugriff auf diese Dienste und gestatten dem Screened Subnet nur für genau definierte Anforderungen den Zugriff ins interne Netz. **Segmentierung** und **Mikrosegmentierung** wenden dasselbe Prinzip innerhalb des Netzes an.

### Erkennung und Prävention

- Ein **IDS** (Intrusion Detection System) beobachtet den Datenverkehr und schlägt Alarm; ein **IPS** (Intrusion Prevention System) sitzt Inline im Datenpfad und kann blockieren. Erkennungsmethoden sind **signaturbasiert** (bekannte Muster) und **anomaliebasiert** (ungewöhnliches Verhalten). Es gibt netzwerkbasierte (NIDS/NIPS) oder hostbasierte Systeme (HIDS/HIPS).
- **Honeypots** erkennen Angreifer, die Bereiche sondieren, die kein legitimer Benutzer aufsucht.

### Inhaltsfilterung und weitere Kontrollen

- **URL- und DNS-Filterung** blockiert schädliche und unerwünschte Kategorien.
- **E-Mail-Sicherheitsgateways** filtern Phishing und Malware.
- **Data Loss Prevention (DLP)** erkennt das Abfließen sensibler Daten aus dem Netzwerk.
- **Geofencing** beschränkt Zugriffe anhand des Standorts.

### WLAN- und VPN-Sicherheit

WPA3 oder WPA2-Enterprise mit 802.1X, Gästeisolierung, Rogue-AP-Erkennung; VPNs mit starker Verschlüsselung und MFA (siehe Lektion zum Fernzugriff).

| Befund | Maßnahme |
|---|---|
| Standardpasswörter, ungenutzte Dienste | Härtungs-Baseline, AAA, Dienste deaktivieren |
| Jedes Gerät erhält Zugriff | 802.1X mit MAB für Ausnahmen, Posture-Prüfung |
| Öffentlicher Server im internen Netz | Screened Subnet mit strikten Firewall-Regeln |
| Keine Erkennung | IDS/IPS und zentrale Protokollierung |
| Uneingeschränktes Surfen | DNS- oder URL-Filterung |

### Regelüberprüfung und Least Privilege

Firewall-Regelwerke wachsen über die Jahre an. Überprüfen Sie sie mindestens jährlich: Entfernen Sie Regeln ohne Treffer, ersetzen Sie breite Regeln (beliebige Quelle, beliebiger Port) durch spezifische, prüfen Sie, ob jede Regel einen Verantwortlichen und eine Ticketreferenz hat, und stellen Sie sicher, dass abgelehnter Verkehr protokolliert wird. Wenden Sie das Prinzip der geringsten Rechte auch auf den Verwaltungszugriff an: Techniker erhalten auf jeder Geräteklasse nur die minimal nötige Rolle.

## So funktioniert es in der Praxis

Die Umsetzung des Dienstleisters, Standort für Standort:

1. **Härtung**: neue Baseline für Switches und Firewalls, lokale Admin-Konten entfernt bis auf ein Notfallkonto im Tresor, TACACS+ für Techniker, nur SSH, SNMPv3, ungenutzte Ports abgeschaltet und in VLAN 999 verschoben.
2. **802.1X an Wanddosen** mit RADIUS, zunächst zwei Wochen im **Monitor-Modus**, um zu sehen, welche Geräte scheitern, danach Durchsetzung. Medizingeräte ohne 802.1X nutzen MAB mit Profiling und landen in einem eingeschränkten VLAN.

```
aaa new-model
aaa authentication dot1x default group radius
dot1x system-auth-control
interface range GigabitEthernet1/0/1 - 40
 switchport mode access
 authentication port-control auto
 mab
 dot1x pae authenticator
```

3. **Screened Subnet**: Das Patientenportal wandert in eine separate Firewall-Zone. Regeln:

```
Allow  INTERNET -> PORTAL     TCP 443
Allow  PORTAL   -> APP-DB     TCP 5432 (nur ein Datenbank-Host)
Deny   PORTAL   -> INTERNAL   any (Protokollierung)
Deny   INTERNET -> INTERNAL   any (Protokollierung)
```

4. **IPS** auf der NGFW für den Datenverkehr zum und vom Portal aktiviert, Alarme gehen ans SIEM.
5. **DNS-Filterung** für alle Standorte, blockiert Malware, Phishing und jugendgefährdende Kategorien, mit einem Antragsprozess für Ausnahmen.

Die Nachprüfung schließt alle fünf Befunde ab.

## Häufige Fehler

- **802.1X direkt am ersten Tag erzwingen.** Drucker und Medizingeräte verlieren den Zugang. Starten Sie im Monitor-Modus und richten Sie Ausnahmen ein.
- **ACLs mit der Deny-Regel über den Permit-Regeln.** Der erste Treffer gewinnt, sodass Verkehr unerwartet blockiert wird. Ordnen Sie Regeln sorgfältig.
- **Temporäre „Any any“-Regeln.** Sie werden dauerhaft. Nutzen Sie spezifische Regeln mit Ablaufdatum und Überprüfung.
- **Hosts im Screened Subnet mit breitem Zugriff nach innen.** Ein kompromittiertes Portal erreicht dann alles. Erlauben Sie nur zwingend benötigte Verbindungen.
- **IPS im Blockiermodus ohne Feintuning.** Fehlalarme blockieren Praxissysteme. Stimmen Sie das IPS zunächst im Erkennungsmodus ab.
- **Einmal härten und nie wieder prüfen.** Konfigurationen driften auseinander. Gleichen Sie Geräte fortlaufend gegen die Baseline ab.
- **MAC Authentication Bypass zu sehr vertrauen.** MAC-Adressen lassen sich leicht kopieren. Platzieren Sie MAB-Geräte in eingeschränkten VLANs mit nur dem nötigen Zugriff und nutzen Sie Geräte-Profiling, um einen Laptop zu erkennen, der sich als Drucker ausgibt.

## Prüfungsschwerpunkt

- Gerätehärtung anwenden: Zugangsdaten, Dienste, Patching, sichere Protokolle.
- ACL- und Firewall-Regeln einschließlich des impliziten Deny lesen und ordnen.
- NAC, 802.1X-Rollen, MAB, Posture-Prüfungen und Port Security erklären.
- Screened Subnets und Segmentierung entwerfen.
- Zwischen IDS und IPS, Signatur- und Anomalieerkennung sowie Inhaltsfilterung wählen.

## Zusammenfassung

- Gehärtete Geräte besitzen keine Standardpasswörter, keine ungenutzten Dienste und nutzen nur sichere Protokolle.
- ACLs und Firewalls filtern Datenverkehr der Reihe nach mit einem impliziten Deny am Ende.
- 802.1X und NAC entscheiden, welche Geräte und Benutzer Zugang erhalten.
- Screened Subnets isolieren öffentliche Dienste von internen Netzen.
- IDS, IPS und Inhaltsfilterung erkennen und blockieren Bedrohungen.
