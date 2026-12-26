---
id: aplus-l-2-4.6
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-4.6]
lang: de
title: "Unzulässige Inhalte, Datenschutz, Lizenzierung und Richtlinien"
summary: "Was Techniker beim Auffinden unzulässiger Inhalte oder eines Richtlinienverstoßes tun müssen (Erstreaktion, Beweismittelkette, Dokumentation), wie Lizenzmodelle und DRM funktionieren und wie Datenschutzregeln für PII, PHI und Zahlungsdaten die tägliche Support-Arbeit beeinflussen."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
    title: "NIST SP 800-61 Rev. 3 Incident Response Recommendations"
    checked: 2026-11-24
    expect: ["incident response"]
  - url: https://www.pcisecuritystandards.org/standards/
    title: "PCI Security Standards"
    checked: 2026-11-24
    expect: ["pci dss"]
  - url: https://www.microsoft.com/en-us/licensing/default
    title: "Microsoft Licensing"
    checked: 2026-11-24
    expect: ["licensing"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Während ein Techniker die Dateien eines Benutzers auf einen neuen Laptop überträgt, entdeckt er einen Ordner mit Bildern, die gegen die Unternehmensrichtlinie und möglicherweise gegen das Gesetz verstoßen. In derselben Woche findet ein anderer Techniker auf einem gemeinsam genutzten Desktop eine Tabellenkalkulation mit Kundenkartennummern, und ein Abteilungsleiter bittet den Helpdesk, eine Kopie einer Design-Anwendung „von der CD aus meinem früheren Job“ zu installieren. Für jede dieser Situationen gibt es klare Regeln darüber, was zu tun ist, was zu unterlassen ist und wer informiert werden muss.
:::

## Was Sie wissen müssen

### Reaktion auf Vorfälle mit unzulässigen Inhalten

Wenn ein Techniker auf unzulässige Inhalte oder Aktivitäten stößt (illegales Material, Richtlinienverstöße, Hinweise auf Betrug):

1. **Identifizieren** Sie, was Sie gefunden haben, ohne weitere Dateien zu öffnen oder tiefer zu suchen als nötig.
2. **Melden** Sie den Fund über den vorgeschriebenen Meldeweg: Vorgesetzte, Sicherheitsteam, Personalabteilung oder Rechtsabteilung, je nach Richtlinie. Besprechen Sie den Vorfall nicht mit Kolleginnen, Kollegen oder dem Benutzer.
3. **Sichern** Sie die Beweise: löschen, kopieren, verschieben oder verändern Sie nichts. Belassen Sie das Gerät im vorgefundenen Zustand oder verwahren Sie es sicher gemäß Anweisung.
4. **Beweismittelkette (Chain of Custody)**: Wird das Gerät als Beweismittel eingezogen, dokumentieren Sie, wer es wann entgegengenommen hat und welche Schritte erfolgt sind, damit es vor Gericht verwertbar bleibt.
5. **Dokumentieren** Sie Ihre Handlungen mit Uhrzeiten und sachlichen Fakten, nicht mit Vermutungen.

Techniker ermitteln nicht auf eigene Faust. Das Verändern von Beweismitteln, selbst in guter Absicht, kann diese unbrauchbar machen und gegen das Gesetz verstoßen.

### Lizenzierung

| Modell | Bedeutung |
|---|---|
| Pro Benutzer (Per User) | Jede namentlich benannte Person benötigt eine Lizenz |
| Pro Gerät / Arbeitsplatz (Per Device / Per Seat) | Jedes Gerät benötigt eine Lizenz |
| Gleichzeitig (Concurrent) | Eine festgelegte Anzahl an Nutzern zur selben Zeit |
| Abonnement (Subscription) | Regelmäßige Zahlung; funktioniert bei Nichtverlängerung nicht mehr |
| Unbefristet (Perpetual) | Einmalig für eine Version erworben; Aktualisierungen können extra kosten |
| Open Source | Kostenfrei nutzbar unter Lizenzbedingungen (GPL, MIT, Apache), die Auflagen enthalten können |
| Private versus geschäftliche Nutzung | Viele „kostenlose“ Lizenzen gelten nur privat; geschäftliche Nutzung erfordert eine kommerzielle Lizenz |
| EULA | Endbenutzer-Lizenzvertrag: die rechtlichen Nutzungsbedingungen |

**Digital Rights Management (DRM)** schränkt das Kopieren oder Nutzen von Medien und Software technisch ein. **Gültige Lizenzen** müssen nachverfolgt werden: Unlizenzierte Nutzung setzt das Unternehmen Prüfungen, Bußgeldern und Sicherheitsrisiken durch manipulierte Software aus. Software von Datenträgern eines früheren Arbeitgebers zu installieren ist nicht zulässig, da die Lizenz jenem Arbeitgeber gehört.

### Regulierte Daten

- **PII (personenbezogene Daten, Personally Identifiable Information)**: Namen, Adressen, Ausweisnummern, E-Mail-Adressen und andere Angaben, die eine Person identifizieren. Geschützt durch Datenschutzgesetze wie die EU-DSGVO.
- **PHI (geschützte Gesundheitsdaten, Protected Health Information)**: Krankenakten und zugehörige Daten; in vielen Ländern durch besondere Gesundheitsdatenschutzgesetze geschützt.
- **PCI-Daten (Payment Card Industry)**: Kartennummern und zugehörige Zahlungsdaten; der PCI-DSS-Standard legt Sicherheitsanforderungen für alle fest, die diese speichern, verarbeiten oder übertragen.
- **Behördliche und exportkontrollierte Daten**: eingestufte oder kontrollierte Informationen mit speziellen Handhabungsvorschriften.
- **Aufbewahrungsfristen (Data Retention)**: Gesetze und Richtlinien, die festlegen, wie lange Daten gespeichert und wann sie gelöscht werden müssen.

Techniker kommen mit diesen Daten mittelbar in Berührung, wenn sie Geräte reparieren und Dateien verschieben. Grundregeln: greifen Sie nur auf das zu, was für die Aufgabe nötig ist, kopieren Sie keine Daten auf private Geräte, melden Sie Daten an unzulässigen Speicherorten und halten Sie Aufbewahrungs- und Löschvorgaben ein.

### Richtlinien

Richtlinien zur akzeptablen Nutzung (AUP), Datenverarbeitungsrichtlinien, BYOD-Richtlinien und Datenschutzhinweise legen für Benutzer und Personal fest, was erlaubt ist. Techniker setzen technische Kontrollen durch und melden Verstöße; sie erteilen keine Ausnahmen im Alleingang.

### Software-Lizenzprüfungen

Hersteller können prüfen, wie ihre Software eingesetzt wird. Bewahren Sie Kaufbelege auf, verwalten Sie Lizenzschlüssel in einem sicheren System und führen Sie ein genaues Software-Inventar, idealerweise mithilfe eines Erkennungswerkzeugs. Entfernen Sie Software von Geräten, die sie nicht mehr benötigen, damit Lizenzen für andere frei werden.

### Zugriff begrenzen und versehentliche Offenlegung eindämmen

Tauchen regulierte Daten am falschen Ort auf, halten Sie die Reaktion eng begrenzt. Senden Sie die Datei nicht an sich selbst, andere Techniker oder die Führungskraft des Benutzers, um sie vermeintlich bequem zu verschieben. Stoppen Sie den Vorgang, der die Daten weiterverbreiten könnte, notieren Sie Ort und Zeitpunkt und melden Sie den Fund über den genehmigten Sicherheitskanal. Datenverantwortliche oder Incident-Leitung müssen jede Verschiebung, Löschung, Sicherungsprüfung oder Beweissicherung anweisen. Halten Sie notwendige Fakten in einem eingeschränkt zugänglichen Vorfallsdatensatz fest und vermeiden Sie Kartennummern, Gesundheitsangaben oder nicht relevante persönliche Daten in gewöhnlichen Ticketnotizen.

Die Datenart kann bestimmen, welches Team und Verfahren beteiligt werden. Sie berechtigt Techniker jedoch nicht, über den zugewiesenen Auftrag hinaus zu ermitteln. Eine Tabelle mit Kartennummern kann eine PCI-Reaktion erfordern; ein Ordner mit Gesundheitsdaten möglicherweise die Datenschutz- oder Compliance-Stelle. Folgen Sie Richtlinien und geltenden Aufbewahrungsvorgaben der Organisation. Nehmen Sie nicht an, dass das Löschen einer sichtbaren Kopie auch synchronisierte oder gesicherte Kopien entfernt, und durchsuchen Sie solche Kopien nicht ohne Anweisung.

Für Softwarelizenzen gilt dieselbe Sorgfalt. Prüfen Sie vor der Installation, ob die Lizenz für den vorgesehenen Benutzer oder das Gerät und die geschäftliche Nutzung gilt. Verwahren Sie Schlüssel im genehmigten sicheren System, nicht im Ticket oder in freigegebenen Dokumenten. Leiten Sie Fragen bei einer Lizenzprüfung über den benannten Verantwortlichen mit Inventar und Kaufnachweis weiter. Installieren Sie keine Kopie eines früheren Arbeitgebers und umgehen Sie einen Kaufantrag nicht mit gecrackter Software.

## So funktioniert es in der Praxis

```text
Unzulässige Bilder bei der Dateiübertragung gefunden:
  - Übertragung stoppen; keine weiteren Dateien öffnen; Ordnerpfad und Uhrzeit notieren
  - IT-Leitung / Sicherheitsverantwortliche gemäß Richtlinie anrufen; Benutzer nicht informieren
  - Alten Laptop gemäß Anweisung eingeschaltet lassen; mit Chain-of-Custody-Formular übergeben:
    Gegenstand, Seriennummer, von, an, Datum/Uhrzeit, Unterschrift, Grund
  - Sachliche Notizen in einem zugriffsbeschränkten Vorfallsprotokoll erfassen (nicht in der normalen Ticket-Warteschlange)

Kartennummern in einer freigegebenen Tabelle:
  - Dem Sicherheitsteam melden (möglicher PCI-DSS-Verstoß)
  - Datei nicht per E-Mail versenden oder kopieren; der Datenverantwortliche verschiebt sie auf ein
    freigegebenes System oder löscht sie gemäß Anweisung; Sicherungen und Synchronisationskopien prüfen
  - Eine DLP-Regel vorschlagen, die Kartennummern in Dokumenten erkennt

„Installation von der CD aus meinem alten Job“:
  - Höflich ablehnen; erklären, dass die Lizenz dem anderen Unternehmen gehört
  - Beschaffungsantrag für eine ordnungsgemäße Lizenz stellen oder eine freigegebene Alternative vorschlagen
```

### Datenschutz während Support-Sitzungen

Fragen Sie bei Fernwartungs- oder Vor-Ort-Einsätzen nach, bevor Sie persönliche Dateien oder E-Mails ansehen, schließen Sie Fenster, die für die Aufgabe nicht benötigt werden, und fertigen Sie keine Screenshots an, auf denen unbeteiligte personenbezogene Daten zu sehen sind. Fernwartungswerkzeuge sollten dem Benutzer anzeigen, dass eine Sitzung aktiv ist, und ihm ermöglichen, sie zu beenden. Protokollieren Sie Sitzungen, damit nachvollziehbar ist, wer worauf zugegriffen hat.

Wenn Sie unsicher sind, wie Sie mit sensiblen Daten oder Inhalten umgehen sollen, auf die Sie stoßen, halten Sie inne und fragen Sie vor dem Handeln Ihre Führungskraft oder das Sicherheitsteam. Eine kurze Verzögerung ist immer besser als eine gut gemeinte Aktion, die Beweismittel zerstört, regulierte Daten weiter verbreitet oder gegen einen Lizenzvertrag verstößt. Dokumentieren Sie die Frage und die Antwort zur späteren Nachvollziehbarkeit im zugriffsbeschränkten Protokoll.

Halten Sie Richtlinien, Ansprechpartner und das Meldeformular für jeden Techniker leicht auffindbar bereit.

```oca-lab
{
  "id": "aplus-l-2-4-6-prohibited-content-response",
  "type": "branch",
  "title": "Auf einen Fund unzulässiger Inhalte reagieren",
  "prompt": "Wählen Sie Maßnahmen, die Personen schützen, Beweise erhalten und die Reaktion auf die Rolle der Techniker beschränken.",
  "start": "found",
  "nodes": {
    "found": {
      "prompt": "Bei der Übertragung von Benutzerdateien scheint ein Ordner unzulässiges Material zu enthalten. Der Kopiervorgang läuft noch. Was sollten Sie zuerst tun?",
      "choices": [
        {
          "label": "Die Übertragung ohne weitere Einsicht stoppen, Ordnerpfad und Zeitpunkt notieren und den Fund über den vorgesehenen Vorfallskanal melden.",
          "next": "preserve",
          "verdict": "best",
          "outcome": "Die Technikerin oder der Techniker begrenzt die Offenlegung und eskaliert den Fund",
          "explain": "Techniker sollen nicht selbst ermitteln. Weitere Übertragung zu stoppen, Grunddaten festzuhalten und den Fund nach Richtlinie zu melden, verringert die Verbreitung. Die Incident-Leitung steuert die Beweissicherung."
        },
        {
          "label": "Weitere Dateien öffnen, um den Inhalt zu bestätigen, und dann den Ordner löschen, damit der Benutzer nicht darauf zugreifen kann.",
          "verdict": "avoid",
          "outcome": "Beweise und Datenschutz können verändert werden",
          "explain": "Weitere Inhalte zu öffnen überschreitet den Auftrag. Eine Löschung kann Beweise verändern oder Aufbewahrungsvorgaben verletzen. Melden Sie den Fund und warten Sie auf Anweisungen."
        }
      ]
    },
    "preserve": {
      "prompt": "Die Sicherheitsleitung bittet Sie, den Laptop zu übergeben. Welche Angaben gehören in das Übergabeprotokoll?",
      "choices": [
        {
          "label": "Gerätekennung, übergebende und übernehmende Person, Datum und Uhrzeit sowie ausgeführte Maßnahme im genehmigten, zugriffsbeschränkten Vorfallsformular festhalten.",
          "verdict": "best",
          "outcome": "Die Verwahrung wird mit sachlichen Angaben dokumentiert",
          "explain": "Die Beweismittelkette benennt das Objekt und jede Übergabe, damit spätere Prüfer sehen, wer wann damit umgegangen ist. Halten Sie Notizen sachlich und zugriffsbeschränkt."
        },
        {
          "label": "Screenshots und eine Kopie des Ordners an das ganze IT-Team mailen, damit alle vom Fund wissen.",
          "verdict": "avoid",
          "outcome": "Sensible Inhalte werden außerhalb des Einsatzteams verbreitet",
          "explain": "Kopieren oder breit Teilen kann weitere Personen exponieren und Beweise verändern. Nutzen Sie den genehmigten Vorfallskanal und überlassen Sie der Incident-Leitung die Zugriffskontrolle."
        }
      ]
    }
  },
  "trademark": "Illustrative Übung zur Reaktion auf Vorfälle auf Grundlage öffentlicher Leitlinien. OpenCert Academy ist nicht mit NIST oder CompTIA verbunden und wird von diesen nicht unterstützt."
}
```

:::warning Häufige Fehler
- **Selbst ermitteln** oder Kolleginnen und Kollegen zeigen, was Sie gefunden haben.
- **Beweismittel löschen oder verschieben.**
- **Fehlende Nachweise zur Beweismittelkette** für Geräte, die an Ermittler übergeben werden.
- **Software ohne gültige Lizenz installieren** oder private Lizenzen geschäftlich nutzen.
- **Sensible Daten per E-Mail versenden**, um sie „an einen sicheren Ort zu bringen“.
:::

:::predict Während einer Dateiübertragung entdecken Sie einen Ordner, der unzulässige Bilder zu enthalten scheint. Die Übertragung läuft noch, und die Incident-Leitung hat sich nicht gemeldet. Sollten Sie mehrere Dateien öffnen, um den Inhalt vor der Meldung zu bestätigen?
Nein. Stoppen Sie die Übertragung, sofern dies ohne Änderung der Quelle möglich ist, öffnen Sie keine weiteren Dateien und notieren Sie Pfad und Zeitpunkt. Melden Sie den Fund über den in der Richtlinie vorgesehenen Kanal und bewahren Sie das Gerät nach Anweisung auf. Kopieren oder löschen Sie das Material nicht und sprechen Sie nicht darüber. Die Incident-Leitung bestimmt Beweissicherung und weitere Prüfung.
:::

:::exam-lens Prüfungsschwerpunkt
- Wenden Sie das Verfahren bei unzulässigen Inhalten an: identifizieren, über vorgesehene Wege melden, Beweise sichern, Beweismittelkette einhalten, dokumentieren.
- Erklären Sie Lizenzmodelle, EULAs, DRM, Open Source, private versus geschäftliche Nutzung und Lizenzverfolgung.
- Erkennen Sie regulierte Daten: PII, PHI, PCI, behördliche Daten sowie Aufbewahrungspflichten.
- Befolgen Sie Richtlinien wie AUPs und Datenschutzregeln im Support-Alltag.
:::

## Zusammenfassung

- Bei unzulässigem Fund: stoppen, melden, sichern, dokumentieren; nicht allein ermitteln.
- Die Beweismittelkette hält Beweise verwertbar.
- Jedes installierte Programm benötigt eine für den Einsatzzweck gültige Lizenz.
- PII, PHI und Kartendaten erfordern besondere Handhabung und eine Meldung bei Fehlplatzierung.
- Greifen Sie nur auf die Daten zu, die für Ihre Aufgabe erforderlich sind.
