---
id: ccsp-l-2.7
exam: isc2-ccsp
exam_version: Exam outline effective 2026-08-01
objective_ids:
- ccsp-2.7
lang: de
title: Datenaufbewahrung, Löschung, Archivierung und Legal Hold
summary: Wie Sie Richtlinien zur Datenaufbewahrung in der Cloud planen und umsetzen, Löschverfahren und -mechanismen einschließlich Cryptographic
  Erase einsetzen, Archivierungsprozesse und Wiederauffindbarkeit sicherstellen sowie Legal Holds anwenden.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/88/r1/final
  title: NIST SP 800-88 Rev. 1, Guidelines for Media Sanitization
  checked: 2026-11-24
  expect:
  - sanitization
- url: https://csrc.nist.gov/glossary/term/cryptographic_erase
  title: Cryptographic erase (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - cryptographic erase
- url: https://commission.europa.eu/law/law-topic/data-protection_en
  title: Data protection (European Commission)
  checked: 2026-11-24
  expect:
  - data protection
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Szenario
Ein Telekommunikationsunternehmen speichert Verbindungsdaten, Kundenverträge, Support-Aufzeichnungen und Marketingdaten in mehreren Cloud-Diensten. Einige Datensätze werden „für alle Fälle“ unbegrenzt aufbewahrt, andere werden nach 30 Tagen gelöscht, obwohl das Steuerrecht sieben Jahre verlangt, und als im vergangenen Jahr ein Rechtsstreit begann, stellte die Rechtsabteilung fest, dass Support-Aufzeichnungen bereits durch eine automatische Regel gelöscht worden waren. Die neue Leitung für Data Governance bittet den Cloud-Sicherheitsmanager, Aufbewahrung, Löschung, Archivierung und Legal Hold sauber zu gestalten.
:::

## Was Sie wissen müssen

### Aufbewahrungsrichtlinien

Eine **Aufbewahrungsrichtlinie** (Retention Policy) legt je Datenkategorie fest, wie lange Daten gespeichert werden, warum (gesetzlicher, regulatorischer, vertraglicher oder geschäftlicher Grund), wo, in welcher Form und wer dafür verantwortlich ist. Sie gleicht zwei gegenläufige Anforderungen aus:

- **Lange genug aufbewahren**: Gesetze und Vorschriften (Steuer-, Finanz-, Telekommunikations-, Gesundheitsrecht), Verträge, Prozessrisiken, geschäftlicher Bedarf.
- **Nicht länger als nötig aufbewahren**: Datenschutzprinzipien wie die Speicherbegrenzung nach der DSGVO, Schadenausmaß bei Sicherheitsvorfällen, Speicherkosten.

Ein **Aufbewahrungsplan** (Retention Schedule) führt Kategorien mit Fristen und Auslösern auf („7 Jahre nach Vertragsende“, „30 Tage nach Anruf“).

### Löschverfahren und -mechanismen

- **Logische Löschung** entfernt Daten aus der Anwendungssicht; Kopien können in Backups, Replikaten und Protokollen verbleiben.
- **Lebenszyklusregeln** (Lifecycle Rules) im Cloud-Speicher löschen Objekte nach einer Frist automatisch.
- **Datenbanklöschung** durch Bereinigungsjobs (Purge Jobs) und Ablaufmechanismen (Time to Live), sofern unterstützt.
- **Cryptographic Erase**: Das Vernichten der Schlüssel, mit denen Daten verschlüsselt sind, macht alle Kopien unlesbar, einschließlich derer auf Datenträgern, auf die der Kunde nicht zugreifen kann.
- **Datenträgerbereinigung durch den Anbieter**: abgedeckt durch die Prozesse des Anbieters (Verfahren nach NIST SP 800-88) und Testatberichte.
- **Nachweis**: protokollieren, was wann durch welchen Prozess gelöscht wurde und wie Backups auslaufen.

### Archivierung

**Archivierung** verlagert nicht mehr aktive Daten in kostengünstigeren Langzeitspeicher und hält sie über die Aufbewahrungsfrist hinweg abrufbar und unverändert:

- Archiv-Speicherklassen nutzen und dabei Abrufzeiten und -kosten berücksichtigen.
- Integrität schützen (Hashes, Object Lock, Write-Once-Speicher).
- Daten **lesbar** halten: Formate, Schemata und Software, die in zehn Jahren zum Lesen benötigt werden, sowie die Schlüssel aufbewahren.
- Dokumentieren, wie Archive abgerufen werden, und den Abruf regelmäßig testen.
- Zugriffskontrolle und Verschlüsselung wie bei Produktivdaten anwenden.

### Legal Hold

Ein **Legal Hold** (Litigation Hold) setzt die reguläre Löschung für Daten aus, die für ein laufendes oder absehbares Gerichtsverfahren, eine Untersuchung oder ein Audit relevant sind. Er setzt Aufbewahrungspläne außer Kraft, bis die Rechtsabteilung ihn freigibt. Anforderungen:

- Ein Prozess, mit dem die Rechtsabteilung Holds schnell verhängen und den Umfang angeben kann (Verantwortliche, Systeme, Zeiträume, Schlüsselwörter).
- Technische Möglichkeit, Daten am Ort zu sichern (Hold-Funktionen in SaaS und Speicher, Object Lock im Legal-Hold-Modus, Aussetzen von Lebenszyklusregeln und Schlüsselvernichtung).
- Information an zuständige Personen, Daten nicht zu löschen.
- Nachweise darüber, wann Holds begonnen und geendet haben.
- Gerichtsverwertbare Sicherung, damit Beweismittel vollständig und unverändert bleiben.

### Aufbewahrung in SaaS und Backups

SaaS-Dienste bewahren gelöschte Elemente häufig für festgelegte Zeiträume in Papierkörben, Versionsverläufen und Anbieter-Backups auf. Kennen Sie diese Zeiträume für jeden Dienst, konfigurieren Sie Aufbewahrungsrichtlinien innerhalb der SaaS-Lösung, sofern verfügbar, und nehmen Sie sie in den Aufbewahrungsplan auf. Richten Sie Ihre eigene Backup-Aufbewahrung nur dort an den längsten Aufbewahrungsfristen aus, wo es nötig ist; lange Backup-Aufbewahrung hält gelöschte personenbezogene Daten weiter am Leben. Viele Organisationen führen kurze operative Backups (Wochen) und separate, kuratierte Archive für lange Aufbewahrungsfristen, statt vollständige Backups über Jahre vorzuhalten.

## So funktioniert es in der Praxis

Das Konzept des Managers für das Telekommunikationsunternehmen:

1. **Aufbewahrungsplan**, abgestimmt mit Rechtsabteilung und Fachbereichen:

| Kategorie | Aufbewahrung | Auslöser | Speicher |
|---|---|---|---|
| Verbindungsdatensätze | 12 Monate | Anrufdatum | Data Warehouse, danach gelöscht |
| Abrechnungs- und Steuerdaten | 7 Jahre | Geschäftsjahresende | Archiv mit Object Lock |
| Kundenverträge | 7 Jahre | Vertragsende | Dokumentenmanagement, danach Archiv |
| Support-Anrufaufzeichnungen | 2 Jahre | Anrufdatum | Objektspeicher mit Lebenszyklusregel |
| Marketingprofile | 24 Monate Inaktivität | Letzte Aktivität | CRM, danach gelöscht |

2. **Mechanismen**: Lebenszyklusregeln je Bucket, Ablauf von Warehouse-Partitionen, CRM-Bereinigungsjobs sowie Verschlüsselungsschlüssel je Kategorie, sodass ganze Kategorien am Ende der Aufbewahrung per Crypto-Erase gelöscht werden können.
3. **Archiv**: Abrechnungsdaten im Archivspeicher mit Object Lock im Compliance-Modus für 7 Jahre; jährlicher Abruftest einer Zufallsstichprobe.
4. **Legal-Hold-Prozess**: Die Rechtsabteilung eröffnet einen Hold im Ticketsystem; das Datenteam richtet Holds in den SaaS-Werkzeugen ein, setzt Legal Hold auf die betroffenen Objekte (wodurch Löschungen unabhängig von Lebenszyklusregeln blockiert werden) und setzt die Schlüsselvernichtung für betroffene Kategorien aus; der Hold-Datensatz dokumentiert Umfang und Datum.
5. **Löschnachweise**: monatlicher Bericht der Löschjobs mit Zählwerten sowie Ablaufdaten der Backups.

```
Legal Hold LH-2026-014
Umfang: Support-Aufzeichnungen für Konten 100233, 100877; 2025-01-01 bis 2026-06-30
Systeme: Aufzeichnungs-Bucket (Object Legal Hold auf 1.412 Objekten gesetzt), CRM-Fallnotizen (Hold angewendet)
Schlüsselvernichtung: ausgesetzt für Schlüssel "support-recordings-2025"
Ausgestellt: 2026-11-10 durch Rechtsabteilung; Freigabe: ausstehend
```

Im nächsten Rechtsstreit bleiben die Aufzeichnungen erhalten, obwohl die zweijährige Lebenszyklusregel einige davon gelöscht hätte.

### Löschanträge von betroffenen Personen

Datenschutzgesetze gewähren Betroffenen in vielen Fällen ein Recht auf Löschung. Löschanträge müssen innerhalb gesetzlicher Fristen alle Kopien erreichen, außer soweit eine gesetzliche Aufbewahrungspflicht oder ein Legal Hold besteht. Erläutern Sie die Handhabung von Backups in den Datenschutzhinweisen (Daten in Backups laufen gemäß dem Backup-Zeitplan ab und werden nicht in Produktivsysteme zurückgespielt).

### Praxisbeispiel: Datenträger aussondern

Ein Speichergerät wird außer Betrieb genommen, nachdem darauf regulierte Datensätze gespeichert waren. Die Anlagenverantwortliche prüft zuerst die Datenklassifizierung, Aufbewahrungspflichten und ob das Gerät wiederverwendet, zurückgegeben oder vernichtet wird. Das Bereinigungsverfahren muss zum Medium und zum Ziel passen. Eine gewöhnliche Dateilöschung belegt nicht, dass verbliebene Daten unwiederbringlich sind. Bei einem vom Anbieter verwalteten Gerät sind vertraglich vorgesehene Bereinigungsnachweise einzuholen und dem Anlagendatensatz zuzuordnen. Bei einem intern kontrollierten Gerät dokumentiert eine autorisierte Person das Verfahren, die Gerätekennung, das Datum und das Prüfergebnis. Lässt sich das Verfahren nicht verifizieren, bleibt das Gerät unter kontrollierter Verwahrung und wird eine genehmigte Alternative angefordert. Eine Wiederverwendung setzt die Gewissheit voraus, dass die vorherigen Informationen der nächsten autorisierten Person nicht mehr zugänglich sind. Aus dem Datensatz sollte außerdem hervorgehen, wer die Aussonderung genehmigt hat und wohin der Datenträger gelangt ist. So entsteht eine nachvollziehbare Entscheidung, ohne die Daten bei der Entsorgung offenzulegen.

:::predict Ein Archiv erreicht den festgelegten Ablaufzeitpunkt, während eine rechtliche Aufbewahrungssperre mehrere Datensätze betrifft. Wie sollte das Speicherteam mit dem Entsorgungsauftrag umgehen?
Die Entsorgung der betroffenen Datensätze aussetzen, den Umfang der Sperre mit der Rechtsberatung bestätigen und die einschlägigen Kopien samt Zugriffshistorie aufbewahren. Nicht betroffene Datensätze für die reguläre Aufbewahrungsprüfung getrennt behandeln. Vor Aufnahme des geschützten Materials in die Vernichtungsliste eine dokumentierte Aufhebung der Sperre verlangen.
:::

```oca-lab
{
  "id": "ccsp-2-7-review",
  "type": "branch",
  "title": "Einen Auftrag zur Archiventsorgung prüfen",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Ein Entsorgungsauftrag umfasst ein in einer Aufbewahrungssperre genanntes Archiv. Was sollte die verwahrende Person zuerst tun?",
      "choices": [
        {
          "label": "Den Auftrag ausführen, weil die Aufbewahrungsfrist abgelaufen ist.",
          "verdict": "avoid",
          "outcome": "Erforderliche Belege könnten verloren gehen.",
          "explain": "Der Fristablauf hebt eine Sperre nicht auf."
        },
        {
          "label": "Die Entsorgung dieses Archivs anhalten und den Umfang mit der Rechtsberatung bestätigen.",
          "verdict": "best",
          "outcome": "Die relevanten Datensätze bleiben verfügbar.",
          "explain": "Für betroffene Inhalte kann die Sperre die planmäßige Entsorgung verhindern.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Die Rechtsberatung hebt die Sperre auf. Welche Belege sind erforderlich, bevor der Entsorgungsauftrag geschlossen wird?",
      "choices": [
        {
          "label": "Weitere Pflichten prüfen und anschließend Genehmigungs- und Bereinigungsnachweise für zulässige Datenträger aufbewahren.",
          "verdict": "best",
          "outcome": "Die Entsorgungsentscheidung ist nachvollziehbar dokumentiert.",
          "explain": "Mit der Aufhebung entfällt eine Einschränkung. Andere Aufbewahrungspflichten und Regeln zum Umgang mit Datenträgern gelten weiterhin."
        },
        {
          "label": "Das Gerät als vernichtet kennzeichnen, sobald die Sperre aufgehoben ist.",
          "verdict": "avoid",
          "outcome": "Der Datensatz würde eine nicht überprüfte Handlung behaupten.",
          "explain": "Die rechtliche Freigabe belegt nicht, was mit dem Datenträger geschehen ist."
        }
      ]
    }
  },
  "prompt": "Ein Archiv erreicht den festgelegten Ablaufzeitpunkt, während eine rechtliche Aufbewahrungssperre mehrere Datensätze betrifft. Wie sollte das Speicherteam mit dem Entsorgungsauftrag umgehen?"
}
```

:::warning Häufige Fehler
- **Alles für immer aufbewahren.** Das erhöht die Folgen von Sicherheitsvorfällen und verstößt gegen Datenschutzregeln. Legen Sie Fristen je Kategorie fest.
- **Vor gesetzlichen Mindestfristen löschen.** Das kann gegen Steuer- oder Branchenvorschriften verstoßen. Klären Sie Pflichten mit der Rechtsabteilung.
- **Backups und Replikate vergessen.** Gelöschte Daten überleben an anderer Stelle. Planen Sie deren Ablauf oder Crypto-Erase.
- **Archive, die niemand lesen kann.** Formate und Schlüssel gehen verloren. Testen Sie den Abruf und bewahren Sie die Werkzeuge auf.
- **Lebenszyklusregeln, die Legal Holds ignorieren.** Beweismittel werden vernichtet. Sorgen Sie dafür, dass Holds Löschungen übersteuern.
- **Keine Löschnachweise.** Sie können Compliance nicht belegen. Protokollieren Sie Löschjobs.

- **Legal Holds nur per E-Mail anweisen.** Menschen vergessen es und Systeme löschen weiter. Setzen Sie Holds technisch in jedem System um.
:::

:::exam-lens Prüfungsschwerpunkt
- Aufbewahrungsrichtlinien erstellen, die rechtliche Anforderungen und Datenschutzprinzipien ausbalancieren.
- Löschmechanismen einschließlich Lebenszyklusregeln und Cryptographic Erase auswählen und überprüfen.
- Archive so gestalten, dass sie integer, lesbar und abrufbar bleiben.
- Legal Holds umsetzen, die reguläre Löschungen außer Kraft setzen.
:::

## Zusammenfassung

- Aufbewahrungspläne legen fest, wie lange, warum und wo Daten gespeichert werden.
- Löschungen müssen alle Kopien erfassen; Cryptographic Erase deckt ab, worauf Sie nicht direkt zugreifen können.
- Archive müssen integer, lesbar und abrufbar bleiben.
- Legal Holds setzen Löschungen für relevante Daten bis zur Freigabe aus.
- Bewahren Sie Nachweise über Löschungen und Holds auf.
- Beziehen Sie SaaS-Papierkörbe und Backups in den Aufbewahrungsplan ein.
