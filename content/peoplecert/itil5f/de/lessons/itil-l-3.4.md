---
id: itil-l-3.4
exam: itil5f
lang: de
title: "Aktivitäten der Überführung"
summary: "Erklären Sie die Überführungsarbeit, die Angebote sicher in die gültige Nutzung bringt."
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-3.4]
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["The product and service lifecycle", "operation, delivery and support"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["What is ITIL Foundation (Version 5) and who is it for?", "value system and guiding principles"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Fehler bei der Überführung der Prüfungsplanung
Ein Schulverbund stellt die Prüfungsplanung während der Sommerferien auf eine neue Plattform um. Funktionstests waren im Mai bestanden, Webinare für Lehrkräfte im Juni abgeschlossen und der Lieferant erklärte das System im Juli für bereit. Am Morgen der Anmeldung im August fehlen jedoch Prüfungsräume in den migrierten Daten, die Screenreader-Bedienung scheitert und der Service Desk liest noch Fehlerbehebungsschritte für das alte System. Die Überführung misslang, weil bestandene Funktionstests nur einen Teil des sicheren Starts im Livebetrieb belegen.
:::

## Überführung bereitet alle vier Dimensionen auf den Livebetrieb vor

### Überführung bringt einen Service in die gültige Nutzung

Überführungsaktivitäten (transition) bereiten Menschen, Prozesse, Informationen, Technologie und Partner auf den Livebetrieb vor. Bereitstellungstests sind ein Teil neben Prüfungen der Datenmigration, Abschluss der Schulung, Supportbereitschaft, Kommunikation, Rückfallplanung und Unterstützung in der Anfangsphase. Jedes Element schützt vor einer anderen Fehlerklasse. Fehlende Raumdaten sind Informationsbereitschaft, veraltete Skripte sind Prozessbereitschaft, und ungetestete Barrierefreiheit ist Konsumentenbereitschaft.

Listen Sie in einem Szenario die Bereitschaft nach Dimension auf, statt einen einzigen Bereitschaftsstempel zu akzeptieren. Das fehlende Element benennt die Überführungslücke, die die Frage prüft.

### Bereitschaftstore schützen den Starttermin

Ein Bereitschaftstor prüft Belege gegen vereinbarte Kriterien, bevor eine Bereitstellung fortfährt. Kriterien können Fehlerschwellen, Datenabgleich, geschulte Supportabdeckung, gesendete Kommunikation, geprobten Rückfall und bestätigte Lieferantenkapazität bei Spitzennachfrage umfassen. Tore sind keine Bürokratie, wenn Kriterien auf bekannte Fehlermodi zurückführen. Sie verhindern, dass Optimismus sich in der Registrierungswoche direkt in Risiko im Livebetrieb verwandelt.

Wählen Sie Torbelege gegenüber Kalenderdruck, wenn ein Szenario beides vermischt. Ein Datum ohne Bereitschaftsbelege ist eine Hoffnung mit angehefteter Frist.

### Überführung lernt aus frühen Livebelegen

Unterstützung in der Anfangsphase (early life support) existiert, weil Livebedingungen immer etwas lehren, das Testumgebungen verfehlt haben. Volumenformen, Benutzerverhalten und Reaktionszeiten der Lieferanten in der Produktion unterscheiden sich von Proben. Überführungsteams, die die ersten Wochen instrumentieren und täglich prüfen, können Schulung, Schwellen und Kapazität korrigieren, bevor kleine Lücken zu verfestigten Gewohnheiten werden. Dieses Lernen speist kontinuierliche Verbesserung und führt oft zurück in Gestaltung oder Bau für die nächste Bereitstellung.

Achten Sie auf Maßnahmen der Intensivbetreuung, tägliche frühe Prüfungen und Korrekturen, die zurück an Bau oder Gestaltung geleitet werden. Nerven allein sind keine Unterstützung in der Anfangsphase.

### Unterstützung in der Anfangsphase schließt die Schleife

Unterstützung in der Anfangsphase bietet erhöhte Aufmerksamkeit nach der Überführung: zusätzliche Personalbesetzung, schnelle Fehlertriage, tägliche Ergebnisprüfungen und klare Eskalation an die Erbauer. Befunde speisen die Verbesserung und führen die Arbeit manchmal zurück zu Gestaltung oder Bau. Ohne Unterstützung in der Anfangsphase wird normales Überführungsrauschen zu Misstrauen der Benutzer, und Beschäftigte bauen Schattenprozesse in genau den Wochen wieder auf, in denen der neue Service ehrliche Nutzung am meisten braucht.

Stimmen Sie die Intensität der Anfangsphase auf Risiko und Neuheit ab. Eine Plattform, die einmal jährlich bei der Registrierung genutzt wird, verdient intensive Abdeckung in diesem Fenster und leichtere Abdeckung danach.


## Bereitschaftstore haben Vorrang vor Kalenderdruck

Bauen Sie den Überführungsplan der Schule mit Bereitschaftstoren neu auf, die die Augustfehler abgefangen hätten.

1. Stimmen Sie migrierte Raum-, Personal- und Prüfungsdaten mit der Freigabe jedes Schulbüros ab.
2. Führen Sie Barrierefreiheits- und Spitzenlastprüfungen mit echten Registrierungsvolumina und assistiven Werkzeugen durch.
3. Schulen Sie Supportpersonal an neuen Skripten und proben Sie die häufigsten Registrierungsvorfallstypen.
4. Bestätigen Sie die Lieferantenabdeckung für das Registrierungsfenster, einschließlich Eskalationszeiten und Kontakte.
5. Proben Sie den Rückfall zum früheren Fahrplanprozess und den Entscheidungsauslöser.
6. Besetzen Sie die Unterstützung in der Anfangsphase täglich während der Registrierung und dimmen Sie sie dann gegen Ergebnis kennzahlen.

```text
Checkliste für die überarbeitete Bereitschaft zur Prüfungsplanung:
- Datentor: 100 % der Raum- und Kandidatendaten abgeglichen und von Schulverwaltungen bestätigt
- Spitzenlast und Barrierefreiheit: mit 2-facher Anmeldespitzenlast getestet, Screenreader-Prüfung bestanden
- Supporttor: neue Service-Desk-Skripte aktiv, die 10 häufigsten Vorfälle geübt
- Rückfalltor: Auslöser des geübten Rückfalls und Go/No-go-Befugnis des Service Owners benannt
- Anfangsphase: tägliches ELS-Huddle während der Anmeldewoche, Abbau erst nach 5 stabilen Tagen
```

Der neu aufgebaute Plan behandelt Bereitschaft als Belege über die Dimensionen hinweg. Daten, Menschen, Prozess, Technologie und Partnerabdeckung steuern jeweils das Datum. Unterstützung in der Anfangsphase verwandelt die erste Registrierungswoche in beaufsichtigtes Lernen statt in öffentliches Scheitern, was das Vertrauen in einen Service schützt, den Schulen in ihrem am stärksten belasteten Moment nutzen.

| Bereitschaftsbereich | Belege | Verhindertes Augustversagen |
|---|---|---|
| Informationen | Abgeglichene Raum- und Prüfungsdaten | Fehlende Raumdatensätze |
| Menschen | Geschulter Support und Schulen | Verwirrte Helpdesk Antworten |
| Prozess | Aktuelle Skripte und Rückfall | Wiederbelebung alter Umgehungen |
| Partner | Bestätigte Spitzenabdeckung | Verzögerungen bei Lieferanteneskalation |

### Den Auguststart nach Belegen begrenzen

Fehlende Kapazitäten in drei Tabellen für besondere Vorkehrungen sind ein blockierendes Risiko, weil sie Zugang und rechtliche Konformität betreffen. Ein kosmetischer Fehler im Verwaltungsbericht ist es nicht. Der Service Owner lässt bestätigte Schulen umstellen und hält betroffene Schulen vorübergehend im Rückfallverfahren, wenn die Daten nicht fristgerecht geklärt werden. Die fehlende Wochenendnummer des Lieferanten wird mit einem echten Eskalationsanruf geprüft. Diese Unterscheidung schützt Kandidatinnen und Kandidaten, ohne den gesamten Start unnötig zu stoppen.

### Ähnliche Prüfungsoptionen zu itil-3.4 unterscheiden

- Trennen Sie Überführungsbereitschaft von Bautests in jedem Szenario.
- Treffen Sie die Startentscheidung anhand von Bereitschaftsbelegen zu Menschen, Prozessen, Informationen, Technologie und Partnern.
- Proben Sie den Rückfall und benennen Sie seinen Auslöser und seine verantwortliche Person.
- Finanzieren Sie Unterstützung in der Anfangsphase passend zu Risiko und Nutzungsspitzen.

### Go/No-go bei unvollständigen Belegen diszipliniert entscheiden

Zwei Tage vor Öffnung der Augustanmeldung sind 98 Prozent der Prüfungsräume sauber abgeglichen. Drei Tabellen zu besonderen Vorkehrungen enthalten aber noch abweichende Raumkapazitäten. Der externe Lieferant hat außerdem seine Telefonnummer für Wochenendeskalationen nicht bestätigt. Ohne Prüfung weiterzumachen gefährdet den Zugang der betroffenen Kandidatinnen und Kandidaten. Der Service Owner trennt deshalb blockierende Lücken von kleinen optischen Mängeln. Die drei Tabellen müssen binnen 24 Stunden von Schulverwaltungen und Migrationsteam abgeglichen werden. In derselben Frist wird mit dem Lieferanten ein echter Eskalationsanruf getestet. Gelingt das nicht, bleiben die drei Schulen beim Rückfallverfahren; nur bestätigte Schulen wechseln. Unkritische optische Mängel kommen mit verantwortlicher Person und Zieldatum in das tägliche ELS-Huddle.

Early Life Support wird passend zu Risiko und Spitzenlast geplant. Für die Prüfungsplattform bedeutet das intensive Besetzung in der Anmeldewoche und danach den kontrollierten Übergang zum Normalbetrieb. Die tägliche Prüfung erfasst Vorfallmuster, Datenqualität und Ergebnisse der Schulen. Verbesserungen fließen zurück in Gestaltung, Bau und kontinuierliche Verbesserung. Erst wenn fünf aufeinanderfolgende Anmeldetage ohne schwerwiegenden Daten- oder Barrierefreiheitsfehler verlaufen, wird die Zusatzbetreuung zurückgefahren.

:::predict Vorhersage vor der Prüfung: Der Sponsor sagt, der Lieferant habe 100 Prozent der Funktionstests bestanden. Deshalb brauche der Service Desk vor dem Start weder neue Skripte noch geübte Rückfallverfahren. Welche zwei Bereitschaftsbereiche fehlen?
**Bereitschaft von Menschen und Prozessen sowie Risikokontrolle der Überführung.** Aktualisierte Service-Desk-Skripte und geübte Vorfallabläufe fehlen ebenso wie ein erprobter Rückfall mit Auslöser und verantwortlicher Person. Funktionstests beweisen das isolierte Softwareverhalten, nicht die Fähigkeit des Teams, Live-Nutzende zu unterstützen oder sauber zurückzurollen.
:::

:::warning Übergabemuster, die den Start gefährden
- Softwaretests mit Servicebereitschaft gleichsetzen: ungeprüfte Migration, alte Skripte und unbestätigter Lieferantendienst gefährden den Start.
- Den Starttermin über gescheiterte Bereitschaftstore stellen: Ein Kalenderdatum ersetzt keine Belege.
- Endanwender schulen und den Service Desk vergessen: alte Skripte beschädigen Vertrauen schon in der ersten Stunde.
- Einen Rückfallplan nie üben: Unter Spitzenlast wird ein ungetesteter Rückfall zum Rätselraten.
- Betreuung am Go-live beenden: Ohne Early Life Support werden frühe Probleme zu dauerhaften Umgehungen.
:::

:::exam-lens ITIL Foundation (Version 5), Prüfpunkte zum Lernziel itil-3.4
- Funktionstests sind nicht dasselbe wie Überführungsbereitschaft bei Personal, Prozessen, migrierten Daten, Technologie und Partnern.
- Go-live braucht objektive Bereitschaftsbelege statt Termindruck, einschließlich geübtem Rückfall mit benanntem Auslöser und Owner.
- Early Life Support passend zu Risiko und Spitzenlast stabilisiert den Service und speist Live-Erkenntnisse zurück in Gestaltung und Verbesserung.
:::
