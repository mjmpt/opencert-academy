---
id: aplus-l-2-3.2
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-3.2]
lang: de
title: "PC-Sicherheitsprobleme beheben"
summary: "So erkennen und beantworten Sie Anzeichen einer Kompromittierung auf einem PC: Browser-Weiterleitungen, Pop-ups, Zertifikatswarnungen, deaktivierte Sicherheitswerkzeuge, unerwartete Dateien und Änderungen, Desktop-Benachrichtigungen, Lösegeldforderungen, fehlgeschlagene OS-Updates sowie E-Mail-Anzeichen eines übernommenen Kontos."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
    title: "NIST SP 800-61 Rev. 3 Incident Response Recommendations"
    checked: 2026-11-24
    expect: ["incident response"]
  - url: https://csrc.nist.gov/pubs/sp/800/83/r1/final
    title: "NIST SP 800-83 Rev. 1 Guide to Malware Incident Prevention and Handling for Desktops and Laptops"
    checked: 2026-11-24
    expect: ["malware"]
  - url: https://learn.microsoft.com/en-us/windows/security/operating-system-security/virus-and-threat-protection/microsoft-defender-smartscreen/
    title: "Microsoft Defender SmartScreen (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["smartscreen"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Eine Projektleiterin ruft an, weil „etwas mit meinem PC nicht stimmt“. Der Browser öffnet eine fremde Suchseite, Windows-Sicherheit meldet, dass der Schutz von einer unbekannten App verwaltet wird, Dateien auf ihrem Desktop haben die neue Endung `.lockd` und Kolleginnen berichten, dass sie E-Mails von ihr über eine „überfällige Rechnung“ erhalten haben. Sie fragt, ob sie neu starten und weiterarbeiten soll. Sicherheitssymptome schnell zu erkennen und in der richtigen Reihenfolge zu reagieren, begrenzt den Schaden.
:::

## Was Sie wissen müssen

### Symptome einer Kompromittierung

| Symptom | Was es bedeuten kann |
|---|---|
| Browser-Weiterleitungen, neue Startseite oder Suchmaschine | Browser-Hijacker, schädliche Erweiterung, Adware |
| Pop-ups und gefälschte Sicherheitswarnungen | Adware oder Scareware, die gefälschte „Bereinigungs“-Tools oder Support-Betrug bewirbt |
| Zertifikatswarnungen auf bekannten Websites | On-Path-Abfangen, Schadsoftware mit eigenen Zertifikaten, falsches Datum bzw. falsche Uhrzeit |
| Sicherheitswerkzeuge deaktiviert oder „verwaltet von“ einer unbekannten App | Schadsoftware, die den Schutz abgeschaltet hat |
| Umbenannte Dateien oder neue Dateiendungen, Lösegeldforderung | Ransomware |
| Unbekannte Programme, Konten oder geplante Aufgaben | Persistenz eines Angreifers |
| Langsame Leistung, hohe CPU- oder Netzwerkauslastung | Krypto-Miner, Botnetz-Aktivität |
| OS-Updates schlagen wiederholt fehl | Schadsoftware blockiert Updates oder System ist beschädigt |
| Gesendete E-Mails, die nicht von der Person stammen, neue Postfachregeln | Kontokompromittierung |
| Desktop-Warnungen unbekannter Apps, Benachrichtigungen von Websites | Schädliche Browser-Benachrichtigungsberechtigungen |
| Zugriff auf eigene Dateien oder Einstellungen verweigert | Geänderte Berechtigungen, Schadsoftware |

Manche „Symptome“ haben harmlose Ursachen: Zertifikatswarnungen können von einer falsch eingestellten Systemuhr stammen, langsame Leistung von einem großen Update. Prüfen Sie zügig, behandeln Sie eindeutige Anzeichen wie Lösegeldforderungen und deaktivierte Sicherheitsfunktionen jedoch als Sicherheitsvorfall.

### Prioritäten bei der Reaktion

1. **Eindämmen**: Trennen Sie das Gerät vom Netzwerk (Ethernet und WLAN), schalten Sie es jedoch nicht aus, falls das Sicherheitsteam Speicherbeweise benötigt.
2. **Melden**: Folgen Sie dem Incident-Prozess; informieren Sie das Sicherheitsteam.
3. **Konten schützen**: Setzen Sie von einem sauberen Gerät aus das Passwort der betroffenen Person zurück, widerrufen Sie Sitzungen und prüfen Sie MFA-Methoden sowie Postfachregeln.
4. **Umfang ermitteln**: Welche Dateien, Freigaben, Konten und anderen Geräte sind betroffen.
5. **Beheben**: Schadsoftware entfernen oder System neu aufsetzen; Dateien aus sauberen Backups wiederherstellen.
6. **Wiederherstellen und überwachen**: Gerät wieder freigeben, auf erneute Anzeichen achten.
7. **Lernen**: Nutzerschulung, Einstiegspunkt schließen.

### Spezifische Maßnahmen

- **Browser-Hijack**: Erweiterungen entfernen, Browsereinstellungen zurücksetzen, scannen, Benachrichtigungsberechtigungen für unbekannte Websites entfernen.
- **Gefälschte Zertifikate**: Den Speicher für vertrauenswürdige Stammzertifizierungsstellen (`certmgr.msc`) auf unbekannte Stellen prüfen; Systemzeit kontrollieren.
- **Deaktivierte Sicherheit**: Defender wieder aktivieren, Manipulationsschutz (Tamper Protection) prüfen; Defender-Offline-Scan ausführen.
- **Ransomware**: Isolieren; Lösegeldforderung sichern; Variante identifizieren; aus Backups wiederherstellen; ohne Entscheidung von Geschäftsleitung und Rechtsabteilung nicht zahlen.
- **Übernommenes E-Mail-Konto**: Bösartige Posteingangsregeln löschen (Weiterleitung an externe Adressen, Verschieben von Antworten in RSS-Ordner), Empfänger informieren.

### Beweissicherung und Kommunikation

Bei einem Sicherheitsvorfall zählt später, was Sie wann getan haben. Notieren Sie Uhrzeiten, was Sie auf dem Bildschirm gesehen haben (machen Sie mit einem Smartphone Fotos von Lösegeldforderungen und Warnungen), welche Maßnahmen Sie ergriffen haben und wen Sie informiert haben. Löschen Sie keine Dateien oder Protokolle, bevor das Sicherheitsteam dies freigibt, da diese möglicherweise benötigt werden, um den Einstiegspunkt zu finden und zu klären, auf welche Daten zugegriffen wurde. Sprechen Sie ruhig mit der betroffenen Person: Erklären Sie, dass das Trennen vom Netzwerk und das Melden richtig waren, dass sie das Gerät erst wieder nutzen darf, wenn die IT es freigibt, und dass sie Details nicht außerhalb des Reaktionsteams besprechen soll, bis der Umfang feststeht. Falls personenbezogene Daten offengelegt worden sein könnten, hat die Organisation möglicherweise gesetzliche Meldepflichten gegenüber Aufsichtsbehörden oder Betroffenen innerhalb fester Fristen; eskalieren Sie daher umgehend.

### Gefälschte Antivirenprogramme und Fernzugriffsbetrug

Manche Angriffe installieren gefälschte Antivirenprogramme, die erfundene Bedrohungen anzeigen und eine Zahlung verlangen. Andere überreden Nutzende dazu, legitime Fernwartungswerkzeuge für einen angeblichen „Techniker“ zu installieren. In beiden Fällen deinstallieren Sie das Programm, prüfen Autostart-Einträge und geplante Aufgaben, scannen mit dem echten Endpunktschutz und prüfen, was der Angreifer erreichen konnte.

## So funktioniert es in der Praxis

```text
1. Nutzender Person sagen: nicht neu starten, Netzwerkkabel jetzt abziehen; WLAN ausschalten
2. Sicherheitsvorfall eröffnen; Sicherheitsteam anrufen
3. Von einem Admin-Arbeitsplatz aus:
   - Anmeldung deaktivieren / Passwort zurücksetzen; Sitzungen widerrufen
   - Postfach: Regel "Forward all to invoices.payments@external.example" entfernen
   - Nachrichtenverfolgung: 120 Phishing-E-Mails gesendet; aus internen Postfächern zurückrufen oder löschen
4. Umfang:
   - Zugeordnete Freigabe \\fs01\projects: Dateien seit 10:42 in .lockd umbenannt -> sofort handeln:
     Zugriff der Person auf die Freigabe sperren; Snapshot der Freigabe erstellen
5. Behebung:
   - PC neu aufsetzen (Ransomware = keiner Bereinigung trauen)
   - Freigabedateien aus dem Backup von letzter Nacht wiederherstellen; mit Snapshot abgleichen
6. Wiederherstellung:
   - Neues Passwort und MFA; Gerät neu registrieren; Nutzende schulen
7. Zeitachse, Indikatoren (Dateiendung, Absenderadressen) und Maßnahmen dokumentieren
```

### Gefälschter Support und Scareware

Pop-ups mit Aussagen wie „Ihr PC ist infiziert, rufen Sie diese Nummer an“ sind Betrugsversuche. Die Browserseite geht häufig in den Vollbildmodus und spielt Ton ab. Schließen Sie den Browser bei Bedarf über den Task-Manager, löschen Sie Website-Berechtigungen für Benachrichtigungen und rufen Sie die Nummer niemals an. Hat die betroffene Person bereits angerufen und Fernzugriff gewährt, behandeln Sie den PC als kompromittiert: trennen Sie ihn vom Netz, entfernen Sie das Fernwartungswerkzeug, scannen Sie oder setzen Sie das System neu auf und setzen Sie Passwörter zurück, die während der Sitzung eingegeben wurden. Falls per Karte gezahlt wurde, sollte die Person umgehend ihre Bank kontaktieren.

Führen Sie nach Abschluss des Vorfalls mit dem Sicherheitsteam eine kurze Nachbesprechung durch: Wie gelangte der Angreifer hinein, welche Schutzmaßnahme hätte dies stoppen müssen und was wird geändert.

Halten Sie die vereinbarten Änderungen jeweils mit verantwortlicher Person und Fälligkeitsdatum fest und prüfen Sie sie beim nächsten Teamtreffen, damit die Erkenntnisse tatsächlich zu Verbesserungen führen.

Teilen Sie anschließend eine kurze, nicht-technische Zusammenfassung mit der Belegschaft.

:::warning Häufige Fehler
- **Bei Anzeichen von Ransomware neu starten oder „einfach weiterarbeiten“.**
- **Einen PC mit Ransomware oder unerlaubtem Fernzugriff bereinigen statt neu aufsetzen.**
- **Cloud-Konto und Postfachregeln der betroffenen Person vergessen.**
- **Netzwerkfreigaben ignorieren**, auf die das kompromittierte Konto zugreifen konnte.
- **Jede Zertifikatswarnung als Angriff behandeln**, ohne zuvor die Systemuhr zu prüfen.
:::

:::exam-lens Prüfungsschwerpunkt
- Symptome erkennen: Weiterleitungen, Pop-ups, Zertifikatswarnungen, deaktivierte Sicherheit, umbenannte Dateien, Lösegeldforderungen, fehlgeschlagene Updates, übernommene E-Mail-Konten, Desktop-Warnungen.
- In der richtigen Reihenfolge reagieren: eindämmen, melden, Konten schützen, Umfang ermitteln, beheben, wiederherstellen, lernen.
- Gezielte Maßnahmen für Browser-Hijacks, gefälschte Zertifikate, deaktivierten Schutz, Ransomware und E-Mail-Kompromittierung anwenden.
:::

## Zusammenfassung

- Manche Sicherheitssymptome haben harmlose Ursachen; prüfen Sie sie, handeln Sie bei eindeutigen Anzeichen aber schnell.
- Zuerst vom Netzwerk trennen; über den Incident-Prozess melden.
- Konten von einem sauberen Gerät aus absichern.
- Nach Ransomware oder Kompromittierung über Fernzugriff das System neu aufsetzen.
- Aus sauberen Backups wiederherstellen und Nutzende schulen.

## Sicherheitsvorfall: Geräte- und Kontobelege zusammenführen

Der Bericht der Projektleiterin enthält mehrere unabhängige Anzeichen: eine unbekannte Browser-Suchseite, Schutz durch eine unbekannte App, umbenannte Dateien und Nachrichten, die sie nicht versandt hat. Die umbenannten Dateien und die E-Mail-Aktivität machen daraus einen Vorfall, auch wenn die Browseränderung allein eine unerwünschte Erweiterung sein könnte. Bitten Sie die Person, den PC nicht weiter zu bedienen. Folgen Sie dem Eindämmungsprozess der Organisation, trennen Sie die Netzwerkverbindung und kontaktieren Sie das Sicherheitsteam. Notieren Sie, wann die Änderungen erstmals auffielen, und bewahren Sie Lösegeldforderung und sichtbare Fehlermeldungen auf. Löschen Sie keine umbenannten Dateien und führen Sie keine improvisierte Bereinigung aus, die Belege vernichten könnte.

Wegen der E-Mail-Aktivität muss die Untersuchung auch das Identitätskonto einbeziehen. Autorisierte Einsatzkräfte prüfen von einem sauberen Verwaltungsgerät aus aktive Sitzungen und Postfachregeln und schützen das Konto nach dem Vorfallverfahren. Prüfen Sie, ob das Konto Nachrichten an interne oder externe Empfänger gesendet hat und ob freigegebene Ordner erreichbar waren. Wurden auch Dateien auf einer Netzwerkfreigabe verändert, notieren Sie Freigabe und Zeitpunkt der ersten Beobachtung und stimmen Sie die Eindämmung mit der zuständigen Person ab. Ziel ist, weiteren Schaden zu verhindern und zugleich genügend Informationen zur Bestimmung des Umfangs zu erhalten.

Die Belege passen zu einer möglichen Kompromittierung des Endgeräts und einem möglichen Missbrauch des Kontos. Sie zeigen für sich allein weder den ursprünglichen Zugangsweg noch, welche Dateien aufgerufen wurden. Leiten Sie aus einer Dateiendung keine bestimmte Malware-Familie ab. Das Sicherheitsteam kann diese Fragen anhand gesicherter Protokolle, Endgerätedaten und Kontoaktivitäten untersuchen. Im Helpdesk-Ticket stehen Beobachtungen, ergriffene Maßnahmen, die Eskalationsstelle und offene Fragen. Nach der Eindämmung kann die Organisation entscheiden, ob sie das Gerät neu aufsetzt, saubere Daten wiederherstellt und betroffene Personen informiert. Geben Sie den PC nicht allein deshalb wieder frei, weil der Desktop normal aussieht.

:::predict Welche Belege machen dieses Ticket schon vor der Ursachenklärung zu einem eskalationspflichtigen Vorfall?
Belege: Dateien haben eine neue Endung, die Person hat die beobachteten Nachrichten nicht gesendet, und eine unbekannte App steuert den Schutz. Diese unabhängigen Anzeichen sprechen für eine mögliche Kompromittierung von Dateien und Konto. Sichern Sie die Details und folgen Sie der Eindämmung für Sicherheitsvorfälle. Sie beweisen weder einen bestimmten Angreifer noch eine bestimmte Malware-Familie.
:::
