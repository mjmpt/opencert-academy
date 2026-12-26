---
id: cissp-l-6.1
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-6.1
lang: de
title: Bewertungs-, Test- und Auditstrategien entwerfen und validieren
summary: 'Wie interne, externe und Drittanbieter-Bewertungen und -Audits geplant werden: Ziele, Umfang, Methoden, Unabhängigkeit, Häufigkeit und
  Rules of Engagement, damit Tests verlässliche Nachweise für Führungskräfte liefern.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/115/final
  title: SP 800-115, Technical Guide to Information Security Testing and Assessment (NIST)
  checked: 2026-11-25
  expect:
  - information security testing
- url: https://csrc.nist.gov/pubs/sp/800/53/a/r5/final
  title: SP 800-53A Rev. 5, Assessing Security and Privacy Controls (NIST)
  checked: 2026-11-25
  expect:
  - assessing security and privacy controls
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
Ein Zahlungsdienstleister führt viele Sicherheitstests durch, aber niemand kann sagen, was sie im Gesamtbild ergeben. Das IT-Team führt wöchentlich einen Schwachstellen-Scan aus. Ein Penetrationstest wird jedes Jahr beim günstigsten Anbieter eingekauft, wobei der Umfang in der Woche zuvor festgelegt wird. Die interne Revision prüft Zugriffskontrollen, wenn Zeit dafür bleibt. Eine große Bankkundin verlangt nun Nachweise dafür, dass die Kontrollen des Unternehmens funktionieren, und der Vorstand fragt den CISO: „Was testen wir, warum, wie oft und wer prüft die Prüfer?“ Der CISO muss eine Bewertungs-, Test- und Auditstrategie entwerfen, die interne, externe und Drittanbieter-Sichten abdeckt und sich selbst validieren lässt.
:::

## Was Sie wissen müssen

### Bewertung, Test und Audit

Diese Begriffe überschneiden sich im Alltag, doch die Unterschiede sind wichtig.

| Aktivität | Zweck | Typisches Ergebnis |
|---|---|---|
| Test | Eine Kontrolle oder ein System praktisch prüfen, um sein Verhalten zu beobachten | Technische Feststellungen, etwa offene Ports oder ausnutzbare Schwachstellen |
| Bewertung (Assessment) | Feststellen, ob Kontrollen korrekt umgesetzt sind, wie beabsichtigt arbeiten und Anforderungen erfüllen | Bewertungsbericht mit Feststellungen und Risikoeinstufungen |
| Audit | Unabhängige Prüfung gegen definierte Kriterien, wie einen Standard, eine Richtlinie oder einen Vertrag | Formelles Urteil oder Bericht für Geschäftsleitung, Aufsichtsbehörden oder Kunden |

NIST SP 800-115 behandelt technische Testmethoden. NIST SP 800-53A beschreibt die Bewertung von Kontrollen mithilfe von drei Methoden: **Untersuchen (Examine)** (Dokumente, Konfigurationen und Aufzeichnungen prüfen), **Befragen (Interview)** (mit Personen sprechen, die die Kontrollen betreiben) und **Testen (Test)** (die Kontrolle ausführen und das Ergebnis beobachten).

### Mit Zielen und Risiken beginnen

Eine Strategie beginnt mit Fragen, nicht mit Werkzeugen. Welche Risiken wiegen am schwersten? Welche Vorschriften, Verträge und Standards gelten? Welche Entscheidungen stützen die Ergebnisse: eine Produktivsetzung, eine Freigabe, ein Kundenvertrag, ein Vorstandsbericht? Die Antworten bestimmen Umfang, Tiefe und Häufigkeit. Hochrisikosysteme wie die Zahlungsabwicklung verdienen tiefere und häufigere Tests als eine Website mit dem Kantinenspeiseplan.

### Intern, extern und Drittanbieter

| Typ | Wer führt es durch | Stärken | Grenzen |
|---|---|---|---|
| Intern | Eigenes Personal der Organisation (Sicherheitsteam, interne Revision) | Kennt die Umgebung; häufig; günstiger | Geringere Unabhängigkeit; teilt möglicherweise blinde Flecken |
| Extern | Beauftragtes externes Unternehmen, das für die Organisation arbeitet | Unabhängige Fähigkeiten und Sichtweise; Glaubwürdigkeit | Kosten; weniger Kontext; begrenzte Zeit |
| Drittanbieter | Eine unabhängige Stelle, die für jemand anderen prüft, etwa Kundenprüfer, Zertifizierungsstelle oder Aufsichtsbehörde | Höchste Unabhängigkeit für die vertrauende Partei | Umfang von anderen vorgegeben; Ergebnisse werden möglicherweise geteilt |

Viele Organisationen kombinieren alle drei: interne fortlaufende Tests, ein jährlicher externer Test sowie Drittanbieter-Audits für Zertifizierungen oder Kundennachweise. Auch die Bewertung von **Lieferanten** gehört zu derselben Strategie: Das Unternehmen kann selbst der Dritte sein, der einen Anbieter auditiert.

### Standort: On-Premises, Cloud und Hybrid

Bewertungen müssen den Systemen folgen. On-Premises-Systeme erlauben direkte Tests. Cloud-Dienste folgen einem Modell der **geteilten Verantwortung**: Der Kunde testet, was er selbst steuert (Konfigurationen, Identitäten, Anwendungen), und stützt sich für den Rest auf die Auditberichte des Anbieters. Viele Anbieter veröffentlichen Regeln dazu, was Kunden ohne vorherige Anfrage testen dürfen. Hybride Umgebungen erfordern beides sowie die Prüfung der Verbindungen dazwischen.

### Unabhängigkeit und Objektivität

Der Wert eines Ergebnisses hängt davon ab, wer es erstellt hat. Niemand sollte seine eigene Arbeit auditieren. Die interne Revision berichtet meist an den Prüfungsausschuss des Vorstands und nicht an den CIO, um ihre Unabhängigkeit zu wahren. Externe Tester sollten rotiert werden oder zumindest einen wechselnden Umfang erhalten, damit sich nicht jedes Jahr dieselben blinden Flecken wiederholen.

### Rules of Engagement

Jeder technische Test benötigt vor dem Start eine schriftliche Genehmigung. Rules of Engagement legen fest: Umfang (Systeme, Adressen, Anwendungen), Ausschlüsse, Testzeitfenster, erlaubte Techniken (zum Beispiel kein Denial of Service), Datenhandhabung, Ansprechpartner für Notfälle und das Vorgehen, falls Tester Hinweise auf einen echten Angriff finden. Tests ohne schriftliche Erlaubnis können selbst bei guten Absichten rechtswidrig sein.

### Häufigkeit und Auslöser

Manche Tests laufen kontinuierlich (Schwachstellen-Scans, Konfigurations-Compliance-Prüfungen), manche periodisch (jährliche Penetrationstests, quartalsweise Zugriffsüberprüfungen) und manche ereignisgesteuert: bei einer größeren Änderung, einem neuen System, einer Fusion oder einem schweren Vorfall.

### Die Strategie validieren

Eine Strategie muss selbst überprüft werden. Wichtige Fragen: Decken die Tests alle Hochrisikosysteme ab? Werden Feststellungen rechtzeitig behoben? Bestätigen sich verschiedene Tests gegenseitig? Werden Ergebnisse an die Personen berichtet, die Entscheidungen treffen? Die interne Revision oder ein externer Gutachter kann das Testprogramm wie jede andere Kontrolle bewerten.

## So funktioniert es in der Praxis

### Der Testplan des Zahlungsdienstleisters

```text
Asset / Bereich              Methode                        Wer              Häufigkeit
Systeme im Internet          Authentifizierter Vuln-Scan    Intern           Wöchentlich
Zahlungsanwendung            Pen-Test (App + API)           Externe Firma    Jährlich + großes Release
Cloud-Konfiguration          Posture-Prüfungen vs. Baseline Internes Tool    Kontinuierlich
Zugriffskontrollen           Kontrollbewertung (Examine,    Interne Revision Halbjährlich
                             Interview, Test)
Gesamte Kontrollumgebung     SOC 2 Type II Prüfung          Unabhängiger     Jährlich
                                                            Prüfer
Wichtige Lieferanten         Prüfung von SOC-Berichten,     Vendor Risk      Jährlich
                             Fragebögen
Incident Response            Tabletop-Übung                 Intern           Halbjährlich
```

### Rules of Engagement für den jährlichen Test

```text
Umfang: Zahlungs-App (produktionsnahes Staging), öffentliche APIs, zwei produktive Web-Frontends
Außerhalb des Umfangs: Anbindung an Kartenabwickler, Denial of Service, Social Engineering
Zeitfenster: 20:00 bis 06:00 Uhr Ortszeit, werktags
Kontakte: CISO (primär), NOC (24x7), Testleitung (Dienstleister)
Abbruchbedingung: Hinweis auf echte Kompromittierung -> stoppen, CISO anrufen, Beweise sichern
Daten: keine Kartendaten extrahieren; Screenshots schwärzen; Bericht verschlüsselt
Autorisierung: vor Start von CIO und Systemverantwortlichem unterzeichnet
```

### Berichterstattung an den Vorstand

Der CISO berichtet über Abdeckung (welche Hochrisikosysteme getestet wurden), Trends (Feststellungen nach Schweregrad im Zeitverlauf) und Behebungsquote (Prozentsatz innerhalb der Zielvorgabe behoben), nicht über rohe Scanner-Zahlen.

:::predict Eine externe prüfende Person bittet darum, einen produktiven Zahlungsdienstleister in einen geplanten Test aufzunehmen. Die unterzeichneten Testregeln schließen diese Verbindung jedoch aus. Was sollte die Testleitung tun?
Lassen Sie den Dienstleister außerhalb des Prüfungsumfangs und unterbinden Sie jede Aktivität, die ihn erreichen könnte. Die unterzeichneten Regeln legen die genehmigte Grenze fest. Eine Bitte der prüfenden Person ändert diese Genehmigung nicht. Die Testleitung sollte die benannte Unternehmensvertretung und die für das System verantwortliche Person kontaktieren, die beantragte Umfangsänderung dokumentieren und vor Beginn geänderter Arbeiten die schriftliche Genehmigung der erforderlichen Stellen einholen. Die Genehmigung muss Systeme, erlaubte Methoden, Zeitfenster, Kontaktpersonen, Datenverarbeitung und Abbruchbedingungen nennen. Kann die Genehmigung vor dem geplanten Zeitfenster nicht eingeholt werden, arbeiten Sie nur an den genehmigten Systemen innerhalb des Umfangs weiter oder verschieben Sie die betroffenen Arbeiten. Bei Unsicherheit über beobachteten Datenverkehr informieren Sie die für den Dienstleister verantwortliche Person über den vereinbarten Weg. Bewahren Sie Testnotizen auf, damit der Bericht zwischen einem geplanten Ausschluss und einer geprüften Kontrolle unterscheidet. Das schützt die Verfügbarkeit des Dienstes und macht die Nachweise belastbar. Vergleichen Sie nach der Prüfung die tatsächlichen Aktivitäten mit dem genehmigten Umfang und halten Sie jede Abweichung zur Prüfung durch die Leitung fest.
:::

:::warning Häufige Fehler
- **Ohne Ziele testen.** Zuerst ausgewählte Tools und Dienstleister liefern Ergebnisse, die niemand braucht.
- **Einen Test ohne schriftliche Genehmigung starten.** Das riskiert rechtliche Probleme und Ausfälle.
- **Personen ihre eigene Arbeit auditieren lassen.** Unabhängigkeit verleiht Auditergebnissen erst Gewicht.
- **Jedes Jahr denselben Umfang wiederholen.** Angreifer halten sich nicht an den Umfang des Vorjahres.
- **Cloud und Lieferanten ignorieren.** Geteilte Verantwortung und Anbieterberichte gehören in den Plan.
- **Aktivität statt Ergebnisse messen.** Die Anzahl der Scans sagt wenig; die Zeit bis zur Behebung sagt mehr.
:::

:::exam-lens Prüfungsschwerpunkt
- Tests, Bewertungen und Audits unterscheiden.
- Interne, externe oder Drittanbieter-Bewertungen für einen Bedarf auswählen.
- Die Methoden Untersuchen (Examine), Befragen (Interview) und Testen (Test) beschreiben.
- Den Inhalt von Rules of Engagement nennen und erklären, warum schriftliche Genehmigung wichtig ist.
- Erläutern, wie sich die Wirksamkeit einer Bewertungsstrategie validieren lässt.
:::

## Zusammenfassung

- Beginnen Sie mit Risiken, Pflichten und Entscheidungen und wählen Sie dann Umfang, Tiefe und Häufigkeit.
- Interne, externe und Drittanbieter-Bewertungen bieten unterschiedliche Unabhängigkeit und Tiefe.
- NIST SP 800-53A bewertet Kontrollen durch Untersuchen, Befragen und Testen.
- Cloud-Tests folgen der geteilten Verantwortung und den Regeln des Anbieters.
- Rules of Engagement und schriftliche Genehmigung stehen vor jedem technischen Test.
- Das Testprogramm selbst braucht Überprüfung: Abdeckung, Rechtzeitigkeit und Berichterstattung.
