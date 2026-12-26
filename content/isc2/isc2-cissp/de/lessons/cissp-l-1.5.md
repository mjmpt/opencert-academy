---
id: cissp-l-1.5
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-1.5
lang: de
title: 'Untersuchungsarten: administrative, strafrechtliche, zivilrechtliche, behördliche und Industriestandard-Untersuchungen'
summary: Die fünf Untersuchungsarten, ihr Beweismaßstab, wer sie leitet und wie die Art der Untersuchung den Umgang mit Beweismitteln verändert.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/86/final
  title: SP 800-86, Integrating Forensic Techniques into Incident Response (NIST)
  checked: 2026-11-23
  expect:
  - forensic
- url: https://csrc.nist.gov/glossary/term/chain_of_custody
  title: Chain of custody, glossary (NIST CSRC)
  checked: 2026-11-23
  expect:
  - chain of custody
- url: https://csrc.nist.gov/glossary/term/digital_forensics
  title: Digital forensics (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - forensics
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
Ein Finanzmanager eines Fertigungsunternehmens steht im Verdacht, Zahlungen an eine Scheinfirma genehmigt zu haben. Der CFO will Antworten bis Freitag. Die Personalabteilung möchte wissen, ob sie ihn freistellen soll. Die interne Revision verlangt sein Postfach. Der Chefjustiziar warnt, dass bei einer späteren Zivilklage oder Übergabe an die Polizei nachlässig erhobene Daten verworfen werden könnten. Zugleich hat eine unbeteiligte Aufsichtsbehörde auf formellem Weg Protokolle zu einem anderen System angefordert. Vier verschiedene Untersuchungen, vier verschiedene Beweismaßstäbe, vier verschiedene Adressaten. Die Sicherheitsmanagerin muss wissen, welche Art von Untersuchung sie unterstützt, bevor jemand eine Tastatur berührt.
:::

## Was Sie wissen müssen

### Warum die Untersuchungsart entscheidend ist

Die Untersuchungsart bestimmt, wer leitet, welche Befugnis nötig ist, welcher Beweismaßstab gilt, wie streng die Beweismittelbehandlung sein muss und welches Ergebnis möglich ist. Sicherheitspersonal unterstützt die Untersuchung meist technisch. Es leitet sie nur selten.

### Die wichtigsten Untersuchungsarten

| Art | Geleitet von | Zweck | Beweismaßstab | Typisches Ergebnis |
|---|---|---|---|---|
| Administrativ (intern) | Personalabteilung, Geschäftsleitung, interne Revision | Durchsetzung von Richtlinien und Arbeitsregeln | Begründete Annahme, meist die niedrigste Hürde | Abmahnung, Kündigung, Richtlinienänderung |
| Strafrechtlich | Strafverfolgungsbehörden, Staatsanwaltschaft | Nachweis einer Straftat | Jenseits begründeter Zweifel | Strafverfolgung, Geldstrafen, Freiheitsstrafe |
| Zivilrechtlich | Parteien und ihre Anwälte | Streitbeilegung, Schadensersatzansprüche | Überwiegende Wahrscheinlichkeit | Schadensersatz, einstweilige Verfügung |
| Behördlich (regulativ) | Aufsichtsbehörde | Prüfung der Einhaltung von Gesetzen oder Vorschriften | Durch die Vorschrift festgelegt | Bußgelder, Anordnungen, Audits |
| Industriestandards | Standardisierungsgremium oder Prüfer einer Kartenorganisation | Prüfung der Konformität zu einem Standard wie PCI DSS | Durch Standard und Vertrag festgelegt | Verlust der Zertifizierung, Vertragsstrafen, Gebühren |

Die Beweisregeln werden strenger, je höher der Einsatz ist. Ein Strafverfahren verlangt die strengste Handhabung, weil Freiheit auf dem Spiel steht.

### Elektronische Beweismittelbeschaffung (eDiscovery)

In Zivilprozessen muss jede Seite möglicherweise relevante elektronische Informationen ermitteln und übergeben. Dies wird als eDiscovery bezeichnet. Ein typischer Prozess identifiziert Quellen, sichert sie, erhebt, verarbeitet, sichtet und übergibt sie. Ein **Legal Hold** setzt die reguläre Löschung für potenziell relevante Daten aus. Sicherheitsmanager helfen, indem sie Aufbewahrungsjobs anhalten, Backups und Protokolle sichern und dokumentieren, was aufbewahrt wurde.

### Grundsätze für Beweismittel

Gute digitale Beweismittel sind:

- **Authentisch**: Sie sind das, was sie vorgeben zu sein.
- **Genau und vollständig**: Sie wurden nicht verändert und zeigen das vollständige Bild, keinen ausgewählten Ausschnitt.
- **Zuverlässig und gerichtsverwertbar**: auf eine Weise erhoben, die ein Gericht oder Gremium anerkennt.
- **Relevant**: Sie stehen in Bezug zum Sachverhalt.

Die Bearbeitungsschritte folgen einem Muster: Identifizieren, Sichern, Erheben, Untersuchen, Analysieren und Berichten. Sicherung kommt zuerst. Arbeiten Sie auf forensischen Kopien, nicht auf Originalen, und prüfen Sie Kopien durch Hashing. Führen Sie ein Protokoll der **Beweismittelkette (Chain of Custody)**, das zeigt, wer das Beweismittel wann hatte, wo es aufbewahrt wurde und was damit geschah. Lücken in der Kette beschädigen die Glaubwürdigkeit.

### Reihenfolge der Flüchtigkeit (Order of Volatility)

Erheben Sie die flüchtigsten Beweise zuerst: CPU-Register und Cache, Arbeitsspeicher (RAM), Netzwerkzustand und laufende Prozesse, danach Datenträger, dann Protokolle und Backups, dann Archive. Das Ziehen des Netzsteckers kann den Speicherinhalt zerstören, während das Weiterlaufenlassen eines kompromittierten Systems weiteren Schaden zulässt; die Entscheidung treffen daher Vorfallleitung und Rechtsabteilung gemeinsam.

### Regeln dazu, wer wo erheben darf

- Mitarbeitende haben am Arbeitsplatz möglicherweise nur eingeschränkte Privatsphäre. Ein Warnbanner und eine unterzeichnete Nutzungsrichtlinie machen Überwachung und Durchsuchung legitim.
- Die Durchsuchung privater Geräte (BYOD) ist sensibler und erfordert eine klare Richtlinie sowie häufig eine Einwilligung.
- Außerhalb der USA können Datenschutzgesetze und Vorgaben von Betriebsräten einschränken, was ohne vorherige Information untersucht werden darf.
- Die Beschlagnahme von Beweismitteln für Strafverfahren erfolgt durch Strafverfolgungsbehörden auf Basis eines Durchsuchungsbeschlusses oder gesetzlicher Befugnis. Sicherheitspersonal sichert und übergibt.

### Rollen in einer Untersuchung

Die Rechtsabteilung steuert die rechtliche Strategie, wodurch Arbeiten dem Anwaltsprivileg unterliegen können. Die ermittelnde oder forensisch prüfende Person erhebt und analysiert. Die Personalabteilung trifft arbeitsrechtliche Entscheidungen. Das Management erhält Ergebnisse. Halten Sie den Kreis klein und behandeln Sie die Fakten vertraulich.

## So funktioniert es in der Praxis

### Wahl der Untersuchungsart beim Fall des Finanzmanagers

1. Beginnen Sie mit einer administrativen Untersuchung unter Leitung von Personal- und Rechtsabteilung, da Richtlinienverstöße vermutet werden.
2. Sichern Sie alles, was später in einem Straf- oder Zivilverfahren zählen könnte. Bereits die erste Erhebung sollte dem strengeren Maßstab genügen, weil Sie sie später nicht wiederholen können.
3. Wenn Betrugsindikatoren auftreten, entscheidet die Rechtsabteilung über eine Einschaltung der Polizei. Strafverfolgungsbehörden können den strafrechtlichen Teil übernehmen.
4. Plant das Unternehmen eine Rückforderung von Geldern, nutzt eine Zivilklage dieselben Beweise unter einem niedrigeren Beweismaßstab.

### Minimalprotokoll der Beweismittelbehandlung

```
Beweismittel-ID:  EV-2026-0412-03
Beschreibung:     Laptop SN 8H2K1, Finanzmanager, eingeschaltet, gesperrt
Erhoben durch:    A. Rivera (Forensik), Zeuge: M. Chen (Personalabteilung)
Erhoben am:       2026-11-20 14:05 UTC, Raum 3.14
Maßnahme:         Speicherabbild, danach vollständiges Datenträgerabbild auf Schreibschutz-Laufwerk
Hash (SHA-256):   vor und nach dem Abbild in der Fallakte protokolliert
Aufbewahrung:     Beweismittelschrank 2, Schlüssel bei der Fallleitung
Übergaben:        2026-11-20 16:30 an Forensiklabor (abgezeichnet durch L. Okoye)
```

Der bei der Erhebung festgehaltene Hash ermöglicht es später jedem nachzuweisen, dass sich das Abbild nicht verändert hat. Die abgezeichneten Übergaben bilden die Beweismittelkette.

### Checkliste für saubere Erhebung

- Tatort fotografieren und Seriennummern notieren.
- Flüchtige Daten zuerst erfassen, vertrauenswürdige Werkzeuge nutzen und jeden Befehl dokumentieren.
- Schreibblocker (Write Blocker) für Datenträger einsetzen.
- Originale und Kopien hashen und Hashes bei jeder Übergabe erneut prüfen.
- Niemals das Original analysieren. Auf einer Kopie arbeiten.
- Jeden Schritt mit Datum, Uhrzeit und Person protokollieren.

### Umgang mit der Anfrage einer Aufsichtsbehörde

Eine behördliche Anfrage hat eine Frist und einen festgelegten Umfang. Bestätigen Sie die Zuständigkeit mit der Rechtsabteilung, erheben Sie nur das, was im Umfang liegt, liefern Sie im geforderten Format und bewahren Sie eine Kopie des Übermittelten auf. Geben Sie keine unbeteiligten Daten heraus.

### Die Beweisgrenze einhalten

Der Finanzmanager bittet den Analysten, ein vollständiges Postfach zu kopieren, bevor die Rechtsberatung den relevanten Zeitraum oder die betroffenen Personen festgelegt hat. Der Analyst sollte das Postfach vor der routinemäßigen Löschung sichern, Sicherungszeitpunkt und Quelle vermerken und die Rechtsberatung um Freigabe einer eingegrenzten Erfassung bitten. Eine zeitnahe Dokumentation sollte festhalten, wer die Daten erfasst hat, mit welcher Methode, ob sie übertragen wurden und wer auf die Arbeitskopie zugegriffen hat. Die Personalabteilung kann das für ihre Richtlinienprüfung ausgewählte Material erhalten, während eine Aufsichtsbehörde nur Unterlagen bekommt, die ihrer formellen Anforderung entsprechen. Wird die Weiterleitung an die Strafverfolgung verfolgt, sollte das Unternehmen sich mit der Rechtsberatung und den Ermittlern abstimmen, statt mehrere Teams dasselbe Original verändern zu lassen. Diese Abfolge sichert Verfügbarkeit und Nachvollziehbarkeit und hält zugleich jede Untersuchung innerhalb ihrer Befugnisse.

:::predict Die Aufsichtsbehörde fordert Postfachunterlagen an, während die Personalabteilung Disziplinarmaßnahmen erwägt. Wer sollte die jeweilige Untersuchung leiten, und wie sollte der Sicherheitsanalyst reagieren?
Das zuständige Team der Aufsichtsbehörde leitet die aufsichtsrechtliche Untersuchung, während die Personalabteilung die arbeitsrechtliche Prüfung leitet. Der Analyst klärt Umfang und Befugnis der Anforderung mit der Rechtsberatung, sichert relevante Unterlagen, dokumentiert Erfassung und Zugriff und gibt nur freigegebenes Material heraus. Der Analyst führt die Untersuchungen nicht zusammen und stellt keine Schuld fest.
:::

:::warning Häufige Fehler
- **Beginnen, bevor die Untersuchungsart feststeht.** Die Art bestimmt Befugnisse, Beweismaßstäbe und den Kreis der Eingeweihten.
- **Originalmedien untersuchen.** Das Starten eines sichergestellten Laptops verändert Zeitstempel und kann Beweise zerstören.
- **Lückenhafte Beweismittelkette.** Eine nicht protokollierte Übergabe kann gute Beweise unbrauchbar machen.
- **Zu spät erheben.** Automatische Löschung und Log-Rotation vernichten Daten. Verhängen Sie frühzeitig einen Legal Hold.
- **Datenschutzregeln ignorieren.** Das Lesen privater E-Mails oder Durchsuchen eines privaten Telefons ohne Befugnis kann Haftung auslösen.
- **Sicherheitspersonal als Polizei behandeln.** Mitarbeitende sichern und unterstützen. Strafverfolgungsbehörden führen strafrechtliche Ermittlungen und Beschlagnahmen durch.
:::

:::exam-lens Prüfungsschwerpunkt
- Wählen Sie anhand eines Szenarios die richtige Untersuchungsart und den passenden Beweismaßstab.
- Wissen Sie, dass Strafverfahren die strengste Beweismittelbehandlung und den höchsten Beweismaßstab verlangen.
- Wenden Sie forensische Grundlagen an: zuerst sichern, auf Kopien arbeiten, hashen, Beweismittelkette, Reihenfolge der Flüchtigkeit.
- Ordnen Sie Legal Holds und eDiscovery zivilrechtlichen Verfahren zu.
- Wählen Sie Antworten, die Rechts- und Personalabteilung einbinden und die Gerichtsverwertbarkeit schützen.
:::

## Zusammenfassung

- Administrative, strafrechtliche, zivilrechtliche, behördliche und Industriestandard-Untersuchungen unterscheiden sich bei Leitung, Beweismaßstab und Ergebnis.
- Behandeln Sie jede Erhebung so, als könne sie vor Gericht landen, weil Sie sie nicht wiederholen können.
- Nutzen Sie Schreibblocker, Hashes, Kopien und eine dokumentierte Beweismittelkette.
- Erfassen Sie flüchtige Daten zuerst und folgen Sie der Reihenfolge der Flüchtigkeit.
- Legal Holds stoppen die reguläre Löschung, wenn ein Rechtsstreit wahrscheinlich ist.
- Rechts- und Personalabteilung leiten die Untersuchung. Die Sicherheit unterstützt sie.
