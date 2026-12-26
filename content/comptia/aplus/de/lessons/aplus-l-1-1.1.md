---
id: aplus-l-1-1.1
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-1.1]
lang: de
title: "Laptop-Hardware: Komponenten sicher austauschen und aufrüsten"
summary: "So tauschen Sie Akkus, Arbeitsspeicher, Speicherlaufwerke, Tastaturen und WLAN-Karten in Laptops aus, planen die Arbeit und erkennen, welche Teile bei modernen, dünnen Geräten vor Ort ersetzt werden können."
origin: ai-draft
sources:
  - url: https://www.comptia.org/en-us/certifications/a/core-1-v15/
    title: "CompTIA A+ Core 1 (V15) exam page"
    checked: 2026-11-24
    expect: ["220-1201"]
  - url: https://learn.microsoft.com/en-us/windows/whats-new/windows-11-requirements
    title: "Windows 11 requirements (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["windows 11"]
  - url: https://learn.microsoft.com/en-us/windows-hardware/design/device-experiences/powercfg-command-line-options
    title: "Powercfg command-line options (Microsoft Learn)"
    checked: 2026-12-26
    expect: ["batteryreport"]
  - url: https://www.usb.org/usb-charger-pd
    title: "USB Charger (USB Power Delivery), USB-IF"
    checked: 2026-11-24
    expect: ["power delivery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Ein Ticket aus dem Vertrieb geht ein: „Der Laptop ist langsam und der Akku hält nur 40 Minuten.“ Das Gerät ist ein drei Jahre alter 14-Zoll-Business-Laptop mit 8 GB RAM und einem NVMe-Laufwerk mit 256 GB, das zu 95 Prozent gefüllt ist. Die Führungskraft möchte das Problem bis Freitag vor einer Fachmesse beheben lassen und fragt, ob Sie das Gerät einfach aufrüsten können, statt ein neues zu bestellen. Sie müssen entscheiden, welche Teile sich austauschen lassen, in welcher Reihenfolge Sie vorgehen und was Sie vor dem Öffnen des Gehäuses prüfen.
:::

## Was Sie wissen müssen

### Planen Sie, bevor Sie das Gehäuse öffnen

Laptops sind dicht gebaut und lassen sich leicht beschädigen. Prüfen Sie vor jeder Reparatur das genaue Modell und suchen Sie im Servicehandbuch des Herstellers nach. Darin steht, welche Teile vom Kunden ausgetauscht werden dürfen (Customer Replaceable Units, CRUs), für welche ein Techniker benötigt wird (Field Replaceable Units, FRUs) und welche auf der Platine verlötet sind. Bei vielen dünnen Laptops sind der Arbeitsspeicher verlötet und der Akku an der Handballenauflage verklebt. Dann kann es richtig sein, nur das Laufwerk auszutauschen. Notieren Sie die Seriennummer und den Garantiestatus: Das Öffnen eines Geräts kann manche Garantien ungültig machen. Der Hersteller tauscht einen abgenutzten Akku möglicherweise kostenlos aus.

Sichern Sie zuerst die Daten des Benutzers, auch wenn Sie nur den Arbeitsspeicher aufrüsten. Ein abgerutschter Schraubendreher kann das Laufwerk oder die Platine beschädigen.

### Elektrostatische Entladung und Stromversorgung

Statische Aufladung Ihres Körpers kann Bauteile zerstören, ohne dass ein sichtbarer Funke entsteht. Tragen Sie ein Antistatik-Armband, das mit einem Erdungspunkt verbunden ist, arbeiten Sie auf einer Antistatikmatte und lassen Sie Teile bis zum Einbau in ihren Antistatikbeuteln. Fahren Sie den Laptop vollständig herunter, statt ihn nur in den Ruhezustand zu versetzen, ziehen Sie das Netzteil ab und trennen Sie, sofern das Handbuch es vorgibt, den internen Akkuanschluss, bevor Sie die Platine berühren. Bei einigen Modellen gibt es dafür im Firmware-Setup eine Option zum Trennen des Akkus.

### Akkus

Laptop-Akkus sind Lithium-Ionen-Akkus. Ihre Kapazität nimmt mit den Ladezyklen ab. Anzeichen für Verschleiß sind eine kurze Laufzeit, ein plötzliches Abschalten bei 20 bis 30 Prozent Ladung und ein aufgeblähter Akku, der das Touchpad oder die Bodenabdeckung anhebt. Ein aufgeblähter Akku ist ein Sicherheitsrisiko: Nehmen Sie das Gerät außer Betrieb und laden, durchstechen oder verbiegen Sie den Akku nicht. Befolgen Sie für Isolierung und Entsorgung die Anweisungen des Herstellers und die örtlichen Vorgaben für den Umgang mit gefährlichen Batterien. Verwenden Sie immer das Ersatzteil des Herstellers, denn Akkuspannung, Anschluss und Firmware-Kommunikation unterscheiden sich je nach Modell.

Viele aktuelle Laptops werden über USB-C mit **USB Power Delivery (USB PD)** geladen. Ladegerät und Laptop handeln Spannung und Stromstärke miteinander aus. Ein Ladegerät für Mobiltelefone mit geringer Leistung kann den Laptop zwar eingeschaltet halten, ihn unter Last aber nicht laden. Benutzer melden das dann als „Akku wird nicht geladen“.

### Arbeitsspeicher

Laptop-Arbeitsspeicher verwendet den kleinen **SODIMM**-Formfaktor. Bei neueren, dünnen Geräten ist **LPDDR**-Speicher auf der Platine verlötet oder ein kompaktes **CAMM**-Modul verbaut. Prüfen Sie vor dem Kauf den Speichertyp (DDR4 oder DDR5), die Anzahl der Steckplätze, die maximal unterstützte Kapazität und ob bereits ein Steckplatz belegt ist. Ein passendes Modulpaar ermöglicht Dual-Channel-Leistung. Windows 11 nennt 4 GB als Mindestanforderung. Die passende Kapazität für ein Business-Gerät hängt jedoch von den Anwendungen und der Arbeitslast ab. Prüfen Sie vor einer Empfehlung die aktuelle Speicherauslastung.

### Speicherlaufwerke

Moderne Laptops verwenden **M.2**-Solid-State-Laufwerke. M.2 bezeichnet den Formfaktor. Das Laufwerk kann das NVMe-Protokoll über PCIe oder das ältere SATA-Protokoll verwenden. Manche Steckplätze unterstützen nur eines davon. Prüfen Sie die Kerbe (M-Key oder B+M-Key) und den Längencode, zum Beispiel 2280 (22 mm breit, 80 mm lang). Ältere Laptops haben 2,5-Zoll-SATA-Schächte. Wenn Sie das Systemlaufwerk austauschen, klonen Sie entweder das alte Laufwerk oder installieren Sie das Betriebssystem neu und stellen Sie die Daten wieder her.

### Weitere Komponenten

- **Tastatur und Touchpad**: Bei dünnen Modellen sind sie oft Teil des Obergehäuses. Ein „Tastaturaustausch“ kann deshalb den Austausch der gesamten Handballenauflage bedeuten.
- **WLAN-Karte**: Eine M.2-2230-Karte mit Antennenkabeln. Markieren Sie vor dem Ausbau, welches Kabel zu welchem Anschluss gehört, häufig Main und Aux.
- **Biometrie**: Fingerabdruckleser und IR-Kameras für Windows Hello sind über kleine Flachbandkabel angeschlossen, die leicht reißen.
- **Near Field Communication (NFC)** und Smartcard-Lesegeräte kommen in Business-Modellen vor. Nach einem Austausch benötigen sie möglicherweise Treiber.

### Vergleich: Welche Teile lassen sich normalerweise austauschen?

| Komponente | Typischer dünner Laptop | Typischer Business- oder Gaming-Laptop |
|---|---|---|
| Akku | Intern, verschraubt oder verklebt | Intern, verschraubt, manchmal extern |
| Arbeitsspeicher | LPDDR verlötet | Ein oder zwei SODIMM-Steckplätze |
| Speicherlaufwerk | Ein M.2-Steckplatz | Ein oder zwei M.2-Steckplätze, manchmal ein 2,5-Zoll-Schacht |
| WLAN-Karte | Oft verlötet | M.2-2230-Karte |
| Tastatur | Teil des Obergehäuses | Bei manchen Modellen ein separates Teil |

### Prüfen Sie die Befunde, bevor Sie ein Teil auswählen

Das Ticket aus dem Vertrieb enthält mindestens zwei Symptome, die unterschiedliche Ursachen haben können. Eine Laufzeit von 40 Minuten passt zu einem abgenutzten Akku, doch der Bericht und der physische Zustand sollten den nächsten Schritt bestimmen. Eine fast volle SSD kann Update-Fehler begünstigen oder wenig Platz für Arbeitsdateien lassen. Das beweist aber nicht, dass das Laufwerk ausfällt. Fragen Sie, wann die Verlangsamung auftritt, prüfen Sie den freien Speicherplatz und beobachten Sie im Task-Manager anhaltende CPU-, Speicher- oder Laufwerksaktivität, bevor Sie ein zweites Upgrade vorschlagen. Notieren Sie die Beobachtungen im Ticket, damit der Benutzer erkennen kann, welche Änderung welches Problem behoben hat.

Die Akkukapazität ist keine genaue Vorhersage der verbleibenden Laufzeit. Die volle Ladekapazität hängt von Temperatur, kürzlichem Laden, Alter, Firmware-Messwerten und Arbeitslast ab. Nutzen Sie den Bericht als einen Befund. Vergleichen Sie seine Werte nach Möglichkeit mit der Diagnose des Herstellers oder dessen Garantiekriterien. Ist das Gerät noch unter Garantie, halten Sie vor dem Öffnen inne und folgen Sie dem Serviceprozess des Herstellers. Eine scheinbar einfache Reparatur kann den Garantieanspruch beeinflussen oder ein freigegebenes Ersatzteil erfordern.

Ermitteln Sie vor einer Bestellung anhand des Servicehandbuchs oder der Systeminformationen die installierte und maximal unterstützte Speicherkonfiguration. Unterschiedlich große Module funktionieren auf manchen Systemen, doch nicht jede Kombination ist deshalb unterstützt oder optimal. Versprechen Sie keinen Leistungsgewinn durch ein Speicherupgrade, solange Arbeitslast und aktuelle Speicherauslastung ihn nicht stützen. Prüfen Sie beim Speicherlaufwerk die genaue M.2-Länge, das Protokoll, die Steckplatzunterstützung und die Bootkonfiguration. Ein Laufwerk kann physisch passen und trotzdem eine nicht unterstützte Schnittstelle verwenden.

### Geben Sie den Laptop sicher wieder in Betrieb

Bewahren Sie das ursprüngliche Laufwerk auf, bis das Ersatzsystem startet, der Benutzer das Vorhandensein der benötigten Dateien bestätigt und die vereinbarten Prüfungen bestanden sind. Ist das Laufwerk verschlüsselt, stellen Sie vor Änderungen an Firmware-Einstellungen oder einem Platinenwechsel sicher, dass der Wiederherstellungsschlüssel verfügbar ist. Kopieren Sie Wiederherstellungsschlüssel nicht in gewöhnliche Ticketnotizen. Halten Sie fest, wo der genehmigte Wiederherstellungsprozess sie speichert, und beschränken Sie den Zugriff auf benötigte Mitarbeitende.

Prüfen Sie nach dem Zusammenbau Gehäusespalten, Tastatur, Touchpad, WLAN-Verbindung und Ladeverhalten. Erstellen Sie den Akku-Bericht erneut, nachdem das Betriebssystem neue Messwerte gesammelt hat. Erklären Sie einen neuen Akku jedoch nicht aufgrund eines sofort erstellten Berichts für defekt. Aktualisieren Sie den Asset-Datensatz mit den genauen Teilenummern und Garantieangaben. Entsorgen Sie Akkus und Elektronikteile über den genehmigten Recyclingweg der Organisation. Bei einem aufgeblähten oder beschädigten Akku beenden Sie die normale Reparatur, vermeiden Sie Biegen und Durchstechen und befolgen Sie die Anweisungen des Herstellers und die örtlichen Vorgaben für gefährliche Batterien.

## So funktioniert es in der Praxis

Für den Laptop aus dem Vertrieb sieht der Plan so aus:

```text
1. Garantie und Servicehandbuch für Modell XYZ 14 Gen 3 prüfen
   -> Akku: CRU, Arbeitsspeicher: 1 SODIMM-Steckplatz + 8 GB verlötet, SSD: M.2 2280 NVMe
2. Akku-Bericht erstellen und Verschleiß bestätigen:
   powercfg /batteryreport /output "%USERPROFILE%\battery.html"
   -> Auslegungskapazität 57.000 mWh, volle Ladekapazität 21.400 mWh (etwa 37,5 Prozent)
3. Benutzerdaten auf die Dateifreigabe sichern
4. Herunterfahren, Netzteil abziehen, internen Akku im Firmware-Setup deaktivieren
5. Antistatik-Armband anlegen; Schrauben der Bodenabdeckung entfernen (zwei verschiedene Längen beachten)
6. Akku austauschen, 8 GB SODIMM einsetzen (gleicher DDR-Typ und gleiche Geschwindigkeit), SSD durch 1 TB NVMe ersetzen
7. Zusammenbauen, starten und im Task-Manager unter Leistung > Arbeitsspeicher 16 GB bestätigen
8. Abbild wiederherstellen oder Betriebssystem neu installieren und anschließend Daten wiederherstellen
9. Akku-Bericht erneut erstellen und die neue volle Ladekapazität im Ticket notieren
```

Der Akku-Bericht ist ein integriertes Windows-Tool. Er zeigt die Auslegungskapazität, die aktuelle volle Ladekapazität und die letzte Nutzung. Damit erhalten Sie Nachweise für das Ticket und einen Garantieanspruch.

Dokumentieren Sie die ausgetauschten Teile, die Teilenummern und die Entsorgung der alten Teile. Lithium-Akkus gehören ins Akku-Recycling und nicht in den Restmüll.

```oca-lab
{
  "id": "aplus-l-1-1-1-battery-triage",
  "type": "branch",
  "title": "Upgrade-Anfrage für den Laptop bewerten",
  "prompt": "Nutzen Sie die Ticketbefunde, um einen sicheren, evidenzbasierten Reparaturplan auszuwählen.",
  "start": "battery",
  "nodes": {
    "battery": {
      "prompt": "Der Laptop läuft etwa 40 Minuten. Der Bericht zeigt 57.000 mWh Auslegungskapazität und 21.400 mWh volle Ladekapazität. Das Gehäuse ist flach. Was sollte die Technikerin oder der Techniker als Nächstes tun?",
      "choices": [
        {
          "label": "Messwerte dokumentieren, Service- und Garantiehinweise für das genaue Modell prüfen und einen unterstützten Akkutausch planen, wenn Herstellerkriterien und Zustimmung des Benutzers dafür sprechen.",
          "next": "storage",
          "verdict": "best",
          "outcome": "Akkubefunde werden mit modellspezifischen Prüfungen bewertet",
          "explain": "Der Bericht zeigt einen deutlichen Kapazitätsverlust, ersetzt aber weder die Serviceanweisungen für das Modell noch die Garantiekriterien. Die Prüfung vor dem Öffnen verhindert eine nicht unterstützte oder unnötige Reparatur."
        },
        {
          "label": "Den Bericht als Beweis ansehen, dass jeder Akku gleicher Größe kompatibel ist, und ihn sofort ohne Prüfung des Handbuchs austauschen.",
          "verdict": "avoid",
          "outcome": "Kompatibilität und Servicevorgaben werden übersprungen",
          "explain": "Akkuspannung, Anschluss, Passform, Firmware-Kommunikation und freigegebene Teilenummern können je nach Modell abweichen. Der Bericht ist ein nützlicher Befund, ersetzt aber nicht die Prüfung des genauen Geräts."
        }
      ]
    },
    "storage": {
      "prompt": "Der Benutzer meldet außerdem eine langsame Leistung, und die 256-GB-SSD ist zu 95 % gefüllt. Welche Nachprüfung trennt das Speicherproblem vom Akkudefekt?",
      "choices": [
        {
          "label": "Dateien des Benutzers sichern, freien Speicherplatz und Laufwerksaktivität bei der Arbeitslast prüfen und anschließend entscheiden, ob Bereinigung oder ein unterstütztes größeres Laufwerk sinnvoll ist.",
          "verdict": "best",
          "outcome": "Das zweite Symptom wird mit eigenen Befunden untersucht",
          "explain": "Wenig freier Speicherplatz kann Updates und Arbeitsdateien einschränken. Der Prozentwert allein belegt jedoch weder einen Laufwerksdefekt noch die Notwendigkeit eines Austauschs. Schützen Sie zuerst die Daten und prüfen Sie die tatsächliche Arbeitslast."
        },
        {
          "label": "SSD und Arbeitsspeicher gemeinsam austauschen, weil die kurze Akkulaufzeit beweist, dass beide Komponenten ausfallen.",
          "verdict": "avoid",
          "outcome": "Unabhängige Symptome werden als eine Diagnose behandelt",
          "explain": "Die Akkukapazität sagt nichts über den Zustand des Arbeitsspeichers oder Laufwerks aus. Unterscheiden Sie die Laufzeitbeschwerde von der Verlangsamung und rüsten Sie nur Teile auf, die durch Modellinformationen und beobachtete Befunde gestützt werden."
        }
      ]
    }
  },
  "trademark": "Illustrative Übung zur Fehlerbehebung. Windows ist eine Marke der Microsoft Corporation. OpenCert Academy ist nicht mit Microsoft verbunden und wird von Microsoft nicht unterstützt."
}
```

:::warning Häufige Fehler
- **Arbeitsspeicher kaufen, bevor Sie die Platine geprüft haben.** Ein DDR5-Modul passt nicht in einen DDR4-Steckplatz, und manche Laptops haben überhaupt keinen Steckplatz. Prüfen Sie zuerst das Servicehandbuch.
- **Einen magnetischen Schraubendreher in der Nähe des Laufwerks verwenden oder lose Schrauben im Gehäuse liegen lassen.** Eine lose Schraube kann einen Kurzschluss auf der Platine verursachen. Verwenden Sie eine Teileablage und eine Schraubenübersicht.
- **Flachbandkabel gerade herausziehen.** Die meisten haben eine kleine Verriegelung (ZIF-Anschluss), die zuerst angehoben werden muss.
- **Antennenkabel verwechseln.** Vertauschte oder lose Kabel verursachen einen schwachen WLAN-Empfang, der wie ein Routerproblem wirkt.
- **Einen aufgeblähten Akku ignorieren.** Er kann Feuer fangen. Nehmen Sie das Gerät sofort außer Betrieb und führen Sie den Akku ordnungsgemäß dem Recycling zu.
- **BitLocker vergessen.** Ein Austausch der Platine oder Änderungen an den Firmware-Einstellungen können eine BitLocker-Wiederherstellungsabfrage auslösen. Halten Sie den Wiederherstellungsschlüssel bereit, bevor Sie beginnen.
:::

:::predict Der Bericht zeigt 57.000 mWh Auslegungskapazität und 21.400 mWh volle Ladekapazität. Das Gehäuse ist flach, und die SSD ist zu 95 % gefüllt. Was stützen die Akkubefunde, und was sollten Sie vor der Bestellung von Teilen prüfen?
Der Bericht stützt die Einschätzung eines erheblichen Verlusts der Akkukapazität. Es verbleiben etwa 37,5 % der Auslegungskapazität. Allein daraus folgt jedoch keine Garantieentscheidung des Herstellers. Prüfen Sie das Servicehandbuch, die Garantie oder Herstellerdiagnose und das genaue freigegebene Ersatzteil. Behandeln Sie die fast volle SSD als separates Leistungs- und Kapazitätsproblem: Sichern Sie die Daten und untersuchen Sie freien Speicherplatz und Arbeitslast, bevor Sie über einen Laufwerkstausch entscheiden.
:::

:::exam-lens Prüfungsschwerpunkt
- Wählen Sie das passende Ersatzteil für einen Laptop: Akku, SODIMM-Arbeitsspeicher, M.2- oder 2,5-Zoll-Speicherlaufwerk, WLAN-Karte oder Tastatur.
- Kennen Sie die Sicherheitsmaßnahmen: ausschalten, Netzteil abziehen, Akku trennen und ESD-Schutz verwenden.
- Erkennen Sie physische Datenschutz- und Sicherheitskomponenten wie biometrische Lesegeräte und NFC.
- Entscheiden Sie, wann eine Komponente verlötet ist und stattdessen ein anderes Teil oder ein neues Gerät benötigt wird.
- Erklären Sie die Grundlagen des Ladens mit USB-C Power Delivery und warum ein Ladegerät mit geringer Leistung Probleme verursacht.
:::

## Zusammenfassung

- Prüfen Sie vor dem Öffnen eines Laptops das Servicehandbuch des Modells, die Garantie und den BitLocker-Status.
- Verwenden Sie ESD-Schutz und trennen Sie die Stromversorgung einschließlich des internen Akkus, bevor Sie arbeiten.
- Laptop-Arbeitsspeicher ist ein SODIMM-Modul oder verlöteter LPDDR-Speicher. Speicherlaufwerke sind meist M.2 (NVMe oder SATA).
- Aufgeblähte Akkus sind eine Brandgefahr und müssen ausgebaut und recycelt werden.
- Belegen Sie den Akkuverschleiß mit `powercfg /batteryreport`.
- Notieren Sie Teilenummern, Änderungen und Entsorgung im Ticket.
