---
id: netp-l-1.8
exam: netplus
lang: de
title: "Moderne Netzwerkumgebungen: SDN, SASE, IoT und Automatisierung"
summary: "Software-Defined Networking, Infrastructure as Code, Zero Trust, SASE, IoT und Operational Technology, VXLAN und weitere Trends beim Aufbau moderner Netze."
---

## Szenario

Ein Einzelhandelsunternehmen eröffnet jeden Monat zehn neue Filialen. Jede Filiale benötigt einen Router, WLAN, Kartenleser, Kameras und intelligente Regalsensoren. Die manuelle Konfiguration jedes Standorts kostet eine Fachkraft einen ganzen Tag und erzeugt kleine Abweichungen, die zu Ausfällen führen. Die IT-Leitung möchte, dass neue Filialen aus einer Vorlage heraus online gehen, Kartenleser von Kameras isoliert werden und Filialmitarbeitende Cloud-Anwendungen ohne VPN zur Zentrale erreichen. Die Werkzeuge dafür sind die Themen moderner Netzwerke: SDN und Automatisierung, Zero Trust, SASE und IoT-Segmentierung.

## Was Sie wissen müssen

### Software-Defined Networking (SDN)

SDN trennt die **Control Plane** (wo Entscheidungen getroffen werden) von der **Data Plane** (wo Pakete weitergeleitet werden). Ein **Controller** programmiert die Geräte über APIs. Eine dritte Ebene ist die **Management Plane**, die zur Konfiguration dient. Vorteile sind zentrale Richtlinien, schnellere Änderungen und bessere Sichtbarkeit.

- **Northbound API**: von Anwendungen zum Controller (häufig REST).
- **Southbound API**: vom Controller zu den Geräten (NETCONF, RESTCONF, OpenFlow, gNMI).
- **Overlay und Underlay**: Das physische IP-Netz bildet das Underlay, Tunnel wie VXLAN bilden das Overlay und transportieren virtuelle Segmente. VXLAN verwendet einen 24-Bit-Network-Identifier (VNI), was rund 16 Millionen Segmente im Vergleich zu 4094 VLANs ermöglicht.
- **Rechenzentrums-Fabrics** nutzen EVPN mit VXLAN. **SD-WAN** überträgt dasselbe Prinzip auf das WAN.

### Infrastructure as Code und Automatisierung

Konfigurationen werden als Text in einer Versionskontrolle gespeichert, geprüft und durch Werkzeuge ausgerollt, was wiederholbare und nachvollziehbare Änderungen ermöglicht.

- **Vorlagen und Variablen** erzeugen die Konfiguration jedes Geräts aus einer einzigen Quelle.
- **Orchestrierung** koordiniert viele Schritte über mehrere Geräte hinweg. **Automatisierung** führt eine einzelne Aufgabe aus.
- **Werkzeuge** umfassen Ansible, Terraform und Python-Skripte, die über SSH, NETCONF oder REST-APIs mit Geräten kommunizieren. NETCONF (RFC 6241) stellt standardisierte Operationen zum Abrufen und Bearbeiten von Konfigurationen bereit.
- **Datenformate**: JSON, YAML und XML.
- **Zero-Touch Provisioning (ZTP)** lässt ein neues Gerät beim ersten Start seine Konfiguration und Firmware automatisch abrufen.
- **Configuration Drift** ist die Abweichung zwischen der beabsichtigten und der tatsächlichen Konfiguration. Vergleichen und beheben Sie diese automatisch.

### Zero Trust Architecture

Zero Trust geht davon aus, dass es kein implizites Vertrauen aufgrund des Netzwerkstandorts gibt. NIST SP 800-207 beschreibt die kontinuierliche Überprüfung jeder Zugriffsanfrage anhand von Identität, Gerätezustand und Kontext mit einem Policy Decision Point und einem Policy Enforcement Point für jede Ressource. Die Ziele sind Least Privilege, Mikrosegmentierung und kein flaches internes Netz. **Zero Trust Network Access (ZTNA)** gewährt Nutzenden Zugriff auf eine bestimmte Anwendung statt auf das gesamte Netz.

### SASE und SSE

**Secure Access Service Edge (SASE)** kombiniert WAN-Funktionen (SD-WAN) mit Cloud-basierter Sicherheit: Secure Web Gateway, Cloud Access Security Broker (CASB), ZTNA und Firewall as a Service. **Security Service Edge (SSE)** bildet die Sicherheitshälfte. Datenverkehr von Zweigstellen und mobilen Nutzenden geht zum nächstgelegenen Point of Presence des Anbieters, statt über die Zentrale zurückgeführt zu werden.

### IoT und Operational Technology

Internet-of-Things-Geräte (Kameras, Sensoren, Smart-Displays, Gebäudesteuerungen) sind zahlreich, besitzen oft schwache Sicherheitsfunktionen und erhalten selten Updates. Segmentieren Sie sie in einem eigenen VLAN oder einer eigenen SSID mit strengen Positivlisten. Gängige Funktechnologien sind Zigbee, Z-Wave, Bluetooth Low Energy und WLAN. **Operational Technology (OT)** und **SCADA/ICS**-Systeme steuern physische Prozesse, verwenden spezielle Protokolle wie Modbus und benötigen eine strikte Isolierung vom Unternehmensnetz.

### Weitere aktuelle Anwendungsfälle

- **IPv6-Einführung** und **Dual Stack**.
- **Edge- und Fog-Computing** verlagern die Verarbeitung nah an die Datenquelle, um Latenz zu verringern.
- **5G und privates Mobilfunknetz (Private Cellular)** liefern drahtlose WAN- und Campus-Netze mit geringer Latenz.
- **Network as a Service** und **Cloud-verwaltete Netzwerke** reduzieren lokale Controller.
- **Software-Defined Access** und **NAC** ordnen Nutzende und Geräte automatisch Gruppen zu.

### Vergleichstabelle

| Ansatz | Gelöstes Problem | Kernidee |
|---|---|---|
| SDN | Langsame, inkonsistente Änderungen | Zentraler Controller und APIs |
| IaC / Automatisierung | Manuelle Fehler, Drift | Konfiguration als Code in Versionskontrolle |
| Zero Trust | Flaches internes Vertrauen | Jede Anfrage prüfen, Least Privilege |
| SASE | Backhauling und Tool-Wildwuchs | Cloud-basiertes Networking und Sicherheit |
| IoT-Segmentierung | Schwache Geräte | Isolieren und per Richtlinie einschränken |

## So funktioniert es in der Praxis

Das Handelsunternehmen erstellt eine Filial-Vorlage.

1. **Variablendatei** für eine Filiale (YAML):

```yaml
store: S0412
wan_ip: 203.0.113.42/30
vlans:
  - { id: 10, name: pos,      subnet: 10.4.12.0/26 }
  - { id: 20, name: cameras,  subnet: 10.4.12.64/26 }
  - { id: 30, name: guest,    subnet: 10.4.12.128/25 }
```

2. Eine Vorlage rendert die Router- und Switch-Konfiguration, und ein Automatisierungswerkzeug spielt sie ein. Ein vereinfachter Ansible-Task:

```yaml
- name: Push store configuration
  hosts: store_routers
  gather_facts: false
  tasks:
    - name: Apply rendered config
      cisco.ios.ios_config:
        src: templates/store.j2
```

3. Mit **ZTP** holt sich der Router seine Datei beim ersten Start selbst ab, sodass sich keine Fachkraft anmelden muss.
4. **Segmentierung**: Firewall-Regeln erlauben `pos` nur den Zugriff auf das Zahlungs-Gateway über TCP 443, erlauben `cameras` nur den Zugriff auf den Videoserver und verweigern jeden Pfad dazwischen.
5. **SASE**: Filialverkehr zu Cloud-Anwendungen verlässt den Standort lokal zum nächstgelegenen Security Point of Presence, ohne die Zentrale zu durchlaufen.
6. **Überprüfung** der beabsichtigten Richtlinie:

```
$ ansible-playbook check.yml --check --diff
changed: [S0412] => (diff shows 2 lines differ on interface Vlan20)
```

Ein Diff im Check-Modus zeigt Drift, ohne etwas zu ändern. Das Unternehmen lässt ihn nächtlich laufen und eröffnet bei jeder Abweichung ein Ticket.

Als eine Kamera entdeckt wurde, die mit dem Internet kommunizierte, war dank der Segmentierung eine einzeilige Korrektur möglich: Verweigerungsregel im `cameras`-VLAN ergänzen und innerhalb von Minuten auf alle Filialen ausrollen.

## Häufige Fehler

- **Ein schlechtes Design automatisieren.** Automatisierung vervielfältigt Fehler genauso schnell wie gute Änderungen. Testen Sie zuerst in einem Labor oder im Check-Modus.
- **Zero Trust als einzelnes Produkt behandeln.** Es ist eine Strategie aus Identität, Gerätezustand, Segmentierung und Überwachung.
- **IoT im Haupt-VLAN belassen.** Eine einzige kompromittierte Kamera erreicht dann das Kassensystem-Netz.
- **Den Controller ungeschützt lassen.** Ein SDN-Controller mit schwachem Passwort steuert das gesamte Netz. Schützen Sie ihn mit MFA und einem Management-Netz.
- **API-Zugangsdaten vernachlässigen.** Speichern Sie Token in einem Vault und nicht in Skripten.
- **Annehmen, SASE mache SD-WAN oder ein gutes lokales Design überflüssig.** Es ergänzt diese.

## Prüfungsschwerpunkt

- Erklären von Control, Data und Management Plane und der Einordnung eines SDN-Controllers.
- Benennen von Einsatzgebieten für VXLAN, Infrastructure as Code, ZTP und Drift-Erkennung.
- Beschreiben von Zero Trust und Abgrenzung zur Perimetersicherheit.
- Erkennen der Komponenten SASE, SSE, ZTNA und CASB.
- Auswählen von Segmentierung für IoT- und OT-Geräte.

## Zusammenfassung

- SDN zentralisiert Entscheidungen in einem Controller und programmiert Geräte über APIs.
- Infrastructure as Code und ZTP machen Netzwerkänderungen wiederholbar und nachvollziehbar.
- Zero Trust prüft jede Anfrage und begrenzt den Zugriff auf die Anwendung.
- SASE liefert WAN und Sicherheit aus der Cloud nah bei den Nutzenden.
- IoT- und OT-Geräte gehören in isolierte Segmente mit minimalem Zugriff.
