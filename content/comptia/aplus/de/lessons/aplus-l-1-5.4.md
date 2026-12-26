---
id: aplus-l-1-5.4
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-5.4]
lang: de
title: "Fehlerbehebung bei Grafik-, Projektor- und Anzeigeproblemen"
summary: "Wie Sie fehlendes Bild, falsche Auflösung, Flimmern, tote Pixel, Einbrennen, Farbprobleme, Projektorabschaltungen und Multi-Monitor-Probleme von Kabeln und Eingängen bis zu Treibern und Hardware beheben."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/troubleshoot/windows-client/performance/stop-error-or-blue-screen-error-troubleshooting
    title: "Advanced troubleshooting for stop or blue screen errors (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["stop error"]
  - url: https://www.usb.org/usb4
    title: "USB4 (USB-IF)"
    checked: 2026-11-24
    expect: ["usb4"]
  - url: https://www.comptia.org/en-us/certifications/a/core-1-v15/
    title: "CompTIA A+ Core 1 (V15) exam page"
    checked: 2026-11-24
    expect: ["220-1201"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Ein Konferenzzentrum hat einen schlechten Montag. Der Projektor im Hauptsaal schaltet sich nach zwanzig Minuten von selbst aus. Im Sitzungssaal zeigt der Laptop eines Gastredners auf dem Wandbildschirm „Kein Signal“. Der Monitor am Empfang flimmert am unteren Rand und hat einen hellen Punkt, der sich nie verändert. Und der zweite Monitor einer Designerin hängt bei einer unscharfen Auflösung fest. Anzeigeprobleme sind sofort sichtbar und dringend, und die meisten haben einfache Ursachen, wenn Sie sie der Reihe nach prüfen.
:::

## Was Sie wissen müssen

### Zuerst die einfachen Dinge prüfen

Viele Anzeigetickets lassen sich durch folgende Prüfungen lösen:

- Stromversorgung des Displays und dessen Betriebsanzeige.
- Die gewählte **Eingangsquelle** (HDMI 1, HDMI 2, DisplayPort, USB-C).
- Fester Sitz der Kabel an beiden Enden sowie Test mit einem bekanntermaßen funktionierenden Kabel.
- Helligkeit auf null heruntergedreht oder die Anzeigetaste des Laptops (Win + P unter Windows) auf „Nur PC-Bildschirm“ gestellt.

### Kein Bild

| Situation | Zu prüfen |
|---|---|
| Monitor hat keine Betriebsanzeige | Netzkabel, Steckdose, Ein-/Ausschalter am Monitor |
| Betriebsanzeige leuchtet, „Kein Signal“ | Eingangsquelle, Kabel, Adapter, Laptop-Anzeigemodus (Win + P) |
| Bild nur auf dem Laptop-Bildschirm | Projektionsmodus, Unterstützung durch Dock oder Adapter, GPU-Treiber |
| Schwarzer Bildschirm nach Windows-Logo | Grafiktreiber; im abgesicherten Modus starten und Treiber zurücksetzen |
| Schwaches Bild mit Taschenlampe sichtbar | Ausfall der Hintergrundbeleuchtung oder des Inverters (LCD) |

### Bildqualitätsprobleme

- **Falsche oder unscharfe Auflösung**: Stellen Sie in den Einstellungen die **native Auflösung** des Displays ein; aktualisieren Sie den Grafiktreiber; prüfen Sie, ob der Adapter die Auflösung unterstützt.
- **Flimmern**: Loses Kabel, falsche Bildwiederholfrequenz, ausfallende Hintergrundbeleuchtung oder ein beschädigtes Laptop-Displaykabel, das beim Bewegen des Deckels flimmert.
- **Tote Pixel** (dauerhaft schwarz) und **hängende Pixel (Stuck Pixels)** (dauerhaft eine Farbe): Hardwaredefekte; prüfen Sie die Pixelrichtlinie des Herstellers für einen Garantieaustausch.
- **Einbrennen (Burn-in)** (OLED) und **Nachleuchten (Image Persistence)**: Statische Inhalte hinterlassen ein Geisterbild; nutzen Sie Bildschirmschoner, automatisches Ausblenden der Taskleiste und Funktionen zur Pixelaktualisierung.
- **Falsche Farben** oder Farbstich: Kabel- oder Steckerbeschädigung, Farbprofil, Nachtmodus oder ein defektes Panel.
- **Verzerrte Geometrie** oder **unscharfes Bild** bei Projektoren: Trapezkorrektur (Keystone) und Fokuseinstellungen.
- **Fehlender Ton über HDMI**: Wählen Sie in den Soundeinstellungen das richtige Wiedergabegerät aus.

### Projektoren

Projektoren verwenden eine Lampe oder eine Laser-/LED-Lichtquelle. Lampenbasierte Projektoren **schalten bei Überhitzung ab**, meist wegen verstopfter Luftfilter, blockierter Lüftungsschlitze oder eines defekten Lüfters. Lampen haben zudem eine Nennlebensdauer; ein dunkles Bild oder die Meldung „Lampe ersetzen“ bedeutet, dass ein Wechsel fällig ist. Lassen Sie den Projektor abkühlen, bevor Sie die Lampe berühren, und setzen Sie nach dem Tausch den Lampenzähler zurück.

### Multi-Monitor-Probleme

Fehlt ein zweiter Monitor oder wird er falsch dargestellt, prüfen Sie **Einstellungen > System > Anzeige**: Klicken Sie auf **Erkennen**, ordnen Sie die Bildschirme entsprechend dem physischen Aufbau an und wählen Sie „Diese Anzeigen erweitern“. GPU und Dock müssen die Anzahl der Displays sowie die Auflösung unterstützen. Ältere Adapter und DisplayLink-Docks benötigen Treiber.

### Treiber

Probleme mit Grafiktreibern verursachen schwarze Bildschirme, Bildfehler, niedrige Auflösung und Abstürze. Aktualisieren Sie über den GPU- oder PC-Hersteller. Verursacht ein neuer Treiber Probleme, nutzen Sie **Geräte-Manager > Grafikkarten > Eigenschaften > Treiber > Vorheriger Treiber** oder starten Sie im **abgesicherten Modus**, der einen grundlegenden Anzeigetreiber lädt.

### Besonderheiten bei Laptops

Testen Sie Laptops zuerst mit einem externen Monitor. Funktioniert der externe Monitor, der eingebaute Bildschirm jedoch nicht, liegt der Fehler im Deckel: Panel, Displaykabel oder Hintergrundbeleuchtung. Ein Flimmern, das sich beim Bewegen des Deckels ändert, deutet meist auf ein verschlissenes Displaykabel im Scharnierbereich hin. Fallen beide Bildschirme aus, prüfen Sie GPU, Grafiktreiber oder Mainboard.

## So funktioniert es in der Praxis

**Projektor schaltet sich ab.**

```text
- Projektormenü zeigt 2.900 von 3.000 Lampenstunden und eine „Temperatur“-Warnung
- Luftfilter mit Staub verstopft; Deckenhalterung blockiert den Abluftauslass
- Filter reinigen, Halterung leicht versetzen, um den Auslass freizumachen; Lampe bestellen
- Nach dem Austausch: Lampenzähler zurücksetzen; 60 Minuten lang testen
```

**„Kein Signal“ vom Laptop des Redners.**

```text
- Wandbildschirm steht auf HDMI 2; Kabel im Sitzungssaal steckt an HDMI 1 -> Eingang umschalten
- Weiterhin kein Bild: Win + P drücken -> „Duplizieren“
- Laptop hat nur USB-C; der Raumadapter ist nur zum Laden -> USB-C-auf-HDMI-Adapter des Raums nutzen
```

**Monitor am Empfang.** Der helle Punkt ist ein hängender Pixel und das Flimmern am unteren Rand bleibt auch nach dem Kabelwechsel bestehen. Der Monitor befindet sich in der Garantie: Notieren Sie die Seriennummer und fordern Sie einen Austausch an.

**Unscharfer Zweitmonitor der Designerin.**

```text
- Einstellungen > Anzeige zeigt 1920 x 1080 auf einem 3840 x 2160 Monitor
- Adapter ist HDMI 1.4 (maximal 4K bei 30 Hz oder 1080p bei 60 Hz)
- Durch ein DisplayPort-Kabel ersetzen; 3840 x 2160 bei 60 Hz und 150 Prozent Skalierung einstellen
```

### Das Symptommuster richtig deuten

Prüfen Sie, ob das Problem bereits in den Firmware-Setup-Bildschirmen vor dem Laden von Windows auftritt. Ist auch die Firmware-Anzeige fehlerhaft (kein Bild, Artefakte, falsche Farben), liegt ein Hardwarefehler vor: Kabel, Display, GPU oder Mainboard. Sieht der Firmware-Bildschirm sauber aus und treten die Probleme erst in Windows auf, verdächtigen Sie Treiber oder Anzeigeeinstellungen. Diese eine Prüfung teilt die meisten Anzeigetickets sofort in zwei Hälften und zeigt Ihnen, ob Sie zum Kabel oder zum Geräte-Manager greifen sollten.

Halten Sie in Besprechungsräumen ein kleines Anzeige-Kit bereit (HDMI- und USB-C-Adapter, ein Ersatz-HDMI-Kabel sowie eine kurze gedruckte Anleitung für Win + P und die Eingangswahl). Das verhindert viele dringende Anrufe kurz vor Präsentationsbeginn und ermöglicht es Gästen, die häufigsten Probleme selbst zu lösen.

Prüfen Sie das Kit wöchentlich und ersetzen Sie fehlende Teile.

### Das Signal vom Ausgang bis zum Bildschirm verfolgen

Verfolgen Sie den Bildpfad der Reihe nach: Videoausgang des Computers, Adapter oder Dock, Kabel, ausgewählter Displayeingang und schließlich Panel. Meldet ein Bildschirm „Kein Signal“, bedeutet das, dass am gewählten Eingang kein nutzbares Signal ankommt. Es zeigt nicht, welche Verbindung ausgefallen ist. Prüfen Sie, ob der Laptop wach ist und auf Duplizieren oder Erweitern eingestellt wurde. Kontrollieren Sie danach den Displayeingang und stecken Sie beide Kabelenden neu ein. Tauschen Sie jeweils nur ein bekannt funktionierendes Kabel oder einen Adapter zum Test. Funktioniert der externe Bildschirm über eine direkte Verbindung, aber nicht über das Dock, prüfen Sie den Dock-Pfad und die unterstützten Ausgänge.

Auflösung und Bildwiederholfrequenz müssen zusammen mit dem Verbindungspfad betrachtet werden. Ein Bildschirm kann unscharf wirken, weil das Betriebssystem eine niedrigere Auflösung gewählt hat oder ein Adapter den gewünschten Modus nicht übertragen kann. Für ein scharfes Bild ist die native Auflösung des Monitors das passende Ziel; außerdem muss eine unterstützte Bildwiederholfrequenz eingestellt sein. Fehlt der gewünschte Modus, prüfen Sie die Fähigkeiten von Adapter und Dock, bevor Sie das Panel für defekt erklären. Skalierung kann Text lesbarer machen, ohne die Panelauflösung zu senken.

:::predict Der Laptop des Gastredners funktioniert bei direktem Anschluss am Wandbildschirm, aber nicht über das Raum-Dock. Eingang und Kabel des Wandbildschirms bleiben gleich. Was sollte die Technikerin als Nächstes eingrenzen?
Prüfen Sie den Dock-Pfad samt Verbindung und unterstütztem Videoausgang mit einem bekannten, kompatiblen Adapter oder einer direkten Verbindung. Der erfolgreiche Direktanschluss macht einen Paneldefekt weniger wahrscheinlich. Er beweist für sich genommen nicht, dass das Dock defekt ist. Ändern Sie ein Element und wiederholen Sie den Test mit demselben Anzeigemodus, bevor Sie das Dock ersetzen.
:::

Sammeln Sie bei Projektoren Nachweise, bevor Sie eine Lampe bestellen. Eine Temperaturwarnung zusammen mit einem verstopften Filter weist auf ein Problem mit der Luftzufuhr hin. Eine Warnung zur Lampenlebensdauer und ein dunkles Bild sprechen für die Lampe. Prüfen Sie nach Reinigung oder Austausch über denselben Zeitraum, nach dem zuvor die Abschaltung auftrat.

:::warning Häufige Fehler
- **Hardware tauschen, bevor Eingangsquelle und Win + P geprüft wurden.**
- **Displays unterhalb ihrer nativen Auflösung betreiben.** Text wirkt unscharf.
- **Eine heiße Projektorlampe berühren.** Lassen Sie sie abkühlen; Lampen können zudem zersplittern.
- **Projektorfilter ignorieren.** Staub führt zu Überhitzung und verkürzt die Lampenlebensdauer.
- **Einen Treiber ohne Rückfallplan aktualisieren.** Wissen Sie, wie Sie zum vorherigen Treiber zurückkehren oder den abgesicherten Modus nutzen.
:::

:::exam-lens Prüfungsschwerpunkt
- Beheben Sie fehlendes Bild, zu dunkles Bild, Flimmern, falsche Auflösung, tote und hängende Pixel, Einbrennen und Farbprobleme.
- Lösen Sie Überhitzung, Lampen- sowie Fokus- und Keystone-Probleme bei Projektoren.
- Konfigurieren Sie mehrere Bildschirme und wählen Sie die richtige Eingangsquelle.
- Aktualisieren Sie Grafiktreiber, setzen Sie sie zurück und nutzen Sie den abgesicherten Modus.
:::

## Zusammenfassung

- Prüfen Sie zuerst Strom, Eingangsquelle, Kabel und Win + P.
- Nutzen Sie die native Auflösung und unterstützte Bildwiederholfrequenzen.
- Tote Pixel, anhaltendes Flimmern und defekte Hintergrundbeleuchtungen bedeuten meist einen Hardwaretausch.
- Projektoren überhitzen bei verschmutzten Filtern; setzen Sie Lampenzähler nach dem Wechsel zurück.
- Firmware-Bildschirmtest: Hardwarefehler, wenn es dort schon falsch ist; Softwarefehler, wenn es erst in Windows auftritt.
