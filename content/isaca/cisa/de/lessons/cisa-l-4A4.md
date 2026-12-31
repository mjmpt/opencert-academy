---
id: cisa-l-4A4
exam: cisa
lang: de
title: Schnittstellen von Quelle bis Ziel prüfen
summary: Die Bestellplattform eines Einzelhändlers sendet Verkaufs-, Zahlungs- und Versanddatensätze an mehrere Services.
  Der Kundendienst sieht widersprüchliche Status, doch jeder Systemeigentümer meldet seine Anwendung als gesund.
---
:::brief Arbeitssituation
Die Bestellplattform eines Einzelhändlers sendet Verkaufs-, Zahlungs- und Versanddatensätze an mehrere Services. Der Kundendienst sieht widersprüchliche Status, doch jeder Systemeigentümer meldet seine Anwendung als gesund.
:::

## Eine Schnittstelle ist eine Kontrollgrenze

Systemschnittstellen übertragen Informationen oder Anfragen zwischen Anwendungen, Datenbanken, Geräten, Organisationen und Anbietern. Sie können Stapeldateien, APIs, Nachrichtenwarteschlangen, Datenbankverbindungen oder manuelle Übertragungen sein. Ein Service kann an der Schnittstelle versagen, während beide Endpunkte gesund wirken.

Die Bestellplattform sendet Verkaufs-, Zahlungs- und Versanddaten an mehrere Services. Der Support sieht verschiedene Status. Die Prüfung bildet Informationsfluss ab, bestimmt Eigentümer beider Enden und klärt Validierung, Übertragung, Empfang und Abgleich.

:::brief Bestellung angenommen, Zahlungsstatus fehlt
Der Zahlungsanbieter verarbeitet Transaktion, aber der Rückruf zur Bestellplattform läuft ab. Der Anbieter zeigt Zahlung als abgeschlossen; Bestellung bleibt offen. Die Schnittstelle braucht Ausnahmeweg, der Abweichung erkennt, Zuständige bestimmt und Transaktion abgleicht, bevor eine weitere Zahlung angefordert wird.
:::

## Schnittstelle und Zweck dokumentieren

Für wichtige Schnittstellen erfassen Sie Quelle, Ziel, Eigentümer, Datenfelder, Richtung, Häufigkeit, Methode, Authentifizierung, Fehlerbehandlung und Geschäftszweck. Bestimmen Sie synchrone oder geplante Übertragung und beteiligte Anbieter. Dokumentation muss aktuellen Betrieb statt nur ursprünglichen Entwurf darstellen.

Vergleichen Sie Schnittstelleninventar mit Architekturdiagrammen, Verträgen, Anwendungseinstellungen und Betriebsprotokollen. Suchen Sie undokumentierte Exporte, Supportverbindungen und lokale Skripte. Ein Dateitransfer kann als Umgehung beginnen und ohne formale Verantwortung zum wichtigen Geschäftsweg werden.

Bestimmen Sie maßgebliche Datenfelder. Ein Statuscode kann in zwei Anwendungen Verschiedenes bedeuten. Eine Zuordnungstabelle definiert Übersetzungen und wird bei Änderungen gesteuert. Werden Daten transformiert, dokumentieren Sie Logik und testen Bedeutungserhalt.

## Datenübertragung und Endpunkte schützen

Schnittstellen nutzen genehmigte Identitäten, Zugriff und Übertragungsschutz passend zu Daten und Risiko. Die Quelle sendet nur benötigte Informationen. Das Ziel prüft Absender und Daten. Zugangsdaten und Schlüssel brauchen kontrollierte Speicherung, Rotation und Entzug. Zuständigkeiten zwischen Teams müssen klar sein.

Prüfen Sie, wer Schnittstelle, Ziel, Zuordnung und Zeitplan erstellen oder ändern kann. Ein Entwickler, der Feed umleiten kann, setzt Daten frei oder verändert Geschäftsdatensätze. Änderungen werden genehmigt, getestet und protokolliert. Anbieteränderungen können Kundenschnittstellen betreffen und brauchen Mitteilung sowie Wirkungsprüfung.

Untersuchen Sie Protokolle von Verbindungen, Fehlern, Wiederholungen und administrativen Änderungen. Protokolle müssen Untersuchung unterstützen, ohne unnötige sensible Daten offenzulegen. Verwahrt ein Anbieter Quellprotokolle, klären Sie Anforderung und Aufbewahrungszeitraum.

## Vollständigkeit und Genauigkeit validieren

Schnittstellenkontrollen erkennen fehlende, doppelte, veränderte oder falsch geordnete Datensätze. Techniken sind Kontrollsummen, Anzahlen, Prüfsummen, Bestätigungen, Sequenznummern, Validierungsregeln und Abgleiche. Methode folgt Transaktion und System. Eine Anzahl erkennt Auslassungen, nicht falsche Werte.

Gleichen Sie Quelle und Ziel anhand Kennungen und wichtiger Merkmale ab. Enthält ein Export 500 Aufträge, bestätigen Sie Empfang von 500 und Übereinstimmung wesentlicher Werte. Untersuchen Sie Ablehnungen und Teilladungen. Eine als zugestellt markierte Datei kann ungültige, vom Ziel verworfene Einträge enthalten.

Testen Sie Fehlerbehandlung. Wird ungültige Nachricht abgewiesen, eingereiht, wiederholt oder unbemerkt verworfen? Warteschlange braucht Zuständige und Schwelle. Wiederholung kann Duplikate erzeugen, wenn Ziel bereits verarbeitete Anfragen nicht erkennt. Wo nötig muss das System neue Transaktion von Wiederholung unterscheiden.

| Schnittstellenkontrolle | Behandeltes Risiko | Zu prüfende Nachweise |
| --- | --- | --- |
| Authentifizierung | Unberechtigte Seite sendet oder empfängt Daten | Serviceidentität, Zugriffskonfiguration, Verbindungsprotokolle |
| Validierung | Ungültige oder unvollständige Daten kommen an | Regeln, verworfene Einträge, Testergebnisse |
| Abgleich | Datensätze gehen verloren, werden dupliziert oder verändert | Summen, Kennungen, Ausnahmenbehebung |
| Fehlerwarteschlange | Fehler bleiben unbemerkt | Warteschlangenwerte, Alarme, Zuständigkeit, Tickets |
| Änderungssteuerung | Zuordnung oder Ziel wird unbefugt verändert | Änderungsantrag, Prüfung, Test, Bereitstellung |
| Überwachung | Beeinträchtigung trifft das Geschäft | Servicemessungen, Alarme, Vorfallsakten |

## Verfügbarkeit und Zeitpunkt überwachen

Schnittstellenverfügbarkeit umfasst zeitgerechte Übertragung und Verarbeitung, nicht nur Netzwerkverbindung. Ein Stapellauf nach Geschäftstermin kann funktional nicht verfügbar sein. Definieren Sie Serviceerwartungen, überwachen Verzögerung und Warteschlangenalter und alarmieren Zuständige bei Überschreitung.

Zeitsynchronisation beeinflusst Ereignisfolge und Vorfallsanalyse. Prüfen Sie einheitliche Zeitzonen und Aufzeichnung von Ereignis- sowie Empfangszeitpunkt. Eine verspätete Nachricht ist je nach Geschäftsregel gültig oder veraltet.

Kapazität wird mit Volumen wichtiger. Eine Warteschlange bewältigt vielleicht normalen Betrieb, aber keinen Saisonhöhepunkt. Prüfen Sie Trends, Grenzwerte, Rückstand und Ressourcenplanung. Begrenzt ein Anbieter Durchsatz, muss Vertrag und Überwachung den Organisationsbedarf abbilden.

## Manuelle Schnittstellen bewerten

Manuelle Übertragungen sind ebenfalls Schnittstellen. Beschäftigte exportieren vielleicht Datei, ändern Spalten und laden sie in ein anderes System. Risiken umfassen falsche Auswahl, unbefugte Änderung, unsichere Speicherung und versäumten Upload. Verfahren brauchen Zuständigkeit, Summenprüfung, Nachweissicherung und Schutz temporärer Kopien.

Beobachten Sie manuelle Übertragung und verfolgen Stichprobe. Vergleichen Sie Quellausgabe, Transformation, Zielimport und Abgleich. Bestimmen Sie, ob Personal Daten ohne unabhängige Prüfung ändern kann. Wird Tabelle als Integrationswerkzeug verwendet, identifizieren Sie Eigentümer, Version, Formeln, Zugriff und Änderungssteuerung.

## Zahlungsrückruf praktisch verfolgen

Das Prüfungsteam verfolgt eine Stichprobe durch Bestellplattform, Anbieter, Rückruf und endgültigen Status. Es vergleicht Kennungen, Zeitstempel, Nachrichten, Wiederholungen und Abgleiche. Bei Zeitüberschreitung bleibt Bestellung offen; ein späterer Rückruf wird wegen abweichendem Referenzformat nicht zugeordnet.

Der Auditor bestimmt Zahl betroffener Transaktionen, doppelte Kundenbelastungen und Erkennung durch Beschäftigte. Er prüft Zuordnungsänderung und Test der Korrektur. Feststellung konzentriert sich auf Schnittstellenzuordnung und Ausnahmebehandlung und behauptet nicht, ein Endpunkt sei ausgefallen.

## Schnittstellen-Governance fortlaufend prüfen

Schnittstellen verändern sich mit Geschäftsprozess und Anbietern. Prüfen Sie Neubewertung von Zuordnungen, Zielen, Zugangsdaten, Volumen und Fehlerbedingungen nach wesentlichen Änderungen. Stillgelegte Verbindungen und Kennungen werden entfernt. Beim Ersatz gleichen Sie Daten über Übergangszeit ab, damit Überlappung keine Duplikate oder Auslassungen schafft. Dokumentieren Sie Prüfungen und weisen Lücken einer Serviceverantwortung zu.

## Was dieses Lernziel prüft

Achten Sie auf abgebildete Zuständigkeit, geschützte Übertragung, gesteuerte Konfiguration, Validierung, Abgleich, Fehlerbehandlung und Überwachung. Die stärkste Antwort verfolgt einen Datensatz über die Schnittstelle und prüft, ob Ausnahme bei Zuständigen ankommt.

Für jede Schnittstelle sollen Eigentümer, Zweck, Datenfelder, Frequenz, Fehlermeldungen, Wiederholungsregeln und Kontaktweg bekannt sein. Bei Anbieterwechsel klären Sie, wer Testdaten freigibt, welcher Endpunkt maßgeblich ist und wie Zugriff nach Übergang entfernt wird. Veraltete Verbindungen können Daten in alte Systeme senden oder Fehler unbemerkt lassen. Prüfen Sie Netz- und Anwendungsaufzeichnungen auf aktive, aber nicht dokumentierte Verbindungen.

:::exam-lens Beide Endpunkte und Übergabe prüfen
Wählen Sie die Antwort, die Quell- und Zieldaten validiert, Fehler- und Wiederholungsverhalten prüft und Abgleich bestätigt. Eine erfolgreiche Verbindung beweist keine vollständige und korrekte Ankunft.
:::
