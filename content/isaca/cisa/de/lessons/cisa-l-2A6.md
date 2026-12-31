---
id: cisa-l-2A6
exam: cisa
lang: de
title: Datenschutz über den Informationslebenszyklus prüfen
summary: Ein Gesundheitsnetz ergänzt einen Online-Terminservice, der Kontaktdaten von Patienten, Gesundheitspräferenzen und
  Standortdaten sammelt. Die Prüfung muss Zweck, Zugriff, Aufbewahrung, Anbieternutzung und Umgang mit Datenschutzanfragen
  verstehen.
---
:::brief Arbeitssituation
Ein Gesundheitsnetz ergänzt einen Online-Terminservice, der Kontaktdaten von Patienten, Gesundheitspräferenzen und Standortdaten sammelt. Die Prüfung muss Zweck, Zugriff, Aufbewahrung, Anbieternutzung und Umgang mit Datenschutzanfragen verstehen.
:::

## Datenschutz gilt im gesamten Datenlebenszyklus

Ein Datenschutzprogramm steuert, wie eine Organisation Informationen über Personen erhebt, nutzt, teilt, aufbewahrt und entsorgt. Es sollte Geschäftszweck, gesetzliche und vertragliche Pflichten, Risiko, Systeme, Anbieter und Erwartungen betroffener Personen verbinden. Datenschutz ist weder bloßer Websitehinweis noch Sicherheitskontrolle gespeicherter Datensätze.

Der Terminservice sammelt Kontaktdaten, Gesundheitspräferenzen und Standortdaten. Die Prüfung bestimmt, warum jedes Datenelement nötig ist, wie es verwendet wird, wer Zugriff hat, wohin es fließt und wann es gelöscht oder de-identifiziert wird. Das Team bestätigt tatsächliche Erhebung, statt sich nur auf eine Produktbeschreibung zu verlassen.

:::brief Ein Feld aus Bequemlichkeit ergänzt
Das Serviceteam fügt genaue Standortdaten hinzu, damit Nutzer eine nahe Klinik finden. Das Feld geht auch an einen Analyseanbieter, doch die geschäftliche Zuständigkeit kann nicht erklären, ob genaue Standortdaten nötig sind. Der Auditor verfolgt Erhebung und Weitergabe, bestimmt Zweck und genehmigte Grundlage und prüft Kontrollen für Zugriff und Aufbewahrung. Bequemlichkeit allein belegt nicht, dass die Datennutzung angemessen ist.
:::

## Zweck und Grundlage bestimmen

Die Organisation definiert Geschäftszweck der Erhebung und bestimmt maßgebliche Pflichten. Anforderungen hängen von Person, Rechtsraum, Service, juristischer Person und Kontext ab. Der Auditor darf keine rechtliche Beurteilung aus allgemeinem Gedächtnis vornehmen. Qualifizierte Datenschutz- und Rechtsfachleute legen anwendbare Pflichten aus. Die Prüfung bewertet, ob Governance, Kontrollen und Nachweise Organisationsentscheidungen stützen.

Der Zweck muss die Erhebung und Nutzung ausreichend genau steuern. „Service verbessern“ erklärt vielleicht nicht, warum eine Anwendung Gesundheitspräferenzen oder Standortverlauf braucht. Dateneigentümer sollten beschreiben, wie jedes Element dem Service dient, ob Nutzung freiwillig ist und was bei Ablehnung geschieht. Spätere Nutzung braucht Prüfung, statt den erklärten Zweck stillschweigend auszuweiten.

Verfolgen Sie Zwecke bis zum Systemverhalten. Vergleichen Sie Datenschutzbewertung, Produktanforderungen, Hinweise, Erfassungsformulare, Datenbankschema, API-Nutzdaten und Anbieterkonfiguration. Sagt die Dokumentation, Standort werde nur für Kliniksuche erhoben, während der Analysefeed genaue Koordinaten speichert, muss der Widerspruch untersucht werden. Eine Absichtserklärung beweist nicht, dass das System ihr folgt.

## Daten minimieren und Zugriff begrenzen

Datenminimierung bedeutet, für den festgelegten Zweck angemessene Informationen zu erheben und aufzubewahren. Das heißt nicht, nützliche Datensätze ohne Prüfung von Service- oder Aufbewahrungspflichten zu löschen. Die Organisation sollte sensible oder detaillierte Datenelemente begründen und eine Aufbewahrungsfrist oder Entscheidungsregel festlegen.

Prüfen Sie Zugriff nach Rolle und Zweck. Beschäftigte der Terminplanung brauchen vielleicht Termindetails, aber keine Analyseexporte. Ein Anbieter braucht möglicherweise eine begrenzte Feldmenge. Privilegierte Nutzer benötigen genehmigten Zugriff und Überwachung. Vergleichen Sie Zugriffsrechte mit tatsächlichen Aufgaben und prüfen Sie Änderungen, Versetzungen und Austritte.

Schutzmaßnahmen müssen Daten über Kopien und Umgebungen hinweg begleiten. Eine Produktionsdatenbank kann kontrolliert sein, während Testumgebungen exportierte Patientendaten enthalten. Analytiker können Dateien lokal herunterladen. Anbieter bewahren vielleicht Protokolle nach Löschung des Kerndatensatzes auf. Erfassen Sie wichtige Datenflüsse und prüfen Sie Schutz, Zugriff, Aufbewahrung und Löschung.

| Lebenszyklusschritt | Datenschutzfrage | Zu prüfende Nachweise |
| --- | --- | --- |
| Erhebung | Ist jedes Feld einem definierten Zweck zugeordnet? | Anforderungen, Formulare, Schema, Hinweise |
| Nutzung | Erfolgt Nutzung innerhalb des genehmigten Zwecks? | Anwendungslogik, Analysejobs, Zugriffsaufzeichnungen |
| Weitergabe | Sind Empfänger und Felder angemessen und gesteuert? | Verträge, API-Nutzdaten, Anbieterkonfigurationen |
| Aufbewahrung | Gibt es Frist oder Prüfkriterium? | Aufbewahrungsplan, Löschjob, Ausnahmedaten |
| Entsorgung | Kann Löschung oder De-Identifikation belegt werden? | Systemprotokolle, Anbieterbestätigungen, Stichprobenprüfung |
| Anfragen | Werden Anfragen Betroffener weitergeleitet und erledigt? | Fallakten, Identitätsprüfung, Antwortnachweis |

## Datenschutzrisiko vor Änderungen bewerten

Ein neuer Service, ein Datenelement, Anbieter oder Sekundärzweck kann Datenschutzrisiko schaffen. Die Organisation sollte betroffene Personen, Sensibilität, möglichen Schaden, Datenflüsse, Zugriff, Aufbewahrung und Schutzmaßnahmen bewerten. Die Form der Bewertung variiert. Sie sollte Gestaltung und Genehmigung beeinflussen, nicht erst nach Start erfolgen.

Der Auditor wählt ein neues Merkmal und verfolgt es durch Änderungssteuerung. Prüfen Sie Datenschutzanalyse, Genehmigung, Datenflussdiagramm, Testnachweise und Startentscheidung. Klären Sie, ob ungelöstes Risiko durch eine befugte Person akzeptiert wurde und Annahmen nach Implementierung erneut geprüft wurden. Waren genaue Standortdaten unnötig, kann eine gröbere Angabe denselben Zweck mit geringerer Exposition erfüllen.

Datenschutzrisiko betrifft nicht nur Vertraulichkeitsverletzungen. Unrichtige Daten können Service oder Entscheidung für eine Person beeinflussen. Überlange Speicherung vergrößert Exposition. Undurchsichtige Nutzung kann Vertrauen mindern, selbst bei eingeschränktem Zugriff. Bewerten Sie mögliche Schäden und nicht nur Wahrscheinlichkeit eines externen Angriffs.

## Transparenz und Anfragen Betroffener prüfen

Personen benötigen verständliche Informationen zu relevanten Datenpraktiken. Die Organisation erklärt wesentliche Erhebung und Nutzung über geeignete Kanäle und vermeidet Aussagen, die tatsächlichem Systemverhalten widersprechen. Die Prüfung vergleicht Hinweise mit beobachteten Datenflüssen und Anbieterpraktiken. Ein bei Veröffentlichung korrekter Hinweis kann nach einer Funktionsänderung veraltet sein.

Je nach geltenden Anforderungen können Personen Anfragen zu Zugriff, Korrektur, Löschung oder anderer Behandlung ihrer Daten stellen. Das Programm muss Anfragen weiterleiten, Identität prüfen, relevante Datensätze finden, richtig reagieren und Abschluss oder begründete Ausnahme dokumentieren. Gehen Sie nicht davon aus, dass eine Datenbank alle Kopien enthält. Daten können auch in Protokollen, Backups, Anbietersystemen und nachgelagerten Exporten liegen.

Testen Sie eine Stichprobe abgeschlossener Anfragen. Verfolgen Sie Eingang, Identitätsprüfung, Umfang, Systemsuche, Anbieterkoordination, Antwort und Abschluss. Prüfen Sie Angemessenheit von Zeitraum und Empfänger. Ein geschlossenes Ticket belegt nicht die Erfüllung. Bei Ablehnung prüfen Sie Grundlage und Genehmigung.

## Serviceanbieter steuern

Verarbeitet ein Anbieter Informationen für die Organisation, legen passende Vereinbarungen zulässige Nutzung, Zugriff, Schutz, Aufbewahrung, Vorfallmeldung und Löschung fest. Bestätigen Sie, dass Vertragsbedingungen tatsächlichem Service und Datenflüssen entsprechen. Ein allgemeiner Zusicherungsbericht des Anbieters deckt vielleicht ein bestimmtes Merkmal oder eine kundenspezifische Konfiguration nicht ab.

Die Organisation muss wissen, welche Anbieter Informationen erhalten und ob Unterauftragnehmer beteiligt sind. Anbieteraufsicht kann Sorgfaltsprüfung, Vertragsprüfung, Assurance-Berichte, Vorfallkoordination und Ausstiegsplanung umfassen. Die Prüfung bestimmt, ob Aufsicht risikoorientiert ist und ob bei Bedarf Nachweise beschafft werden können.

Prüfen Sie beim Analyseanbieter übermittelte Felder, Zweck, Zugriffswege, Aufbewahrung und Vertragsbedingungen. Klären Sie, ob genaue Standortdaten nötig sind und ob der Service mit weniger Detail funktioniert. Kann der Anbieter Löschung nicht bestätigen, dokumentieren Sie Kontrollgrenze und Wirkung auf das Datenschutzrisiko der Organisation.

## Vorfälle und Ausnahmen behandeln

Datenschutzvorfälle umfassen unbefugten Zugriff, fehlgeleitete Informationen, übermäßige Erhebung, Verlust, unrichtige Offenlegung oder Nichterfüllung einer Anfrage. Das Reaktionsverfahren sollte Vorfälle anhand zugewiesener Rollen erkennen, bewerten, eindämmen, untersuchen und kommunizieren. Meldepflichten und Fristen hängen von geltenden Anforderungen ab. Der Auditor verifiziert diese mit qualifizierten Fachleuten.

Ausnahmen brauchen dokumentierten Zweck, Umfang, Verantwortliche, Schutzmaßnahmen, Genehmigung, Prüftermin und Ablauf. Ein vorübergehender Datenexport für Migration darf keine dauerhaft unverwaltete Kopie werden. Ändert sich der Geschäftszweck, prüfen Sie Erhebung, Zugriff und Aufbewahrung erneut.

## Prüfen, ob das Programm aus Betriebsergebnissen lernt

Datenschutzaufsicht sollte Vorfallstrends, verspätete Anfragen, Zugriffsausnahmen, Aufbewahrungsfehler und Anbieteränderungen für Kontrollen nutzen. Die Prüfung kann gemeldete Vorfälle mit Service-Desk-Daten und Sicherheitsereignissen vergleichen, um Eskalationslücken zu erkennen. Sie kann auch prüfen, ob Beschwerde oder Vorfall Gestaltung und Schulung änderten. Ein geschlossenes Vorfallticket beweist keine behobene Ursache. Prüfen Sie Maßnahme und bei passendem Risiko einen späteren Fall.

## Belegen, was Nachweise zeigen

Verbinden Sie Feststellungen mit konkretem Datenfluss, Zweck, Verpflichtung und Kontrolle. Sagen Sie, ob das Problem Erhebung, Nutzung, Zugriff, Weitergabe, Aufbewahrung, Anfragen oder Löschung betrifft. Behaupten Sie keinen Rechtsverstoß, sofern die qualifizierte Anforderungsanalyse ihn nicht stützt. Erläutern Sie tatsächliche und mögliche Wirkungen sorgfältig und schützen Sie sensible Angaben im Bericht.

Empfehlungen können Dateneigentum klären, Datenschutzprüfung für neue Funktionen verlangen, unnötige Felder reduzieren, Anbieteraufsicht verbessern oder Löschung verifizieren. Das Management wählt Gestaltung und akzeptiert Restrisiko innerhalb seiner Befugnis. Die Nachprüfung sollte tatsächliches Systemverhalten und Datensätze testen, nicht nur eine überarbeitete Richtlinie.

## Löschung und De-Identifikation verifizieren

Löschung kann mehr umfassen als das Entfernen einer Zeile aus der Hauptdatenbank. Die Organisation kann Sicherungskopien, Suchindizes, exportierte Berichte und Anbieterdatensätze behalten. Bestimmen Sie Systeme im Umfang der Aufbewahrungsregel und Nachweise für den Abschluss. Ein Löschjob sollte Fehler protokollieren und einer zuständigen Person zuweisen. Bei De-Identifikation ist zu klären, ob Daten über andere aufbewahrte Informationen Personen zugeordnet werden können. Eine Bezeichnung wie „anonym“ beweist nicht, dass Wiedererkennung unmöglich ist.

## Was dieses Lernziel prüft

Achten Sie auf Datenschutz-Governance im gesamten Informationslebenszyklus. Die stärkste Antwort bestimmt Zweck, Umfang, Datenfluss, verantwortliche Personen, Schutz und Nachweise. Datenschutzhinweis, Zugriffskontrolle oder Anbietervereinbarung allein beweist keine Wirksamkeit des Gesamtprogramms.

:::exam-lens Informationen von Erhebung bis Entsorgung verfolgen
Wählen Sie die Maßnahme, die Gründe der Erhebung, Bewegung und Nutzung von Informationen, Zugriff sowie Anfragen- und Aufbewahrungsprozesse prüft. Begrenzen Sie die Schlussfolgerung auf tatsächlich geprüfte Systeme und Zeiträume.
:::
