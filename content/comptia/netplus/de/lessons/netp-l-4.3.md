---
id: netp-l-4.3
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-4.3]
lang: de
title: "Netzwerksicherheitsfunktionen und Abwehrtechniken"
summary: "Wie Sie Netzwerkabwehrmaßnahmen umsetzen: Gerätehärtung, ACLs und Firewall-Regeln, NAC und 802.1X, Port Security, Screened Subnets, IDS und IPS, Inhaltsfilterung, VPN- und WLAN-Sicherheit sowie sichere Verwaltung."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/hardening
    title: "Hardening (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["hardening"]
  - url: https://csrc.nist.gov/pubs/sp/800/41/r1/final
    title: "NIST SP 800-41 Rev. 1, Guidelines on Firewalls and Firewall Policy"
    checked: 2026-11-24
    expect: ["firewall"]
  - url: https://csrc.nist.gov/glossary/term/network_access_control
    title: "Network access control (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["network access control"]
  - url: https://www.ieee802.org/1/pages/802.1x-2010.html
    title: "IEEE 802.1X Port-Based Network Access Control (IEEE 802.1 WG)"
    checked: 2026-11-24
    expect: ["port-based network access control"]
  - url: https://csrc.nist.gov/pubs/sp/800/94/final
    title: "NIST SP 800-94, Guide to Intrusion Detection and Prevention Systems"
    checked: 2026-11-24
    expect: ["intrusion detection"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief ACL-Reihenfolge blockiert HTTPS versehentlich vor der Permit-Zeile
Eine Arztpraxisgruppe mit vier Standorten hat eine Risikobewertung mit einer Reihe von Mängeln abgeschlossen: Switches nutzen noch Standardpasswörter und betreiben ungenutzte Dienste, jedes an eine Wanddose angeschlossene Gerät erhält Netzzugriff, der öffentliche Patientenportal-Server steht im internen Netz, es gibt keine Angriffserkennung, und Mitarbeitende können jede Website aufrufen. Der IT-Dienstleister muss diese Befunde in konkrete Abwehrmaßnahmen umsetzen, ohne den Praxisbetrieb zu stören.
:::

## Firewalls, ACLs, IDS/IPS, NAC, VPNs und Honeypots einsetzen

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

```oca-lab
{
  "id": "netp-l-4-3-acl-first-match",
  "type": "policy",
  "evaluation": "first-match",
  "title": "ACL-First-Match-Verdeckung an der DMZ beheben",
  "prompt": "Stellen Sie sicher, dass externe Benutzer HTTPS (TCP 443) auf dmz/web erreichen, während SSH (TCP 22) und DB (TCP 5432) blockiert bleiben.",
  "trademark": "Simuliertes Browser-Labor ausgerichtet an den Themen des CompTIA Network+ (N10-009) Prüfungsplans. CompTIA und Network+ sind eingetragene Marken von CompTIA, Inc. OpenCert Academy ist nicht mit CompTIA verbunden.",
  "rules": [
    {
      "id": "deny-all-shadow",
      "effect": "DENY",
      "subject": "internet",
      "action": "*",
      "resource": "dmz/web",
      "enabled": true
    },
    {
      "id": "allow-web-https",
      "effect": "ALLOW",
      "subject": "internet",
      "action": "tcp:443",
      "resource": "dmz/web",
      "enabled": true
    },
    {
      "id": "deny-ssh-dmz",
      "effect": "DENY",
      "subject": "internet",
      "action": "tcp:22",
      "resource": "dmz/web",
      "enabled": true
    },
    {
      "id": "deny-db-direct",
      "effect": "DENY",
      "subject": "internet",
      "action": "tcp:5432",
      "resource": "internal/db",
      "enabled": true
    }
  ],
  "requests": [
    {
      "label": "Internet-Nutzer ruft HTTPS auf dmz/web auf",
      "subject": "internet",
      "action": "tcp:443",
      "resource": "dmz/web",
      "expect": "ALLOW",
      "explain": "Deaktivieren Sie deny-all-shadow oberhalb von allow-web-https."
    },
    {
      "label": "Internet-Nutzer versucht SSH auf dmz/web",
      "subject": "internet",
      "action": "tcp:22",
      "resource": "dmz/web",
      "expect": "DENY",
      "explain": "SSH aus dem Internet bleibt durch deny-ssh-dmz blockiert."
    },
    {
      "label": "Internet-Nutzer versucht PostgreSQL auf internal/db",
      "subject": "internet",
      "action": "tcp:5432",
      "resource": "internal/db",
      "expect": "DENY",
      "explain": "Direkter DB-Zugriff bleibt durch deny-db-direct blockiert."
    }
  ]
}
```

## Regeln nach dem Prinzip „erster Treffer“ und die Platzierung expliziter Deny-Regeln bewerten

Der Dienstleister führt die Maßnahmen Praxis für Praxis ein:

1. **Härtung**: neue Basiskonfiguration für Switches und Firewalls; lokale Administratorkonten bis auf ein Notfallkonto in einem Tresor entfernen; TACACS+ für Techniker, ausschließlich SSH, SNMPv3; ungenutzte Ports deaktivieren und VLAN 999 zuweisen.
2. **802.1X an Wandanschlüssen** mit RADIUS zunächst zwei Wochen im **Überwachungsmodus** betreiben, um festzustellen, welche Geräte scheitern, danach die Zugriffskontrolle erzwingen. Medizinische Geräte ohne 802.1X nutzen MAB mit Geräteprofilierung und gelangen in ein eingeschränktes VLAN.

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

3. **Screened Subnet**: Das Patientenportal in eine separate Firewall-Zone verschieben. Regeln:

```
Allow  INTERNET -> PORTAL     TCP 443
Allow  PORTAL   -> APP-DB     TCP 5432 (nur ein Datenbank-Host)
Deny   PORTAL   -> INTERNAL   any (Protokollierung)
Deny   INTERNET -> INTERNAL   any (Protokollierung)
```

4. **IPS** auf der NGFW für den Datenverkehr zum und vom Portal aktiviert, Alarme gehen ans SIEM.
5. **DNS-Filterung** für alle Standorte, blockiert Malware, Phishing und jugendgefährdende Kategorien, mit einem Antragsprozess für Ausnahmen.

Die Nachprüfung schließt alle fünf Befunde ab.

Ordnen Sie ACL-Einträge immer von spezifisch zu allgemein und testen Sie Änderungen von einem isolierten Testclient.

:::predict Was passiert in einer Top-Down-ACL, wenn eine breite `DENY ANY`-Regel über einer `PERMIT HTTPS`-Regel steht?
Da ACLs beim ersten Treffer abbrechen, verwirft das breite DENY sämtlichen Verkehr, bevor das PERMIT erreicht wird.
:::

:::warning Keine breiten Deny-Regeln vor spezifischen Allow-Ausnahmen platzieren
- **802.1X direkt am ersten Tag erzwingen.** Drucker und Medizingeräte verlieren den Zugang. Starten Sie im Monitor-Modus und richten Sie Ausnahmen ein.
- **ACLs mit der Deny-Regel über den Permit-Regeln.** Der erste Treffer gewinnt, sodass Verkehr unerwartet blockiert wird. Ordnen Sie Regeln sorgfältig.
- **Temporäre „Any any“-Regeln.** Sie werden dauerhaft. Nutzen Sie spezifische Regeln mit Ablaufdatum und Überprüfung.
- **Hosts im Screened Subnet mit breitem Zugriff nach innen.** Ein kompromittiertes Portal erreicht dann alles. Erlauben Sie nur zwingend benötigte Verbindungen.
- **IPS im Blockiermodus ohne Feintuning.** Fehlalarme blockieren Praxissysteme. Stimmen Sie das IPS zunächst im Erkennungsmodus ab.
- **Einmal härten und nie wieder prüfen.** Konfigurationen driften auseinander. Gleichen Sie Geräte fortlaufend gegen die Baseline ab.
- **MAC Authentication Bypass zu sehr vertrauen.** MAC-Adressen lassen sich leicht kopieren. Platzieren Sie MAB-Geräte in eingeschränkten VLANs mit nur dem nötigen Zugriff und nutzen Sie Geräte-Profiling, um einen Laptop zu erkennen, der sich als Drucker ausgibt.
:::

:::exam-lens ACL-Regeln korrekt ordnen und mehrschichtige Abwehr auswählen
- Gerätehärtung anwenden: Zugangsdaten, Dienste, Patching, sichere Protokolle.
- ACL- und Firewall-Regeln einschließlich des impliziten Deny lesen und ordnen.
- NAC, 802.1X-Rollen, MAB, Posture-Prüfungen und Port Security erklären.
- Screened Subnets und Segmentierung entwerfen.
- Zwischen IDS und IPS, Signatur- und Anomalieerkennung sowie Inhaltsfilterung wählen.

Wichtige Punkte:

- Gehärtete Geräte besitzen keine Standardpasswörter, keine ungenutzten Dienste und nutzen nur sichere Protokolle.
- ACLs und Firewalls filtern Datenverkehr der Reihe nach mit einem impliziten Deny am Ende.
- 802.1X und NAC entscheiden, welche Geräte und Benutzer Zugang erhalten.
- Screened Subnets isolieren öffentliche Dienste von internen Netzen.
- IDS, IPS und Inhaltsfilterung erkennen und blockieren Bedrohungen.
:::
