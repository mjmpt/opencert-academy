---
id: cissp-l-4.1
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-4.1
lang: de
title: Sichere Entwurfsprinzipien in Netzwerkarchitekturen
summary: OSI- und TCP/IP-Modell, IPv4 und IPv6, sichere Protokolle, Segmentierung und Mikrosegmentierung, SDN und SD-WAN, WLAN und Mobilfunk,
  CDNs sowie konvergierte Protokolle, angewandt auf ein reales Redesign.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/215/final
  title: SP 800-215, Guide to a Secure Enterprise Network Landscape (NIST)
  checked: 2026-11-25
  expect:
  - enterprise network
- url: https://csrc.nist.gov/glossary/term/software_defined_networking
  title: Software-defined networking (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - software
- url: https://csrc.nist.gov/pubs/sp/800/153/final
  title: SP 800-153, Guidelines for Securing Wireless Local Area Networks (NIST)
  checked: 2026-11-25
  expect:
  - wireless
- url: https://datatracker.ietf.org/doc/html/rfc8200
  title: RFC 8200, Internet Protocol, Version 6 (IPv6) Specification (IETF)
  checked: 2026-11-25
  expect:
  - ipv6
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
Ein Fertigungsunternehmen betreibt ein einziges flaches Netzwerk. Büro-PCs, IP-Kameras, Gebäudesteuerungen, Fabrik-PLCs und die ERP-Datenbank teilen sich ein VLAN und einen Adressbereich. Ein externer Dienstleister schließt in einem Besprechungsraum einen infizierten Laptop an, und innerhalb einer Stunde hat sich ein Wurm auf jeden Windows-Host ausgebreitet, einschließlich der HMI-Stationen an der Produktionslinie. Das Werk steht zwei Tage still. Der Vorstand genehmigt ein Netzwerk-Redesign mit einer klaren Vorgabe: „Stellen Sie sicher, dass ein einzelnes infiziertes Gerät nie wieder alles erreichen kann.“ Der Sicherheitsarchitekt muss eine Architektur entwerfen, die den Datenverkehr nach Vertrauen und Zweck trennt, sichere Protokolle nutzt sowie WLAN, Cloud und Außenstandorte berücksichtigt.
:::

## Was Sie wissen müssen

### Netzwerkmodelle

Das **OSI-Modell** umfasst sieben Schichten: Bitübertragung, Sicherung, Vermittlung, Transport, Sitzung, Darstellung und Anwendung. Das **TCP/IP-Modell** umfasst vier: Netzzugang, Internet, Transport und Anwendung. Sicherheitsteams nutzen die Modelle, um Protokolle, Angriffe und Kontrollen einzuordnen:

| Schicht (OSI) | Beispiele | Typische Angriffe | Typische Kontrollen |
|---|---|---|---|
| 1 Bitübertragung | Kabel, Funk | Abhören, Störsender | Physischer Schutz, Glasfaser |
| 2 Sicherung | Ethernet, Wi-Fi, ARP | ARP-Spoofing, MAC-Flooding | Port Security, 802.1X, Dynamic ARP Inspection |
| 3 Vermittlung | IP, ICMP, Routing | IP-Spoofing, Route Hijacking | Filterung, uRPF, IPsec |
| 4 Transport | TCP, UDP | SYN-Flood, Port-Scans | Stateful Firewalls, SYN-Cookies |
| 5 bis 7 | TLS, HTTP, DNS, SQL | Injection, Session Hijacking | WAF, sichere Programmierung, TLS |

### IPv4 und IPv6

IPv4 nutzt 32-Bit-Adressen mit privaten Bereichen (10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16) und NAT. IPv6 nutzt 128-Bit-Adressen (RFC 8200), besitzt einen riesigen Adressraum, ersetzt ARP durch Neighbor Discovery und wurde mit IPsec-Unterstützung entworfen. Sicherheitsrisiken bei IPv6 sind meist betrieblicher Natur: Hosts mit standardmäßig aktiviertem IPv6, die niemand überwacht, Übergangstunnel, die IPv6 innerhalb von IPv4 an Filtern vorbeileiten, sowie unautorisierte Router Advertisements. Die Regel ist einfach: Verwalten Sie IPv6 bewusst oder deaktivieren Sie es dort, wo es nicht genutzt wird, aber ignorieren Sie es niemals.

### Sichere Protokolle

Ersetzen Sie Klartextprotokolle durch geschützte Varianten: Telnet durch SSH, FTP durch SFTP oder FTPS, HTTP durch HTTPS, SNMPv1 und v2c durch SNMPv3, LDAP durch LDAPS oder LDAP mit StartTLS sowie einfaches DNS durch DNSSEC für Integrität zuzüglich verschlüsselter DNS-Transporte, wo die Richtlinie es erlaubt. **IPsec** schützt den Datenverkehr auf der Vermittlungsschicht, und **TLS** auf der Transport- und Anwendungsschicht.

### Segmentierung

Segmentierung begrenzt, wie weit sich ein Angreifer oder Wurm bewegen kann.

| Technik | Umsetzung | Stärke | Typischer Einsatz |
|---|---|---|---|
| Physische Segmentierung | Getrennte Switches und Kabel | Stark; kostspielig | Hochsicherheits- oder OT-Netze |
| Logische Segmentierung | VLANs, VRFs, Subnetze mit Firewalls dazwischen | Flexibel; hängt von korrekter Filterung ab | Unternehmenszonen |
| Mikrosegmentierung | Richtlinie pro Workload, oft in Host- oder Hypervisor-Software | Feingranular; begrenzt Ost-West-Verkehr | Rechenzentren, Cloud |
| Air Gap | Überhaupt keine Netzwerkverbindung | Am stärksten; hoher Betriebsaufwand | Sehr kritische Systeme |

Ein **Zonenmodell** gruppiert Systeme nach Vertrauen und Funktion, etwa Benutzer, Server, Verwaltung, Gast, IoT und OT. Verkehr zwischen Zonen passiert Durchsetzungspunkte mit expliziten Regeln. Zero-Trust-Ansätze führen dies weiter: kein implizites Vertrauen allein aufgrund des Netzwerkstandorts.

### Konvergierte Protokolle

Viele Dienste, die früher getrennte Netze nutzten, laufen heute über IP: Speicher (iSCSI, FCoE), Sprache und Video (VoIP), Gebäudesteuerungen und industrielle Protokolle. Konvergenz spart Geld, bringt aber kritischen Datenverkehr neben gewöhnlichen Verkehr. Geben Sie konvergiertem Datenverkehr eigene Segmente, Quality of Service und eine Überwachung, die diese Protokolle versteht.

### Software-Defined Networking und SD-WAN

**SDN** trennt die Control Plane von der Data Plane. Ein zentraler Controller entscheidet, wie der Datenverkehr fließt, und programmiert die Switches über APIs. Vorteile sind zentrale Richtlinien und schnelle Änderungen. Das Hauptrisiko ist die Konzentration: Wer den Controller steuert, steuert das Netzwerk. Schützen Sie ihn durch starke Authentifizierung, ein separates Verwaltungsnetz, API-Sicherheit und Änderungskontrolle.

**SD-WAN** steuert Datenverkehr unter einer zentralen Richtlinie über mehrere WAN-Verbindungen wie Breitband, MPLS und LTE. Häufig wird es in einem **SASE**-Modell mit Cloud-Sicherheitsdiensten kombiniert. **Virtual Private Clouds** in der Cloud wenden dieselben Segmentierungsideen mit Subnetzen, Routingtabellen und Sicherheitsgruppen an.

### WLAN, Mobilfunk und Content Delivery

WLAN sollte WPA3 oder zumindest WPA2 mit Enterprise-Authentifizierung (802.1X mit EAP), getrennte SSIDs und Segmente für Gäste und IoT sowie Überwachung auf unautorisierte Access Points nutzen, wie in NIST SP 800-153 beschrieben. Andere Funktechnologien wie Bluetooth, Zigbee, Satellitenverbindungen sowie private 4G- oder 5G-Netze benötigen jeweils eine eigene Risikoprüfung. **Content Distribution Networks** cachen Inhalte nahe bei den Benutzern und fangen große DDoS-Angriffe ab, bevor sie den Ursprungsserver erreichen.

## So funktioniert es in der Praxis

### Das Redesign des Fertigungsunternehmens

```text
Zone            Inhalt                           Erlaubte Ziele
USER            Büro-PCs, Drucker                SERVER (App-Ports), INTERNET über Proxy
SERVER          ERP-, Datei-, Mailserver         DB nur auf Datenbankports
DB              ERP-Datenbank                    nichts ausgehend außer Backups
MGMT            Jump-Hosts, Monitoring           alle Zonen auf Verwaltungsports
OT              PLCs, HMIs, Historian            nur OT-DMZ
OT-DMZ          Historian-Replikat, Patch-Relay  SERVER (Berichte), OT (Patches, nach Zeitplan)
IOT             Kameras, Gebäudesteuerungen      nur ihr jeweiliger Controller
GUEST           Besucher-WLAN                    nur INTERNET
```

Jede Zone ist ein VLAN und ein Subnetz. Eine Firewall setzt die Regeln zwischen den Zonen durch, mit Standardverweigerung (Default Deny). Die OT-Zone kommuniziert niemals direkt mit dem Büronetz. Server-Workloads im Rechenzentrum erhalten Mikrosegmentierung, sodass ein kompromittierter Server seine Nachbarn nicht scannen kann.

### Zu prüfende Ergebnisse

- Ein Test-Laptop in der USER-Zone kann keine einzige OT-Adresse erreichen.
- Verwaltungsprotokolle (SSH, SNMPv3) funktionieren ausschließlich aus der MGMT-Zone.
- IPv6 ist entweder mit denselben Regeln vollständig verwaltet oder auf Segmenten deaktiviert, die es nicht verwenden.

:::predict Nachweis: Ein Laptop eines Auftragnehmers wurde in ein gemeinsam genutztes VLAN aufgenommen, und ab Werk eingesetzte HMI waren aus diesem Netzwerk erreichbar. Welche Designänderung begrenzt eine Wiederholung am besten?
Ordnen Sie Geräte von Auftragnehmenden einem eingeschränkten Segment zu und entfernen Sie Routen von diesem Segment zu den HMI der Fabrik. Erlauben Sie ausschließlich dokumentierte Datenflüsse über eine kontrollierte OT-Grenze. Wenden Sie anschließend gleichwertige IPv6-Regeln an und testen Sie sie, oder deaktivieren Sie IPv6, sofern es ungenutzt ist. Prüfen Sie die Erreichbarkeit aus den Zonen für Auftragnehmende, Nutzende, Verwaltung und WLAN. Eine VLAN-Bezeichnung allein belegt keine Isolation. Lassen Sie die für die Fabrik verantwortliche Person bestätigen, dass der genehmigte Wartungsweg weiterhin funktioniert und das Netzwerk der Auftragnehmenden von Produktionsanlagen getrennt bleibt.
:::
```oca-lab
{
  "id": "cissp-4-1-network-zones-v1",
  "type": "branch",
  "title": "Eine Netzwerkgrenze prüfen",
  "start": "contractor",
  "nodes": {
    "contractor": {
      "prompt": "Ein Laptop eines Auftragnehmers benötigt für eine Besprechung Internetzugang. Das HMI-Netzwerk der Fabrik muss geschützt bleiben. Wo sollte er angeschlossen werden?",
      "choices": [
        {
          "label": "Zur Vereinfachung an das gemeinsame VLAN für Büro und Fabrik anschließen.",
          "verdict": "avoid",
          "outcome": "Der Laptop erhält unnötigen Zugriff auf kritische Systeme.",
          "explain": "Ein gemeinsam genutztes Segment beseitigt die Grenze, die durch die Neugestaltung entstehen soll."
        },
        {
          "label": "In einem eingeschränkten Gastsegment mit reinem Internetzugang platzieren.",
          "verdict": "best",
          "outcome": "Der Laptop kann online arbeiten, ohne eine Route zu den Fabriksystemen zu haben.",
          "explain": "Der Zugriff richtet sich nach dem begrenzten Vertrauen in das Gerät und dem geschäftlichen Bedarf.",
          "next": "ipv6"
        }
      ]
    },
    "ipv6": {
      "prompt": "Die IPv4-Firewall blockiert den Datenverkehr von Nutzenden zur OT. IPv6 ist jedoch aktiviert und es gibt keine geprüften Regeln dafür. Was sollte das Team tun?",
      "choices": [
        {
          "label": "Gleichwertige IPv6-Regeln anwenden und testen oder IPv6 deaktivieren, wenn es nicht verwendet wird.",
          "verdict": "best",
          "outcome": "Für aktivierten Datenverkehr gilt an der Grenze eine ausdrückliche, überprüfbare Regelung.",
          "explain": "Eine geregelte Abdeckung schließt die Lücke, ohne Annahmen vorauszusetzen."
        },
        {
          "label": "Annehmen, dass die IPv4-Regeln automatisch auch IPv6 abdecken.",
          "verdict": "avoid",
          "outcome": "Das Team lässt einen ungeprüften Pfad außerhalb seiner Regelprüfung.",
          "explain": "Für jedes Adressformat ist eine gezielte und getestete Kontrollabdeckung nötig."
        }
      ]
    }
  }
}
```

:::warning Häufige Fehler
- **Segmentierung ohne Filterung.** VLANs allein stoppen keinen Verkehr, wenn das Routing zwischen ihnen offen ist.
- **Ost-West-Verkehr ignorieren.** Die meiste Wurmausbreitung erfolgt innerhalb des Netzes; Mikrosegmentierung begegnet dem.
- **IPv6 unverwaltet lassen.** Standardmäßig aktiviertes IPv6 und Tunnel können IPv4-Kontrollen umgehen.
- **Den SDN-Controller in ein Benutzernetz stellen.** Er ist ein hochwertiges Ziel und braucht eine eigene geschützte Zone.
- **IoT und OT mit Bürosystemen mischen.** Schwache Geräte werden zu Einstiegspunkten; isolieren Sie sie.
- **Klartext-Verwaltungsprotokolle behalten.** Telnet und SNMPv1 legen Zugangsdaten offen.
:::

:::exam-lens Prüfungsschwerpunkt
- Ordnen Sie Protokolle, Angriffe und Kontrollen den OSI- und TCP/IP-Schichten zu.
- Erklären Sie Sicherheitsaspekte bei IPv6.
- Wählen Sie sichere Alternativen für Klartextprotokolle.
- Vergleichen Sie physische, logische Segmentierung, Mikrosegmentierung und Air Gaps.
- Beschreiben Sie Sicherheitsaspekte von SDN, SD-WAN, WLAN und CDNs.
:::

## Zusammenfassung

- Das OSI- und das TCP/IP-Modell helfen bei der Einordnung von Angriffen und Kontrollen.
- IPv6 muss bewusst verwaltet werden; unüberwachtes IPv6 umgeht Kontrollen.
- Nutzen Sie SSH, SFTP, HTTPS, SNMPv3, LDAPS, IPsec, TLS und DNSSEC statt Klartextprotokollen.
- Segmentieren Sie nach Vertrauen und Funktion; Mikrosegmentierung stoppt Ost-West-Ausbreitung.
- Schützen Sie SDN-Controller und isolieren Sie konvergierten, IoT- und OT-Datenverkehr.
- Sichern Sie WLAN mit WPA3 oder Enterprise-WPA2 und nutzen Sie CDNs zur Abwehr von DDoS.
