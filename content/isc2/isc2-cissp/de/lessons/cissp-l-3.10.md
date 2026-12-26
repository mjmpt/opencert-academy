---
id: cissp-l-3.10
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-3.10
lang: de
title: Den Lebenszyklus von Informationssystemen verwalten
summary: Sicherheitsarbeit in jeder Lebenszyklusphase, von Stakeholder-Bedürfnissen und Anforderungen über Design, Entwicklung, Verifizierung,
  Transition, Betrieb und Außerbetriebnahme, verknüpft mit NIST Systems Engineering und dem Risk Management Framework.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/160/v1/r1/final
  title: SP 800-160 Vol. 1 Rev. 1, Engineering Trustworthy Secure Systems (NIST)
  checked: 2026-11-25
  expect:
  - systems security engineering
- url: https://csrc.nist.gov/pubs/sp/800/37/r2/final
  title: SP 800-37 Rev. 2, Risk Management Framework (NIST)
  checked: 2026-11-25
  expect:
  - risk management framework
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
Ein vor zehn Jahren entwickeltes System zur Schadensbearbeitung läuft noch immer im Rechenzentrum eines regionalen Versicherers. Niemand findet mehr die ursprünglichen Sicherheitsanforderungen. Vier seiner Administratorkonten gehören Personen, die das Unternehmen vor Jahren verlassen haben. Das Betriebssystem hat das End of Support überschritten, und der Fachbereich möchte die Daten innerhalb eines Jahres auf eine neue Cloud-Plattform verlagern. Der neue CISO stellt im Lenkungsausschuss eine einfache Frage: „An welchem Punkt im Leben dieses Systems haben wir festgelegt, was ‚sicher genug‘ bedeutet, und wer hat es überprüft?“ Die ehrliche Antwort lautet „nie“. Diese Lektion führt durch den Lebenszyklus von Informationssystemen und zeigt die Sicherheitsarbeit, die in jede Phase gehört, damit das nächste System nicht genauso endet.
:::

## Was Sie wissen müssen

### Warum eine Lebenszyklusbetrachtung

Sicherheitsprobleme, die in den Anforderungen günstig zu beheben sind, werden im Design teuer, in der Produktion sehr teuer und nach einem Datenabfluss manchmal unmöglich zu korrigieren. Eine Lebenszyklusbetrachtung verankert Sicherheitsaufgaben in jeder Phase mit klaren Verantwortlichen und Nachweisen. NIST SP 800-160 Volume 1 behandelt dies als **Systems Security Engineering**: Sicherheit ist Teil der Systementwicklung und kein nachträglicher Zusatz. Das **Risk Management Framework** in NIST SP 800-37 liefert die begleitenden Governance-Schritte.

### Phase 1: Stakeholder-Bedürfnisse und Anforderungen

Der Lebenszyklus beginnt mit dem Verständnis, wofür das System gedacht ist und wer ein Interesse daran hat: Fachverantwortliche, Benutzer, Rechts- und Datenschutzteams, Aufsichtsbehörden, Betrieb. Sicherheitsarbeit in dieser Phase:

- Daten und deren Klassifizierung identifizieren, einschließlich personenbezogener Daten;
- geltende Gesetze, Vorschriften und Verträge ermitteln;
- die **Risikotoleranz** der Organisation für dieses System festlegen;
- Schutzbedarf für Vertraulichkeit, Integrität und Verfügbarkeit definieren.

### Phase 2: Anforderungsanalyse

Bedürfnisse werden in **Sicherheitsanforderungen** überführt, die spezifisch und testbar sind. „Das System muss sicher sein“ lässt sich nicht testen. „Jeder Administratorzugriff erfordert phishing-resistente MFA und wird im zentralen SIEM protokolliert“ hingegen schon. Anforderungen umfassen Funktionen (welche Sicherheitsfunktionen vorhanden sein müssen), Zusicherung bzw. Assurance (wie viele Nachweise dafür nötig sind, dass sie funktionieren) und Einschränkungen (was niemals passieren darf).

### Phase 3: Architektur und Design

Designer wenden sichere Designprinzipien an: Least Privilege, Defense in Depth, Fail Secure, Separation of Duties, minimale Angriffsfläche, Secure Defaults. **Threat Modeling** untersucht, wie der Entwurf angegriffen werden könnte. Kontrollen werden ausgewählt, um die Anforderungen zu erfüllen, häufig aus einem Katalog wie NIST SP 800-53. Designentscheidungen und akzeptierte Risiken werden dokumentiert.

### Phase 4: Entwicklung und Implementierung

Entwickler befolgen Standards für sicheres Programmieren, härten Konfigurationen gegen Baselines, verwalten Geheimnisse ordnungsgemäß und führen bereits während der Entwicklung Sicherheitstests durch. Komponenten von Drittanbietern werden auf Schwachstellen und Lizenzen geprüft.

### Phase 5: Integration

Komponenten werden zusammengeführt: Anwendungen, Datenbanken, Identitätssysteme, externe Dienste. Die Sicherheitsarbeit prüft, ob Schnittstellen Authentifizierung und Autorisierung durchsetzen, ob das Vertrauen zwischen Komponenten begrenzt ist und ob Verknüpfungen mit anderen Organisationen durch Vereinbarungen abgedeckt sind.

### Phase 6: Verifizierung und Validierung

| Aktivität | Beantwortete Frage | Beispiele |
|---|---|---|
| **Verifizierung (Verification)** | Haben wir das System richtig gebaut, wie spezifiziert? | Anforderungstests, Code-Review, Konfigurationsprüfungen |
| **Validierung (Validation)** | Haben wir das richtige System für seinen Zweck gebaut? | Abnahmetests mit Benutzern, Einsatzszenarien, Risikoprüfung |

Beide liefern Nachweise für die Entscheidung, das System in Betrieb zu nehmen.

### Phase 7: Transition und Deployment

Das System geht in die Produktion über. Daten werden sicher migriert, Testdaten und Testkonten werden entfernt, das Betriebspersonal erhält Runbooks, und die Dokumentation wird übergeben. Im Behördenumfeld erzeugt der RMF-Schritt **Authorize** eine Authorization to Operate (ATO), bei der eine leitende Führungskraft das Restrisiko akzeptiert.

### Phase 8: Betrieb und Wartung

Den größten Teil seiner Lebensdauer verbringt ein System in dieser Phase. Die Sicherheitsarbeit umfasst Patchen, Schwachstellenscans, Protokollierung und Monitoring, Konfigurations- und Änderungsmanagement, Zugriffsüberprüfungen sowie regelmäßige Neubewertungen. Der RMF-Schritt **Monitor** hält das Risikobild aktuell, und größere Änderungen können eine neue Bewertung auslösen.

### Phase 9: Außerbetriebnahme und Entsorgung

Wenn ein System außer Betrieb genommen wird, umfasst die Sicherheitsarbeit:

- Migration oder Archivierung von Daten gemäß Aufbewahrungsregeln;
- Widerruf von Konten, API-Schlüsseln und Zertifikaten;
- Entfernen von Firewall-Regeln, DNS-Einträgen und Integrationen;
- Bereinigung oder Vernichtung von Datenträgern;
- Aktualisierung des Asset-Inventars und der Systemdokumentation.

### Einordnung der RMF-Schritte

| RMF-Schritt (SP 800-37) | Passende Lebenszyklusphasen |
|---|---|
| Prepare | Vor und während Bedürfnisse und Anforderungen |
| Categorize | Bedürfnisse und Anforderungen |
| Select | Anforderungen und Design |
| Implement | Entwicklung und Integration |
| Assess | Verifizierung und Validierung |
| Authorize | Transition |
| Monitor | Betrieb bis zur Außerbetriebnahme |

## So funktioniert es in der Praxis

### Behebung beim Schadenssystem und die neue Plattform

Der CISO teilt die Arbeit in zwei Stränge auf.

```text
Strang 1: das alte Schadenssystem (Betrieb und Außerbetriebnahme)
  * die vier verwaisten Admin-Konten noch heute deaktivieren; alle Konten monatlich prüfen
  * kompensierende Kontrollen für das nicht unterstützte OS: in eigenem Segment isolieren,
    eingehenden Zugriff auf das Application-Tier beschränken, Monitoring verstärken
  * Außerbetriebnahme planen: Datenarchivierung gemäß Aufbewahrungsplan, Zertifikatswiderruf,
    Entfernung von Firewall-Regeln, Medienbereinigung, Inventaraktualisierung

Strang 2: die neue Cloud-Plattform (Start eines neuen Lebenszyklus)
  * Stakeholder-Workshop: Datenklassen, Vorschriften, Risikotoleranz
  * schriftliche, testbare Sicherheitsanforderungen, vom Fachverantwortlichen unterzeichnet
  * Threat Model des Designs vor der Entwicklung
  * Verifizierungs- und Validierungsnachweise vor dem Go-live
  * benannter Eigentümer für den Betrieb, mit Zugriffsüberprüfungen und Patch-Zielen
```

### Eine testbare Anforderung

```text
REQ-SEC-014: Jede Änderung an einer Schadenssumme wird mit Benutzer, Uhrzeit, altem Wert
und neuem Wert protokolliert. Protokolle werden sieben Jahre aufbewahrt und können von
Anwendungsadministratoren nicht verändert werden.
Verifizierung: Automatisierter Test ändert einen Schaden und prüft den Protokolleintrag.
Validierung: Schadensprüfer bestätigen, dass das Protokoll ihren Ermittlungsbedarf deckt.
```

:::predict Nachweis: Eine Version besteht ihre Funktionstests, doch im Prüfprotokoll fehlt die Angabe, welcher Administrator einen regulierten Datensatz geändert hat. Kann das System genehmigt werden?
Die Genehmigung zurückstellen, bis die Änderung am regulierten Datensatz im Prüfprotokoll einer Person zugeordnet werden kann oder ein befugter Risikoverantwortlicher eine dokumentierte Ausnahme genehmigt. Mit einem synthetischen Datensatz und einem benannten Testkonto prüfen, ob das Ereignis handelnde Person, Zeitpunkt, Datensatz, Aktion und Ergebnis in einem geschützten zentralen Speicher erfasst. Erfolgreiche Funktionstests schließen diese Kontrolllücke nicht.
:::

### Durchgearbeitetes Beispiel: Die Entscheidung anwenden

Nein. Die Nachweise zeigen, dass eine Sicherheitsanforderung nicht erfüllt ist. Daher sollte das Team die Genehmigung zurückstellen, bis die Protokollierung korrigiert ist oder ein befugter Risikoverantwortlicher eine dokumentierte Ausnahme genehmigt. Die Anforderung bis zu Entwurf, Umsetzung und Testfall verfolgen. Prüfen, ob das Ereignis eine zuordenbare Identität, Zeitpunkt, betroffenen Datensatz, Aktion und Ergebnis enthält und ob der Zugriff auf das Protokoll kontrolliert wird. Für einen aussagekräftigen Test ein vorgesehenes Testkonto und einen synthetischen Datensatz verwenden und anschließend das Ereignis im zentralen Speicher prüfen. Der Test sollte außerdem bestätigen, dass gewöhnliche Anwendungsadministratoren die aufbewahrten Nachweise nicht umschreiben können. Bei der Validierung wird geprüft, ob der resultierende Datensatz die tatsächliche Untersuchung eines Prüfers unterstützt. Bei der Verifizierung wird geprüft, ob die Umsetzung die angegebene Anforderung erfüllt. Diese Aussagen getrennt halten. Stellt ein gemeinsamer Identitätsdienst den Namen der handelnden Person bereit, diese Abhängigkeit dokumentieren und sein Fehlerverhalten testen. Eine Freigabeentscheidung sollte offene Feststellungen, betroffene Anlagen, kompensierende Maßnahmen, zuständigen Genehmiger und Ablaufdatum nennen. Nach der Korrektur den Test wiederholen und sein Ergebnis dem Änderungsdatensatz beifügen. Allgemeine Funktionstests ersetzen nicht den Nachweis, dass eine bestimmte Kontrolle funktioniert.

:::warning Häufige Fehler
- **Sicherheit erst am Ende hinzufügen.** Anforderungen nach dem Design erzwingen teure Nacharbeiten oder schwache kompensierende Kontrollen.
- **Nicht testbare Anforderungen schreiben.** „Sicher“ oder „robust“ lässt sich nicht verifizieren; formulieren Sie messbare Aussagen.
- **Verifizierung und Validierung verwechseln.** Verifizierung prüft die Umsetzung gegen die Spezifikation; Validierung prüft die Eignung für den Zweck.
- **Den Go-live als Ziellinie betrachten.** Der Betrieb ist die längste Phase und erfordert fortlaufende Sicherheitsarbeit.
- **Hardware ausmustern, aber Konten und Zertifikate vergessen.** Übrig gebliebene Zugangsdaten und Regeln überdauern das System.
- **Verlust der Verantwortlichkeit.** Jedes System braucht über seine gesamte Lebensdauer einen benannten Eigentümer.
:::

:::exam-lens Prüfungsschwerpunkt
- Ordnen Sie Sicherheitsaktivitäten der richtigen Lebenszyklusphase zu.
- Unterscheiden Sie Verifizierung von Validierung.
- Verknüpfen Sie RMF-Schritte mit Lebenszyklusphasen, einschließlich der Autorisierung vor dem Betrieb.
- Beschreiben Sie, was eine sichere Außerbetriebnahme und Entsorgung abdecken muss.
:::

## Zusammenfassung

- Sicherheit gehört in jede Phase, von den Stakeholder-Bedürfnissen bis zur Entsorgung.
- Anforderungen müssen spezifisch und testbar sein und vor dem Design festgelegt werden.
- Das Design wendet sichere Prinzipien, Threat Modeling und ausgewählte Kontrollen an.
- Verifizierung fragt „richtig gebaut?“; Validierung fragt „richtiges System?“.
- Der Betrieb erfordert Patchen, Monitoring, Change Control und Neubewertungen.
- Die Außerbetriebnahme umfasst Daten, Konten, Zertifikate, Regeln, Medien und Dokumentation.
