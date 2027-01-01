---
id: cippe-l-5Cb
exam: cippe
lang: de
title: "Online-Verhaltenswerbung und Ad-Tech"
summary: "Erklärt, wie Artikel 5 Absatz 3 der ePrivacy-Richtlinie, die EDSA-Leitlinien zum technischen Anwendungsbereich und zum Social-Media-Targeting sowie die DSGVO-Regeln zum Profiling auf Cookies, SDKs und programmatische Werbung wirken, und wo die Einwilligungskette bricht."
review:
  expert: { by: "Hermes German technical review AI", date: "2027-01-01" }
  second: { by: "Hermes German editorial review AI", date: "2027-01-01" }
status: published
---

:::brief Wren News: Audit der programmatischen Werbung

Wren News betreibt eine kostenlose Nachrichtenwebsite, die durch Werbung finanziert wird. Das Einwilligungsbanner sagt, dass weiteres Surfen bedeutet, dass der Besucher Cookies zustimmt, und das Ad-Operations-Team betreibt einen Stapel von Tags: eine Consent-Management-Plattform, eine Supply-Side-Plattform, drei Analyse-Pixel und ein Software Development Kit in der mobilen App. Die Vertriebsleiterin möchte eine Liste jedes Unternehmens, das Besucherdaten erhält. Ein Kunden-Audit stellt fest, dass eine Gebotsanfrage mit einer Cookie-Kennung die Seite verlässt, bevor der Besucher das Banner berührt, und dass zwei Empfänger in der Anbieterliste fehlen. Die Datenschutzverantwortliche behandelt den Befund als Problem der Einwilligungskette, nicht als Konfigurationsproblem der Tags.

:::

## Wo Artikel 5 Absatz 3 beginnt

Artikel 5 Absatz 3 der ePrivacy-Richtlinie ist der Einstiegspunkt für Cookies und ähnliche Technologien. Mitgliedstaaten müssen sicherstellen, dass das Speichern von Informationen auf oder der Zugriff auf Informationen in der Endeinrichtung von Teilnehmern und Nutzern nur erlaubt ist, wenn die Person klare und umfassende Informationen über die Zwecke erhalten und das Recht auf Ablehnung angeboten bekommen hat. Die Regel hat auch eine enge Ausnahme für Speicherung oder Zugriff, die allein der Durchführung der Übertragung einer Kommunikation dient oder für einen vom Nutzer ausdrücklich angeforderten Dienst der Informationsgesellschaft unbedingt erforderlich ist.

Die Regel betrifft das Gerät, nicht nur personenbezogene Daten. Die Leitlinien 2/2023 des EDSA zum technischen Anwendungsbereich von Artikel 5 Absatz 3 bestätigen, dass die Vorschrift über HTTP-Cookies hinausgeht. Lokaler Speicher, Tracking-Pixel, Software Development Kits, Gerätekennungen und andere Mittel zum Lesen oder Schreiben von Informationen auf einem Telefon, Laptop oder verbundenen Gerät können alle darunter fallen. Das zählt für ein Ad-Tech-Audit: Ein Team, das nur Browser-Cookies inventarisiert, übersieht das App-SDK und den serverseitigen Pixel.

Wo die Informationen personenbezogene Daten sind, gilt die DSGVO zusätzlich. Die Einwilligung für nicht wesentliche Speicherung oder Zugriff muss Artikel 4 Absatz 11 und Artikel 7 erfüllen: freiwillig, für den konkreten Fall, in Kenntnis der Sachlage und unmissverständlich, durch eine klare bestätigende Handlung nachgewiesen, belegbar und ebenso leicht zu widerrufen wie zu erteilen. Das Banner ist die Schnittstelle, nicht die Rechtsgrundlage.

## Vom Banner zur Gebotsanfrage: die Einwilligungskette

Programmatische Werbung bewegt Daten durch eine Kette von Akteuren. Ein Herausgeber verkauft Platz auf seiner Seite. Eine Consent-Management-Plattform zeichnet die Auswahl des Besuchers auf. Eine Supply-Side-Plattform bündelt die Gelegenheit und sendet eine Gebotsanfrage an eine Ad Exchange. Demand-Side-Plattformen bieten im Namen von Werbetreibenden, oft mit Zielgruppensegmenten von Datenmanagementplattformen. Messanbieter zählen Impressionen und Conversions. Jedes Glied kann Informationen auf dem Gerät speichern oder lesen, und jeder Empfänger, der personenbezogene Daten verarbeitet, braucht eine Rechtsgrundlage und eine transparente Beschreibung.

Die Kette bricht an vorhersehbaren Stellen. Das Banner fragt Einwilligung für die eigenen Cookies des Herausgebers, aber die Gebotsanfrage geht an ein Dutzend Anbieter, die der Besucher nie gesehen hat. Ein Tag feuert, bevor die Consent-Plattform ein Signal zurückgibt. Ein Anbieter erscheint im Gebotsstrom, aber nicht in der Anbieterliste im Banner. Ein Widerruf aktualisiert das Cookie des Herausgebers, aber nicht die Kennungen, die bereits mit Partnern geteilt wurden. Das App-SDK verfolgt die Werbekennung, während das Website-Banner die einzige Einwilligungsoberfläche ist. Ein neuer Unteranbieter wird dem Stapel hinzugefügt ohne neue Information. Jeder dieser Fälle macht aus einer gültigen ersten Schicht eine ungültige Kette.

## Die Einwilligung muss den Umfang der Weitergabe nennen

Die Einwilligung ist spezifisch. Sie muss die Zwecke, die Datenkategorien und die Empfänger oder Empfängerkategorien umfassen, denen die Person zustimmt. Eine vage Zeile über Partner ist schwach, wenn die Daten an Hunderte Unternehmen für Profiling, Messung und websiteübergreifendes Tracking fließen. Artikel 7 Absatz 1 ergänzt eine Nachweispflicht: Der Verantwortliche muss zeigen können, dass die Person eingewilligt hat. Ein brauchbarer Nachweis enthält die Bannerversion, die angezeigten Zwecke und Anbieter, den Zeitstempel, die Sprache, das Gerät und die getroffene Auswahl.

Der Widerruf gehört zur selben Pflicht. Artikel 7 Absatz 3 verlangt, dass der Widerruf so einfach ist wie die Erteilung, und die Person muss vor der Einwilligung über dieses Recht informiert werden. Für Ad-Tech muss der Widerruf mitwandern. Wenn ein Besucher am Dienstag widerruft, sollte das Einwilligungssignal, das am Mittwoch an jeden Anbieter gesendet wird, diese Wahl widerspiegeln, und der Herausgeber sollte zeigen können, welche Anbieter die Aktualisierung erhalten haben.

## Social-Media-Targeting

Soziale Medien fügen eine zweite Rollenschicht hinzu. Ein Werbetreibender, der eine Kundenliste hochlädt, um eine Custom Audience zu bilden, ist Verantwortlicher für diese Liste und für die gewählten Targeting-Kriterien. Die Plattform ist Verantwortlicher für ihr eigenes Werbesystem, und nach der Analyse der Leitlinien 8/2020 des EDSA zum Targeting von Nutzern sozialer Medien können Plattform und Targeter für den Targeting-Vorgang gemeinsam Verantwortliche sein. Gemeinsame Verantwortlichkeit bringt eine Vereinbarung nach Artikel 26 und Transparenz darüber mit sich, wer was tut.

Das Hashen von E-Mail-Adressen vor dem Hochladen ändert den rechtlichen Status der Liste nicht. Ein Hash ist Pseudonymisierung nach Artikel 4 Absatz 5, solange der Werbetreibende die Originaladressen behält und die Plattform den Hash einem Konto zuordnen kann. Der Werbetreibende braucht weiterhin eine Rechtsgrundlage für den Upload, muss Kunden nach Artikel 13 oder 14 informieren und prüfen, dass die Zielgruppenkriterien keine besonderen Kategorien von Daten herausgreifen. Eine Lookalike Audience aus Kunden, die ein Gesundheitsprodukt gekauft haben, kann die Reichweite gesundheitsbezogenen Targetings über die Personen hinaus ausdehnen, die dafür eingewilligt haben.

## Profiling und Artikel 22

Profiling nach Artikel 4 Absatz 4 ist automatisierte Verarbeitung, die persönliche Aspekte einer Person bewertet, etwa Interessen, Verhalten, Standort oder Vorlieben. Ad-Targeting ist normalerweise Profiling. Artikel 22 ist enger: Er schützt eine Person vor einer Entscheidung, die ausschließlich auf automatisierter Verarbeitung beruht, einschließlich Profiling, und die rechtliche Wirkung oder ähnlich erhebliche Folgen für sie hat. Das Bilden eines Zielgruppensegments ist für sich genommen keine Entscheidung nach Artikel 22. Die EDSA-Leitlinien zu automatisierter Entscheidungsfindung und Profiling untersuchen diese Grenze.

Die Grenze zählt, wenn das System beginnt, etwas für die Person zu entscheiden, statt sie zu beschreiben. Eine automatisierte Entscheidung, die einen Preis festsetzt, ein Angebot ablehnt, den Zugang sperrt oder jemanden so einordnet, dass es einen Dienst bestimmt, kann die Schwelle überschreiten. Artikel 22 Absatz 2 erlaubt die Entscheidung dann nur, wenn sie für einen Vertrag erforderlich, gesetzlich erlaubt oder auf ausdrückliche Einwilligung gestützt ist. Artikel 22 Absatz 3 verlangt Garantien, einschließlich menschlichen Eingreifens, der Möglichkeit, seinen Standpunkt darzulegen, und eines Wegs, das Ergebnis anzufechten. Artikel 22 Absatz 4 beschränkt Entscheidungen auf Grundlage besonderer Kategorien von Daten.

## Kontrollpunkte in der Einwilligungskette

Die Tabelle übersetzt die Kette in Prüfpunkte für das Audit. Nutzen Sie sie, wenn ein Kunde fragt, wo die Einwilligung den Datenfluss deckt.

| Glied | Frage | Typisches Versagen | Kontrolle |
|---|---|---|---|
| Tag-Inventar | Was liest oder schreibt auf dem Gerät? | Nur Cookies aufgeführt | Pixel, SDKs, lokalen Speicher und Kennungen erfassen |
| Erste Schicht | Sind die Informationen klar und die Ablehnung einfach? | Annehmen dominiert, Ablehnen versteckt | Gleichwertige Steuerelemente für Annehmen und Ablehnen, klare Sprache |
| Anbieterliste | Entspricht sie den tatsächlichen Empfängern? | Unbekannte Bieter erhalten Daten | Liste aktualisieren, nicht gelistete Tags sperren, Verträge prüfen |
| Einwilligungssignal | Warten Tags auf eine gültige Auswahl? | Tag feuert beim Seitenladen | Tag-Manager-Sperre, Tests vor der Einwilligung |
| Nachweis | Können Sie die Auswahl belegen? | Keine Version oder kein Zeitstempel | Einwilligungsprotokoll mit Umfang und Bannerversion |
| Widerruf | Erreicht er jeden Partner? | Nur Herausgeber-Cookie gelöscht | Signal weiterleiten, Sperrliste, testen |
| Social-Upload | Sind Grundlage und Information vorhanden? | Gehashte Liste als anonym behandelt | Grundlage, Information, Rollenanalyse, Kriterienprüfung |

## Audit-Ablauf für Wren News

1. Inventarisieren Sie jedes Tag, jeden Pixel, jedes SDK und jeden Speicherschlüssel auf der Website und in der App. Klassifizieren Sie jedes als unbedingt erforderlich oder nicht wesentlich und halten Sie fest, wer die Daten erhält.
2. Testen Sie die erste Schicht in einem sauberen Browser. Bestätigen Sie, dass kein nicht wesentliches Tag vor einer Auswahl feuert, einschließlich Tags, die über das App-SDK geladen werden.
3. Lesen Sie das Banner wie ein Besucher. Prüfen Sie, ob die Informationen zu Zwecken klar sind, ob die Ablehnung so einfach ist wie die Zustimmung und ob eine Formulierung Einwilligung durch Scrollen nahelegt.
4. Vergleichen Sie die Anbieterliste in der Consent-Plattform mit den Empfängern in Gebotsanfragen und Serverprotokollen. Fügen Sie fehlende Empfänger hinzu oder sperren Sie deren Tags.
5. Prüfen Sie die Einwilligungsnachweise. Bestätigen Sie, dass Zwecke, Anbieter, Version und Zeitstempel gespeichert sind und dass der Nachweis mit dem stromabwärts gesendeten Signal verknüpft werden kann.
6. Testen Sie den Widerruf. Widerrufen Sie die Einwilligung, prüfen Sie dann, dass sich das Signal für jeden Anbieter ändert und dass ein späterer Besuch das Tracking nicht standardmäßig wiederherstellt.
7. Prüfen Sie Rollen und Verträge. Identifizieren Sie Verantwortliche und gemeinsam Verantwortliche, schließen Sie bei Bedarf eine Vereinbarung nach Artikel 26 ab und halten Sie Bedingungen nach Artikel 28 für Auftragsverarbeiter fest.
8. Prüfen Sie jede automatisierte Entscheidung, die über Segmentierung hinausgeht, etwa automatisierte Preisgestaltung oder Berechtigung, gegen Artikel 22 und Artikel 35.

## Wo die Kette am häufigsten bricht

:::warning Berechtigte Interessen öffnen nicht das Cookie-Glas

Einige Einwilligungsbanner bieten einen Schalter, mit dem die Website für Werbe-Cookies auf berechtigte Interessen statt auf Einwilligung setzen kann. Dieser Schalter erfüllt Artikel 5 Absatz 3 der ePrivacy-Richtlinie nicht. Die Vorschrift verlangt klare Informationen und das Recht, Speicherung oder Zugriff auf dem Gerät abzulehnen, und der DSGVO-Standard für Einwilligung gilt, wo Einwilligung der Weg ist. Artikel 6 Absatz 1 Buchstabe f ist eine Rechtsgrundlage für die Verarbeitung personenbezogener Daten, nachdem die Geräteregel erfüllt ist; er kann die Geräteregel selbst nicht ersetzen. Entfernen Sie den Schalter oder beschränken Sie ihn auf Verarbeitung, die keine Speicherung oder keinen Zugriff auf der Endeinrichtung umfasst.

:::

:::exam-lens Geräteregeln, Datenregeln und Entscheidungsregeln trennen

Dieses Lernziel verlangt, drei Schichten zu unterscheiden. Artikel 5 Absatz 3 ePrivacy regelt den Zugriff auf die Endeinrichtung und verlangt Informationen und ein Recht auf Ablehnung, mit einer engen Ausnahme für unbedingt Erforderliches. Die DSGVO regelt die personenbezogenen Daten, die danach fließen: Rechtsgrundlage, Transparenz, Rollen und Rechte. Artikel 22 regelt ausschließlich automatisierte Entscheidungen mit rechtlicher oder ähnlich erheblicher Wirkung, eine engere Kategorie als Profiling. Häufige Verwechslungen sind, Artikel 5 Absatz 3 auf Cookies zu beschränken, einen Schalter für berechtigte Interessen als gültige Einwilligung zu behandeln, SDKs und Pixel zu ignorieren, anzunehmen, die Einwilligung des Herausgebers decke jeden nachgelagerten Anbieter, und jedes Werbesegment als Entscheidung nach Artikel 22 zu behandeln. In einem Szenario verfolgen Sie zuerst den Datenfluss und prüfen dann die Einwilligung an jedem Glied.

:::
