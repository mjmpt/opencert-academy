---
id: netp-l-2.4
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-2.4]
lang: de
title: "Physische Installationen: Racks, Verkabelung, Stromversorgung und Umgebung"
summary: "Was bei der Installation von Netzwerktechnik zählt: IDF- und MDF-Räume, Höheneinheiten und Luftstrom, Patchfelder und Kabelmanagement, Stromversorgung (USV, PDU, Stromkreise), Umgebungsüberwachung, Brandbekämpfung und physische Sicherheit."
origin: ai-draft
sources:
  - url: https://www.ieee802.org/3/af/
    title: "IEEE 802.3af DTE Power via MDI (IEEE 802.3 WG)"
    checked: 2026-11-24
    expect: ["power"]
  - url: https://csrc.nist.gov/glossary/term/availability
    title: "Availability (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["availability"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/final
    title: "NIST SP 800-53 Rev. 5, Security and Privacy Controls"
    checked: 2026-11-24
    expect: ["security and privacy controls"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief IDF-Schrank überhitzt nach Einbau neuer PoE-Switches
Eine wachsende Anwaltskanzlei übernimmt ein zweites Stockwerk. Der Plan sieht vor: "Stellen Sie die Switches in die Putzkammer." Bei der Begehung entdeckt die Netzwerktechnik fehlende Kühlung, eine einzige Wandsteckdose, die mit einem Staubsauger geteilt wird, eine Wasserleitung an der Decke und kein Schloss an der Tür. Im Vorjahr überhitzte der Hauptserverraum im August und zwei Switches fielen aus. Die zuständige Partnerin fragt, was eine ordnungsgemäße Installation erfordert und was sie kosten wird. Diese Lektion behandelt die physische Seite von Netzwerken, die mehr Ausfälle verursacht als die meisten Konfigurationsfehler.
:::

## Rack-Luftstrom, Kabelführung, USV-Leistung und Erdung planen

### Räume und Verteilung

- Der **Main Distribution Frame (MDF)** ist der zentrale Raum, in dem meist die Internetleitungen, Core-Switches, Firewalls und Server stehen.
- **Intermediate Distribution Frames (IDFs)** sind kleinere Verteilerschränke oder -räume auf jeder Etage oder in jedem Gebäudeteil, die über Backbone-Verkabelung (häufig Glasfaser) mit dem MDF verbunden sind.
- **Übergabepunkt (Demarcation Point, Demarc)**: die Stelle, an der die Zuständigkeit des Anbieters endet und Ihre beginnt. Kennen Sie deren Lage und beschriften Sie sie.
- Horizontale Kupferstrecken vom IDF zu den Wanddosen sind für Twisted-Pair-Ethernet auf **100 Meter** begrenzt (90 m Festverlegung plus Patchkabel), weshalb große Etagen mehr als einen IDF benötigen.

### Racks

- Die Bauhöhe von Rack-Geräten wird in **Höheneinheiten (Rack Units, U oder HE)** gemessen: 1U = 1,75 Zoll (44,45 mm). Gängige Racks haben 42U.
- **Zweipfosten-Racks (Two-Post)** tragen Patchfelder und leichte Switches; **Vierpfosten-Racks (Four-Post)** und geschlossene Schränke nehmen Server und schwere Technik auf.
- Planen Sie den **Luftstrom**: Die meisten Netzwerk- und Servergeräte saugen kalte Luft vorne an und stoßen warme Luft hinten aus. Ordnen Sie Reihen im **Warmgang-/Kaltgang-Prinzip (Hot Aisle / Cold Aisle)** an, setzen Sie Blindabdeckungen in leere Felder und halten Sie die Luftstromrichtung der Switches (Front-to-Back oder Back-to-Front) konsistent zum Raum.
- Schwere Geräte gehören nach unten; lassen Sie Platz für Kabelmanagement und Erweiterungen.

### Verkabelung und Beschriftung

- **Patchfelder** schließen horizontale Kabel im Rack ab; kurze Patchkabel verbinden die Felder mit den Switches.
- Nutzen Sie horizontale und vertikale **Kabelführungen**, halten Sie Strom- und Datenkabel getrennt, beachten Sie den Biegeradius (besonders bei Glasfaser) und vermeiden Sie zu fest gezogene Kabelbinder, die Leitungen quetschen.
- **Beschriften** Sie beide Enden jedes Kabels sowie jeden Port und halten Sie die Dokumentation (Port-Pläne, Rack-Pläne) aktuell.
- Plenum-zertifizierte Kabel (schwer entflammbar mit geringer Rauchentwicklung) sind vielerorts in Luftführungsbereichen durch Bauvorschriften vorgeschrieben.

### Stromversorgung

| Komponente | Zweck |
|---|---|
| Eigener Stromkreis (Dedicated Circuit) | Verhindert, dass andere Verbraucher die Sicherung der Netzwerktechnik auslösen |
| USV (UPS, unterbrechungsfreie Stromversorgung) | Hält Geräte bei kurzen Ausfällen am Laufen und ermöglicht bei langen ein sauberes Herunterfahren; dimensioniert nach VA/W und Laufzeit |
| PDU (Power Distribution Unit) | Verteilt Strom im Rack; verwaltete PDUs melden Last und können Ausgänge aus der Ferne schalten |
| Redundante Netzteile | Doppelte Netzteile an getrennten PDUs und Stromkreisen überstehen einen Ausfall |
| Generator | Für lange Ausfälle, mit automatischem Transferschalter |
| PoE-Budget | Gesamtleistung, die der Switch an Telefone, APs und Kameras liefern kann |

Berechnen Sie die Last: Addieren Sie die Wattzahl aller Geräte, halten Sie die USV in einem sicheren Auslastungsbereich ihrer Kapazität und prüfen Sie die Laufzeit bei dieser Last.

### Umgebung

Überwachen Sie **Temperatur** und **Luftfeuchtigkeit** mit alarmfähigen Sensoren. Zu hohe Hitze verkürzt die Lebensdauer der Hardware; zu geringe Luftfeuchtigkeit erhöht das Risiko elektrostatischer Entladung; zu hohe Feuchtigkeit führt zu Kondensation. Halten Sie Wasserleitungen fern oder ergänzen Sie Leckage-Sensoren. Räume benötigen für Elektronik geeignete **Brandbekämpfung** (in Serverräumen sind saubere Löschgassysteme üblich; Sprinkler sind oft baurechtlich vorgeschrieben) sowie Rauchmelder.

### Physische Sicherheit

Schließen Sie Räume und Schränke ab, steuern Sie den Zugang über Ausweise und Protokolle, nutzen Sie Kameras wo gerechtfertigt, und lassen Sie in öffentlichen Bereichen niemals Patch-Ports aktiv. Physischer Zugriff auf einen Switch verschafft einem Angreifer einen Konsolenport und einen Weg zur Umgehung von Netzwerkkontrollen.

### Dokumentation für den Raum

Jede Installation benötigt einen kleinen Satz an Unterlagen direkt am Rack und im IT-Wiki: einen **Rack-Belegungsplan (Rack Elevation)** (was in welcher Höheneinheit sitzt), einen **Port-Plan** vom Patchfeld bis zur Wanddose, einen **Stromverteilungsplan** (welches Gerät an welcher PDU, USV und welchem Stromkreis hängt) sowie Kontaktdaten und Leitungs-IDs des Anbieters am Demarc. Wenn nachts jemand gerufen wird, entscheiden diese Unterlagen darüber, ob die Behebung zehn Minuten oder zwei Stunden dauert. Aktualisieren Sie sie im Rahmen jeder Änderung, nicht erst später.

## Physische Installationen auf Kühlung und Stromlast prüfen

Die Empfehlung der Technik für die neue Etage:

1. **Raum**: Umbau eines kleinen Büros zu einem IDF statt der Putzkammer. Es erhält eine abschließbare Tür mit Ausweisleser, einen eigenen 20-A-Stromkreis, eine kleine Split-Klimaanlage sowie einen Temperatur- und Feuchtigkeitssensor, der per E-Mail an das IT-Postfach alarmiert.
2. **Rack**: Ein geschlossener 24U-Schrank mit Front-to-Back-Luftstrom, zwei 48-Port-Patchfeldern, zwei 48-Port-PoE-Switches, horizontalen Kabelführungen zwischen Feldern und Switches sowie Blindabdeckungen in ungenutzten Feldern.
3. **Backbone**: Zwei Fasern OM4-Multimode-Glasfaser zum MDF im darunterliegenden Geschoss (etwa 40 m) mit SFP+-Modulen für 10-Gbit/s-Uplinks.
4. **Strom**: Eine 1500-VA-Line-Interactive-Rack-USV. Lastberechnung:

```
2 x PoE switch (base)          2 x 60 W  = 120 W
PoE devices: 20 phones x 6 W            = 120 W
             6 APs x 15 W               =  90 W
Patch panel lights, sensor               =  10 W
Total                                    ≈ 340 W
UPS 1500 VA / 1000 W -> about 34 % load; vendor chart gives about 25 minutes runtime
```

5. **Dokumentation**: Rack-Belegungsplan, Port-Plan und Beschriftungen (`IDF2-PP1-24` am Patchfeld, identisch an der Wanddose).

Die Partnerin genehmigt den Umbau des Büros, nachdem deutlich wird, dass der Kammer-Plan den Ausfall vom letzten Sommer wiederholt hätte.

Kalkulieren Sie PoE-Leistungsbudgets einschließlich Einschaltspitzen sowie getrennte A/B-Stromversorgungen.

:::predict Warum stehen Server-Racks in Warm-/Kaltgang-Anordnung Vorderseite an Vorderseite?
Gleiche Ansaug- und Abluftseiten verhindern, dass warme Abluft wieder in Nachbargeräte eingesaugt wird.
:::

:::warning Nicht alle Dual-PSU-Switches an einen einzigen USV-Stromkreis hängen
- **Räume ohne Kühlung.** Switches und USV-Akkus fallen bei Hitze vorzeitig aus. Planen Sie Kühlung von Tag eins an.
- **Stromkreise mit anderen Verbrauchern teilen.** Ein Wasserkocher oder Staubsauger löst die Sicherung aus. Verwenden Sie einen eigenen Stromkreis.
- **Die 100-m-Grenze für Kupfer ignorieren.** Zu lange Strecken verursachen Fehler, die wie Softwareprobleme aussehen. Ergänzen Sie einen IDF oder nutzen Sie Glasfaser.
- **Keine Beschriftung.** Jeder Umzug wird zur manuellen Kabelverfolgung. Beschriften Sie beide Enden.
- **Gemischte Luftstromrichtungen.** Back-to-Front-Switches in einem Front-to-Back-Rack blasen heiße Luft in den Ansaugbereich. Gleichen Sie den Luftstrom ab.
- **Netzwerkräume offen stehen lassen.** Physischer Zugriff hebelt die meisten Netzwerksicherheitskontrollen aus.
:::

:::exam-lens Rack-Standards, Kühlung, Strombudgets und Beschriftung prüfen
- Erklären von MDF, IDF, Demarc sowie Backbone- gegenüber Horizontalverkabelung.
- Planen von Racks: Höheneinheiten, Luftstrom, Warm- und Kaltgänge, Kabelmanagement und Beschriftung.
- Auswählen von Stromkomponenten: eigene Stromkreise, USV, PDU, redundante Netzteile, Generatoren, PoE-Budget.
- Erklären von Umgebungskontrollen (Temperatur, Luftfeuchtigkeit, Brandbekämpfung) und physischer Sicherheit.

Wichtige Punkte:

- Der MDF beherbergt zentrale Komponenten; IDFs versorgen Etagen über Backbone-Verbindungen.
- Racks erfordern geplanten Luftstrom, Kabelmanagement und Beschriftungen.
- Eigene Stromkreise, USV, PDUs und redundante Netzteile halten die Stromversorgung stabil.
- Überwachen Sie Temperatur sowie Luftfeuchtigkeit und nutzen Sie eine geeignete Brandbekämpfung.
- Schließen Sie Netzwerkräume ab; physischer Zugriff umgeht logische Kontrollen.
:::
