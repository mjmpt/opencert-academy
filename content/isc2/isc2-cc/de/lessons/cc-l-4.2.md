---
id: cc-l-4.2
exam: isc2-cc
exam_version: "exam outline effective 2026-09-01"
objective_ids: [cc-4.2]
lang: de
title: 'Netzwerksicherheitsarchitektur: Segmentierung, DMZ, VLANs, Zero Trust und sicherer Fernzugriff'
summary: 'Wie Sie Netzwerke so entwerfen, dass Schäden begrenzt bleiben: Segmentierung mit Subnetzen und VLANs, eine DMZ für öffentliche Dienste, Mikrosegmentierung, Netzwerkzugriffskontrolle, Zero-Trust-Prinzipien und sicherer Fernzugriff sowie die Einordnung von IoT- und OT-Geräten.'
sources:
  - url: https://csrc.nist.gov/glossary/term/demilitarized_zone
    title: "Demilitarized zone (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["demilitarized zone"]
  - url: https://csrc.nist.gov/pubs/sp/800/207/final
    title: "SP 800-207, Zero Trust Architecture (NIST)"
    checked: 2026-12-23
    expect: ["zero trust"]
  - url: https://csrc.nist.gov/pubs/sp/800/41/r1/final
    title: "SP 800-41 Rev. 1, Guidelines on Firewalls and Firewall Policy (NIST)"
    checked: 2026-12-23
    expect: ["firewall"]
---

:::brief Flaches Büronetz lässt Malware bis ins Finanz-VLAN gelangen
Eine Universität betreibt ein einziges großes flaches Netzwerk. Laptops von Studierenden, PCs von Mitarbeitenden, Laborgeräte, Gebäudekameras, der Gehaltsabrechnungsserver und die öffentliche Website teilen sich denselben Adressbereich. Als der Laptop eines Studierenden mit einem Wurm infiziert wird, erreicht dieser innerhalb einer Stunde den Gehaltsabrechnungsserver und zwei Laborgeräte. Die Vorfallsanalyse kommt zu dem Schluss, dass das Netzwerkdesign aus einer kleinen Infektion einen großen Vorfall gemacht hat. Die Netzwerksicherheitsarchitektin wird beauftragt, das Netzwerk so umzugestalten, dass ein einzelnes kompromittiertes Gerät nicht mehr alles erreichen kann.
:::

## Segmentierung, DMZ, VLANs, Zero Trust und Fernzugriff planen

### Warum Architektur wichtig ist

In einem **flachen Netzwerk** kann jedes Gerät mit jedem anderen kommunizieren. Wird ein Gerät kompromittiert, kann sich der Angreifer frei bewegen, was als **laterale Bewegung (Lateral Movement)** bezeichnet wird. Eine Sicherheitsarchitektur nutzt **Segmentierung** und kontrollierte Pfade zwischen Zonen, um einzuschränken, was jedes Gerät erreichen darf. Das unterstützt Defense in Depth und das Prinzip der geringsten Rechte auf Netzwerkebene.

### Segmentierung

**Netzwerksegmentierung** unterteilt ein Netzwerk in kleinere Zonen mit Kontrollen dazwischen:

- **Subnetze** teilen IP-Adressbereiche auf, und Router oder Firewalls steuern den Datenverkehr zwischen ihnen.
- **VLANs (Virtual LANs)** trennen den Datenverkehr logisch auf denselben physischen Switches auf Layer 2. Jedes VLAN bildet eine eigene Broadcast-Domäne. Der Datenverkehr zwischen VLANs läuft über einen Router oder eine Firewall, wo Regeln greifen.
- **Physische Trennung (Air Gap)** hält kritische Netzwerke vollständig getrennt. Sie ist selten, wird aber für bestimmte industrielle und eingestufte Systeme eingesetzt.

Typische Zonen sind Benutzer, Server, Verwaltung, Gäste, IoT, Zahlungssysteme, Entwicklung und Produktion. Jede Zone erhält Regeln entsprechend ihrem tatsächlichen Bedarf.

### Die DMZ

Eine **demilitarisierte Zone (DMZ)**, auch **Screened Subnet** genannt, ist ein Netzwerksegment zwischen dem Internet und dem internen Netzwerk. Sie beherbergt **öffentlich zugängliche Dienste** wie Webserver, Mail-Relays und DNS-Server. Firewalls erlauben:

- Internet zur DMZ: nur die benötigten Ports (wie 443 zum Webserver).
- DMZ zum internen Netzwerk: sehr wenig, nur spezifische Verbindungen (etwa vom Webserver zu einem einzelnen Datenbankport).
- Internet zum internen Netzwerk: keinen direkten Zugriff.

Wird ein Server in der DMZ kompromittiert, befindet sich der Angreifer weiterhin außerhalb des internen Netzwerks.

### Mikrosegmentierung

**Mikrosegmentierung** wendet sehr feingranulare Regeln bis auf die Ebene einzelner Workloads oder Anwendungen an, häufig mithilfe von Software-Defined Networking oder Host-Firewalls in Rechenzentren und Clouds. Zwei Server im selben Subnetz können dennoch daran gehindert werden, miteinander zu kommunizieren, sofern keine Regel dies erlaubt.

### Netzwerkzugriffskontrolle

**Netzwerkzugriffskontrolle (Network Access Control, NAC)** prüft Geräte, bevor sie dem Netzwerk beitreten dürfen. Mithilfe von Standards wie **802.1X** kann sie Benutzer oder Geräte authentifizieren, den Zustand prüfen (gepatcht, aktiver Virenschutz) und das Gerät dem passenden VLAN zuweisen oder bei Nichtbestehen in ein Quarantäne-VLAN verschieben.

### Zero Trust

**Zero Trust** geht davon aus, dass es kein implizites Vertrauen allein aufgrund des Netzwerkstandorts gibt. NIST SP 800-207 beschreibt die Zero-Trust-Architektur als Verlagerung der Verteidigung von statischen Netzwerkperimetern hin zu Benutzern, Assets und Ressourcen. Zentrale Grundgedanken:

- Jede Zugriffsanfrage wird anhand von Identität, Gerätezustand und Kontext authentifiziert und autorisiert.
- Der Zugriff wird pro Sitzung und pro Ressource nach dem Prinzip der geringsten Rechte gewährt.
- Das Netzwerk wird als feindlich betrachtet, daher wird der Datenverkehr verschlüsselt und überwacht.
- Ein **Policy Decision Point** trifft die Entscheidung, und ein **Policy Enforcement Point** lässt den Zugriff zu oder blockiert ihn.

Zero Trust ersetzt Segmentierung nicht, sondern ergänzt sie um identitätsbasierte Prüfungen bei jedem Zugriff.

### Sicherer Fernzugriff

Mitarbeitende im Homeoffice oder auf Reisen benötigen Zugriff auf interne Ressourcen:

- **VPN** mit MFA: ein verschlüsselter Tunnel in das Netzwerk. Bewährt, gewährt jedoch oft breiten Netzwerkzugriff.
- **Zero Trust Network Access (ZTNA)**: gewährt nach Prüfung von Identität und Gerät ausschließlich Zugriff auf bestimmte Anwendungen, ohne das Gerät ins interne Netzwerk aufzunehmen.
- **Jump-Server / Bastion-Hosts**: gehärtete Server mit Protokollierung, über die Administratoren gehen müssen, um Verwaltungsoberflächen zu erreichen.
- **Remote Desktop Gateways** anstelle von direkt aus dem Internet erreichbarem RDP.

### IoT- und OT-Geräte

Geräte des **Internet of Things (IoT)** (Kameras, Sensoren, Smart-TVs) und **Operational Technology (OT)** wie Gebäudesteuerungen und Laborgeräte können oft keinen Virenschutz ausführen, haben schwache Standardeinstellungen und erhalten selten Updates. Platzieren Sie diese in **eigenen Segmenten** mit strengen Regeln, ändern Sie Standardzugangsdaten und überwachen Sie sie.

### Eingebettete und Cloud-Netzwerke

Dieselben Prinzipien gelten in der Cloud: virtuelle Netzwerke, Subnetze, Sicherheitsgruppen und private Endpunkte. Eine Cloud-Architektur kann die Segmentierung erleichtern, da Regeln als Code definiert werden.

### Dokumentation des Designs

Netzwerkdiagramme und Datenflusspläne müssen aktuell gehalten werden, damit Einsatzkräfte wissen, welche Systeme welche anderen erreichen können.

```oca-walkthrough
{
  "id": "cc-l-4-2-segmentation-zones",
  "mode": "flow",
  "platform": "Network Security Architecture",
  "title": "Zonenbasierte Segmentierung vom Internet bis zur Datenschicht",
  "caption": "Abgegrenzte Netzwerkzonen begrenzen Schäden und erzwingen Prüfungen an jeder Grenze.",
  "trademark": "Veranschaulichendes Diagramm gemäß dem ISC2 Certified in Cybersecurity (CC) Exam Outline. ISC2 und Certified in Cybersecurity sind Marken von ISC2, Inc. OpenCert Academy steht in keiner Verbindung zu ISC2.",
  "nodes": [
    {
      "id": "inet",
      "label": "Nicht vertrauenswürdiges Internet",
      "sub": "Externe Aufrufer"
    },
    {
      "id": "dmz",
      "label": "DMZ / Screened Subnet",
      "sub": "Öffentliche Proxys"
    },
    {
      "id": "app",
      "label": "Interne App-Zone",
      "sub": "Segmentiertes VLAN"
    },
    {
      "id": "data",
      "label": "Geschützte Datenschicht",
      "sub": "Kein direkter Internetzugang"
    }
  ],
  "steps": [
    {
      "label": "1. Externe Anfrage trifft ein",
      "note": "Nicht vertrauenswürdiger Verkehr passiert ausschließlich genehmigte Perimeterkontrollen.",
      "activeNodes": [
        "inet"
      ]
    },
    {
      "label": "2. Terminierung in der DMZ",
      "note": "Öffentliche Server liegen in der DMZ, sodass ein Befall keinen direkten LAN-Zugriff eröffnet.",
      "activeNodes": [
        "dmz"
      ]
    },
    {
      "label": "3. Weiterleitung in die App-Zone",
      "note": "Nur ausdrücklich freigegebene Protokolle erreichen das interne Anwendungs-VLAN.",
      "activeNodes": [
        "app"
      ]
    },
    {
      "label": "4. Zugriff auf die Datenschicht",
      "note": "Die Datenschicht akzeptiert Verbindungen nur von autorisierten Anwendungsidentitäten.",
      "activeNodes": [
        "data"
      ]
    }
  ]
}
```

## Explizite Vertrauensgrenzen zwischen Zonen durchsetzen

Das neue Design der Architektin:

```text
Internet
  |
Edge-Firewall (standardmäßig blockieren)
  |-- DMZ: öffentliche Website, Mail-Relay    (443/25 eingehend; Web -> DB 5432 nur)
  |
Core-Firewall zwischen internen Zonen
  |-- VLAN 10 Mitarbeiter-PCs        -> Server nur über Anwendungsports
  |-- VLAN 20 Studierendengeräte     -> nur Internet; Bibliotheksportal 443
  |-- VLAN 30 Server (Gehaltsabr.)   <- nur aus Mitarbeiter-App-Subnetz und Admin-Jump-Host
  |-- VLAN 40 Laborgeräte            <- nur von Labor-PCs; kein Internet
  |-- VLAN 50 Kameras/IoT            -> nur Videorekorder
  |-- VLAN 60 Verwaltung             <- nur über Admin-Jump-Host mit MFA
  |-- VLAN 99 Quarantäne (NAC)       -> nur Bereinigungsserver
Fernzugriff: ZTNA für Mitarbeiter-Apps; VPN + MFA für Admins über Jump-Host
NAC: 802.1X für Mitarbeiter- und Studierenden-WLAN; unbekannte Geräte in Quarantäne
```

### Den Wurm erneut durchspielen

Im neuen Design befindet sich ein infizierter Studierenden-Laptop in VLAN 20. Er kann das Internet und das Bibliotheksportal erreichen, aber die Core-Firewall blockiert ihn gegenüber den Server- und Labor-VLANs. Der Wurm bleibt auf eine Zone beschränkt, und das IDS schlägt bei Scan-Versuchen an der Firewall Alarm.

### Einführung

Das Team migriert pro Wartungsfenster am Wochenende eine Zone und beginnt mit Kameras und Laborgeräten, da sich diese am einfachsten isolieren lassen. Firewall-Regeln werden zunächst im Überwachungsmodus protokolliert, um notwendige Verbindungen vor dem Blockieren zu erkennen.

Vor der Freigabe einer Regel erfasst der Netzwerkingenieur Quellzone, Ziel, Protokoll und Port, geschäftliche Verantwortung und Begründung. Eine Regel wie „Anwendungs-Subnetz der Mitarbeitenden zum Payroll-Datenbankserver über TCP 5432“ ist prüfbar; „jedes interne Netz zu jedem Server“ nicht. Standardmäßig wird der Verkehr verweigert. Ausnahmen sind an ein Ticket sowie ein Ablauf- oder Prüftermin gebunden. Im Änderungsfenster testen Sie aus jeder betroffenen Zone einen repräsentativen erlaubten und einen verbotenen Datenfluss. Prüfen Sie, ob die Anwendung funktioniert, die Firewall die erwartete Entscheidung protokolliert und abgewiesener Verkehr keinen anderen Weg über eine zweite Schnittstelle findet. Ein Überwachungsmodus ist nur dann sinnvoll, wenn die Plattform ihn unterstützt und das Risiko es zulässt. Danach wird die freigegebene Regel erzwungen und das Protokoll erneut geprüft. Die NIST-Leitlinie zu Firewalls betont Richtliniendefinition, Tests, Bereitstellung und laufende Verwaltung. Zero Trust ergänzt eine Identitäts- und Geräteprüfung vor dem Zugriff; eine interne Adresse allein ist kein Vertrauensnachweis.

:::predict Warum prüft eine Zero-Trust-Architektur auch Anfragen aus dem internen Büronetz?
Zero Trust vertraut keinem Netzwerkstandort pauschal und prüft bei jeder Anfrage Identität, Gerätezustand und Least Privilege.
:::

:::warning Verkehr nicht allein wegen interner Herkunft vertrauen
- **Flache Netzwerke**, in denen jedes Gerät jedes andere erreichen kann.
- **VLANs ohne Filterung dazwischen.** Eine wirksame Trennung erfordert Firewall- oder ACL-Regeln.
- **Der DMZ breiten Zugriff** auf das interne Netzwerk gewähren.
- **Zero Trust für ein einzelnes Produkt halten.** Es ist eine Architektur und ein Satz von Prinzipien.
- **IoT-Geräte im Mitarbeiternetzwerk betreiben**, noch dazu mit Standardpasswörtern.
:::

:::exam-lens Öffentliche und interne Assets der passenden Zone zuordnen
- Segmentierung mit Subnetzen, VLANs und physischer Trennung erklären.
- Zweck und Regeln einer DMZ beschreiben.
- Mikrosegmentierung, NAC und Zero Trust beschreiben.
- Sicheren Fernzugriff auswählen: VPN, ZTNA, Jump-Hosts.
- IoT- und OT-Geräte in geschützten Segmenten platzieren.

Wichtige Erkenntnisse:

- Segmentierung begrenzt laterale Bewegungen nach einer Kompromittierung.
- VLANs und Subnetze trennen Zonen; Firewalls steuern den Datenverkehr zwischen ihnen.
- Eine DMZ nimmt öffentliche Dienste zwischen dem Internet und dem internen Netzwerk auf.
- Zero Trust prüft bei jedem Zugriff Identität und Gerät statt des Netzwerkstandorts.
- Isolieren Sie IoT- und OT-Geräte und nutzen Sie VPN, ZTNA oder Jump-Hosts für den Fernzugriff.
:::
