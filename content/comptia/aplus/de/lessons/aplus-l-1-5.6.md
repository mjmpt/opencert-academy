---
id: aplus-l-1-5.6
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-5.6]
lang: de
title: "Fehlerbehebung bei Druckern: Druckqualität, Papierstaus, Konnektivität und Warteschlangen"
summary: "Wie Sie häufige Druckerprobleme lösen: Streifen, blasse oder Geisterbilder, nicht fixierter Toner, Papierstaus, Mehrfacheinzüge, unleserliche Zeichen, Offline-Drucker und blockierte Druckwarteschlangen."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows-hardware/drivers/print/
    title: "Printing (Windows drivers, Microsoft Learn)"
    checked: 2026-11-24
    expect: ["print"]
  - url: https://learn.microsoft.com/en-us/universal-print/fundamentals/universal-print-whatis
    title: "What is Universal Print (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["universal print"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ping
    title: "ping (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["ping"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Eine vielbeschäftigte Anwaltskanzlei meldet den ganzen Morgen Druckerprobleme. Verträge aus dem Laserdrucker weisen senkrechte schwarze Linien und Toner auf, der bei Berührung verschmiert. Die Dokumente einer Rechtsanwaltsfachangestellten kommen als Seiten voller zufälliger Symbole heraus. Die Druckaufträge einer weiteren Person hängen mit „Fehler: Wird gedruckt“ in der Warteschlange und blockieren alle anderen. Und der Drucker im zweiten Stock wird auf jedem PC als „Offline“ angezeigt, obwohl sein Display normal aussieht. Jedes Symptom weist auf einen anderen Teil des Druckers oder des Druckpfads hin.
:::

## Was Sie wissen müssen

### Symptome bei der Druckqualität (Laser)

| Symptom | Wahrscheinliche Ursache |
|---|---|
| Senkrechte Linien oder Streifen | Zerkratzte Bildtrommel, verschmutzter oder beschädigter Abstreifer, verschmutzte Ladewalze |
| Sich in regelmäßigen Abständen wiederholende Markierungen | Beschädigte Walze oder Bildtrommel; der Abstand zwischen den Markierungen entspricht dem Umfang der Walze |
| Blasse Ausdrucke | Niedriger Tonerstand, Einstellung der Tonerdichte, Sparmodus |
| Geisterbilder (schwache Kopie eines früheren Bildes) | Problem mit Bildtrommel oder Reinigung, Problem an der Fixiereinheit |
| Toner verschmiert oder reibt sich ab | Fixiereinheit erreicht Temperatur nicht oder fällt aus |
| Sprenkel | Austretender Toner, verschmutzter Papierweg |
| Leere Seiten | Leerer oder noch versiegelter Toner (Schutzstreifen nicht entfernt), Übertragungsfehler |
| Zerknittertes oder welliges Papier | Fixiereinheit, feuchtes Papier, falscher Papiertyp |

Bei Tintenstrahldruckern bedeuten Streifen und fehlende Farben meist verstopfte Düsen: Führen Sie Reinigung und Ausrichtung durch. Bei Thermodruckern bedeuten blasse oder leere Etiketten ein falsches Medium, falsch herum eingelegtes Medium oder einen verschmutzten Druckkopf.

### Papierzufuhr

- **Papierstaus**: falscher Papiertyp, feuchtes oder gewelltes Papier, überfüllte Fächer, abgenutzte Einzugsrollen oder abgerissene Reste von einem früheren Stau.
- **Mehrfacheinzüge**: abgenutztes Trennpolster, Papier nicht aufgefächert, Papier zu dünn.
- **Kein Papiereinzug**: abgenutzte Einzugsrollen, Fach nicht eingerastet, Größenabweichung zwischen Facheinstellung und eingelegtem Papier.

### Unleserliche Ausgabe

Seiten voller zufälliger Zeichen bedeuten fast immer den **falschen Treiber** oder einen beschädigten Auftrag. Der Drucker erhält Daten in einer Sprache, die er nicht versteht, zum Beispiel PostScript an einen reinen PCL-Drucker. Installieren Sie den richtigen Treiber, leeren Sie die Warteschlange und drucken Sie erneut.

### Konnektivität und „Offline“

Ein als „Offline“ angezeigter Drucker hat möglicherweise:

- Seine IP-Adresse geändert (keine DHCP-Reservierung).
- Die Netzwerk- oder WLAN-Verbindung verloren.
- Eine fehlschlagende SNMP-Statusabfrage, wodurch Windows ihn als offline markiert, obwohl er drucken kann.
- Einen Energiesparmodus, aus dem er bei Netzwerkverkehr nicht aufwacht.

Prüfen Sie die IP des Druckers auf seinem Display, pingen Sie ihn an und vergleichen Sie die Adresse mit dem in Windows konfigurierten Port.

### Druckwarteschlangen und der Spooler

Unter Windows verwaltet der Dienst **Druckwarteschlange (Print Spooler)** die Aufträge in der Warteschlange. Ein beschädigter Auftrag kann alle nachfolgenden Aufträge blockieren. Beheben Sie dies, indem Sie den Auftrag abbrechen; lässt er sich nicht abbrechen, stoppen Sie den Spooler, leeren Sie den Spool-Ordner und starten Sie den Dienst neu.

### Netzwerkdrucker und Sicherheitseinstellungen

Manche Druckerprobleme entstehen durch Sicherheitsänderungen statt durch Defekte. Wenn eine Firewall-Regel, eine VLAN-Änderung oder eine neue Switch-Konfiguration die vom Drucker genutzten Ports blockiert (TCP 9100 für Raw-Printing, IPP auf TCP 631, SMB auf 445 für freigegebene Drucker, SNMP auf UDP 161 für Statusabfragen), erscheint der Drucker als offline oder Aufträge bleiben hängen. Ändern sich das Zertifikat des Druckservers oder die TLS-Einstellungen des Druckers, können Clients beim Drucken über IPPS mit Sicherheitsfehlern scheitern. Prüfen Sie aktuelle Änderungen im Änderungsprotokoll, bevor Sie Teile tauschen. Auch die Treiberinstallation ist unter modernem Windows eingeschränkt: Standardbenutzer können einen Druckertreiber von einer Freigabe oft nicht ohne Administrator installieren, was sich beim Hinzufügen eines Druckers als Abfrage von Administrator-Anmeldedaten zeigt. Verteilen Sie Drucker und Treiber über Gruppenrichtlinien, MDM oder den Cloud-Druckdienst, um dies zu vermeiden.

### Protokolle des Druckers nutzen

Geschäftsdrucker führen auf ihrer Webseite ein Ereignisprotokoll mit Stauorten, Fehlercodes und Wechseln von Verbrauchsmaterialien. Wenn Sie dieses lesen, bevor Sie eine Klappe öffnen, erfahren Sie oft, welche Rolle oder welches Fach versagt, wie häufig das Problem auftritt und ob es nach dem Wechsel eines Verbrauchsmaterials begonnen hat.

## So funktioniert es in der Praxis

**Senkrechte Linien und Verschmieren am Laserdrucker.** Drucken Sie die eigene Konfigurationsseite des Druckers direkt über dessen Menü. Dieselben Linien erscheinen ebenfalls; der Fehler liegt also im Drucker und nicht am PC. Verschmieren bedeutet, dass die Fixiereinheit nicht richtig fixiert. Die Wartungsseite zeigt die Fixiereinheit am Ende ihrer Lebensdauer: Bauen Sie das Wartungskit (Fixiereinheit und Rollen) sowie eine neue Tonerkartusche mit Bildtrommel ein und setzen Sie anschließend den Zähler zurück.

**Zufällige Symbole.**

```text
PS> Get-Printer -Name "Paralegal-Laser" | Select DriverName, PortName
DriverName: Generic PostScript   PortName: 10.0.3.44
```

Der Drucker unterstützt nur PCL. Wechseln Sie den Treiber auf den PCL-Universaltreiber des Herstellers und drucken Sie eine Testseite.

**Blockierte Warteschlange.**

```text
PS> Get-PrintJob -PrinterName "Floor1-MFP"
PS> Stop-Service Spooler
PS> Remove-Item C:\Windows\System32\spool\PRINTERS\* -Force
PS> Start-Service Spooler
```

Senden Sie anschließend den Auftrag des Benutzers erneut. Führen Sie dies auf einem Druckserver außerhalb der Geschäftszeiten durch oder warnen Sie Benutzer vorher, da dadurch alle eingereihten Aufträge auf diesem Server gelöscht werden.

**Drucker im zweiten Stock offline.**

```text
- Druckerdisplay zeigt 10.0.3.61; PCs nutzen Port 10.0.3.25
- Drucker hatte keine DHCP-Reservierung und änderte seine Adresse nach einem Stromausfall
- Reservierung für 10.0.3.25 anlegen (oder Port aktualisieren), Drucker neu starten, testen
```

### Eingrenzen: Drucker, Pfad oder PC

Eine hilfreiche Gewohnheit ist es, den Druckpfad in drei Teile zu zerlegen und jeden einzeln zu testen. Drucken Sie eine **Konfigurations- oder Testseite direkt aus dem eigenen Menü des Druckers**: Ist sie fehlerhaft, liegt der Fehler bei der Druckerhardware oder den Verbrauchsmaterialien. Ist sie einwandfrei, drucken Sie eine **Testseite aus Windows** (Druckereigenschaften): Schlägt diese fehl, prüfen Sie Treiber, Port und Netzwerk. Funktioniert die Windows-Testseite, scheitert aber eine bestimmte Anwendung, liegt das Problem in der Anwendung oder im Dokument. Diese Reihenfolge verhindert, dass Sie Toner tauschen, um ein Treiberproblem zu lösen, oder Treiber neu installieren, um eine verschlissene Fixiereinheit zu beheben. Notieren Sie das Ergebnis jedes Tests im Ticket.

### Den gesamten Druckpfad diagnostizieren

Trennen Sie Druckwerk, Verbindung, Treiber und Anwendung voneinander. Beginnen Sie mit der Konfigurationsseite des Druckers. Sind dieselben Linien oder Schmierer darauf zu sehen, prüfen Sie Verbrauchsmaterialien und Druckmechanik. Ist sie sauber, senden Sie eine Windows-Testseite. Schlägt diese fehl, kommen Treiber, Port oder Netzwerkpfad infrage. Druckt sie korrekt, aber ein einzelnes Dokument ist unleserlich, vergleichen Sie den Druck aus einer anderen Anwendung, bevor Sie gemeinsam genutzte Einstellungen ändern.

Nutzen Sie das Ereignisprotokoll des Druckers und die dort angezeigte Adresse als Nachweis. Eine erreichbare IP-Adresse belegt nicht, dass der konfigurierte Windows-Port auf dieselbe Adresse zeigt. Auch ein erfolgreicher Ping beweist nicht, dass der Druckdienst einen Auftrag annimmt. Vergleichen Sie die Druckeranzeige mit dem konfigurierten Port und senden Sie eine Testseite. Ist nur ein Client betroffen, liegt die Ursache eher in dessen Warteschlange, Treiber oder Anwendung.

:::predict Die interne Konfigurationsseite des Druckers ist sauber und eine Windows-Testseite wird korrekt gedruckt. Nur das PDF eines Benutzers gibt zufällige Symbole aus. Welchen Teil des Pfads sollten Sie zuerst untersuchen?
Untersuchen Sie den Dokument- oder Anwendungspfad dieses Benutzers und vergleichen Sie ihn mit einem anderen einfachen Dokument. Die saubere interne Seite spricht gegen einen Fehler des Druckwerks. Die erfolgreiche Windows-Testseite zeigt, dass der grundlegende Treiber- und Verbindungspfad funktionieren kann. Prüfen Sie für diesen Benutzer den ausgewählten Treiber und das Verhalten des Dokuments, bevor Sie Einstellungen für alle ändern.
:::

Vergleichen Sie bei einem Offline-Drucker dessen aktuelle Adresse mit dem Port, der auf dem Client oder Server konfiguriert ist. Hat sich die Adresse nach einem Stromereignis geändert, korrigieren Sie den Port oder richten Sie eine Reservierung ein. Testen Sie den Druck von einem betroffenen Arbeitsplatz und dokumentieren Sie abschließend Adresse und Port.

:::warning Häufige Fehler
- **Einen erfolgreichen Ping als erfolgreichen Drucktest behandeln.** Senden Sie eine Testseite von einem betroffenen Client.
- **Bei jedem Qualitätsproblem den Toner tauschen.** Viele Probleme stammen von Bildtrommel, Fixiereinheit oder Rollen.
- **Den Spooler-Ordner auf einem Druckserver während der Geschäftszeiten leeren**, ohne die Benutzer zu warnen.
- **Treiber neu installieren, wenn schon die eigene Testseite des Druckers den Defekt zeigt.** Das ist ein Hardwareproblem.
- **IP-Adressänderungen ignorieren.** Verwenden Sie DHCP-Reservierungen für Drucker.
- **Vergessen, die Transportsicherung (Schutzstreifen) von einer neuen Tonerkartusche zu entfernen**, was leere Seiten verursacht.
:::

:::exam-lens Prüfungsschwerpunkt
- Diagnostizieren Sie Druckqualitätsprobleme bei Laser-, Tintenstrahl- und Thermodruckern anhand der Symptome.
- Beheben Sie Papierstaus, Mehrfacheinzüge und fehlenden Papiereinzug.
- Erkennen Sie unleserliche Ausgaben als Treiberproblem.
- Beheben Sie Offline-Drucker und blockierte Warteschlangen, einschließlich Neustart des Druckerspoolers.
:::

## Zusammenfassung

- Drucken Sie die eigene Testseite des Druckers, um Hardware- von Softwarefehlern zu trennen.
- Linien und Streifen: Bildtrommel oder Abstreifer; Verschmieren: Fixiereinheit.
- Unleserliche Seiten: falscher Treiber.
- Offline-Drucker: IP, Netzwerk und Reservierungen prüfen.
- Blockierte Warteschlangen: Auftrag abbrechen oder Spooler neu starten und Spool-Ordner leeren.
