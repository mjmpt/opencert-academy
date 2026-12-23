---
id: netp-l-1.5
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.5]
lang: de
title: "Übertragungsmedien: Kupfer, Glasfaser und Funk"
summary: "Twisted-Pair-Kategorien, Koaxialkabel, Singlemode- und Multimode-Glasfaser, Geschwindigkeiten, Entfernungen und wann Sie welches Medium wählen."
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
  - url: https://www.rfc-editor.org/rfc/rfc826
    title: "RFC 826, Ethernet Address Resolution Protocol (IETF)"
    checked: 2026-11-23
    expect: ["ethernet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief WLAN-Ausfälle im Lager durch EMI nahe Motorantrieben
Ein Unternehmen verkabelt ein neues Stockwerk. Der Gebäudetechniker hat Kabel der Kategorie 5e angeboten, weil es günstig ist. Der Netzwerktechniker weiß jedoch, dass im Gebäude Wi-Fi-6-Access-Points, 10-Gbit/s-Uplinks zum Serverraum und Kameras eingesetzt werden, die Strom über das Kabel benötigen. Ein zweites Ticket aus dem Rechenzentrum meldet, dass eine 10-Gbit/s-Verbindung zwischen zwei Gebäuden mit einem kurzen Patchkabel funktioniert, über die lange Strecke jedoch ausfällt. In beiden Fällen geht es um die Wahl des richtigen Übertragungsmediums für Entfernung, Geschwindigkeit und Umgebung.
:::

## Kupfer-Twisted-Pair, Single-Mode- und Multi-Mode-Glasfaser vergleichen

### Twisted-Pair-Kupferkabel

Twisted Pair ist das Standardkabel für Arbeitsplätze, Telefone und Access Points. Adernpaare aus Kupfer werden miteinander verdrillt, sodass sich Störungen von einem Draht im Partnerdraht auslöschen. Engere Verdrillungen erzielen bessere Übertragungswerte. Ethernet über Twisted Pair nutzt 8P8C-Stecker (umgangssprachlich RJ45) und eine maximale Kanallänge von **100 Metern** (328 ft), aufgeteilt in bis zu 90 m feste Verlegekabel plus Patchkabel.

| Kategorie | Typischer Ethernet-Einsatz | Bandbreitenspezifikation | Hinweise |
|---|---|---|---|
| Cat 5 | 100 Mbit/s | 100 MHz | Veraltet |
| Cat 5e | 1 Gbit/s (1000BASE-T) | 100 MHz | Minimum für neue Gigabit-Installationen |
| Cat 6 | 1 Gbit/s, 10 Gbit/s bis ca. 55 m | 250 MHz | Häufig bei Neuinstallationen |
| Cat 6a | 10 Gbit/s (10GBASE-T) bis 100 m | 500 MHz | Dicker, meist geschirmt |
| Cat 7 und 8 | 25/40 Gbit/s auf kurzen Strecken (Cat 8 bis 30 m) | 600 MHz bis 2 GHz | Rechenzentrum Top-of-Rack |

- **UTP** (ungeschirmt) ist am günstigsten und flexibelsten. **STP/FTP/S/FTP** (geschirmt) ergänzen Folie oder Geflecht, um elektromagnetischen Störungen (EMI) und Übersprechen (Crosstalk) entgegenzuwirken, und benötigen eine ordnungsgemäße Erdung.
- **Massivleiter (Solid Core)** wird für feste Verlegestrecken in Wänden eingesetzt. **Litze (Stranded)** ist flexibel und wird für Patchkabel verwendet.
- **Plenum-Mäntel (CMP)** entwickeln weniger giftigen Rauch und sind in Bereichen mit Luftführung (Zwischendecken als Lüftungskanal) vorgeschrieben. **PVC (CMR, Riser)** kommt an anderen Stellen zum Einsatz.

### Koaxialkabel

Koaxialkabel bestehen aus einem Innenleiter, einer Isolierung, einer geflochtenen Abschirmung und einem Außenmantel. Sie transportieren Kabelfernsehen und Kabelmodemanschlüsse ins Haus, meist mit **F-Steckern**. RG-6 ist der gängige Typ in Wohngebäuden, während RG-59 für kurze Strecken mit niedrigen Frequenzen genutzt wird. Koax ist unempfindlich gegenüber Störungen, wird aber für neue LAN-Verkabelungen nicht mehr verwendet.

### Glasfaserkabel

Glasfaser überträgt Lichtimpulse durch einen Glaskern, ist daher immun gegen EMI, strahlt keine Signale ab und unterstützt große Entfernungen sowie sehr hohe Geschwindigkeiten.

| Typ | Kerndurchmesser | Lichtquelle | Typische Reichweite | Einsatz |
|---|---|---|---|---|
| Multimode (MMF) OM3 / OM4 | 50 Mikrometer | VCSEL-Laser (850 nm) | 10 Gbit/s bis ca. 300 bis 400 m | Innerhalb eines Gebäudes oder Campus |
| Singlemode (SMF) OS2 | 9 Mikrometer | Laser (1310 oder 1550 nm) | 10 km bis 80 km und darüber hinaus | Zwischen Gebäuden, Metro, WAN |

Multimode besitzt einen breiteren Kern, sodass Licht mehrere Pfade nimmt und auseinanderläuft (Modendispersion), was die Reichweite begrenzt. Singlemode lässt nur einen Lichtpfad zu, weshalb Signale mit geringerer Dämpfung viel weiter gelangen. Die Mantelfarbe gibt oft einen Hinweis auf den Typ: Orange oder Türkis (Aqua) für Multimode, Gelb für Singlemode; in der Prüfung müssen Sie sich jedoch auf Beschriftungen verlassen und nicht allein auf Farben.

### Funk als Übertragungsmedium

WLAN, Mobilfunk und Punkt-zu-Punkt-Richtfunk teilen sich ein offenes Medium, das anfällig für Störungen ist. Sie eignen sich für Mobilität und schwer verkabelbare Bereiche. Sie bieten geringeren sowie schwankenden Durchsatz und erfordern mehr Absicherung als kabelgebundene Strecken.

### Direct Attach und weitere Kabeltypen

- **Direct Attach Copper (DAC)** ist ein kurzes Twinax-Kabel mit fest integrierten Transceivern an beiden Enden. Es verbindet Switches und Server innerhalb desselben Racks, bei passiven Varianten bis etwa 7 m.
- **Active Optical Cables (AOC)** besitzen fest verbundene Optiken an einem Glasfaserkabel für Strecken von einigen zehn Metern.
- **Serielle und Konsolenkabel** nutzen RJ45 auf DB9 oder USB für das Out-of-Band-Management.

### Bidirektionale und Duplex-Glasfaser

Standard-Glasfaserverbindungen nutzen zwei Fasern, eine zum Senden und eine zum Empfangen (Duplex). **Bidirektionale (BiDi)** Transceiver senden und empfangen auf unterschiedlichen Wellenlängen über eine einzige Faser und halbieren damit die benötigte Faseranzahl.

## Übertragungsmedien nach Distanz, Bandbreite und Störfestigkeit wählen

Für das neue Stockwerk wählt der Techniker:

1. **Horizontale Verkabelung:** Cat 6a zu jedem Schreibtisch, jeder Wanddose und jedem Access-Point-Standort. Es unterstützt 10GBASE-T sowie Multi-Gigabit-Wi-Fi-6-Uplinks (2,5 und 5 Gbit/s) und liefert zuverlässig PoE bis 100 m.
2. **Steigleitung (Riser) zum Serverraum:** OM4-Multimode-Glasfaser für 40 m. Ein 10-Gbit/s-SFP+-Kurzstreckenmodul ist preisgünstig.
3. **Zwischen Gebäuden:** OS2-Singlemode, da die 600-m-Strecke die Grenzen von Multimode bei 10 Gbit/s überschreitet.

Bei der fehlerhaften Gebäudeverbindung liest der Techniker die Transceiver-Details am Switch aus:

```
Switch# show interfaces transceiver detail
Gi1/0/49   Temperature: 38.1 C
           Tx Power: -2.1 dBm   Rx Power: -14.8 dBm
           Type: 10GBASE-SR  (850 nm, multimode)
```

Der Transceiver ist ein SR-Modul für Multimode bei 850 nm, das Kabel zwischen den Gebäuden ist jedoch Singlemode und 600 m lang. Das empfangene Licht ist sehr schwach (-14,8 dBm) und liegt deutlich unter der Empfindlichkeit des Moduls. Der Einsatz passender 10GBASE-LR-Optiken (1310 nm, Singlemode) auf dem Singlemode-Kabel löst das Problem. Ein kurzes Patchkabel funktionierte nur, weil der Verlust über wenige Meter minimal ist.

Die Faustregeln für die Prüfung:

| Anforderung | Medium |
|---|---|
| Desktop, Telefon, AP, bis 100 m, PoE | Twisted Pair, Cat 5e oder höher (Cat 6a für 10G) |
| Störungsreiche Umgebung (Motoren, Leuchten) | Geschirmtes Twisted Pair oder Glasfaser |
| Zwischen Gebäuden, lange Strecke | Singlemode-Glasfaser |
| Im Rack, kurz, günstiges 10/25/40G | DAC |
| Innerhalb eines Gebäudes bei 10G+ über 100 bis 400 m | Multimode-Glasfaser |
| Kabel-TV oder ISP-Koax-Übergabe | Koax |

Auf einem Host können Sie prüfen, welche Link-Geschwindigkeit ausgehandelt wurde:

```
PS C:\> Get-NetAdapter | Format-Table Name, LinkSpeed, FullDuplex
Name        LinkSpeed  FullDuplex
Ethernet    1 Gbps     True
```

Ein Link mit 1 Gbit/s auf einer Cat-6a-Strecke, die eigentlich 10 Gbit/s liefern sollte, deutet auf ein beschädigtes Kabel, einen schlechten Abschluss oder einen auf 1 Gbit/s begrenzten Switch-Port hin.

Prüfen Sie Brandschutzanforderungen (Plenum) vor dem Einziehen von Kabeln in Deckenluftkanäle und dokumentieren Sie Messprotokolle.

:::predict Welche Glasfaserart unterstützt Campus-Strecken über mehrere Kilometer mit Laseroptik?
Single-Mode-Faser (SMF) nutzt einen schmalen Kern und Laserlicht für deutlich größere Entfernungen.
:::

:::warning Standard-Kupferkabel nicht neben Hochspannungsleitungen verlegen
- **Die 100-m-Grenze bei Twisted Pair überschreiten.** Dämpfung und Laufzeit lassen Links abbrechen oder herunterhandeln.
- **Glasfasertypen mischen.** Singlemode und Multimode arbeiten nicht zusammen, ebenso wenig wie nicht passende Wellenlängen.
- **Unpassende Transceiver einsetzen.** SR benötigt Multimode, LR benötigt Singlemode, und beide Enden einer Verbindung müssen vom selben Typ sein.
- **Kabel direkt neben Stromleitungen verlegen.** Störungen verursachen CRC-Fehler. Kreuzen Sie Stromkabel im rechten Winkel oder verwenden Sie Schirmung.
- **Nicht-Plenum-Kabel in Plenum-Bereichen verlegen.** Das verstößt gegen Brandschutzvorschriften.
- **Glasfaser zu stark biegen.** Das Unterschreiten des minimalen Biegeradius verursacht Dämpfung. Gehen Sie vorsichtig mit den Fasern um.
:::

:::exam-lens Kabelkategorien, Reichweiten und Funkbänder passend auswählen
- Ordnen Sie eine Anforderung (Entfernung, Geschwindigkeit, EMI, Gebäudetyp) dem passenden Kupfer- oder Glasfasermedium zu.
- Kennen Sie die 100-m-Grenze und die Geschwindigkeiten der Kabelkategorien.
- Unterscheiden Sie Singlemode und Multimode anhand von Kerndurchmesser, Lichtquelle und Reichweite.
- Wissen Sie, wann Plenum-, geschirmte oder Direct-Attach-Kabel angebracht sind.
- Erkennen Sie ein zueinander passendes Paar aus Transceiver und Glasfaser.

Wichtige Punkte:

- Twisted Pair deckt die letzten 100 m ab, wobei Cat 6a für 10 Gbit/s und PoE geeignet ist.
- Koax überträgt Dienste von Kabelnetzbetreibern und ist im neuen LAN-Design selten.
- Multimode-Glasfaser eignet sich für kurze Gebäudestrecken, Singlemode für lange Strecken.
- Schirmung, Glasfaser und Plenum-Mäntel lösen Anforderungen an Störfestigkeit und Brandschutz.
- Beide Enden einer Glasfaserverbindung benötigen passende Optiken und denselben Fasertyp.
:::
