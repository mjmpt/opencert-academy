---
id: cisa-l-4A3
exam: cisa
lang: de
title: Geplante Jobs und automatisierten Produktionsbetrieb steuern
summary: Ein nächtlicher Abrechnungslauf eines Versicherers übersieht gelegentlich eine Partnerdatei. Beschäftigte starten
  den Ablauf manuell erneut, aber niemand kann zeigen, ob doppelte Transaktionen entstanden oder wer den Neustart genehmigte.
---
:::brief Arbeitssituation
Ein nächtlicher Abrechnungslauf eines Versicherers übersieht gelegentlich eine Partnerdatei. Beschäftigte starten den Ablauf manuell erneut, aber niemand kann zeigen, ob doppelte Transaktionen entstanden oder wer den Neustart genehmigte.
:::

## Automatisierte Jobs sind Produktionsprozesse

Geplante Jobs verschieben, transformieren, gleichen ab und berichten Daten ohne einzelne manuelle Auslösung. Automatisierung kann Einheitlichkeit und Umfang erhöhen; ein fehlgeschlagener Job verzögert oder verfälscht aber Geschäftsverarbeitung. Die Organisation kennt Zweck, Abhängigkeiten, Eigentümer und Fehlerbehandlung wichtiger Jobs.

Der Abrechnungslauf verpasst gelegentlich eine Partnerdatei. Beschäftigte starten manuell erneut, können jedoch keine Duplikate ausschließen. Die Prüfung verfolgt Job von Planung über Eingang, Ausführung, Ausgabe und Abgleich bis zur Ausnahmebehandlung. Schedulerstatus „abgeschlossen“ beweist kein korrektes Geschäftsergebnis.

:::brief Neustart verarbeitet gestrige Datei doppelt
Der erste Lauf erreichte Zeitüberschreitung, nachdem ein Teil der Ausgabe geschrieben wurde. Eine Bedienperson startete den Job von vorn. Das System akzeptierte doppelte Datensätze, weil frühere Schritte nicht auf Abschluss geprüft wurden. Gestaltung braucht definierte Neustartpunkte, Transaktionsbehandlung und Abgleich.
:::

## Jobinventar und Zeitplan pflegen

Identifizieren Sie wichtige Jobs, Eigentümer, Zweck, Eingaben, Ausgabe, Abhängigkeiten, Häufigkeit und Kritikalität. Das Inventar umfasst Automatisierung in Anwendungen, Betriebssystemen, Workflowwerkzeugen, Cloudplattformen und Anbieterservices. Versteckte Skripte und von Nutzern gebaute Abläufe fehlen womöglich, wenn Eigentümerschaft unklar ist.

Zeitpläne berücksichtigen Abhängigkeiten und Verarbeitungsfenster. Abrechnung hängt vielleicht von Dateieingang, Datenbank und nachgelagertem Abgleich ab. Kommt eine Partnerdatei verspätet, alarmiert der Scheduler Zuständige oder nutzt genehmigten Ausweichweg. Prüfen Sie Zeitplanung und konkurrierende Jobs, die Ressourcen oder Daten beeinflussen.

Vergleichen Sie Dokumentation und Systemkonfiguration. Suchen Sie deaktivierte, veraltete, doppelte und undokumentiert geänderte Jobs. Bestätigen Sie, dass Eigentümer Zweck und Ausgabe erklären können. Ein Job ohne Eigentümer läuft vielleicht lange nach Prozessänderung weiter.

## Zugriff und Änderungen an Automatisierung steuern

Jobdefinitionen, Skripte, Zeitpläne, Zugangsdaten und Ausgabeziele sind sensible Konfiguration. Beschränken Sie Erstellung, Änderung, Genehmigung und Ausführung in Produktion. Änderungen werden getestet und erfasst. Geteilte Bedienkonten erschweren Zuordnung von Änderung und Neustart.

Trennen Sie Entwicklung und Produktion, soweit möglich. Entwickler dürfen Produktionsjobs nicht stillschweigend zur Vorfalllösung ändern. Notfalländerungen brauchen genehmigten Weg und zeitnahe Nachprüfung. Bestätigen Sie, dass Freigaben genaue bereitgestellte Skript- oder Konfigurationsversion nennen.

Zugangsdaten von Services werden geschützt und auf Jobbedarf begrenzt. Prüfen Sie, wer sie abrufen oder erneuern kann. Läuft ein Job mit umfassender Administratoridentität, bestimmen Sie, ob engere Rechte möglich und Aktivitäten zuordenbar sind.

| Jobkontrolle | Prüfungsfrage | Nachweise |
| --- | --- | --- |
| Zeitplan | Entspricht Zeitpunkt Abhängigkeiten und Geschäftsfenstern? | Schedulerkonfiguration, Laufhistorie, Abhängigkeitskarte |
| Eingabe | Sind erwartete Daten vollständig und gültig? | Eingang, Validierung, Quellensummen |
| Ausführung | Sind Läufe erkennbar und steuerbar? | Jobprotokolle, Bedienidentität, Änderungshistorie |
| Fehler | Werden Probleme erkannt und zugewiesen? | Alarme, Vorfalltickets, Wiederholungsregeln |
| Neustart | Läuft Verarbeitung ohne Duplikate oder Verlust weiter? | Neustartverfahren, Duplikaterkennung, Abgleich |
| Ausgabe | Erreicht Ergebnis richtiges Ziel und wird abgeglichen? | Ausgabedaten, Summen, nachgelagerte Bestätigung |

## Abschluss und Geschäftsergebnis überwachen

Überwachung erfasst Start, Abschluss, Dauer, Status, wichtige Mengen und Ausnahmen. Ein Job kann mit Warnung oder Teilausgabe enden. Schwellen folgen Geschäftsauswirkung. Fehlt Zahlungsdatei, braucht es womöglich sofortige Warnung; ein unwichtiger Bericht kann einen anderen Eskalationsweg haben.

Verantwortliche prüfen Ausnahmen und dokumentieren Behandlung. Prüfen Sie erreichbare Alarmkanäle und Untersuchung wiederholter Fehler. Löschen Bedienpersonen Warnungen zum Abschluss der Warteschlange, muss die Ursache trotzdem untersucht und Datensätze abgeglichen werden.

Gleichen Sie Ausgaben mit Quelle und Folgeaufzeichnungen ab, wenn Integrität wichtig ist. Ein erfolgreicher Programmcode zeigt nur, dass Programm lief. Er belegt weder vollständige Partnerabrechnung noch Übereinstimmung nachgelagerter Summen.

## Sicheren Neustart und Wiederherstellung gestalten

Neustartverfahren definieren Fortsetzungspunkt und Behandlung teilweiser Arbeit. Mögliche Kontrollen sind Transaktionssteuerung, Checkpoints, Duplikaterkennung und Abgleich. Gestaltung passt zu System und Daten. Ein manueller Neustart ohne Nachweis kann doppelte, fehlende oder falsch geordnete Transaktionen erzeugen.

Testen Sie Ausfälle: fehlende Eingabe, voller Speicher, unterbrochene Verbindung, ungültiger Datensatz und Teilabschluss. Prüfen Sie sicheren Stopp, Alarm, klaren Zustand und Fortsetzung. Ein erfolgreicher Normalbetrieb testet Wiederherstellung nicht.

Bei Anbieterlaufjobs klären Sie verfügbare Protokolle und Nachweise. Bestimmen Sie Verantwortung für Neustartgenehmigung, Kundenmitteilung und Abgleich. Für kritische Transaktionen darf eine undurchsichtige Anbieterhandlung nicht ohne Aufsicht ausreichen.

## Abrechnungsfehler praktisch untersuchen

Der Auditor wählt mehrere Fehl- und Neustartnächte. Er vergleicht Eingangstempel, Schedulerprotokolle, Eingabemengen, Ausgabesummen, Bedienhandlungen und Folgeabgleich. Ein Neustart begann nach Teilverarbeitung. Das Team prüft Duplikaterkennung und Genehmigung.

Bewahrt der Ablauf keinen Checkpoint auf, braucht die Organisation kontrollierte Wiederherstellung. Die Prüfung kann Risiko doppelter oder fehlender Abrechnung, genehmigte Neustartkriterien, Alarmverantwortung und End-to-End-Abgleich berichten. Nachprüfung simuliert Fehler und bestätigt unverfälschte Fortsetzung.

## Wiederholte Fehler und Ausnahmen prüfen

Wiederholte Jobfehler zeigen möglicherweise Abhängigkeit, Kapazitätsmangel, schlechte Planung oder schwache Wiederherstellung. Vergleichen Sie Vorfälle über Zeit, erkennen wiederholte Neustarts und prüfen Maßnahmenabschluss. Eine zeitweilige Umgehung kann Verarbeitung ermöglichen, aber Risiko bleibt. Zuständige setzen Frist und beheben Ursache, statt Notfallbehandlung zum Normalweg werden zu lassen.

## Was dieses Lernziel prüft

Achten Sie auf Jobverantwortung, gesteuerte Zeitpläne und Änderungen, vollständige Eingabe, überwachte Ausführung, sicheren Neustart und abgeglichene Ausgabe. Erfolgsstatus überzeugt nicht, wenn Geschäftsergebnis ungeprüft ist.

Bei einem Abrechnungslauf ist die Anzahl verarbeiteter Datensätze ein nützlicher Kontrollpunkt, aber nicht der Geschäftserfolg. Vergleichen Sie Eingangsmenge, akzeptierte und abgewiesene Zeilen, erzeugte Rechnungen und Übertragungsbestätigungen. Ein Job kann mit Status „erfolgreich“ enden, obwohl ein Teil der Konten wegen eines ungültigen Feldes übersprungen wurde. Prüfen Sie, ob der Fehleralarm an eine zuständige Person ging und ob ein kontrollierter Wiederanlauf doppelte Rechnungen verhindert. Ein Wiederholungslauf sollte den betroffenen Bereich erkennen und den bereits bestätigten Teil nicht erneut buchen. Stimmen Sie die Endsumme mit dem nachgelagerten Finanzsystem ab.
:::exam-lens Job von Eingabe bis abgeglichener Ausgabe verfolgen
Wählen Sie die Handlung, die Abhängigkeiten, Berechtigungen, Fehler, Neustarts und Folgeergebnisse prüft. Automatisierung braucht wie ein manueller Prozess operative Zuständigkeit und Nachweise.
:::
