---
id: netp-l-1.5b
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.5]
lang: de
title: "Stecker, Transceiver und Anschlussstandards"
summary: "Kupfer- und Glasfaserstecker, Transceiver der SFP-Familie, Verdrahtungsstandards T568A und T568B sowie Ethernet-Bezeichnungen."
origin: ai-draft
sources:
  - url: https://www.ieee802.org/3/
    title: "IEEE 802.3 Ethernet Working Group (IEEE)"
    checked: 2026-11-23
    expect: ["ethernet"]
  - url: https://standards.ieee.org/ieee/802.3/10422/
    title: "IEEE 802.3 Standard for Ethernet (IEEE)"
    checked: 2026-11-23
    expect: ["ethernet"]
  - url: https://www.rfc-editor.org/rfc/rfc791
    title: "RFC 791, Internet Protocol (IETF)"
    checked: 2026-11-23
    expect: ["internet protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Neuer 10G-Uplink verbindet nicht wegen unpassender SFP-Optiken
Ein Techniker soll 24 Kabel in einem Verteilerraum auflegen und Optiken für einen neuen Switch bestellen. Das Patchpanel ist mit T568B beschriftet, die vorhandenen Wanddosen sind nach T568A verdrahtet, und auf der Bestellliste stehen "SFP, SFP+, QSFP, LC, SC, MPO". Der Techniker muss wissen, welchem Standard er folgt, worin sich ein Straight-Through- von einem Crossover-Kabel unterscheidet und welcher Stecker sowie Transceiver zu welcher Verbindung passt. Eine falsche Wahl verursacht keinen Brand, kann aber einen ganzen Tag Fehlersuche kosten.
:::

## Kupferstecker, Glasfaserferrulen und SFP-Transceiver erkennen

### Kupferstecker

| Stecker | Verwendet für | Hinweise |
|---|---|---|
| 8P8C ("RJ45") | Ethernet | Acht Adern, vier Paare |
| RJ11 | Analogtelefon, DSL | Sechs Positionen, meist zwei Kontakte für die Leitung belegt |
| F-Stecker | Koaxiales Kabel-TV und Kabelmodem | Schraubverschluss |
| BNC | Älteres Koax-Ethernet, Video, Messgeräte | Bajonettverschluss |
| DB-9 (RS-232) | Serielle Konsole | Oft über USB-Adapter genutzt |
| USB-C, Micro-USB | Konsole an neueren Geräten | |

### Glasfaserstecker

| Stecker | Beschreibung | Typischer Einsatz |
|---|---|---|
| LC (Lucent) | Kleiner Formfaktor, Push-Pull-Riegel, Duplex-Clip | Moderne Switches und SFPs |
| SC (Subscriber) | Quadratisch, Push-Pull | Patchpanels, ältere Geräte, PON |
| ST (Straight Tip) | Rund mit Bajonettverschluss | Älteres Multimode |
| MPO/MTP | 12 oder 24 Fasern in einer rechteckigen Ferrule | 40G- und 100G-Paralleloptik, hochdichte Trunks |
| FC | Rund mit Schraubgewinde | Messgeräte, Telekommunikation |

Stecker gibt es mit unterschiedlichen Schliffarten. **UPC** (Ultra Physical Contact) ist meist blau, und **APC** (Angled Physical Contact, 8-Grad-Schrägschliff) ist grün. APC verringert Rückreflexionen und wird bei Kabelfernsehen und passiven optischen Netzen (PON) eingesetzt. Stecken Sie niemals APC und UPC zusammen.

### Transceiver

Ein Transceiver ist ein im laufenden Betrieb tauschbares Modul (Hot-Swappable), das elektrische Signale auf das Übertragungsmedium umsetzt. Switch-Ports stellen den Schacht (Cage) bereit, und Sie wählen das passende Modul.

| Formfaktor | Geschwindigkeit | Hinweise |
|---|---|---|
| SFP | 1 Gbit/s (bis zu 4 Gbit/s) | Small Form-Factor Pluggable, LC Duplex |
| SFP+ | 10 Gbit/s | Gleiche Größe wie SFP, andere Elektronik |
| SFP28 | 25 Gbit/s | |
| QSFP+ | 40 Gbit/s | Vier Lanes zu je 10 Gbit/s, MPO oder LC |
| QSFP28 | 100 Gbit/s | Vier Lanes zu je 25 Gbit/s |
| QSFP-DD / OSFP | 400 Gbit/s | Acht Lanes |
| GBIC | 1 Gbit/s | Älter und größer als SFP |

Modulnamen folgen der Benennung nach IEEE 802.3: `1000BASE-T` (Kupfer), `1000BASE-SX` (Kurzwellen-Multimode), `1000BASE-LX` (Langwelle), `10GBASE-SR` (Short Range Multimode), `10GBASE-LR` (Long Range Singlemode, 10 km) und `10GBASE-T` (Twisted Pair). Die erste Zahl gibt die Geschwindigkeit an, BASE steht für Basisband-Signalisierung, und der Zusatz beschreibt das Medium oder die Reichweite.

### Verdrahtungsstandards

Die Standards **TIA/EIA-568** legen die Reihenfolge der acht Adern in einem 8P8C-Stecker fest. T568A und T568B unterscheiden sich lediglich darin, dass die Paare 2 und 3 die Plätze tauschen.

| Pin | T568A | T568B |
|---|---|---|
| 1 | Weiß/Grün | Weiß/Orange |
| 2 | Grün | Orange |
| 3 | Weiß/Orange | Weiß/Grün |
| 4 | Blau | Blau |
| 5 | Weiß/Blau | Weiß/Blau |
| 6 | Orange | Grün |
| 7 | Weiß/Braun | Weiß/Braun |
| 8 | Braun | Braun |

- Ein **Straight-Through-Kabel** (1:1-Kabel) verwendet an beiden Enden denselben Standard. Es verbindet ungleiche Geräte, etwa einen PC mit einem Switch.
- Ein **Crossover-Kabel** hat T568A an einem Ende und T568B am anderen. Es war vor Auto MDI-X für gleichartige Geräte (Switch zu Switch) nötig. Moderne Ports erkennen und korrigieren die Paarung automatisch, sodass Crossover-Kabel heute selten gebraucht werden.
- Ein **Rollover-Kabel** (Konsolenkabel) kehrt alle Pins um und verbindet einen seriellen PC-Anschluss mit dem Konsolenport eines Geräts.
- 10/100-Mbit/s-Ethernet nutzt die Pins 1, 2, 3 und 6. Gigabit-Ethernet und schneller nutzen alle vier Adernpaare.

### Abschlusshardware (Termination Hardware)

- **Patchpanel**: fester Abschluss für horizontale Verlegekabel, von dem kurze Patchkabel zum Switch führen.
- **110-Block** und **66-Block**: Schneidklemmenblöcke (Punch-Down Blocks). Ein **Auflegewerkzeug (Punch-Down Tool)** drückt jede Ader ein und schneidet das überstehende Ende ab. 110 wird für Daten genutzt, 66 für ältere Telefonie.
- **Keystone-Modul** und **Wanddose**: der Abschluss auf Benutzerseite.
- **Demarcation Point (Demarc)**: der Übergabepunkt, an dem die Zuständigkeit des Anbieters endet und die des Kunden beginnt.
- **MDF** (Main Distribution Frame) und **IDF** (Intermediate Distribution Frame): Haupt- und Unterverteilerräume.

## T568A- und T568B-Belegungsstandards konsequent einhalten

**Eine Strecke auflegen.** Folgen Sie dem einen im Gebäude durchgängig genutzten Standard (hier T568B), denn das Mischen der Standards auf einer Strecke erzeugt ein Split Pair mit starkem Übersprechen.

1. Entfernen Sie etwa 25 mm Mantel und entdrillen Sie die Paare nur so weit wie nötig (unter 13 mm bei Cat 6).
2. Ordnen Sie die Paare nach T568B und legen Sie jede Ader mit dem 110-Auflegewerkzeug auf den Block des Patchpanels auf.
3. Schließen Sie die Wanddose nach demselben Standard an und beschriften Sie beide Enden.
4. Testen Sie mit einem Kabelzertifizierer oder zumindest einem Verdrahtungstester (Wire-Map-Tester). Ein gutes Ergebnis listet jedes Pin-Paar auf:

```
Wire map: 1-1 2-2 3-3 4-4 5-5 6-6 7-7 8-8   PASS
Length: 47 m    NEXT margin: 6.2 dB   PASS
```

Ein vertauschtes Paar würde `3-6, 6-3` anzeigen, und ein Split Pair besteht zwar den Durchgangstest, fällt aber beim Übersprechen (NEXT) durch.

**Optiken bestellen.** Für den neuen Switch:

| Verbindung | Entfernung | Glasfaser | Modul |
|---|---|---|---|
| Switch zum Server-Rack | 3 m | keine (DAC) | SFP+-DAC-Kabel |
| Switch zum Verteiler | 60 m | OM4 | 10GBASE-SR SFP+, LC |
| Gebäude zu Gebäude | 600 m | OS2 | 10GBASE-LR SFP+, LC |
| Core zu Core | 40 km | OS2 | 10GBASE-ER oder ZR |

Sie können das installierte Modul direkt auf dem Switch prüfen:

```
Switch# show inventory
NAME: "TenGigabitEthernet1/1/1", DESCR: "10GBASE-SR SFP+"
Switch# show interfaces status
Port      Name     Status      Vlan  Duplex  Speed  Type
Te1/1/1   uplink   connected   trunk full    10G    10GBase-SR
```

### Stecker im Kurzvergleich

| Anforderung | Wählen Sie |
|---|---|
| Duplex-Glasfaser, hohe Packungsdichte | LC |
| Einfache Push-Pull-Handhabung am Panel | SC |
| 40G- oder 100G-Parallelglasfaser | MPO/MTP |
| Rückreflexion bei PON oder CATV minimieren | APC (grün) |

Lagern Sie beschriftete Ersatz-SFP-Optiken nach Wellenlänge, Reichweite und Fasertyp in jedem Verteilerschrank.

:::predict Warum müssen Wellenlänge und Fasertyp auf beiden Seiten eines SFP-Links übereinstimmen?
Eine Single-Mode-Optik mit 1310 nm arbeitet nicht zuverlässig mit einer Multi-Mode-Optik mit 850 nm zusammen.
:::

:::warning T568A und T568B nicht unbeabsichtigt an gegenüberliegenden Enden mischen
- **T568A und T568B an einem Kabel mischen.** Das Ergebnis ist ein Crossover-Kabel und bei einer Wandleitung eine Fehlanpassung zum Patchpanel.
- **Zu weit entdrillen.** Das erhöht das Übersprechen. Halten Sie die Verdrillung bis direkt an den Stecker heran bei.
- **Nicht unterstützte Dritthersteller-Module verwenden.** Manche Switches weisen unbekannte Optiken ab. Prüfen Sie die Herstellerkompatibilität.
- **APC- mit UPC-Steckern verbinden.** Das führt zu Beschädigungen und hoher Dämpfung.
- **Faserenden nicht reinigen.** Ein Staubkorn verursacht bereits deutlichen Signalverlust. Prüfen und reinigen Sie vor jedem Stecken.
- **Annehmen, SFP+ funktioniere in beide Richtungen in SFP-Schächten.** Ein SFP+-Modul in einem reinen 1-Gbit/s-SFP-Schacht baut keinen 10G-Link auf.
:::

:::exam-lens Stecker, optische Transceiver und Verdrahtungsstandards erkennen
- Erkennen Sie Stecker anhand eines Bildes oder einer Beschreibung (LC, SC, ST, MPO, RJ11, 8P8C, F-Stecker, BNC).
- Ordnen Sie Transceiver-Formfaktoren den passenden Geschwindigkeiten zu.
- Wenden Sie T568A und T568B sowie Straight-Through und Crossover korrekt an.
- Lesen Sie eine Ethernet-Standardbezeichnung (zum Beispiel `10GBASE-LR`) und schließen Sie auf Geschwindigkeit und Medium.
- Benennen Sie Abschlusshardware und Werkzeuge (Auflegewerkzeug, Patchpanel, Demarc).

Wichtige Punkte:

- 8P8C-Ethernet-Stecker folgen T568A oder T568B, wobei identische Enden ein Straight-Through-Kabel ergeben.
- LC und SC sind die verbreiteten Duplex-Glasfaserstecker, und MPO bündelt viele Fasern für 40G und 100G.
- SFP steht für 1G, SFP+ für 10G, SFP28 für 25G, QSFP+ für 40G und QSFP28 für 100G.
- Ethernet-Bezeichnungen wie `10GBASE-SR` kodieren Geschwindigkeit, Signalisierung und Medium.
- Legen Sie durchgängig nach einem Standard auf, beschriften Sie beide Enden und prüfen Sie die Strecke mit einem Kabeltester.
:::
