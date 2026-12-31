---
id: cisa-l-3B2
exam: cisa
lang: de
title: Konfiguration und Produktionsfreigabe steuern
summary: Eine Bank will eine Aktualisierung des Kreditservices bereitstellen. Der getestete Build bestand, doch nach einer
  Abhängigkeitsänderung wurde das Paket neu gebaut und der Konfigurationsdatensatz nicht aktualisiert.
---
:::brief Arbeitssituation
Eine Bank will eine Aktualisierung des Kreditservices bereitstellen. Der getestete Build bestand, doch nach einer Abhängigkeitsänderung wurde das Paket neu gebaut und der Konfigurationsdatensatz nicht aktualisiert.
:::

## Eine Freigabe ist kontrollierte Änderung einer bekannten Konfiguration

Konfigurations- und Freigabemanagement erhalten verlässliche Beziehungen zwischen genehmigten Anforderungen, Systemkomponenten, getesteten Änderungen und Produktionszustand. Eine Konfigurationsbasis erfasst genehmigten Ausgangszustand. Änderungssteuerung bewertet und genehmigt Anträge. Freigabemanagement koordiniert Paketierung, Tests, Bereitstellung, Kommunikation und Rücksetzung.

Das Paket der Bank wurde nach Änderung einer Abhängigkeit neu erstellt. Frühere Testergebnisse gelten möglicherweise nicht mehr für das neue Artefakt. Der Auditor klärt Änderungen, Genehmigung, erforderliche Wiederholung betroffener Tests und Übereinstimmung von Produktionskonfiguration und genehmigtem Paket.

:::brief Der Release-Hash stimmt nicht mit dem Testdatensatz überein
Die Testumgebung verwendete ein Paket, Produktion soll eines mit anderer Buildkennung erhalten. Der Entwickler sagt, nur eine Bibliothek sei aktualisiert. Die Freigabeleitung überprüft Änderung und Auswirkungen und verlangt angemessene Wiederholungstests. Eine Erklärung ersetzt keinen Versionsnachweis.
:::

## Bekannte Basis pflegen

Eine Basis nennt genehmigte Konfiguration eines Systems oder einer Komponente zu einem Zeitpunkt. Sie kann Softwareversionen, Einstellungen, Abhängigkeiten, Schnittstellen, Zugriffsrollen und Infrastruktur umfassen. Die Organisation legt Eigentümerschaft, Genehmigung und Erkennung von Abweichungen fest.

Die Basis muss Produktion widerspiegeln. Ein Standarddokument zeigt vielleicht nicht tatsächliche Bereitstellung. Vergleichen Sie genehmigte Einstellungen mit Systemdaten, Konfigurationsrepository, Artefakten und Überwachung. Untersuchen Sie Unterschiede. Manche sind genehmigte Ausnahmen, andere Drift oder undokumentierte Änderungen.

Konfigurationselemente brauchen Kennungen und Beziehungen. Ein Anwendungsrelease hängt womöglich von Datenbankschema, Betriebssystemabbild, Bibliothek und Funktionsoptionen ab. Kann das Team Komponenten einer Freigabe nicht bestimmen, kann es Auswirkungen nicht zuverlässig bewerten oder Build nicht reproduzieren.

## Vorgeschlagene Änderungen bewerten und genehmigen

Änderungsanträge beschreiben Grund, Umfang, betroffene Komponenten, Risiken, Testplan, Umsetzungsschritte, Rücksetzung und Genehmigungen. Prüfende bewerten Geschäftsauswirkung, Sicherheit, Datenschutz, Kapazität, Kompatibilität und Abhängigkeiten. Genehmigung erfolgt vor Umsetzung, außer bei definiertem Notfallverfahren.

Die Bibliotheksaktualisierung der Bank kann Schwachstellen, Kompatibilität und Laufzeitverhalten beeinflussen. Der Änderungsdatensatz nennt Abhängigkeitsversion, Quelle, Auswirkungsanalyse, Testergebnisse und Genehmigung. Eine kleine Versionsnummer beweist geringes Risiko nicht. Bestimmen Sie Komponente und abhängige Kontrollen.

Trennen Sie Aufgaben, wo praktikabel. Bei einer Hochrisikoänderung sollten Antragsteller, Entwickler, Genehmiger, Tester und Bereitsteller nicht alle dieselbe Person sein. Kleine Teams brauchen vielleicht kompensierende Prüfung wie unabhängige Genehmigung und Kontrolle nach Start. Notfalländerungen sind rasch nachzuprüfen und mit genehmigten Kriterien abzugleichen.

| Freigabekontrolle | Prüfungsfrage | Nachweise |
| --- | --- | --- |
| Basis | Ist genehmigter Zustand bekannt und aktuell? | Konfigurationsdatensatz, Repository, Produktionsvergleich |
| Änderungsantrag | Sind Umfang, Risiko und Wirkung dokumentiert? | Antrag, Komponenten, Bewertung |
| Genehmigung | Genehmigte richtige Befugnis vor Bereitstellung? | Genehmigungsdatensatz, Rollen, Ausnahmenhistorie |
| Tests | Decken Tests das tatsächlich geänderte Artefakt ab? | Buildkennung, Testergebnisse, Fehler, Nachtest |
| Bereitstellung | Erhielt Produktion genehmigtes Paket? | Manifest, Bereitstellungsprotokolle, Konfigurationsprüfung |
| Rücksetzung | Kann Service nach fehlgeschlagenem Release wiederhergestellt werden? | Rücksetzverfahren, Wiederherstellungsnachweis, Entscheider |

## Integrität von Build und Paket schützen

Der Freigabeprozess erhält den Zusammenhang von Quelle, Abhängigkeiten, Build, Tests und bereitgestelltem Artefakt. Versionen und Genehmigungen werden erfasst. Änderungen an Build-Pipelines und Freigabe-Repositories sind zu beschränken. Bereitstellungszugangsdaten sind zu schützen. Wird nach Test neu gebaut, muss Unterschied ermittelt und Testgültigkeit neu bewertet werden.

Eine automatisierte Pipeline kann Builds reproduzierbarer machen, braucht aber ebenfalls kontrollierte Konfiguration und Prüfung. Ein Pipelineadministrator kann Schritte ändern oder Kontrollen umgehen. Prüfen Sie Änderungskompetenz, Prüfverfahren sowie Protokolle mit Akteur und Artefaktkennung.

Drittkomponenten brauchen Aufsicht. Führen Sie ein Inventar wichtiger Abhängigkeiten und überwachen Updates. Klären Sie vertrauenswürdige Quellen, Integritätsprüfung und Schwachstellenbewertung. Ein Anbieterpatch kann Fehler beheben, zugleich Verhalten ändern oder Kompatibilitätstests erfordern.

## Bereitstellung und Rücksetzung planen

Bereitstellungsverfahren legen Reihenfolge, Zuständigkeit, Zeitpunkt, Verifizierung, Kommunikation und Erfolgskriterien fest. Das Team weiß, wann gestoppt oder zurückgesetzt wird und wer entscheidet. Rücksetzung kann bei geänderten Datenschemata oder Kundendaten schwierig sein. Der Plan erklärt Wiederherstellung und Wahrung der Datenintegrität.

Gestaffelte oder begrenzte Bereitstellung kann Risiko verringern. Ein Pilot deckt Fehler vor breiter Einführung auf, braucht aber ausgewählte und überwachte Gruppe. Legen Sie fest, wie Ergebnisse über Fortsetzung entscheiden. Eine gestaffelte Freigabe, die trotz schwerer Fehler automatisch weitergeht, ist keine wirksame Schutzmaßnahme.

Nach Bereitstellung verifizieren Sie Produktionszustand und überwachen unerwartete Wirkung. Vergleichen Sie Versionskennungen und Einstellungen mit Freigabedatensatz. Prüfen Sie Vorfälle, Fehler, Transaktionsergebnisse und Zugriffsänderungen. Dokumentation und Supportunterlagen müssen neuen Zustand abbilden.

## Notfall- und nicht genehmigte Änderungen behandeln

Dringende Korrekturen können bei Ausfall oder aktivem Sicherheitsvorfall nötig sein. Auch das Notfallverfahren verlangt befugte antragstellende Person, unmittelbare Risikobewertung, Nachweissicherung und begrenzten Umfang. Nachprüfung klärt Änderung, Test und dauerhafte Geltung.

Eine nicht genehmigte Änderung kann durch Konfigurationsüberwachung oder Abweichung zur Basis auffallen. Bestimmen Sie Zeitpunkt, Ausführende, betroffene Systeme und Wirkung auf Sicherheit oder Geschäftsverhalten. Nehmen Sie keine Böswilligkeit an. Prüfen Sie Genehmigungsnachweise und Auswirkungen.

Wiederholte Notfalländerungen können mangelhafte Planung, Kapazität oder normales Verfahren zeigen. Prüfen Sie Trends und Ursachen. Vielleicht braucht es bessere Testumgebungen, Freigabeplanung, Anbieterkoordination oder Management technischer Altlasten.

## Bankfreigabe praktisch prüfen

Der Auditor vergleicht getestete Paketkennung und Manifest. Die Abhängigkeitsänderung erzeugte ein neues Artefakt. Das Team prüft Änderungsantrag, Abhängigkeitsdaten, Testwirkungsanalyse, Genehmigung und Nachtests. Es bestätigt, ob Pipeline das Artefakt nach Freigabe verändern kann und das Produktionsprotokoll das konkrete Paket erfasst.

Betrifft die Abhängigkeit den Service, wurde aber kein einschlägiger Regressionstest ausgeführt, fehlt der Startentscheidung ein Nachweis. Die Prüfung berichtet Lücke und Risiko, nimmt jedoch nicht an, die Änderung habe einen Fehler verursacht. Das Management kann Tests verlangen, Freigabe verschieben oder Risiko befugt und dokumentiert akzeptieren.

## Abschluss der Freigabe verifizieren

Abschluss bestätigt bereitgestellten Zustand, aktualisiert Konfigurationsdatensätze, weist Fehler zu oder schließt sie und erfasst Erkenntnisse. Ein abgeschlossenes Freigabeticket beweist keine Übereinstimmung mit der Basis. Wählen Sie Komponenten und vergleichen tatsächliche Einstellungen mit genehmigtem Release.

Nachverfolgung kontrolliert Erfassung und Untersuchung fehlgeschlagener Bereitstellungen und Rücksetzungen. Wurde zurückgesetzt, prüfen Sie, ob Daten- und Konfigurationsänderungen ebenfalls rückgängig waren. Wurde eine zeitweilige Ausnahme genehmigt, prüfen Sie Ablauf und Neubewertung.

## Was dieses Lernziel prüft

Achten Sie auf kontrollierte Baselines, Auswirkungsanalyse, vorherige Genehmigung, Test des echten Artefakts, sichere Bereitstellung, Rücksetzung und Nachkontrolle. Ein erfolgreicher Test älteren Builds stützt nicht automatisch geändertes Produktionsrelease.

Nehmen Sie eine Bankänderung an der Berechnung von Überziehungsgebühren. Die genehmigte Anforderung muss auf Codeänderung, Build, Testfall und Produktionsfreigabe verweisen. Wenn ein Entwickler den getesteten Build nachträglich neu erstellt, reicht der frühere Testerfolg nicht als Beleg für das ausgelieferte Paket. Vergleichen Sie Versionskennung oder Hash, Genehmigungszeitpunkt und Bereitstellungsprotokoll. Prüfen Sie außerdem, ob der Rollback die vorherige Konfiguration tatsächlich wiederherstellt und ob zwischenzeitlich entstandene Buchungen konsistent bleiben. Eine Rücksetzoption ohne Geschäftsabgleich kann den technischen Zustand wiederherstellen und zugleich fehlerhafte Gebühren in den Konten belassen.
:::exam-lens Genehmigtes Artefakt bis in Produktion verfolgen
Wählen Sie die Antwort, die Komponenten, Genehmigungen, Testergebnisse, Bereitstellung und Rücksetzbereitschaft bestätigt. Ein Releaseetikett oder Entwicklerzusicherung allein belegt keine Konfigurationsintegrität.
:::
