---
id: aplus-l-1-5.5
exam: aplus
lang: de
title: "Fehlerbehebung bei Mobilgeräte-Hardware: Akkus, Laden, Bildschirme und Anschlüsse"
summary: "Wie Sie schwache Akkulaufzeit, aufgeblähte Akkus, Ladefehler, Überhitzung, gebrochene Bildschirme, nicht reagierende Touchscreens, Flüssigkeitsschäden und Anschlussprobleme an Smartphones, Tablets und Laptops diagnostizieren."
---

## Szenario

Ein Außendienstunternehmen stattet 60 Techniker mit Tablets und robusten Smartphones aus. Diese Woche erfasst der Helpdesk: ein Tablet, dessen Gehäuse sich nicht mehr schließen lässt, weil die Rückseite sich wölbt, zwei Smartphones, die nur laden, wenn das Kabel in einem bestimmten Winkel gehalten wird, einen Laptop, der auf dem Schoß des Benutzers sehr heiß wird und sich abschaltet, ein Smartphone mit gesprungenem Bildschirm, das Geisterberührungen registriert, und ein Smartphone, das in eine Pfütze gefallen ist. Hardwarefehler bei Mobilgeräten verbinden Sicherheitsrisiken, Datenrisiken und Garantiebedingungen; daher kommt es auf die richtige Reihenfolge der Maßnahmen an.

## Was Sie wissen müssen

### Akkus

Lithium-Ionen-Akkus verschleißen durch Ladezyklen und Hitze. Symptome:

- **Schwache Akkulaufzeit**: Prüfen Sie den Batteriezustand in den Einstellungen (iPhone: Einstellungen > Batterie > Batteriezustand; Windows-Laptops: `powercfg /batteryreport`). Prüfen Sie außerdem stromintensive Apps, hohe Bildschirmhelligkeit und schwachen Empfang, der das Funkmodul stärker beansprucht.
- **Aufgeblähter Akku**: Ein gewölbtes Gehäuse, ein angehobener Bildschirm oder ein hochgedrücktes Touchpad. Dies ist ein Brandrisiko. Schalten Sie das Gerät aus, laden Sie es nicht, drücken oder durchstechen Sie den Akku nicht und lagern Sie es in einem feuerfesten Behälter, bis ein geschulter Techniker den Akku ersetzt oder der Hersteller das Gerät zurücknimmt.
- **Plötzliche Abschaltungen bei einer Restladung** von 20 bis 30 Prozent: verschlissener Akku.

### Ladeprobleme

| Symptom | Wahrscheinliche Ursache |
|---|---|
| Lädt nur in einem bestimmten Winkel | Flusen im Anschluss, abgenutztes Kabel oder beschädigte Buchse |
| Lädt sehr langsam | Schwaches Netzteil, USB-C PD nicht ausgehandelt, beschädigtes Kabel |
| „Zubehör wird nicht unterstützt“ | Nicht zertifiziertes oder beschädigtes Kabel |
| Laptop „Netzbetrieb, wird nicht geladen“ | Netzteilleistung zu gering, Ladeschwelle gesetzt, Akkudefekt |
| Überhaupt keine Ladung | Netzteil, Kabel, Anschluss, Akku oder Platine |

Untersuchen Sie den Anschluss mit einer Taschenlampe. Flusen aus Hosentaschen sind eine sehr häufige Ursache; entfernen Sie sie vorsichtig mit einem nichtmetallischen Werkzeug bei ausgeschaltetem Gerät. Testen Sie mit einem bekanntermaßen funktionierenden, zertifizierten Kabel und Netzteil. USB-C-Laptops benötigen ein USB-PD-Netzteil mit ausreichender Leistung.

### Überhitzung

Ursachen sind blockierte Lüftungsschlitze (Laptops auf Betten und dem Schoß), Staub in Lüftern, rechenintensive Apps, Laden beim Spielen, direkte Sonneneinstrahlung und defekte Akkus. Smartphones zeigen Temperaturwarnungen und deaktivieren möglicherweise das Laden oder den Kamerablitz, bis sie abkühlen. Reinigen Sie bei Laptops Lüftungsschlitze und Lüfter und betreiben Sie sie auf harten Oberflächen.

### Bildschirme und Touch-Bedienung

- **Gesprungene Bildschirme** mit Geisterberührungen oder ohne Touch-Reaktion erfordern den Austausch des Digitizers oder des gesamten Displays.
- **Nicht reagierender Touchscreen** ohne Beschädigung: neu starten, Schutzfolie entfernen, Bildschirm reinigen, Betriebssystem aktualisieren und unter Windows die Touch-Kalibrierung ausführen.
- **Dunkles Display**: Einstellungen für Helligkeit und automatische Helligkeit, Energiesparmodus oder Ausfall der Hintergrundbeleuchtung.

### Flüssigkeits- und physische Schäden

Bei Kontakt mit Flüssigkeiten: sofort ausschalten, nicht laden, Hülle, SIM-Schublade und eventuelle herausnehmbare Akkus entfernen und das Gerät trocknen lassen. Viele Geräte besitzen **Flüssigkeitsindikatoren**, die sich verfärben, was Auswirkungen auf Garantieentscheidungen hat. Schutzarten gegen Wasser (IP-Schutzarten wie IP67/IP68) gelten nur für begrenzte Einwirkung und lassen mit der Zeit sowie nach Stürzen nach.

### Weitere Hardwaresymptome

- **Defekte Tasten** oder eine klemmende Lautstärketaste: oft durch Reinigung zu beheben; sonst Austausch im Rahmen der Garantie.
- **Kein Ton** aus den Lautsprechern: Prüfen Sie, ob das Gerät mit einem Bluetooth-Headset verbunden ist und ob das Lautsprechergitter sauber ist.
- **Kamera funktioniert nicht**: Zuerst Berechtigungen prüfen, dann die Hardware.
- **GPS ungenau**: Einstellungen der Ortungsdienste, schlechte Sicht zum Himmel oder Hardware.
- **Physisch beschädigte Anschlüsse** nach Stürzen: Austausch oder Reparaturservice.

### Softwareursachen, die wie Hardware wirken

Mehrere „Hardware“-Beschwerden haben Softwareursachen. Ein Smartphone, das seinen Akku über Nacht entlädt, hat möglicherweise eine App, die in der Synchronisierung festhängt, ein schwaches Mobilfunksignal oder dauerhaft aktive Ortungsdienste. Ein Gerät, das nach einem Update heiß wird, indiziert eventuell einen Tag lang Dateien neu. Prüfen Sie den Akkuverbrauch je App, starten Sie das Gerät neu und installieren Sie ausstehende Updates, bevor Sie Ersatzteile bestellen.

## So funktioniert es in der Praxis

Bearbeiten Sie die Tickets der Woche nach Risiko geordnet:

```text
1. Aufgeblähter Tablet-Akku (Sicherheit zuerst)
   - Ausschalten, nicht laden, in feuerfesten Behälter legen, kennzeichnen
   - Garantiefall anlegen; Ersatztablet ausgeben; das alte Gerät per MDM aus der Ferne löschen,
     sobald es ersetzt wurde
2. Smartphone in einer Pfütze
   - Ausschalten, Hülle und SIM entfernen, mit dem Anschluss nach unten trocknen; kein Reis, kein Heißluftföhn
   - Flüssigkeitsindikator prüfen; im Ticket dokumentieren; nach 24 bis 48 Stunden testen
3. Heißer Laptop schaltet sich ab
   - Lüftungsschlitze voller Staub; Lüfter und Schlitze reinigen; Akku-Bericht zeigt 45 Prozent Kapazität
   - Akku tauschen; Nutzung auf einer harten Oberfläche empfehlen
4. Smartphones laden nur in einem Winkel
   - Flusen in den USB-C-Anschlüssen; mit Kunststoffwerkzeug reinigen; mit zertifiziertem Kabel testen -> behoben
5. Gesprungener Smartphone-Bildschirm mit Geisterberührungen
   - Über die MDM-verwaltete Cloud-Sicherung sichern; zum Displaytausch einsenden
```

Bevor ein Gerät zur Reparatur geht, bestätigen Sie eine Sicherung, entfernen Sie es aus allen Konten, die eine Reaktivierung sperren, falls der Hersteller dies verlangt, und notieren Sie Seriennummer und IMEI im Ticket.

### Einen Prozess für Ersatzgeräte und Reparaturen aufbauen

Ein Unternehmen mit vielen Mobilgeräten profitiert von einem einfachen Prozess: einem Pool an Ersatzgeräten, die bereits im MDM registriert sind, einer Standardversandbox für Reparaturen und einer Checkliste für den Tausch (sichern, bei BYOD von privaten Konten abmelden, löschen, versenden, erfassen). Verfolgen Sie Reparaturzahlen nach Modell. Treten bei einem Modell häufig Anschluss- oder Akkufehler auf, stützen diese Daten beim nächsten Gerätewechsel eine andere Modellwahl oder eine andere Schutzhülle für den Außendienst.

Halten Sie das Ergebnis jeder Reparatur im Anlagenverzeichnis des Geräts fest, einschließlich der Akkugesundheit in Prozent oder des getauschten Teils, damit Trends in der Flotte sichtbar werden.

## Häufige Fehler

- **Einen aufgeblähten Akku laden oder zusammendrücken.** Stellen Sie die Nutzung ein und isolieren Sie das Gerät.
- **Metallwerkzeuge in Ladeanschlüssen verwenden.** Sie können Kontakte kurzschließen.
- **Nasse Geräte mit Hitze trocknen.** Das kann Bauteile und Dichtungen beschädigen.
- **Einen Akku tauschen, wenn eine App der Verbraucher ist.** Prüfen Sie zuerst den Akkuverbrauch je App.
- **Geräte ohne Sicherung zur Reparatur senden** oder ohne Aktivierungssperren zu entfernen, wo erforderlich.

## Prüfungsschwerpunkt

- Beheben Sie schwache Akkugesundheit, aufgeblähte Akkus, Ladefehler und Überhitzung.
- Diagnostizieren Sie gebrochene Bildschirme, nicht reagierende Touchscreens und Digitizer-Probleme.
- Gehen Sie sicher mit Flüssigkeits- und physischen Schäden um.
- Erkennen Sie Fehler an Anschlüssen, Tasten, Lautsprechern, Kamera und GPS.

## Zusammenfassung

- Aufgeblähte Akkus sind ein Brandrisiko: ausschalten, isolieren, ersetzen.
- Ladeprobleme entstehen oft durch Flusen, Kabel oder zu schwache Netzteile.
- Überhitzung entsteht durch blockierte Lüftungsschlitze, Staub, hohe Last und alte Akkus.
- Flüssigkeitsschaden: ausschalten, trocknen, nicht laden, Indikatoren prüfen.
- Sichern Sie Daten und notieren Sie Kennungen, bevor Sie Geräte zur Reparatur einsenden.
