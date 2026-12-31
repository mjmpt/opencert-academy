---
id: cisa-l-1B4
exam: cisa
lang: de
title: Prüfungsanalysen nutzen, ohne der Ausgabe blind zu vertrauen
summary: Ein Prüfungsteam erhält einen umfangreichen Transaktionsexport und sucht doppelte Lieferantenzahlungen sowie ungewöhnliche
  Administratoraktionen. Die Daten stammen aus zwei Systemen mit unterschiedlichen Kennungen.
---
:::brief Arbeitssituation
Ein Prüfungsteam erhält einen umfangreichen Transaktionsexport und sucht doppelte Lieferantenzahlungen sowie ungewöhnliche Administratoraktionen. Die Daten stammen aus zwei Systemen mit unterschiedlichen Kennungen.
:::

## Analysen erweitern, was Auditoren prüfen können

Prüfungsanalysen nutzen Daten, um Muster, Beziehungen, Ausnahmen und Veränderungen zu erkennen, die weitere Prüfungsarbeit leiten können. Ein Skript vergleicht viele Datensätze schneller als eine manuelle Prüfung. Das macht das Ergebnis nicht automatisch verlässlich. Vor einer Nutzung muss der Auditor Quelle, Population, Felder, Umwandlungen und Logik verstehen.

Das Team sucht doppelte Lieferantenzahlungen. Im Finanzsystem stehen Rechnungen unter Lieferantenkennungen, im Beschaffungssystem unter Anbieterkennungen. Stimmen die Kennungen nicht verlässlich überein, kann eine Verknüpfung echte Treffer auslassen oder nicht zusammengehörige Anbieter verbinden. Vor der Suche nach Duplikaten braucht das Team eine verlässliche Zuordnungstabelle, eine definierte Duplikatbedingung und einen Vollständigkeitstest für beide Quellpopulationen.

Analysen können Planung, Kontrolltests, aussagebezogene Verfahren, kontinuierliche Überwachung und Nachverfolgung unterstützen. Sie können Bereiche für vertiefte Arbeit erkennen. Sie beweisen nicht automatisch Betrug, Kontrollversagen oder Geschäftsauswirkung. Ein Ausreißer ist ein Signal für Untersuchung. Der Auditor muss seine Bedeutung bestimmen.

:::brief Zahlungen, die doppelt aussehen
Die Abfrage findet zwei Zahlungen mit gleichem Betrag und Rechnungsdatum. Eine gehört zu einer anderen juristischen Einheit und hat eine andere Rechnungsnummer. Eine andere scheint eine aufgeteilte Zahlung zu sein, die zwei Geschäftsbereiche eingegeben haben. Die Ausgabe ist nützlich, weil sie Aufmerksamkeit lenkt. Vor der Bezeichnung als Duplikat muss der Auditor Quelldatensätze prüfen und Geschäftsablauf verstehen.
:::

## Analyse an einem Prüfungsziel ausrichten

Beginnen Sie mit der Frage. „Ungewöhnliche Aktivität finden“ ist zu breit. „Lieferantenrechnungen mit gleichem Anbieter, gleicher Rechnungsreferenz, Währung und gleichem Betrag erkennen, die im Quartal mehr als einmal bezahlt wurden“ beschreibt ein prüfbares Muster. Der Auditor sollte klären, wie Gutschriften, Stornierungen, Wechselkurse und geteilte Rechnungen die Logik beeinflussen.

Legen Sie bei Administratoraktivitäten fest, welche Handlungen und Konten wichtig sind. Ein Dienstkonto kann Tausende gewöhnliche Änderungen erzeugen. Eine Person nutzt ein Notfallkonto vielleicht nur zweimal. Eine nach Volumen sortierte Abfrage kann Routineautomation hervorheben und ein seltenes Hochrisikoereignis übersehen. Ziel, Bedrohungsszenario und Geschäftsprozess bestimmen, welche Merkmale analysiert werden.

Ein Analyseplan sollte Quellsysteme, Dateneigentümer, Zeitraum, Felder, Extraktionsmethode, Logik, erwartete Ausgabe und Validierungsverfahren nennen. Er sollte auch festlegen, wie Ausnahmen behandelt werden. So wird eine einmalige Abfrage nicht zu einem undurchsichtigen Ergebnis, das niemand reproduzieren kann.

## Quelldaten vor Umwandlung validieren

Prüfen Sie, ob Daten den Umfang vollständig abdecken. Vergleichen Sie Zeilenzahlen, Datumsgrenzen, Datensatzkennungen und Summen mit einer vertrauenswürdigen Quelle oder einem Bericht. Prüfen Sie Extraktionsfilter und Berechtigungen. Klären Sie, ob Datensätze geändert oder gelöscht werden können und ob der Export relevante Historie enthält. Speichert das Quellsystem nur den aktuellen Zustand, trägt es womöglich keinen Test früherer Aktivitäten.

Bewerten Sie Bedeutung und Qualität der Felder. Ein Datumsfeld kann in einem System lokale Zeit und im anderen UTC verwenden. Eine leere Benutzerkennung kann eine automatisierte Aktion, einen fehlenden Wert oder eine fehlerhafte Verknüpfung bedeuten. Nach einer Softwarefreigabe kann sich die Bedeutung eines Statuscodes ändern. Prüfen Sie Datenwörterbücher und bestätigen Sie Deutungen mit sachkundigen Verantwortlichen. Gleichen Sie wichtige Felder mit einzelnen Quelldatensätzen ab.

Dokumentieren Sie Datenaufbereitung. Halten Sie Normalisierung, Deduplizierung, Verknüpfungen, Ausschlüsse, Behandlung leerer Werte, Währungsumrechnung und Zeitzonenanpassungen fest. Bewahren Sie Quelldaten und Umwandlungsschritte. Ändert eine Tabelle Datumsformate oder entfernt führende Nullen einer Kennung, können unterschiedliche Datensätze unbemerkt zusammengefasst werden.

## Analyselogik gestalten und testen

Übersetzen Sie die Prüfungsfrage in ausdrückliche Regeln. Ein Test auf doppelte Zahlungen kann nach normalisiertem Anbieter, Rechnungsnummer, Währung, Betrag und Zahlungsstatus gruppieren. Ein Test auf nahe Duplikate kann einen Ähnlichkeitsschwellenwert für Rechnungsreferenzen verwenden. Ein Fachspezialist sollte die Logik prüfen und bekannte Beispiele testen, bevor sie auf die gesamte Population angewendet wird.

Testen Sie falsch positive und falsch negative Ergebnisse. Eine bekannte legitime Teilzahlung zeigt, ob die Abfrage zu weit ist. Ein bekanntes früheres Duplikat zeigt, ob das Muster erkannt wird. Prüfen Sie Datensätze knapp außerhalb eines Schwellenwerts. Eine Abfrage ohne Ausnahmen kann korrekt sein. Sie kann aber auch falsches Feld, falschen Zeitraum, falsche Verknüpfung oder Filter verwenden.

Bei Analysen mit hoher Auswirkung nutzen Sie eine unabhängige Neuberechnung oder eine zweite Methode. Berechnet das Skript Zahlungssummen, vergleichen Sie eine Stichprobe mit Quellsystemwerten. Hängt eine Verknüpfung von einer Zuordnungstabelle ab, prüfen Sie nicht zugeordnete Datensätze und doppelte Zuordnungen. Erzeugt ein Algorithmus einen Risikowert, untersuchen Sie Merkmale, Gewichtung und Grenzen. Ein ausgefeiltes Dashboard kann fehlerhafte Eingaben verdecken.

| Analyseschritt | Kontrollfrage | Aufzubewahrende Nachweise |
| --- | --- | --- |
| Extraktion | Deckt die Abfrage Zeitraum und Quellen ab? | Abfrage, Parameter, Summen, Quellverantwortliche |
| Aufbereitung | Wurden Datensätze normalisiert oder ausgeschlossen? | Umwandlungsskript und Änderungsprotokoll |
| Analyse | Entspricht die Logik dem Prüfungsziel? | Regeldefinition, Testfälle und Version |
| Validierung | Erzeugten bekannte Datensätze erwartete Ergebnisse? | Nachvollzug, Abgleich und geprüfte Beispiele |
| Untersuchung | Was bedeuten Ausnahmen im Geschäftskontext? | Quelldatensätze, Antwort Verantwortlicher, Erledigung |
| Schlussfolgerung | Welche Population und welches Risiko stützt die Ausgabe? | Einschränkungen und nachweisgestützte Aussage |

## Ergebnisse mit professioneller Skepsis deuten

Eine Ausnahmeliste enthält Hinweise. Untersuchen Sie, ob jedes Element die Testbedingung erfüllt und gegen geltende Kriterien verstößt. Ein gleicher Zahlungsbetrag kann eine wiederkehrende Zahlung sein. Eine ungewöhnliche Administratoraktion kann eine genehmigte Wartung darstellen. Ein normal wirkendes Ereignis kann trotzdem unberechtigt sein, wenn das Konto kompromittiert war.

Gruppieren Sie Ergebnisse nach relevanten Merkmalen wie Geschäftsbereich, Akteur, Zeit, Dienst und Ausnahmetyp. Muster können eine Kontrollschwäche zeigen, die einzelne Einträge nicht erkennen lassen. Eine Aggregation kann aber Ausreißer verdecken. Prüfen Sie Zusammenfassungen und ausgewählte Einzeldatensätze. Verlassen Sie sich nicht nur auf Durchschnittswerte, wenn wenige schwere Ereignisse das Risiko bestimmen.

Berücksichtigen Sie, ob die Analyse die richtige Einheit verwendet. Eine Tagessumme kann doppelte Transaktionen am selben Tag verbergen. Eine Benutzeranzahl kann verschiedene Identitäten zusammenfassen. Eine Lieferantenaggregation kann eine bestimmte Tochtergesellschaft verschleiern. Die Einheit muss zum Kriterium und Risiko passen. Ist das nicht der Fall, verbessern Sie die Analyse oder begrenzen die Aussage.

## Daten schützen und Werkzeugrisiken steuern

Prüfungsdaten können personenbezogene Angaben, Kontokennungen, Finanzwerte oder sensible Systemabläufe enthalten. Nutzen Sie genehmigte Werkzeuge und Repositories. Beschränken Sie Zugriff, vermeiden Sie unnötige Felder und beachten Sie Aufbewahrungsregeln. Ein Cloud-Analysedienst kann einen neuen Anbieter und Datenstandort einführen. Prüfen Sie, ob die Nutzung erlaubt ist und Daten nach Organisationsvorgaben geteilt werden dürfen.

Auch Skripte und Abfragewerkzeuge brauchen Kontrolle. Bewahren Sie die verwendete Version auf, beschränken Sie Änderungen und prüfen Sie wesentliche Anpassungen. Eine vom Prozessverantwortlichen verfasste Abfrage kann nützlich sein, doch der Auditor muss ihre Logik verstehen und validieren. Ein extern heruntergeladenes Skript ist vor Verwendung zu inspizieren. Zugangsdaten sind sicher aufzubewahren und nicht in Code oder Arbeitspapiere einzubetten.

Automatisierung kann Umfang und Konsistenz erhöhen und zugleich einen Fehler vervielfachen. Eine falsche Verknüpfung auf alle Datensätze angewendet erzeugt einen großen, einheitlichen Fehler. Prüfende sollten Logik und Stichproben untersuchen, statt aus Datensatzmenge oder Gestaltung auf Korrektheit zu schließen. Dokumentieren Sie verantwortliche Analyseperson und erfolgte Prüfung.

## Die Zahlungsabfrage praktisch prüfen

Das Team gleicht zuerst Finanzexport und Periodensummen ab und prüft, ob stornierte und rückgängig gemachte Zahlungen enthalten sind. Es validiert die Anbieterzuordnung anhand der Beschaffungsdaten. Die Abfrage gruppiert Rechnungen nach Anbieter, Rechnungsreferenz, Währung, Betrag und Zahlungsstatus. Ähnliche Rechnungsreferenzen werden separat markiert, um wahrscheinliche Eingabefehler zu finden.

Das Team testet die Abfrage anhand bekannter Teilzahlungen und früherer Duplikate. Danach wird jede Ausgabe mit Rechnungsbildern, Genehmigungsaufzeichnungen, Bankbestätigung und Gutschriften geprüft. Ein Eintrag wird als Duplikat bestätigt. Ein weiterer ist eine gültige Rate. Ein dritter bleibt ungeklärt, weil die Anbieterkennung keiner juristischen Einheit zugeordnet ist. Der Auditor berichtet den bestätigten Sachverhalt und die Einschränkung, nicht jede Abfrageausgabe als Feststellung.

Für Administratorereignisse gruppiert eine getrennte Analyse Aktionen nach Konto und Vorgang. Das Team prüft die Systemzeitzone, schließt geplante Dienstaktivität erst nach Validierung des Dienstkontenregisters aus und untersucht privilegierte Aktionen rund um das Freigabefenster. Ungewöhnliches Volumen kann eine Nachprüfung leiten, belegt aber keine Absicht.

## Analyse reproduzierbar halten

Eine andere prüfende Person sollte die Analyse erneut ausführen oder prüfen können. Bewahren Sie Abfrage, Eingabedateien oder Quellenangaben, Felddefinitionen, Parameter, Umwandlungshistorie, Ausgabe, Validierungsarbeit und Behandlung von Ausnahmen auf. Kennzeichnen Sie explorative Analysen als solche, bis Logik und Daten validiert sind. Notieren Sie Version und Extraktionsdatum der Quelldaten.

Ändert die Organisation eine Abfrage nach der Prüfung, bewahren Sie die für die Schlussfolgerung verwendete Version auf. Verändert eine neue Kontrolle oder Systemfreigabe die Datensemantik, bewerten Sie die Gültigkeit der Analyse erneut. Analysen lassen sich wiederverwenden, wenn Population, Definitionen und Risikoannahmen weiterhin gelten.

## Was dieses Lernziel prüft

Ein Szenario kann große Datenmengen zeigen und fragen, wie Analysen Prüfungsarbeit unterstützen sollen. Definieren Sie zuerst Ziel und Population. Validieren Sie Eingaben und Umwandlungslogik. Testen Sie das Verfahren anhand bekannter Fälle. Untersuchen Sie Ausnahmen mit Quelldaten. Begrenzen Sie die Schlussfolgerung auf das, was die Analyse tatsächlich belegt.

:::exam-lens Ausgabe bis zur Validierung als Hinweis behandeln
Bevorzugen Sie eine Antwort, die Quelldaten und Analyselogik validiert und Ausnahmen anschließend mit unabhängigen Nachweisen bestätigt. Eine Abfrage allein beweist weder Fehlverhalten noch eine fehlgeschlagene Kontrolle.
:::
