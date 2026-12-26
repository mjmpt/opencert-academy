---
id: netp-l-1.7b
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.7]
lang: de
title: "IPv4 in der Praxis: NAT, Subnetzplanung und IPv6-Adressierung"
summary: "Praktische Adressplanung mit NAT und Routenzusammenfassung sowie IPv6-Adresstypen, Notation und Autokonfiguration für die Prüfung."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc4291
    title: "RFC 4291, IP Version 6 Addressing Architecture (IETF)"
    checked: 2026-11-23
    expect: ["link-local"]
  - url: https://www.rfc-editor.org/rfc/rfc4862
    title: "RFC 4862, IPv6 Stateless Address Autoconfiguration (IETF)"
    checked: 2026-11-23
    expect: ["stateless address autoconfiguration"]
  - url: https://www.rfc-editor.org/rfc/rfc3022
    title: "RFC 3022, Traditional IP Network Address Translator (IETF)"
    checked: 2026-11-23
    expect: ["network address translator"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Übernahme verursacht überlappende RFC-1918-Subnetze
Das Unternehmen aus der vorherigen Lektion wurde darüber informiert, dass sein ISP nun IPv6 anbietet und ein Partner ausschließlich über IPv6 kommunizieren wird. Die Netzwerktechnik muss zusätzlich zum bestehenden IPv4-Design einen IPv6-Plan erstellen, erklären, warum die IPv4-Hosts mit privaten Adressen weiterhin das Internet erreichen, und festlegen, wie Hosts ihre IPv6-Adressen erhalten. Dabei fragt eine Kollegin, warum zwei Zweigstellen nicht direkt verbunden werden können: Beide nutzen `192.168.1.0/24`.
:::

## VLSM-Planung, NAT-Übersetzung und IPv6-Adressierung entwerfen

### NAT und PAT

Network Address Translation (RFC 3022) schreibt Adressen in Paket-Headern um, wenn sie ein Grenzgerät passieren, sodass private Hosts eine kleinere Anzahl öffentlicher Adressen nutzen können.

| Typ | Zuordnung | Verwendung |
|---|---|---|
| Statisches NAT | Eine private zu einer öffentlichen Adresse, dauerhaft | Bereitstellung eines internen Servers |
| Dynamisches NAT | Private Adressen zu einem Pool öffentlicher Adressen | Heute selten |
| PAT (NAT Overload) | Viele private zu einer öffentlichen Adresse, getrennt durch Port | Nahezu alle Heim- und Büro-Internetzugänge |
| Portweiterleitung | Öffentlicher Port zu einem internen Host und Port | Veröffentlichung eines Dienstes hinter PAT |

Eine PAT-Übersetzungstabelle kann wie folgt aussehen:

```
Router# show ip nat translations
Pro  Inside global         Inside local          Outside global
tcp  203.0.113.5:40001     192.168.10.37:51514   93.184.216.34:443
tcp  203.0.113.5:40002     192.168.10.40:49722   93.184.216.34:443
```

Beide internen Hosts erscheinen als `203.0.113.5`, jedoch mit unterschiedlichen Quellports. NAT unterbricht echte Ende-zu-Ende-Adressierung und verkompliziert Protokolle, die Adressen in Nutzdaten einbetten, verbirgt aber zugleich die interne Struktur. Für sich allein ist es keine Sicherheitskontrolle.

### Planung und Routenzusammenfassung

- Überlappende private Bereiche zwischen Standorten oder fusionierten Unternehmen erfordern eine Umnummerierung oder NAT dazwischen. Wählen Sie von Beginn an unterschiedliche Teile des RFC-1918-Adressraums für jeden Standort, zum Beispiel `10.1.0.0/16` für Standort 1 und `10.2.0.0/16` für Standort 2.
- **Routenzusammenfassung** (Supernetting) stellt mehrere zusammenhängende Subnetze durch ein einziges Präfix dar. Die vier Netze `192.168.4.0/24` bis `192.168.7.0/24` lassen sich zu `192.168.4.0/22` zusammenfassen, da die ersten 22 Bits übereinstimmen. Zusammenfassungen verkleinern Routing-Tabellen und verbergen Instabilitäten.
- Ein **/31** ist auf Punkt-zu-Punkt-Verbindungen zulässig (RFC 3021), und ein **/32** identifiziert einen einzelnen Host wie ein Loopback-Interface.
- **Dokumentationsbereiche** für Beispiele sind `192.0.2.0/24`, `198.51.100.0/24` und `203.0.113.0/24`.

### IPv6-Grundlagen

IPv6 verwendet 128-Bit-Adressen, geschrieben als acht Gruppen zu je vier Hexadezimalziffern, zum Beispiel `2001:0db8:0000:0000:0000:ff00:0042:8329`. Zwei Kürzungsregeln gelten:

1. Führende Nullen innerhalb einer Gruppe dürfen entfallen: `2001:db8:0:0:0:ff00:42:8329`.
2. Eine einzige Folge aufeinanderfolgender Null-Gruppen darf durch `::` ersetzt werden, und zwar nur einmal: `2001:db8::ff00:42:8329`.

Eine IPv6-Präfixlänge funktioniert wie CIDR, zum Beispiel `2001:db8:1::/48`. Ein normales LAN-Subnetz ist ein `/64`: 64 Bits Netzpräfix und 64 Bits Interface Identifier. Es gibt keinen Broadcast und keine Notwendigkeit, innerhalb eines Subnetzes Adressen zu sparen.

### IPv6-Adresstypen

| Typ | Präfix | Zweck |
|---|---|---|
| Global Unicast | `2000::/3` | Im Internet routbar |
| Unique Local (ULA) | `fc00::/7` (genutzt als `fd00::/8`) | Privat, ähnlich wie RFC 1918 |
| Link-Local | `fe80::/10` | Nur auf einem Link gültig, immer vorhanden, genutzt für Neighbor Discovery und Next Hops von Routing-Protokollen |
| Loopback | `::1/128` | Der lokale Host |
| Unspecified | `::/128` | Noch keine Adresse |
| Multicast | `ff00::/8` | Eins-zu-viele, zum Beispiel `ff02::1` alle Knoten |
| Anycast | Aus Unicast-Raum zugewiesen | Nächstgelegenes von mehreren Zielen |

Das Dokumentationspräfix lautet `2001:db8::/32`.

### Wie Hosts IPv6-Adressen erhalten

- **SLAAC** (Stateless Address Autoconfiguration, RFC 4862): Ein Router sendet ein Router Advertisement mit einem Präfix, und der Host bildet seinen eigenen Interface Identifier, entweder aus der MAC-Adresse (EUI-64) oder zufällig für den Datenschutz.
- **DHCPv6 Stateful**: Ein Server weist Adressen und Optionen zu.
- **DHCPv6 Stateless**: SLAAC für die Adresse, DHCPv6 für Optionen wie DNS.
- **Statische** Konfiguration für Server und Router.

Neighbor Discovery (über ICMPv6) ersetzt ARP: Eine Neighbor Solicitation fragt "Wer hat diese Adresse?", und ein Neighbor Advertisement antwortet.

### Koexistenzmechanismen

| Mechanismus | Prinzip |
|---|---|
| Dual Stack | Hosts betreiben IPv4 und IPv6 gleichzeitig |
| Tunneling | IPv6-Pakete werden für einen reinen IPv4-Pfad in IPv4 gekapselt |
| NAT64 / DNS64 | Reine IPv6-Clients erreichen reine IPv4-Server |

```oca-lab
{
  "id": "netp-l-1-7b-subnet-28",
  "type": "subnet",
  "title": "Einen VLSM-/28-Serverblock berechnen",
  "prompt": "Prüfen Sie die genauen Adressgrenzen eines kleinen 14-Host-DMZ-Subnetzes vor der NAT-Änderung.",
  "trademark": "Simuliertes Browser-Labor ausgerichtet an den Themen des CompTIA Network+ (N10-009) Prüfungsplans. CompTIA und Network+ sind eingetragene Marken von CompTIA, Inc. OpenCert Academy ist nicht mit CompTIA verbunden.",
  "cidr": "10.20.30.16/28",
  "questions": [
    {
      "field": "mask",
      "label": "Subnetzmaske (dezimal mit Punkten)",
      "answer": "255.255.255.240",
      "explain": "28 Netzbits lassen 4 Hostbits (Blockgröße 16): 256 minus 16 = 240."
    },
    {
      "field": "first",
      "label": "Erste nutzbare Host-IP",
      "answer": "10.20.30.17",
      "explain": "Eine Adresse oberhalb der Netzwerk-ID 10.20.30.16."
    },
    {
      "field": "last",
      "label": "Letzte nutzbare Host-IP",
      "answer": "10.20.30.30",
      "explain": "Eine Adresse unterhalb von Broadcast 10.20.30.31."
    },
    {
      "field": "broadcast",
      "label": "Broadcast-Adresse",
      "answer": "10.20.30.31",
      "explain": "Der nächste /28-Block beginnt bei .32."
    }
  ]
}
```

## Private Bereiche, PAT und IPv6-Präfixstruktur vergleichen

**Überlappungen beheben.** Beide Zweigstellen verwenden `192.168.1.0/24`. Dauerhaft lässt sich das Problem lösen, indem eine Zweigstelle auf `192.168.2.0/24` umnummeriert wird. Ist eine Umnummerierung nicht möglich, kann die Zentrale NAT zwischen den Netzen einsetzen. Dadurch erscheint Zweigstelle B für Zweigstelle A als `10.99.2.0/24`. Die Netzwerktechnik entscheidet sich für die Umnummerierung und plant ein Wartungsfenster.

**IPv6 auf einem Client anzeigen.** Nachdem der ISP `2001:db8:a100::/48` delegiert hat, weist die Netzwerktechnik dem VLAN der Mitarbeitenden `2001:db8:a100:10::/64` zu. Ein Host in diesem VLAN zeigt Folgendes an:

```
C:\> ipconfig
Ethernet adapter Ethernet:
   IPv6 Address. . . . . . . . . . . : 2001:db8:a100:10:5c3f:1b2a:9e44:7d10
   Temporary IPv6 Address. . . . . . : 2001:db8:a100:10:a1b2:c3d4:e5f6:0718
   Link-local IPv6 Address . . . . . : fe80::5c3f:1b2a:9e44:7d10%7
   Default Gateway . . . . . . . . . : fe80::1%7
```

Beobachtungen: Die globale Adresse verwendet dasselbe `/64`-Präfix. Die temporäre Adresse dient dem Datenschutz, ändert sich regelmäßig und wird für ausgehende Verbindungen verwendet. Die Link-Local-Adresse beginnt mit `fe80`; die Zone `%7` bezeichnet die Schnittstelle. Das Standard-Gateway ist eine Link-Local-Adresse, was normal ist.

Unter Linux:

```
$ ip -6 addr show dev eth0
inet6 2001:db8:a100:10:5c3f:1b2a:9e44:7d10/64 scope global dynamic mngtmpaddr
inet6 fe80::5c3f:1b2a:9e44:7d10/64 scope link
$ ping -6 -c 2 2001:db8:a100:10::1
```

**Prüfung der Zusammenfassung.** Die Subnetze `10.1.0.0/24`, `10.1.1.0/24`, `10.1.2.0/24` und `10.1.3.0/24` ergeben zusammengefasst `10.1.0.0/22`, weil 4 Subnetze zu je 256 Adressen 1024 Adressen bilden und 1024 genau 10 Host-Bits entsprechen, sodass 32 minus 10 gleich /22 ist. Der Zweigstellen-Router kündigt eine Route statt vier an.

### IPv4 und IPv6 im Vergleich

| Merkmal | IPv4 | IPv6 |
|---|---|---|
| Adresslänge | 32 Bits | 128 Bits |
| Notation | Dezimal mit Punkten | Hexadezimal, durch Doppelpunkte getrennt |
| Broadcast | Ja | Nein, stattdessen Multicast |
| Auflösung | ARP | Neighbor Discovery |
| Konfiguration | DHCP, statisch | SLAAC, DHCPv6, statisch |
| Header | Variabel, mit Prüfsumme | Fest 40 Bytes, ohne Prüfsumme |
| Bedarf an NAT | Hoch | Nicht erforderlich |

Pflegen Sie eine zentrale IPAM-Übersicht für alle CIDR-Blöcke, Reservierungen und NAT-Pools.

:::predict Wie lautet die kürzeste gültige komprimierte Form von `2001:0db8:0000:0000:0000:ff00:0042:8329`?
Führende Nullen kürzen und die längste Null-Folge einmal zusammenfassen ergibt `2001:db8::ff00:42:8329`.
:::

:::warning `::` niemals zweimal in derselben IPv6-Adresse verwenden
- **`::` zweimal verwenden.** Es darf in einer Adresse nur einmal vorkommen.
- **Ein anderes Präfix als /64 im LAN nutzen.** SLAAC erfordert /64.
- **NAT für eine Firewall halten.** Setzen Sie auch bei IPv6 eine Stateful Firewall ein, da Hosts globale Adressen erhalten.
- **Vergessen, dass Link-Local-Adressen eine Zone benötigen.** Geben Sie auf einem Host mit mehreren Schnittstellen das Interface an (`%7`, `%eth0`).
- **IPv6 deaktivieren, um ein Problem zu "beheben".** Dies kann Funktionen beschädigen und verdeckt die eigentliche Ursache. Beheben Sie den Fehler gezielt.
- **Überlappende Zweigstellen-Bereiche.** Führen Sie ein IP-Adressmanagement-Register (IPAM) über jedes zugewiesene Präfix.
:::

:::exam-lens VLSM, NAT/PAT und IPv6-Notationsregeln sicher anwenden
- Identifizieren eines IPv6-Adresstyps anhand seines Präfixes.
- Korrektes Kürzen und Ausschreiben einer IPv6-Adresse.
- Erklären von SLAAC, DHCPv6 und der Rolle von Router Advertisements.
- Unterscheiden von statischem NAT, dynamischem NAT und PAT.
- Zusammenfassen zusammenhängender Subnetze sowie Erkennen von Dual Stack, Tunneling und NAT64.

Wichtige Punkte:

- PAT lässt viele private Hosts eine öffentliche Adresse über unterschiedliche Quellports gemeinsam nutzen.
- Das Zusammenfassen angrenzender Subnetze verkleinert Routing-Tabellen.
- IPv6 hat 128-Bit-Adressen, keinen Broadcast und nutzt /64 als Standard-Subnetz.
- Link-Local, Unique Local und Global Unicast sind die zentralen Adresstypen.
- Hosts konfigurieren sich per SLAAC oder DHCPv6, und Neighbor Discovery ersetzt ARP.
:::
