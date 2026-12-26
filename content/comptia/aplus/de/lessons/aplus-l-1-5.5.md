---
id: aplus-l-1-5.5
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-5.5]
lang: de
title: "Fehlerbehebung bei Mobilgeräte-Hardware: Akkus, Laden, Bildschirme und Anschlüsse"
summary: "Wie Sie schwache Akkulaufzeit, aufgeblähte Akkus, Ladefehler, Überhitzung, gebrochene Bildschirme, nicht reagierende Touchscreens, Flüssigkeitsschäden und Anschlussprobleme an Smartphones, Tablets und Laptops diagnostizieren."
origin: ai-draft
sources:
  - url: https://www.usb.org/usb-charger-pd
    title: "USB Charger (USB Power Delivery), USB-IF"
    checked: 2026-11-24
    expect: ["power delivery"]
  - url: https://support.apple.com/guide/iphone/welcome/ios
    title: "iPhone User Guide (Apple Support)"
    checked: 2026-11-24
    expect: ["iphone"]
  - url: https://csrc.nist.gov/pubs/sp/800/124/r2/final
    title: "NIST SP 800-124 Rev. 2 Guidelines for Managing the Security of Mobile Devices"
    checked: 2026-11-24
    expect: ["mobile devices"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Ein Außendienstunternehmen stattet 60 Techniker mit Tablets und robusten Smartphones aus. Diese Woche erfasst der Helpdesk: ein Tablet, dessen Gehäuse sich nicht mehr schließen lässt, weil die Rückseite sich wölbt, zwei Smartphones, die nur laden, wenn das Kabel in einem bestimmten Winkel gehalten wird, einen Laptop, der auf dem Schoß des Benutzers sehr heiß wird und sich abschaltet, ein Smartphone mit gesprungenem Bildschirm, das Geisterberührungen registriert, und ein Smartphone, das in eine Pfütze gefallen ist. Hardwarefehler bei Mobilgeräten verbinden Sicherheitsrisiken, Datenrisiken und Garantiebedingungen; daher kommt es auf die richtige Reihenfolge der Maßnahmen an.
:::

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

### Zuerst nach Sicherheit priorisieren, dann die Ursache eingrenzen

Behandeln Sie nicht jedes Ticket zu Mobilgeräten wie eine gewöhnliche Fehlersuche. Ein aufgeblähter Akku ändert die Priorität: Beenden Sie Laden und Nutzung, üben Sie keinen Druck auf das Gehäuse aus und befolgen Sie die Handhabungs- und Herstellervorgaben der Organisation. Stellen Sie ein Ersatzgerät bereit, damit die Technikerin weiterarbeiten kann, ohne das verdächtige Gerät eingeschaltet zu lassen. Dokumentieren Sie den sichtbaren Zustand und die ergriffenen Maßnahmen. Laden Sie einen aufgeblähten Akku nicht erneut, um zu prüfen, ob er noch funktioniert.

Halten Sie Tests bei gewöhnlichen Ladefehlern kontrolliert. Prüfen Sie den Anschluss bei ausgeschaltetem Gerät und testen Sie anschließend ein bekannt funktionierendes Kabel und ein geeignetes Netzteil. Fällt ein Kabel an mehreren Geräten aus, während ein anderes funktioniert, ist wahrscheinlich das Kabel die gemeinsame Ursache. Funktionieren bekannte Zubehörteile an einem einzelnen Smartphone nicht und ist der Anschluss sichtbar beschädigt, muss der Anschluss oder die Ladeschaltung gewartet werden.

:::predict Laut Außendienstticket lädt ein Smartphone mit dem Ersatzkabel normal. Das Kabel des Benutzers versagt an diesem und an einem zweiten kompatiblen Smartphone. Welches Teil sollte zuerst ersetzt werden, und was zeigt dieser Test?
Ersetzen Sie zuerst das Kabel des Benutzers. Dasselbe Kabel versagt an zwei Geräten, während das Ersatzkabel am gemeldeten Smartphone funktioniert. Dieser Vergleich weist eher auf das gemeinsame Zubehörteil als auf den Anschluss des Smartphones hin. Testen Sie das ursprüngliche Smartphone mit dem Ersatzkabel erneut und halten Sie fest, ob der Ladevorgang ohne Biegen oder Festhalten des Steckers stabil bleibt.
:::

Bildschirmprobleme müssen separat eingegrenzt werden. Begannen Touch-Probleme nach einem Sturz und ist das Glas gesprungen, sprechen Geisterberührungen oder tote Bereiche für eine Reparatur von Display und Digitizer. Ist der Bildschirm äußerlich intakt, starten Sie das Gerät neu, entfernen Sie eine möglicherweise störende Schutzfolie, reinigen Sie die Oberfläche und prüfen Sie Softwareupdates, bevor Sie ein Panel bestellen. Vergleichen Sie bei einem Laptop mit hitzebedingter Abschaltung den Bericht des Benutzers mit dem Zustand der Lüftungsöffnungen und der Arbeitslast. Eine blockierte Öffnung und Staub sprechen für ein Kühlungsproblem. Ein Akkubericht mit verringerter Kapazität ist ein separater Hinweis darauf, dass auch der Akku ersetzt werden muss.

Bei Flüssigkeitsschäden ist Zurückhaltung wichtig. Schalten Sie das Gerät aus und schließen Sie kein Ladegerät an, solange noch Feuchtigkeit vorhanden sein könnte. Dokumentieren Sie den Kontakt mit Flüssigkeit und den sichtbaren Zustand und befolgen Sie die Reparaturhinweise des Herstellers. Prüfen Sie vor Reparatur oder Austausch den Status der verwalteten Sicherung. Prüfen Sie nach dem Service die ursprüngliche Aufgabe, etwa Laden ohne Abwinkeln des Kabels oder Touch-Eingaben über den gesamten Bildschirm.

```oca-lab
{
  "id": "aplus-l-1-5-5-mobile-charge-triage",
  "type": "branch",
  "title": "Ladebeschwerde bei einem Mobilgerät eingrenzen",
  "prompt": "Wählen Sie anhand der Vergleichsnachweise die nächste Reparaturmaßnahme.",
  "trademark": "Originalübung zur Fehlersuche. USB-C ist eine Marke des USB Implementers Forum. OpenCert Academy ist unabhängig vom USB-IF.",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "Ein Smartphone lädt mit dem Ersatzkabel. Das Kabel des Benutzers versagt an diesem und an einem zweiten kompatiblen Smartphone.",
      "choices": [
        {
          "label": "Das Kabel des Benutzers ersetzen und den Smartphone-Test wiederholen.",
          "verdict": "best",
          "outcome": "Ein gemeinsames Zubehörteil ist eingegrenzt.",
          "explain": "Das Ersatzkabel funktioniert am gemeldeten Smartphone, während das Kabel des Benutzers an mehreren Geräten versagt. Wiederholen Sie den Test nach dem Austausch."
        },
        {
          "label": "Sofort ein Ersatz-Smartphone bestellen.",
          "verdict": "avoid",
          "outcome": "Der Fehler kann beim Kabel bleiben.",
          "explain": "Das Smartphone wurde mit dem Ersatzkabel geladen. Der geräteübergreifende Vergleich weist zuerst auf das gemeinsame Zubehörteil hin."
        }
      ]
    }
  }
}
```

:::warning Häufige Fehler
- **Einen aufgeblähten Akku laden oder zusammendrücken.** Stellen Sie die Nutzung ein und isolieren Sie das Gerät.
- **Metallwerkzeuge in Ladeanschlüssen verwenden.** Sie können Kontakte kurzschließen.
- **Nasse Geräte mit Hitze trocknen.** Das kann Bauteile und Dichtungen beschädigen.
- **Einen Akku tauschen, wenn eine App der Verbraucher ist.** Prüfen Sie zuerst den Akkuverbrauch je App.
- **Geräte ohne Sicherung zur Reparatur senden** oder ohne Aktivierungssperren zu entfernen, wo erforderlich.
:::

:::exam-lens Prüfungsschwerpunkt
- Beheben Sie schwache Akkugesundheit, aufgeblähte Akkus, Ladefehler und Überhitzung.
- Diagnostizieren Sie gebrochene Bildschirme, nicht reagierende Touchscreens und Digitizer-Probleme.
- Gehen Sie sicher mit Flüssigkeits- und physischen Schäden um.
- Erkennen Sie Fehler an Anschlüssen, Tasten, Lautsprechern, Kamera und GPS.
:::

## Zusammenfassung

- Aufgeblähte Akkus sind ein Brandrisiko: ausschalten, isolieren, ersetzen.
- Ladeprobleme entstehen oft durch Flusen, Kabel oder zu schwache Netzteile.
- Überhitzung entsteht durch blockierte Lüftungsschlitze, Staub, hohe Last und alte Akkus.
- Flüssigkeitsschaden: ausschalten, trocknen, nicht laden, Indikatoren prüfen.
- Sichern Sie Daten und notieren Sie Kennungen, bevor Sie Geräte zur Reparatur einsenden.
