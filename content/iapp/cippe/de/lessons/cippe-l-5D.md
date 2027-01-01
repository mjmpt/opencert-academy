---
id: cippe-l-5D
exam: cippe
lang: de
title: "Cloud Computing und Auftragsverarbeiterketten"
summary: "Erklärt die Rollen von Verantwortlichem und Auftragsverarbeiter bei Cloud-Diensten, den Vertrag nach Artikel 28 und die Regeln für Unterauftragsverarbeiter, Sicherheits- und Meldepflichten nach Artikel 32, internationale Übermittlungen von Cloud-Daten und die Abbildung der Datenflüsse eines Anbieters."
review:
  expert: { by: "Hermes German technical review AI", date: "2027-01-01" }
  second: { by: "Hermes German editorial review AI", date: "2027-01-01" }
status: published
---

:::brief Elmsworth Health: Cloud-Migration

Elmsworth Health betreibt drei Krankenhäuser und verlagert sein Terminsystem zu einem Software-as-a-Service-Anbieter. Der Anbieter speichert die Daten in einem Mitgliedstaat, aber seine Muttergesellschaft in den Vereinigten Staaten leistet technischen Support und kann remote auf Produktivsysteme zugreifen. Der Anbieter nutzt drei Unterauftragsverarbeiter für Sicherungen, Nachrichten und Analyse. Die Beschaffung hat ein ISO 27001-Zertifikat und einen Standardvertrag, der Unterauftragsverarbeiter ohne Mitteilung erlaubt. Der Datenschutzbeauftragte fragt, wer der Verantwortliche ist, welche Bedingungen nach Artikel 28 fehlen und wie der Supportzugriff abgedeckt ist.

:::

## Rollen in einem Cloud-Dienst

Artikel 4 Nummer 7 definiert den Verantwortlichen als die Stelle, die allein oder gemeinsam mit anderen über die Zwecke und Mittel der Verarbeitung entscheidet. Artikel 4 Nummer 8 definiert den Auftragsverarbeiter als die Stelle, die personenbezogene Daten im Auftrag des Verantwortlichen verarbeitet. In einer Cloud-Vereinbarung sind die Bezeichnungen im Vertrag ein Ausgangspunkt, nicht die Antwort. Die Leitlinien 07/2020 des EDSA, die die Begriffe Verantwortlicher und Auftragsverarbeiter nach der DSGVO erklären, verlangen den Blick auf die tatsächlichen Entscheidungen: Wer bestimmt, warum die Daten verarbeitet werden, und wer bestimmt, wie.

Ein Anbieter hat oft mehr als eine Rolle. Er ist Auftragsverarbeiter für die Kundeninhalte, die er nach Weisung hostet. Er ist Verantwortlicher für seine eigenen Konto-, Abrechnungs-, Betrugspräventions- und Dienst-Telemetriedaten. Er kann gemeinsam Verantwortlicher mit dem Kunden für eine Funktion sein, bei der beide Zweck und Mittel bestimmen. Nach Artikel 28 Absatz 10 wird ein Auftragsverarbeiter, der über Weisungen hinausgeht und Zwecke und Mittel für eine Verarbeitungstätigkeit bestimmt, für diese Tätigkeit Verantwortlicher.

Cloud-Dienstmodelle ändern die technische Aufteilung, nicht die rechtliche Prüfung. Bei Infrastructure as a Service steuert der Kunde meist das Betriebssystem und die Anwendung. Bei Software as a Service steuert der Anbieter mehr vom Stack. Schreiben Sie in jedem Modell die Rolle für jeden Datensatz und jeden Zweck auf, weil ein Vertrag mehrere Verarbeitungstätigkeiten mit unterschiedlichen Rollen abdecken kann.

## Was Artikel 28 im Vertrag verlangt

Artikel 28 Absatz 1 verlangt, dass der Verantwortliche nur Auftragsverarbeiter einsetzt, die ausreichende Garantien für angemessene technische und organisatorische Maßnahmen bieten. Artikel 28 Absatz 3 verlangt einen schriftlichen Vertrag, auch in elektronischer Form, der Gegenstand und Dauer, Art und Zweck der Verarbeitung, die Art der personenbezogenen Daten und die Kategorien betroffener Personen sowie die Pflichten und Rechte des Verantwortlichen festlegt.

Derselbe Absatz listet die Bedingungen, die dem Vertrag Inhalt geben. Der Auftragsverarbeiter darf nur nach dokumentierten Weisungen des Verantwortlichen verarbeiten, einschließlich bei Übermittlungen in Drittländer. Er muss die Vertraulichkeit für autorisierte Personen gewährleisten. Er muss alle Maßnahmen nach Artikel 32 ergreifen. Er muss die Regeln für die Einschaltung eines weiteren Auftragsverarbeiters beachten. Er muss den Verantwortlichen bei der Beantwortung von Rechten betroffener Personen unterstützen. Er muss bei den Pflichten aus den Artikeln 32 bis 36 helfen, also Sicherheit, Datenschutzverletzungsmeldung, Folgenabschätzungen und vorherige Konsultation. Am Ende des Dienstes muss er die Daten nach Wahl des Verantwortlichen löschen oder zurückgeben und vorhandene Kopien löschen, es sei denn, Recht verlangt die Speicherung. Er muss die Informationen bereitstellen, die zum Nachweis der Einhaltung nötig sind, und Audits und Inspektionen ermöglichen. Er muss dem Verantwortlichen außerdem unverzüglich mitteilen, wenn eine Weisung gegen die DSGVO zu verstoßen scheint.

Artikel 28 Absätze 6 bis 8 erlauben dem Vertrag die Nutzung von Standardvertragsklauseln, die von der Kommission oder einer Aufsichtsbehörde angenommen wurden. Diese Klauseln sind eine Vorlage für die Pflichten nach Artikel 28, kein Ersatz für die Prüfung, wie der Dienst tatsächlich funktioniert.

## Unterauftragsverarbeiter und die Haftungskette

Artikel 28 Absatz 2 verbietet es einem Auftragsverarbeiter, einen weiteren Auftragsverarbeiter ohne vorherige besondere oder allgemeine schriftliche Genehmigung des Verantwortlichen einzubeziehen. Ist die Genehmigung allgemein, muss der Auftragsverarbeiter den Verantwortlichen über beabsichtigte Änderungen informieren, die einen Unterauftragsverarbeiter hinzufügen oder ersetzen, und ihm die Gelegenheit zum Widerspruch geben. Artikel 28 Absatz 4 verlangt, dass dieselben Datenschutzpflichten vertraglich auf den Unterauftragsverarbeiter übertragen werden. Er hält auch den ursprünglichen Auftragsverarbeiter gegenüber dem Verantwortlichen für die Erfüllung durch den Unterauftragsverarbeiter voll haftbar.

Diese Haftungsregel ist der Grund, warum eine Liste der Unterauftragsverarbeiter ein lebendes Dokument ist. Ein Anbieter, der Analyse- oder Support-Unterauftragsverarbeiter ohne Mitteilung hinzufügt, kann das Risikoprofil des Dienstes, die Orte des Datenzugriffs und die Übermittlungsanalyse ändern. Gute Praxis ist, eine aktuelle Liste, eine Ankündigungsfrist für Änderungen, ein Widerspruchs- und Ausstiegsrecht und eine Weitergabeklausel zu verlangen, die die Bedingungen nach Artikel 28 abbildet. Ist ein Unterauftragsverarbeiter in einem Drittland, braucht auch er einen Übermittlungsmechanismus, und der Verantwortliche sollte ihn sehen.

## Sicherheit und Behandlung von Datenschutzverletzungen

Artikel 32 gilt für Verantwortliche und Auftragsverarbeiter. Das Sicherheitsniveau hängt vom Stand der Technik, den Kosten der Maßnahmen, der Art und dem Umfang der Verarbeitung, ihrem Kontext und ihren Zwecken sowie dem Risiko für betroffene Personen ab. Beide Parteien müssen angemessene technische und organisatorische Maßnahmen umsetzen, um dieses Niveau zu erreichen. Der Artikel nennt Pseudonymisierung und Verschlüsselung, die Fähigkeit, dauerhafte Vertraulichkeit, Integrität, Verfügbarkeit und Belastbarkeit zu gewährleisten, die Fähigkeit, den Zugriff nach einem Vorfall wiederherzustellen, und ein Verfahren zur regelmäßigen Prüfung und Bewertung der Maßnahmen.

Der EDSA-Leitfaden für kleine Unternehmen ergänzt, dass Verantwortliche und Auftragsverarbeiter die Maßnahmen an den Kontext anpassen müssen. Ein Sicherungsanbieter für ein Krankenhaus braucht andere Kontrollen als ein Newsletter-Werkzeug. Der Vertrag sollte festlegen, wer was tut: Zugriffskontrolle, Protokollierung, Schwachstellenmanagement, Schlüsselverwaltung, Wiederherstellung von Sicherungen und Vorfallkommunikation.

Artikel 33 Absatz 2 gibt dem Auftragsverarbeiter eine besondere Pflicht: Sobald er von einer Verletzung des Schutzes personenbezogener Daten erfährt, muss er den Verantwortlichen unverzüglich informieren. Der Verantwortliche entscheidet dann, ob er die Aufsichtsbehörde benachrichtigt, innerhalb von 72 Stunden, soweit möglich und es sei denn, die Verletzung führt wahrscheinlich nicht zu einem Risiko, und ob er betroffene Personen nach Artikel 34 informiert. Der Vertrag sollte den Meldekanal, den Inhalt der Meldung und die Unterstützung des Auftragsverarbeiters festlegen.

## Übermittlungen in einer Cloud-Vereinbarung

Kapitel V der DSGVO gilt für jede Übermittlung personenbezogener Daten, die verarbeitet werden, an ein Drittland oder eine internationale Organisation. Eine Übermittlung ist nicht nur eine ins Ausland gesendete Kopie einer Datenbank. Fernzugriff aus einem Drittland auf in der EU gespeicherte Daten kann eine Übermittlung sein, das ist die Frage, die der EDSA in seinen Leitlinien 05/2021 zum Zusammenspiel von Artikel 3 und Kapitel V behandelt.

Die Übermittlungswerkzeuge sind geschichtet. Artikel 45 erlaubt eine Übermittlung, wenn die Kommission entschieden hat, dass ein Drittland, ein Gebiet oder ein Sektor ein angemessenes Schutzniveau gewährleistet. Artikel 46 erlaubt eine Übermittlung mit geeigneten Garantien und durchsetzbaren Rechten und Rechtsbehelfen betroffener Personen, einschließlich Standarddatenschutzklauseln und verbindlicher interner Datenschutzvorschriften. Die Ausnahmen nach Artikel 49 gelten für bestimmte Situationen und sind nicht für wiederkehrende Routineübermittlungen gedacht. Der EDSA-Leitfaden für kleine Unternehmen beschreibt die drei Wege als Übermittlungen auf Grundlage eines Angemessenheitsbeschlusses, geeigneter Garantien oder Ausnahmen.

Für Cloud-Dienste muss die Analyse Speicherorte, Supportzugriff, Unterauftragsverarbeiter und Weiterübermittlungen abdecken. Hängen die Garantien vom Recht des Ziellandes ab, verlangen die Empfehlungen 01/2020 des EDSA zu Maßnahmen, die Übermittlungswerkzeuge ergänzen, eine Bewertung des Drittlandsrechts und bei Bedarf ergänzende Maßnahmen. Starke Verschlüsselung mit Schlüsseln in der EU kann Teil dieser Analyse sein; sie ist keine pauschale Antwort für Daten, die während der Verarbeitung lesbar sein müssen.

## Die Bedingungen des Anbieters lesen

Die Tabelle listet die Bedingungen, die in einer Cloud-Vereinbarung zu prüfen sind, und die Warnsignale, die eine Nachfrage erfordern.

| Bedingung | Zu prüfen | Warnsignal |
|---|---|---|
| Rolle | Welche Partei entscheidet über Zweck und Mittel für jeden Datensatz | Vertrag nennt den Anbieter für alles Auftragsverarbeiter |
| Unterauftragsverarbeiter | Aktuelle Liste, Änderungsmitteilung, Widerspruchsrecht, Weitergabe | Allgemeine Erlaubnis ohne Mitteilung und ohne Liste |
| Standort | Speicherung, Sicherungen, Supportzugriff und Länder des Fernzugriffs | Region nur für den Primärspeicher genannt |
| Sicherheit | Maßnahmen nach Artikel 32, Tests, Schlüsselverwaltung, Protokollierung | Nur Zertifikat, keine Beschreibung der Kontrollen |
| Datenschutzverletzung | Meldung an den Verantwortlichen unverzüglich, Inhalt, Zusammenarbeit | Meldung innerhalb einer langen festen Frist oder erst nach Bewertung |
| Löschung | Rückgabe oder Löschung am Ende, Sicherungen und Kopien | Daten für Anbieteranalyse aufbewahrt |
| Audit | Informationen, Audits und Inspektionen, Berichte | Kein Auditrecht über ein öffentliches Zertifikat hinaus |
| Übermittlungen | Mechanismus für jeden Drittlandzugriff, Bedingungen für Weiterübermittlung | Standardklauseln unterschrieben, aber keine Übermittlungsprüfung |

## Die Datenflüsse von Elmsworth Health abbilden

1. Listen Sie jeden Datensatz im Dienst auf: Patientenakten, Terminverlauf, Supporttickets, Protokolle, Sicherungen und Abrechnungskontakte. Nennen Sie den Zweck für jeden.
2. Ordnen Sie die Rolle für jeden Zweck zu. Elmsworth Health ist Verantwortlicher für Patientenakten; der Anbieter ist Auftragsverarbeiter für das Hosting und Verantwortlicher für seine eigene Abrechnung und Dienst-Telemetrie.
3. Listen Sie die Unterauftragsverarbeiter, ihre Funktionen und ihre Länder auf. Prüfen Sie, dass der Vertrag sie genehmigt und Änderungen mitgeteilt werden.
4. Vergleichen Sie den Vertrag mit Artikel 28 Absatz 3. Ergänzen Sie jede fehlende Bedingung zu Weisungen, Vertraulichkeit, Sicherheit, Rechteunterstützung, Unterstützung bei Datenschutzverletzungen, Löschung, Audit oder Übermittlung.
5. Prüfen Sie den Übermittlungsmechanismus für Speicherung, Sicherungen, Supportzugriff und jeden Unterauftragsverarbeiter. Dokumentieren Sie die Bewertung und jede ergänzende Maßnahme.
6. Prüfen Sie Sicherheits- und Meldebedingungen gegen Artikel 32 und Artikel 33 Absatz 2. Bestätigen Sie, wer überwacht, wer meldet und wie schnell.
7. Planen Sie den Ausstieg: Rückgabeformat, Löschung von Primär- und Sicherungskopien, Übergangsunterstützung und Nachweis der Löschung.
8. Setzen Sie Prüfauslöser: neuer Unterauftragsverarbeiter, neues Land, neue Datenkategorie, neue Funktion, die die Rolle ändert.

## Rolle, Vertrag und Übermittlung sind getrennte Prüfungen

:::predict Ein Cloud-Anbieter nutzt einen Unterauftragsverarbeiter in einem Drittland, und der Unterauftragsverarbeiter verliert ein Sicherungsband. Der Anbieter teilt dem Krankenhaus mit, der Unterauftragsverarbeiter hafte und das Krankenhaus solle ihn direkt in Anspruch nehmen. Ist das richtig?

Nein. Artikel 28 Absatz 4 verlangt, dass der Anbieter dem Unterauftragsverarbeiter dieselben Pflichten auferlegt, und er hält den Anbieter gegenüber dem Verantwortlichen für die Erfüllung durch den Unterauftragsverarbeiter voll haftbar. Das Krankenhaus kann sich an den Anbieter wenden. Das Krankenhaus hat weiterhin eigene Pflichten: Es brauchte einen rechtmäßigen Übermittlungsmechanismus für den Drittlandzugriff, und es hätte den Unterauftragsverarbeiter genehmigen oder eine ordnungsgemäße Mitteilung über die Änderung erhalten müssen.

:::

:::warning Ein Zertifikat schließt die Akte nicht

Ein ISO 27001-Zertifikat oder die Aussage eines Anbieters, DSGVO-konform zu sein, ist Nachweis eines Managementsystems oder einer Position, nicht Beweis, dass diese Verarbeitung rechtmäßig ist. Der Verantwortliche braucht weiterhin einen Vertrag nach Artikel 28 mit den geforderten Bedingungen, eine Rollenbewertung für jeden Datensatz, eine Übermittlungsanalyse für jeden Drittlandzugriff und einen Nachweis der Sicherheitsmaßnahmen. Legen Sie das Zertifikat als einen Input in die Akte und beantworten Sie die Fragen nach Artikel 28 gesondert.

:::

:::exam-lens Rolle, Vertrag und Übermittlung trennen

Dieses Lernziel verlangt, drei Prüfungen zu trennen. Rolle: Wer entscheidet über Zweck und Mittel für diesen Datensatz, und kann ein Auftragsverarbeiter durch Überschreiten der Weisungen Verantwortlicher werden? Vertrag: Enthält die schriftliche Vereinbarung nach Artikel 28 Absatz 3 die zwingenden Bedingungen, und wie werden Unterauftragsverarbeiter genehmigt, mitgeteilt und gebunden? Übermittlung: Hat jede Drittlandspeicherung oder jeder Drittlandzugriff einen Weg nach Artikel 45, 46 oder 49, und deckt der Vertrag ihn ab? Häufige Verwechslungen sind, die Vertragsbezeichnung als entscheidend zu behandeln, anzunehmen, ein Fehler des Unterauftragsverarbeiters beende die Haftung des Anbieters, ein Zertifikat als Einhaltung zu behandeln und den Remote-Supportzugriff aus einem Drittland zu ignorieren. In einem Szenario bilden Sie zuerst den Datenfluss ab und wenden dann jede Prüfung auf das Glied an, das sie regelt.

:::
