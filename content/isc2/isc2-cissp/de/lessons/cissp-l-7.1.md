---
id: cissp-l-7.1
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-7.1
lang: de
title: Ermittlungen verstehen und ordnungsgemäß durchführen
summary: 'Wie Beweise so gesichert und behandelt werden, dass sie verwertbar bleiben: der forensische Prozess von der Sicherung bis zum Bericht,
  Order of Volatility, Chain of Custody, Ermittlungstechniken, forensische Werkzeuge und häufige digitale Artefakte.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/86/final
  title: SP 800-86, Guide to Integrating Forensic Techniques into Incident Response (NIST)
  checked: 2026-11-25
  expect:
  - forensic
- url: https://csrc.nist.gov/glossary/term/chain_of_custody
  title: Chain of custody (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - chain of custody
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
An einem Freitagnachmittag meldet der Finanzdirektor, dass ein leitender Buchhalter vor seiner Kündigung möglicherweise Bankdaten von Kunden auf ein privates Cloud-Konto kopiert hat. HR möchte dem Mitarbeiter sofort kündigen, die Rechtsabteilung weist darauf hin, dass der Fall vor Gericht landen könnte, und ein übereifriger IT-Techniker hat sich bereits auf dem Laptop des Mitarbeiters angemeldet, "um mal nachzusehen". Der CISO stoppt jeden weiteren Zugriff und zieht die Einsatzleitung hinzu. Die Ermittlung muss klären, was geschehen ist, und dabei jedes Beweisstück verwertbar halten, unabhängig davon, ob der Fall als interne Disziplinarmaßnahme, Zivilklage oder Strafanzeige endet.
:::

## Was Sie wissen müssen

### Ermittlungsarten und Beweismaßstäbe

Die Art der Ermittlung bestimmt, wie streng die Beweisbehandlung sein muss. Administrative Ermittlungen prüfen interne Richtlinienverstöße. Zivilverfahren erfordern ein **Überwiegen der Beweise (Preponderance of Evidence)**. Strafverfahren erfordern den Beweis **ohne jeden vernünftigen Zweifel (Beyond a Reasonable Doubt)**. Aufsichtsrechtliche Ermittlungen folgen den Regeln der jeweiligen Behörde. Da aus einem internen Fall ein Rechtsstreit werden kann, besteht die sichere Praxis darin, Beweise von Anfang an so zu behandeln, als könnten sie vor Gericht verwendet werden.

### Der forensische Prozess

NIST SP 800-86 beschreibt vier Phasen:

| Phase | Ziel | Beispiele |
|---|---|---|
| Sicherung (Collection) | Daten identifizieren, kennzeichnen, protokollieren und erfassen unter Wahrung der Integrität | Datenträger-Images, Arbeitsspeicherabzüge, Protokollexporte, Fotos |
| Untersuchung (Examination) | Große Datenmengen verarbeiten, um relevante Elemente zu finden | Filterung, Stichwortsuche, Dateiwiederherstellung, Dekodierung |
| Analyse (Analysis) | Schlussfolgerungen aus den untersuchten Daten ziehen | Zeitachsen (Timelines), Ereigniskorrelation, Zuordnung von Handlungen |
| Berichterstattung (Reporting) | Ergebnisse, Methoden und Grenzen darstellen | Schriftlicher Bericht, Sachverständigengutachten |

### Grundsätze der Beweissicherung

- **Das Original nicht verändern.** Arbeiten Sie an forensischen Kopien, nicht am Originaldatenträger. Verwenden Sie beim Erstellen von Datenträger-Images **Write-Blocker**.
- **Reihenfolge der Flüchtigkeit (Order of Volatility)**: Sichern Sie die flüchtigsten Daten zuerst, da sie am schnellsten verloren gehen: CPU-Register und Cache, dann Arbeitsspeicher (RAM), laufende Prozesse und Netzwerkverbindungen, dann temporäre Dateien, dann Festplatte, dann entfernte Protokolle und Backups.
- **Alles hashen**: Berechnen Sie bei der Erfassung einen kryptografischen Hash (etwa SHA-256) für jedes Image und prüfen Sie ihn später erneut, um nachzuweisen, dass nichts verändert wurde.
- **Alles dokumentieren**: Wer, was, wann, wo und wie, einschließlich Fotos vom Tatort und von Bildschirmen.
- **Live- versus Dead-Erfassung**: Das Ziehen des Netzsteckers schützt zwar den Datenträger, zerstört aber den Arbeitsspeicher; das vorherige Sichern des Arbeitsspeichers bewahrt laufende Prozesse, Verschlüsselungsschlüssel und Netzwerkverbindungen. Die Wahl hängt vom Einzelfall ab.

### Beweismittelkette (Chain of Custody)

Die **Chain of Custody** ist das dokumentierte, lückenlose Protokoll darüber, wer jedes Beweisstück wann, warum und wie behandelt hat, von der Sicherung bis vor Gericht. Lücken oder unerklärte Zugriffe können Beweise unverwertbar machen oder ihre Glaubwürdigkeit mindern. Praktische Kontrollen: Beweismitteltaschen mit manipulationssicheren Siegeln, eindeutige Beweisstücknummern, ein bei jeder Übergabe unterzeichnetes Übergabeprotokoll und eine verschlossene Aufbewahrung mit beschränktem Zugang.

### Beweisarten und -regeln

- **Sachbeweise (Real Evidence)**: physische Gegenstände, wie ein Laptop oder ein USB-Stick.
- **Urkunden- und Dokumentenbeweise (Documentary Evidence)**: Aufzeichnungen, Protokolle, E-Mails und Dateien.
- **Zeugenbeweise (Testimonial Evidence)**: Aussagen von Zeugen, einschließlich Sachverständigen.
- **Demonstrative Beweise (Demonstrative Evidence)**: Diagramme und Zeitachsen, die andere Beweise veranschaulichen.

Beweise müssen **relevant**, **authentisch** (nachweislich das, was sie zu sein vorgeben) und **zuverlässig** sein sowie rechtmäßig erlangt worden sein. Protokolle, die im normalen Geschäftsbetrieb entstehen, haben in der Regel mehr Gewicht als nachträglich erstellte Aufzeichnungen.

### Ermittlungstechniken

Ermittler erstellen **Zeitachsen (Timelines)** aus vielen Quellen, korrelieren Ereignisse über Systeme hinweg, führen Befragungen durch und prüfen **Motiv, Gelegenheit und Mittel**. Das **Locardsche Austauschprinzip** besagt, dass jeder Kontakt eine Spur hinterlässt, was digital bedeutet, dass Handlungen irgendwo Artefakte hinterlassen. Ermittler bleiben objektiv: Sie suchen sowohl nach Beweisen, die eine Theorie widerlegen, als auch nach solchen, die sie stützen.

### Forensische Werkzeuge und Artefakte

Zu den Werkzeugen gehören Disk-Imaging-Tools, Write-Blocker, Werkzeuge zur Arbeitsspeichererfassung, forensische Suiten zur Dateisystemanalyse, Werkzeuge zur Netzwerkpaketaufzeichnung und Plattformen zur Protokollanalyse. Werkzeuge sollten getestet und fachlich anerkannt sein, und ihre Versionen müssen festgehalten werden.

Häufige **Artefakte**:

| Quelle | Artefakte |
|---|---|
| Endgerät | Dateisystem-Zeitstempel, Browserverlauf, Listen zuletzt geöffneter Dateien, Prefetch- und Ausführungsspuren, USB-Geräteverlauf, gelöschte Dateien, Arbeitsspeicherinhalte |
| Netzwerk | Proxy- und Firewall-Protokolle, DNS-Anfragen, NetFlow, Paketmitschnitte |
| Cloud und SaaS | Anmeldeprotokolle, Audit-Protokolle zu Dateifreigaben und Downloads, Admin-Aktivitätsprotokolle |
| Mobilgerät | Nachrichten, App-Daten, Standortverlauf |

### Berichterstattung und rechtliche Abstimmung

Ermittlungen binden die Rechtsabteilung frühzeitig ein, insbesondere wenn Datenschutzgesetze, Arbeitnehmerrechte oder Strafverfolgungsbehörden betroffen sind. Berichte nennen Fakten, Methoden, Werkzeuge, Feststellungen und Grenzen, ohne Spekulation. Manche Fälle müssen innerhalb festgelegter Fristen an Aufsichtsbehörden oder Strafverfolgungsbehörden gemeldet werden.

## So funktioniert es in der Praxis

### Bearbeitung des Buchhalter-Falls

```text
1. Stopp: Keine weiteren Anmeldungen am Laptop; der IT-Techniker schreibt genau auf,
   was er wann getan hat (seine Handlungen sind nun Teil des Protokolls).
2. Rechtsabteilung und HR legen den Ermittlungsumfang fest; Legal Hold auf Postfach,
   Cloud-Dateien und Protokolle des Benutzers.
3. Sicherung (nach Order of Volatility): Laptop läuft noch -> Arbeitsspeicher sichern,
   dann herunterfahren und Datenträger mit Write-Blocker imagen; SHA-256-Hashes protokollieren.
4. Protokolle exportieren: Proxy- und DNS-Protokolle, Cloud-Anmelde- und Download-Audit-Protokolle,
   DLP-Alarme, Zutrittskontrollprotokolle der letzten 30 Tage.
5. Chain of Custody: Laptop eingetütet und versiegelt, Beweisstücknummern, Übergabeprotokoll
   unterzeichnet, verschlossene Beweismittelaufbewahrung.
6. Untersuchung und Analyse auf Kopien: Zeitachse zeigt einen großen Export aus dem
   Finanzsystem, einen Browser-Upload auf eine private Cloud-Domain und einen angeschlossenen
   USB-Stick am selben Tag.
7. Bericht an Rechtsabteilung und HR mit Fakten, Methoden und Grenzen; Rechtsabteilung
   entscheidet über die nächsten Schritte.
```

### Warum die Anmeldung des Technikers wichtig ist

Seine Anmeldung hat Zeitstempel verändert und möglicherweise gelöschte Daten überschrieben. Das zerstört den Fall nicht, muss aber ehrlich dokumentiert werden, damit die Verteidigung keine verdeckte Manipulation behaupten kann.

### Widersprüchliche Nachweise ohne Vermutungen klären

Das Abbild des Laptops der Buchhaltungskraft hat einen bestätigten Erfassungshash. Der Cloud-Prüfexport zeigt um 16:42 einen umfangreichen Download. Der Proxy-Datensatz zeigt um 16:47 eine Browserverbindung zu einem privaten Speicherdienst. Die beschäftigte Person sagt, die Dateien seien für genehmigte Arbeit verschoben worden. Eine Zeugin erinnert sich an einen Wechseldatenträger, kann dessen Eigentümer jedoch nicht identifizieren. Die ermittelnde Person dokumentiert jede Quelle und ihre Grenzen und erstellt anschließend anhand der ursprünglichen Zeitstempel und dokumentierten Zeitzonen eine Zeitleiste. Die Abfolge innerhalb von fünf Minuten begründet weitere Prüfung, beweist für sich genommen aber weder, wer die Übertragung ausgelöst hat, noch was die Dateien enthielten. Das Team prüft den genehmigten Arbeitsauftrag, einschlägige Dateizugriffsdatensätze und den Geräteverlauf anhand forensischer Kopien. Die frühere Anmeldung der technischen Fachkraft wird dokumentiert, da sie Zeitstempel am Endgerät beeinflusst haben könnte. Rechtsabteilung und HR prüfen den genehmigten Umfang vor Befragungen oder weiterer Datenerhebung. Der Bericht trennt unmittelbar beobachtete Ereignisse von Deutungen und weist auf fehlende Datensätze hin. So erhalten Entscheidungstragende eine nachvollziehbare Darstellung, ohne eine plausible Erklärung als erwiesene Tatsache zu behandeln.

:::predict Das Cloud-Prüfprotokoll hält um 16:42 einen umfangreichen Download fest. Fünf Minuten später verzeichnet das Proxy-Protokoll eine Verbindung zu einem privaten Speicherdienst. Eine Zeugin erinnert sich lediglich an einen Wechseldatenträger. Was kann die ermittelnde Person jetzt feststellen?
Die Datensätze stützen eine Ereignisabfolge, die weiterer Prüfung bedarf. Sie belegen jedoch nicht, wer welche Dateien verschoben hat oder weshalb. Genehmigte Datensätze sichern und miteinander abgleichen, forensische Kopien untersuchen, Aussage und Grenzen der Zeugin dokumentieren und Beobachtungen getrennt von Schlussfolgerungen berichten.
:::

:::warning Häufige Fehler
- **Auf dem Originalgerät ermitteln.** Jede Aktion verändert Beweise; arbeiten Sie auf verifizierten Kopien.
- **Reflexartig den Stecker ziehen.** Arbeitsspeicherbeweise gehen verloren; entscheiden Sie je nach Fall.
- **Lücken in der Chain of Custody.** Undokumentierte Weitergaben schwächen oder zerstören den Beweiswert.
- **Cloud- und SaaS-Protokolle vergessen.** Aufbewahrungsfristen sind kurz; sichern Sie sie schnell.
- **In Berichten spekulieren.** Nennen Sie Fakten, Methoden und Grenzen.
- **Die Rechtsabteilung außen vor lassen.** Datenschutz-, Arbeits- und Strafrecht bestimmen, was wie erhoben werden darf.
:::

:::exam-lens Prüfungsschwerpunkt
- Die Phasen Sicherung, Untersuchung, Analyse und Berichterstattung beschreiben.
- Order of Volatility, Write-Blocker und Hashing bei der Beweissicherung anwenden.
- Chain of Custody erklären und wissen, was sie unterbricht.
- Beweisarten und Beweismaßstäbe für verschiedene Ermittlungsarten unterscheiden.
- Forensische Artefakte auf Endgeräten, in Netzwerken und in Cloud-Diensten identifizieren.
:::

## Zusammenfassung

- Behandeln Sie jede Ermittlung so, als könnten die Beweise vor Gericht landen.
- Sichern Sie flüchtige Daten zuerst, nutzen Sie Write-Blocker und verifizieren Sie mit Hashes.
- Die Chain of Custody dokumentiert jede Handhabung jedes Beweisstücks.
- Beweise müssen relevant, authentisch, zuverlässig und rechtmäßig erlangt sein.
- Zeitachsen aus Endgerät-, Netzwerk- und Cloud-Artefakten zeigen, was geschehen ist.
- Berichte nennen Fakten, Methoden und Grenzen; die Rechtsabteilung begleitet den Prozess.
