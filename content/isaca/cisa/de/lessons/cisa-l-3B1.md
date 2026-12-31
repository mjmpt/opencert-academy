---
id: cisa-l-3B1
exam: cisa
lang: de
title: Produktionsbereitschaft eines Systems bestimmen
summary: Eine Regionalbank will einen Ersatzservice für Kredite starten. Funktionstests bestehen, aber Ergebnisse zu Barrierefreiheit,
  Sicherheit, Wiederherstellung und Nutzerabnahme fehlen. Das Startteam will den angekündigten Termin halten.
---
:::brief Arbeitssituation
Eine Regionalbank will einen Ersatzservice für Kredite starten. Funktionstests bestehen, aber Ergebnisse zu Barrierefreiheit, Sicherheit, Wiederherstellung und Nutzerabnahme fehlen. Das Startteam will den angekündigten Termin halten.
:::

## Bereitschaft ist eine nachweisgestützte Entscheidung

Implementierungsbereitschaft fragt, ob System, Kontrollen, Daten und Support für den Produktionseinsatz bereit sind. Funktionstests sind nur ein Teil. Die Organisation definiert Bereitschaftskriterien vor den Tests und entscheidet anhand von Nachweisen, ob sie erfüllt sind.

Beim Kreditsystem fehlen Ergebnisse zu Barrierefreiheit, Sicherheit, Wiederherstellung und Nutzerabnahme. Der Starttermin macht das System nicht bereit. Die Prüfung bestimmt Entscheidungseigentümer, geltende Kriterien, vorhandene Nachweise und Behandlung offener Probleme. Ein Start kann verzögert, eingegrenzt oder mit genehmigter Risikoentscheidung erlaubt werden. Die Entscheidung muss informiert sein.

:::brief Der Testbericht sagt „bestanden“, aber der Wiederherstellungstest fand nicht statt
Das Projektdashboard zeigt grün. Die Wiederherstellungsumgebung war nicht verfügbar, daher markierte das Team den Test als nicht zutreffend. Die Verantwortung für Geschäftskontinuität wurde nicht einbezogen. Der Auditor prüft Kriterium und Umfang, bestimmt, ob Wiederherstellung erforderlich ist, und bewertet alternative Nachweise. Ein fehlender Test ist kein Bestehen.
:::

## Bereitschaftskriterien vor Ergebnissen festlegen

Kriterien spiegeln Geschäftsanforderungen, Kontrollziele, Servicebedarf und Implementierungsrisiken wider. Dazu gehören Funktion, Sicherheit, Leistung, Datenkonvertierung, Barrierefreiheit, Nutzerbereitschaft, Support, Backup, Wiederherstellung, Überwachung und Rücksetzung. Kriterien benennen Verantwortliche, Nachweis und akzeptablen Zustand.

Einige Kriterien sind verpflichtend. Andere erlauben vielleicht genehmigte Ausnahmen. Das Projekt unterscheidet Fehler von akzeptierter Einschränkung. Ein Fehler verletzt eine Anforderung. Bei akzeptiertem Risiko erlaubt eine befugte Person wissentlich eine Exposition. Eine Projektleitung darf nicht jeden fehlgeschlagenen Test für den Zeitplan als akzeptabel einstufen.

Legen Sie Sperrkriterien fest. Ein schwerer ungelöster Autorisierungsfehler verhindert womöglich Start. Ein kleiner optischer Fehler kann nach Bereitstellung verfolgt werden, wenn er keine wesentliche Wirkung hat. Einstufung folgt dokumentiertem Schweregrad und Geschäftsauswirkung, nicht Druck von Beteiligten oder Anbieterwunsch.

## Anforderungen und Risiken testen

Tests lassen sich zu genehmigten Anforderungen und Kontrollzielen zurückverfolgen. Funktionstests prüfen Geschäftsverhalten, Integrationstests Schnittstellen, Sicherheitstests Zugriff, Konfiguration, Eingaben, Protokolle und Schwachstellen. Leistungstests prüfen erwartete und Spitzenlast. Wiederherstellungstests prüfen Rücksicherung und Servicefortsetzung. Nutzerabnahme prüft operative Eignung.

Kein einzelner Testtyp beweist vollständige Bereitschaft. Eine Vorführung übersieht vielleicht Produktionskonfiguration. Ein Sicherheitsscan kann Geschäftslogik verpassen. Nutzerabnahme bestätigt Nutzbarkeit, nicht Datenintegrität. Das Bereitschaftspaket zeigt Abdeckung und Grenzen aller relevanten Risikobereiche.

Testbedingungen müssen wiederholbar und repräsentativ sein. Verwenden Sie genehmigte Umgebungen und Daten. Bestimmen Sie, ob Produktionsdaten persönliche Informationen enthalten und ihre Nutzung genehmigt ist. Bestätigen Sie relevante Integrationen, Rollen und Konfiguration in Testumgebung. Weicht sie von Produktion ab, dokumentieren und bewerten Sie die Auswirkung.

| Bereitschaftsbereich | Zu prüfende Nachweise | Entscheidungsfrage |
| --- | --- | --- |
| Geschäftsfunktion | Anforderungsverfolgung, Testergebnisse, Nutzerabnahme | Arbeiten wichtige Workflows wie genehmigt? |
| Sicherheit und Datenschutz | Bewertung, Zugriffstests, Fehlerbehandlung | Sind wesentliche Expositionen beseitigt oder befugt akzeptiert? |
| Datenkonvertierung | Abgleich, Stichprobe, Ausnahmen | Sind konvertierte Daten ausreichend vollständig und korrekt? |
| Betrieb | Runbooks, Überwachung, Schulung, Zuständigkeit | Kann Personal Service betreiben und unterstützen? |
| Resilienz | Backup, Wiederherstellung, Failover, Ergebnisse | Erholt sich der Service im genehmigten Zeitraum? |
| Freigabesteuerung | Genehmigung, Konfiguration, Rücksetzplan | Ist der vorgesehene Build sicher bereitstellbar? |

## Fehlerbehandlung bewerten

Fehler werden mit Schwere, betroffener Anforderung, Zuständigen, Status, Termin und Nachtestnachweis erfasst. Das Team bestätigt, dass Korrektur das Problem löst, ohne Regression auszulösen. Ein geschlossenes Ticket belegt keine Korrektur. Prüfen Sie erneuten Test und Produktionsversion.

Muster sind wichtig. Viele geringfügige Fehler in einer Komponente können ein umfassenderes Qualitätsproblem zeigen. Wiederholte Zugriffstestfehler weisen womöglich auf ein unvollständiges Rollenmodell hin. Ein Rückstand ist nur akzeptabel, wenn die Organisation Risiko versteht, Arbeit priorisiert und Restrisiko genehmigt.

Ungelöste Schwachstellen brauchen Kontext. Bestimmen Sie betroffene Komponenten, Exposition, Ausnutzbarkeit, kompensierende Maßnahmen und Reaktionspläne. Der Auditor akzeptiert Risiko nicht selbst, prüft aber ausreichende Informationen für die zuständige Stelle und Handeln innerhalb ihrer Befugnis.

## Betriebsbereitschaft bestätigen

Betrieb muss neue Services überwachen, unterstützen und wiederherstellen können. Prüfen Sie Runbooks, Servicedesk-Zuordnung, Alarme, Eskalationskontakte, Kapazitätsgrenzen, Backuppläne und Wartungszuständigkeit. Bestätigen Sie Zugriff und Schulung. Hängt Support von einem Anbieter ab, prüfen Sie Kontakte, Leistungsvereinbarung und Nachweiszugriff.

Auch Geschäftsprozesse brauchen Vorbereitung. Nutzer benötigen vielleicht Schulungen, geänderte Verfahren, Kundenkommunikation und Ausnahmewege. Ein technisch korrektes System kann Fehler auslösen, wenn Beschäftigte neue Abläufe nicht verstehen. Prüfen Sie Nutzerbereitschaft durch realistische Aufgaben und beobachtete Ergebnisse.

## Startentscheidung nachvollziehbar machen

Die Freigabestelle braucht eine knappe Bereitschaftszusammenfassung mit erfüllten Kriterien, fehlgeschlagenen oder unvollständigen Tests, wesentlichen Fehlern, Abhängigkeiten und Gegenmaßnahmen. Die Entscheidung nennt genehmigende Person, Datum, Bedingungen und akzeptierte Risiken. Bei gestaffeltem Start werden Gruppe, Überwachung, Rücksetzschwelle und Stoppbefugnis definiert.

Vergleichen Sie genehmigten Build mit getesteter Version. Wurden Code oder Konfiguration nach Tests geändert, prüfen Sie Regressionstests. Testfreigabe für eine frühere Version gilt nicht automatisch für Release Candidate.

## Bankenstart praktisch prüfen

Das Team verfolgt eine wichtige Kreditzusageanforderung zu Testfällen und Ergebnissen. Funktionstests bestehen, doch ein rollenbasierter Zugriffstest für delegierte Prüfer schlug fehl. Das Ticket ist als behoben markiert, aber der Nachtest nutzt einen anderen Build. Der Auditor verifiziert den Produktionskandidaten, Nachtest und Ausnahmeverfahren.

Das Team prüft außerdem Wiederherstellungs- und Supportnachweise. Fehlen Wiederherstellungstests, entscheiden Führungskräfte, ob ein begrenzter Transaktionsumfang mit Gegenmaßnahmen startet oder Termin verschoben wird. Der Bericht nennt Nachweislücke und Geschäftsauswirkung. Der Auditor trifft die Startentscheidung nicht für das Management.

## Was dieses Lernziel prüft

Achten Sie auf vorab definierte Kriterien, Abdeckung von Geschäft und Kontrollrisiken, verlässliche Tests, erneute Fehlerprüfung, Betriebsbereitschaft und befugte Entscheidung. Die stärkste Antwort unterscheidet unvollständigen Test von bestandenem Test und verifiziert den Release-Build.



**Abhängigkeiten und Einschränkungen in der Freigabe behandeln.**

Ein System kann die eigenen Tests bestehen und dennoch von einer ungeprüften externen Funktion abhängen. Erstellen Sie eine Übersicht über Identität, Datenübertragung, Zahlungsdienst, Support und Wiederherstellung. Prüfen Sie, ob jede Abhängigkeit vor Start erreichbar und vertraglich abgedeckt ist. Bei Anbieterbelegen klären Sie Zeitraum, System und ausgeschlossene Kontrollen. Eine allgemeine Zusicherung darf nicht als Nachweis für eine konkrete Konfiguration gelten.

Bedingte Freigaben müssen eine befugte Person, Ablauf, Überwachung und Stoppkriterium nennen. Ein Pilot kann den Umfang begrenzen, aber nur, wenn betroffene Kunden, Transaktionen und Supportwege klar sind. Prüfen Sie, wer bei gehäuften Fehlern den Start stoppt und wie Daten sicher zurückgeführt werden. Ohne diese Entscheidungen ist „begrenzte Freigabe“ keine wirksame Risikobehandlung.
:::exam-lens Bereitschaft am Release Candidate prüfen
Wählen Sie die Handlung, die Kriterien und Nachweise der tatsächlichen Version prüft, offene Fehler und Abhängigkeiten bewertet und eine befugte Startentscheidung bestätigt. Zeitplan und Dashboardfarbe belegen keine Bereitschaft.
:::
