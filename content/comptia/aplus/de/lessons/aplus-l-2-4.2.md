---
id: aplus-l-2-4.2
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-4.2]
lang: de
title: "Grundlagen des Change-Managements"
summary: "Wie Change-Management funktioniert: dokumentierte Anträge, Zweck und Umfang, Risikoanalyse, Testergebnisse, Rollback-Pläne, Genehmigung durch ein Change Advisory Board, Wartungsfenster, Umsetzung und Überprüfung nach der Änderung."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/128/final
    title: "NIST SP 800-128 Guide for Security-Focused Configuration Management"
    checked: 2026-11-24
    expect: ["configuration management"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/final
    title: "NIST SP 800-53 Rev. 5 Security and Privacy Controls"
    checked: 2026-11-24
    expect: ["security and privacy controls"]
  - url: https://www.comptia.org/en-us/certifications/a/core-2-v15/
    title: "CompTIA A+ Core 2 (V15) exam page"
    checked: 2026-11-24
    expect: ["220-1202"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
An einem Dienstag um 11:00 Uhr aktualisierte ein Techniker die Firmware des Core-Switches im Büro, „weil das Update verfügbar war“. Der Switch startete neu, benötigte 12 Minuten bis zur erneuten Erreichbarkeit, und das Callcenter verlor in dieser Zeit jeden Anruf. Niemand hatte die Änderung genehmigt, es gab keinen Rollback-Plan, und das Update veränderte eine Standard-VLAN-Einstellung, wodurch zwei Drucker ausfielen. Change-Management existiert genau dafür, solche Vorfälle zu verhindern.
:::

## Was Sie wissen müssen

### Warum Change-Management

Die meisten Ausfälle entstehen durch Änderungen. Ein Änderungsprozess stellt sicher, dass Änderungen geplant, geprüft, zu einer Zeit mit geringer Auswirkung eingeplant, getestet, umkehrbar und dokumentiert sind. Außerdem gibt er dem Unternehmen ein Mitspracherecht darüber, wann eine Unterbrechung stattfindet.

### Elemente eines Änderungsantrags

| Element | Inhalt |
|---|---|
| Dokumentierter Geschäftsprozess | Der standardisierte Ablauf, wie Änderungen beantragt und genehmigt werden |
| Zweck der Änderung | Warum sie benötigt wird (Sicherheitskorrektur, neue Funktion, Support-Ende) |
| Umfang | Welche Systeme, Standorte und Benutzer betroffen sind |
| Änderungstyp | Standard (vorab genehmigt, Routine), Normal (erfordert Prüfung), Notfall (dringende Behebung) |
| Datum und Uhrzeit | Vorgeschlagenes Wartungsfenster |
| Betroffene Systeme und Auswirkungen | Ausfallzeit, betroffene Benutzer, Abhängigkeiten |
| Risikoanalyse | Risikostufe (niedrig, mittel, hoch), was schiefgehen könnte |
| Testergebnisse | Nachweise aus einer Test- oder Pilotumgebung |
| Rollback-Plan | Wie die Änderung bei einem Fehlschlag rückgängig gemacht wird, sowie der Entscheidungspunkt |
| Umsetzungsplan | Schrittweise Maßnahmen und verantwortliche Person |
| Genehmigung durch das Change Board | Freigabe durch das Change Advisory Board (CAB) oder die genehmigende Stelle |
| Endbenutzerakzeptanz | Bestätigung der Benutzer, dass die Änderung für sie funktioniert |
| Überprüfung nach der Änderung | War sie erfolgreich? Gab es Probleme? Gewonnene Erkenntnisse |

### Änderungstypen

- **Standardänderungen** sind risikoarm, routinemäßig und vorab genehmigt (zum Beispiel das Hinzufügen eines Benutzers zu einer Standardgruppe oder das Austauschen eines Toners).
- **Normale Änderungen** durchlaufen den vollständigen Prozess.
- **Notfalländerungen** beheben dringende Probleme wie eine aktiv ausgenutzte Schwachstelle oder einen Ausfall. Sie können schnell von einer kleineren Gruppe genehmigt werden, werden danach aber dokumentiert und überprüft.

### Change Advisory Board (CAB)

Ein CAB prüft normale Änderungen, kontrolliert Risiken, Zeitpläne sowie Konflikte mit anderen Änderungen und Geschäftsereignissen und genehmigt oder lehnt sie ab. In kleinen Organisationen kann das CAB aus dem IT-Leiter und einer Vertretung aus dem Fachbereich bestehen.

### Wartungsfenster

Ein Wartungsfenster ist ein vereinbarter Zeitraum für Änderungen, etwa Sonntag von 06:00 bis 08:00 Uhr, in dem die Auswirkungen am geringsten sind. Benutzer werden vorab informiert. Rund um kritische Geschäftsphasen wie das Ende des Geschäftsjahres können Änderungssperren (Change Freezes) gelten.

### Konfigurationsmanagement

Aktualisieren Sie nach einer Änderung Konfigurationsaufzeichnungen, Diagramme und Baselines, damit die Dokumentation der Realität entspricht. Nicht erfasste Änderungen stiften bei späterer Fehlersuche Verwirrung.

### Änderungen an Benutzer kommunizieren

Benutzer akzeptieren geplante Unterbrechungen deutlich besser als Überraschungen. Eine gute Änderungsankündigung nennt, was sich ändert, wann es stattfindet, wie lange es dauert, was die Benutzer bemerken werden, was sie tun sollten (Arbeit speichern, neu starten, erneut anmelden) und an wen sie sich wenden können. Versenden Sie die Mitteilung früh genug für die Planung, meist einige Tage vorher, und senden Sie am Tag selbst eine kurze Erinnerung. Bestätigen Sie nach der Änderung den Abschluss und teilen Sie mit, wie Probleme gemeldet werden können. Bei Änderungen, die die Arbeitsweise verändern, etwa bei einer neuen Anmeldemethode, fügen Sie eine kurze Anleitung mit Screenshots hinzu.

### Rollback in der Praxis

Ein Rollback-Plan ist nur nützlich, wenn er vor der Änderung durchdacht wurde. Er nennt den Punkt, an dem das Team den Rollback beschließt (zum Beispiel „wenn die Telefone bis 06:40 Uhr nicht funktionieren“), die genauen Schritte, die benötigte Zeit und wie bestätigt wird, dass das System wieder normal läuft. Konfigurationssicherungen unmittelbar vor der Änderung, VM-Snapshots und das vorherige Firmware-Abbild sind gängige Rollback-Werkzeuge. Üben Sie Rollbacks bei risikoreichen Änderungen in einer Testumgebung.

### Katalog der Standardänderungen

Führen Sie eine kurze Liste genehmigter Standardänderungen mit ihren Schritten: einen Drucker hinzufügen, genehmigte Software installieren, ein VPN-Profil zurücksetzen. Techniker können diese ohne CAB-Prüfung durchführen, was den Prozess schlank hält und dem CAB Zeit für echte Risiken lässt.

## So funktioniert es in der Praxis

So hätte das Firmware-Update des Switches ablaufen sollen:

```text
Änderungsantrag CR-2026-118
Zweck:        Freigegebenes Sicherheitsupdate für den Core-Switch installieren
Umfang:       Core-Switch SW-CORE-01; alle kabelgebundenen Benutzer, Telefone, Drucker
Typ:          Normal
Risiko:       Mittel (Neustart erforderlich; Standardkonfiguration kann sich ändern)
Tests:        Auf Ersatz-Switch im Labor eingespielt; Release Notes geprüft:
              Standard-VLAN-Verhalten ändert sich -> explizite VLAN-Konfiguration vor Upgrade ergänzen
Fenster:      Sonntag 06:00 bis 07:00 Uhr; Callcenter geschlossen
Plan:         1 laufende Konfiguration sichern; 2 explizite VLAN-Einstellungen hinzufügen;
              3 Firmware hochladen; 4 neu starten; 5 Ports, VLANs, Telefone und Drucker prüfen
Rollback:     Falls bis 06:40 Uhr nicht verifiziert, vorheriges Firmware-Abbild starten und Konfiguration wiederherstellen
Genehmigung:  CAB am Mittwoch; fachlich Verantwortlicher (Callcenter-Leitung) stimmt zu
Kommunikation: E-Mail an Mitarbeitende am Donnerstag; Statusseite während des Fensters
Nachprüfung:  Montags-Stand-up; Netzwerkdokumentation mit neuer Firmware-Version aktualisieren
```

### Beispiel für eine Notfalländerung

Eine kritische Schwachstelle in der VPN-Appliance wird aktiv ausgenutzt. Der IT-Leiter genehmigt telefonisch eine Notfalländerung, der Patch wird noch am selben Abend eingespielt, und die Änderung wird bei der nächsten CAB-Sitzung dokumentiert und überprüft. Geschwindigkeit ist erlaubt, das Auslassen der Dokumentation nicht.

### Arbeiten mit dem Prozess

Change-Management funktioniert, wenn es verhältnismäßig bleibt. Zu viel Papierkram bei kleinen Änderungen verleitet dazu, den Prozess zu umgehen. Nutzen Sie Standardänderungen für Routinearbeiten, halten Sie Formulare kurz und geben Sie dem CAB klare Informationen, damit Genehmigungen schnell erfolgen. Erfassen Sie fehlgeschlagene Änderungen und ihre Ursachen, denn wiederholte Fehlschläge zeigen, wo Tests oder Planung verbessert werden müssen.

Prüfen Sie den Änderungskalender jede Woche, damit zusammenhängende Änderungen nicht im selben Fenster kollidieren.

Halten Sie Konflikte und deren Lösung im Änderungsprotokoll fest.

### Vor dem Start die Wiederherstellungszeit prüfen

Am Sonntag steht eine Stunde zur Verfügung. Beim Probelauf brauchte das Team 12 Minuten zum Starten des alten Abbilds, 3 Minuten zum Wiederherstellen der Konfiguration und 5 Minuten zum Prüfen von Anrufen und Druckaufträgen. Die Arbeiten folgen aufeinander. Ab 06:40 Uhr bleiben genau 20 Minuten. Für einen zweiten Start oder die Suche nach einer Datei bleibt keine Reserve.

:::predict Was soll der Änderungsverantwortliche tun, wenn das vorherige Abbild um 05:55 Uhr fehlt?
Die Änderung zurückstellen. Das freigegebene Abbild beschaffen, mit dem Antrag abgleichen und den Zeitplan erneut abstimmen. Eine gesicherte Konfiguration allein stellt die alte Firmware nicht wieder her. Wer während der Suche beginnt, gefährdet das einzige Zeitfenster für den Rückfall.
:::

Legen Sie dem Antrag eine Prüfliste bei. Nennen Sie für jeden Test die zuständige Person, das Gerät und den erforderlichen Nachweis. Die Verbindungsanzeige am Telefonport sagt wenig darüber aus, ob ein Mitarbeiter Anrufe tätigen und entgegennehmen kann. Ein Drucker kann lokal eine Statusseite ausgeben und dennoch aus der Buchhaltung unerreichbar sein.

Erfassen Sie nach der Übung die tatsächliche Dauer jedes Wiederherstellungsschritts. Hat die Prüfung länger gedauert, setzen Sie beim nächsten Antrag den Entscheidungszeitpunkt früher an oder beantragen Sie ein längeres Fenster. Lassen Sie die Anpassung vor der Terminplanung vom Dienstverantwortlichen genehmigen.

```oca-lab
{
  "id": "aplus-l-2-4-2-window",
  "type": "branch",
  "title": "Über die Fortsetzung von CR-2026-118 entscheiden",
  "prompt": "Halten Sie sich auch kurz vor Ende des Zeitfensters an den genehmigten Plan.",
  "start": "verify",
  "nodes": {
    "verify": {
      "prompt": "Um 06:34 Uhr sind alle Ports aktiv. Das Testtelefon klingelt, aber beide Drucker der Buchhaltung haben noch keinen Auftrag erhalten. Was tun Sie?",
      "choices": [
        {
          "label": "Erfolg melden, weil der Switch Daten weiterleitet.",
          "verdict": "avoid",
          "outcome": "Zwei Abnahmetests fehlen.",
          "explain": "Beide Drucker gehören zum Umfang. Der Switch-Status allein belegt keine funktionierenden Warteschlangen."
        },
        {
          "label": "Aus der Buchhaltung drucken und das Ergebnis vor 06:40 Uhr festhalten.",
          "verdict": "best",
          "outcome": "Der Test prüft den betroffenen Dienst.",
          "explain": "Die gezielte Prüfung lässt noch Zeit für den vereinbarten Rückfall.",
          "next": "deadline"
        }
      ]
    },
    "deadline": {
      "prompt": "Es ist 06:40 Uhr. Beide Drucktests scheitern weiterhin. Der Techniker möchte noch zehn Minuten nach der Ursache suchen.",
      "choices": [
        {
          "label": "Den genehmigten Rückfall starten und den Dienstverantwortlichen informieren.",
          "verdict": "best",
          "outcome": "Die volle Zeit für die Wiederherstellung bleibt erhalten.",
          "explain": "Verwenden Sie das alte Abbild und die gesicherte Konfiguration. Prüfen Sie danach Telefonie und Druck erneut."
        },
        {
          "label": "Bis 06:50 Uhr weiter untersuchen.",
          "verdict": "avoid",
          "outcome": "Es blieben nur zehn Minuten.",
          "explain": "Der Probelauf erforderte zwanzig Minuten. Die Übergabe um 07:00 Uhr wäre gefährdet."
        }
      ]
    }
  }
}
```

:::warning Häufige Fehler
- **Änderungen während der Geschäftszeiten vornehmen**, „weil das Update verfügbar war“.
- **Kein Rollback-Plan**, oder ein Plan, der nie getestet wurde.
- **Release Notes überspringen** und geänderte Standardwerte übersehen.
- **Dokumentation nach der Änderung nicht aktualisieren**.
- **Jede Änderung als Notfall behandeln**, um das CAB zu umgehen.
:::

:::exam-lens Prüfungsschwerpunkt
- Erklären Sie die Elemente des Change-Managements: dokumentierter Prozess, Zweck, Umfang, Risikoanalyse, Testergebnisse, Rollback-Plan, Genehmigung durch das Change Board, Endbenutzerakzeptanz, Umsetzung und Überprüfung.
- Unterscheiden Sie Standard-, Normal- und Notfalländerungen.
- Erklären Sie Wartungsfenster, Änderungssperren und die Rolle des CAB.
:::

## Zusammenfassung

- Die meisten Ausfälle entstehen durch Änderungen; planen Sie sie sorgfältig.
- Jede normale Änderung hat Zweck, Umfang, Risiko, Testergebnisse, Rollback und Genehmigung.
- Planen Sie Änderungen in vereinbarten Wartungsfenstern und informieren Sie die Benutzer.
- Notfalländerungen laufen schnell ab, werden aber dokumentiert und überprüft.
- Aktualisieren Sie die Dokumentation nach jeder Änderung.
