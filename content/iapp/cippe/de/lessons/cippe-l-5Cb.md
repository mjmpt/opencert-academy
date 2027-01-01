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

Artikel 5 Absatz 3 der ePrivacy-Richtlinie ist der Einstiegspunkt für Cookies und ähnliche Technologien. Die Mitgliedstaaten müssen sicherstellen, dass Informationen in der Endeinrichtung von Teilnehmern und Nutzern nur gespeichert oder abgerufen werden dürfen, nachdem der Teilnehmer oder Nutzer nach klarer und umfassender Information über die Zwecke eingewilligt hat. Eine Einwilligung ist nicht erforderlich, wenn Speicherung oder Zugriff allein der Übertragung einer Kommunikation dienen oder für einen vom Teilnehmer oder Nutzer ausdrücklich angeforderten Dienst der Informationsgesellschaft unbedingt erforderlich sind.

Die Regel betrifft das Gerät, nicht nur personenbezogene Daten. Die Leitlinien 2/2023 des EDSA zum technischen Anwendungsbereich von Artikel 5 Absatz 3 bestätigen, dass die Vorschrift über HTTP-Cookies hinausgeht. Lokaler Speicher, Tracking-Pixel, Software Development Kits, Gerätekennungen und andere Mittel zum Lesen oder Schreiben von Informationen auf einem Telefon, Laptop oder verbundenen Gerät können alle darunter fallen. Das zählt für ein Ad-Tech-Audit: Ein Team, das nur Browser-Cookies inventarisiert, übersieht das App-SDK und Tracking-Pixel.

Wo die Informationen personenbezogene Daten sind, gilt die DSGVO zusätzlich. Die Einwilligung für nicht wesentliche Speicherung oder Zugriff muss Artikel 4 Absatz 11 und Artikel 7 erfüllen: freiwillig, für den konkreten Fall, in Kenntnis der Sachlage und unmissverständlich, durch eine klare bestätigende Handlung nachgewiesen, belegbar und ebenso leicht zu widerrufen wie zu erteilen. Das Banner ist die Schnittstelle, nicht die Rechtsgrundlage.

## Vom Banner zur Gebotsanfrage: die Einwilligungskette

Programmatische Werbung bewegt Daten durch eine Kette von Akteuren. Ein Herausgeber verkauft Platz auf seiner Seite. Eine Consent-Management-Plattform zeichnet die Auswahl des Besuchers auf. Eine Supply-Side-Plattform bündelt die Gelegenheit und sendet eine Gebotsanfrage an eine Ad Exchange. Demand-Side-Plattformen bieten im Namen von Werbetreibenden, oft mit Zielgruppensegmenten von Datenmanagementplattformen. Messanbieter zählen Impressionen und Conversions. Jedes Glied kann Informationen auf dem Gerät speichern oder lesen, und jeder Empfänger, der personenbezogene Daten verarbeitet, braucht eine Rechtsgrundlage und eine transparente Beschreibung.

Wren hat zwei nicht aufgeführte Empfänger und eine verfrühte Gebotsanfrage entdeckt. Verfolgen Sie die Kennung bis zum Auslesen auf dem Gerät zurück. Prüfen Sie, ob bereits eine Einwilligung vorlag. Liest das Werbe-Tag beim Erstbesuch ohne Einwilligung das Cookie aus, sperren Sie es vor der nächsten Auktion. Scrollen und Weiterlesen gelten nicht als Einwilligung.

## Die Einwilligung muss den Umfang der Weitergabe nennen

Nennen Sie alle Verantwortlichen, die dieselbe Einwilligung nutzen. Geben Sie die betroffenen Daten an und ermöglichen Sie eine getrennte Wahl für unterschiedliche Zwecke. Der Sammelbegriff Partner lässt offen, wer Profile erstellt. Dokumentieren Sie für Artikel 7 Absatz 1 die Wahl, den Zeitpunkt, die Bannerversion sowie die angezeigten Zwecke und Verantwortlichen. Beschränken Sie Kennungen im Protokoll auf das Nötige.

Der Widerruf gehört zur selben Pflicht. Artikel 7 Absatz 3 verlangt, dass der Widerruf so einfach ist wie die Erteilung, und die Person muss vor der Einwilligung über dieses Recht informiert werden. Für Ad-Tech muss der Widerruf mitwandern. Wenn ein Besucher am Dienstag widerruft, sollte das Einwilligungssignal, das am Mittwoch an jeden Anbieter gesendet wird, diese Wahl widerspiegeln, und der Herausgeber sollte zeigen können, welche Anbieter die Aktualisierung erhalten haben.

## Social-Media-Targeting

Soziale Medien fügen eine zweite Rollenschicht hinzu. Ein Werbetreibender, der eine Kundenliste hochlädt, um eine Custom Audience zu bilden, ist Verantwortlicher für diese Liste und für die gewählten Targeting-Kriterien. Die Plattform ist Verantwortlicher für ihr eigenes Werbesystem, und nach der Analyse der Leitlinien 8/2020 des EDSA zum Targeting von Nutzern sozialer Medien können Plattform und Targeter für den Targeting-Vorgang gemeinsam Verantwortliche sein. Gemeinsame Verantwortlichkeit bringt eine Vereinbarung nach Artikel 26 und Transparenz darüber mit sich, wer was tut.

Die Plattform kann gehashte Adressen Konten zuordnen. Damit bleiben die Daten personenbezogen. Eine Pseudonymisierung nach Artikel 4 Absatz 5 erfordert auch die getrennte, geschützte Aufbewahrung der Zusatzinformationen. Prüfen Sie die Grundlage für den Upload und die Information nach Artikel 13 oder 14. Offenbart ein Segment Gesundheitsdaten, ist zusätzlich eine Ausnahme nach Artikel 9 erforderlich. Bestandskunden können nicht für Personen einer ähnlichen Zielgruppe einwilligen.

## Profiling und Artikel 22

Profiling nach Artikel 4 Absatz 4 ist automatisierte Verarbeitung, die persönliche Aspekte einer Person bewertet, etwa Interessen, Verhalten, Standort oder Vorlieben. Ad-Targeting ist normalerweise Profiling. Artikel 22 ist enger: Er schützt eine Person vor einer Entscheidung, die ausschließlich auf automatisierter Verarbeitung beruht, einschließlich Profiling, und die rechtliche Wirkung oder ähnlich erhebliche Folgen für sie hat. Das Bilden eines Zielgruppensegments ist für sich genommen keine Entscheidung nach Artikel 22. Die EDSA-Leitlinien zu automatisierter Entscheidungsfindung und Profiling untersuchen diese Grenze.

Die automatische Verweigerung eines wesentlichen Dienstes kann diese Schwelle überschreiten. Bei vertraglicher Erforderlichkeit oder ausdrücklicher Einwilligung schützt Artikel 22 Absatz 3 unter anderem das Recht, menschliches Eingreifen zu erwirken, den eigenen Standpunkt darzulegen und die Entscheidung anzufechten. Bei Zulassung durch Unionsrecht oder mitgliedstaatliches Recht muss dieses nach Artikel 22 Absatz 2 Buchstabe b Garantien vorsehen. Artikel 22 Absatz 4 schränkt Entscheidungen auf Basis besonderer Datenkategorien zusätzlich ein.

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
2. Testen Sie ein neues Browserprofil und eine Neuinstallation der App getrennt. Prüfen Sie, dass Werbe-Cookies und SDK-Tracking vor der Einwilligung und nach Ablehnung inaktiv bleiben.
3. Lesen Sie das Banner wie ein Besucher. Prüfen Sie, ob die Informationen zu Zwecken klar sind, ob die Ablehnung so einfach ist wie die Zustimmung und ob eine Formulierung Einwilligung durch Scrollen nahelegt.
4. Sperren Sie beide nicht aufgeführten Empfänger. Prüfen Sie vor der Freigabe Rollen, Hinweise, Rechtsgrundlagen und eine neue Einwilligung, wo die bisherige Wahl nicht ausreicht.
5. Prüfen Sie die Einwilligungsnachweise. Bestätigen Sie, dass Zwecke, Anbieter, Version und Zeitstempel gespeichert sind und dass der Nachweis mit dem stromabwärts gesendeten Signal verknüpft werden kann.
6. Testen Sie den Widerruf. Widerrufen Sie die Einwilligung, prüfen Sie dann, dass sich das Signal für jeden Anbieter ändert und dass ein späterer Besuch das Tracking nicht standardmäßig wiederherstellt.
7. Prüfen Sie Rollen und Verträge. Identifizieren Sie Verantwortliche und gemeinsam Verantwortliche, schließen Sie bei Bedarf eine Vereinbarung nach Artikel 26 ab und halten Sie Bedingungen nach Artikel 28 für Auftragsverarbeiter fest.
8. Prüfen Sie jede automatisierte Entscheidung, die über Segmentierung hinausgeht, etwa automatisierte Preisgestaltung oder Berechtigung, gegen Artikel 22 und Artikel 35.

## Wo die Kette am häufigsten bricht

:::warning Werbe-Cookies vor der Einwilligung

Einige Einwilligungsbanner bieten einen Schalter, mit dem sich die Website für Werbe-Cookies auf berechtigte Interessen statt auf Einwilligung stützen kann. Dieser Schalter kann die nach Artikel 5 Absatz 3 der ePrivacy-Richtlinie erforderliche Einwilligung nicht ersetzen. Die Vorschrift verlangt eine Einwilligung nach klarer und umfassender Information über die Zwecke, vorbehaltlich der engen Ausnahmen für die Übertragung einer Kommunikation und einen unbedingt erforderlichen Dienst. Der DSGVO-Standard für Einwilligung gilt, wenn Einwilligung der Weg ist. Artikel 6 Absatz 1 Buchstabe f kann eine Rechtsgrundlage für die spätere Verarbeitung personenbezogener Daten sein, wenn seine Bedingungen erfüllt sind. Er ersetzt aber keine erforderliche Einwilligung für den Zugriff auf Endeinrichtungen. Entfernen Sie den Schalter oder beschränken Sie ihn auf Verarbeitungen ohne Speicherung oder Zugriff auf Endeinrichtungen.

:::

:::exam-lens Geräteregeln, Datenregeln und Entscheidungsregeln trennen

Dieses Lernziel verlangt, drei Schichten zu unterscheiden. Artikel 5 Absatz 3 der ePrivacy-Richtlinie regelt den Zugriff auf Endeinrichtungen und verlangt eine vorherige Einwilligung nach klarer und umfassender Information über die Zwecke, vorbehaltlich enger Ausnahmen für die Übertragung einer Kommunikation und einen unbedingt erforderlichen, ausdrücklich angeforderten Dienst. Die DSGVO regelt die personenbezogenen Daten, die danach fließen: Rechtsgrundlage, Transparenz, Rollen und Rechte. Artikel 22 regelt ausschließlich automatisierte Entscheidungen mit rechtlicher oder ähnlich erheblicher Wirkung, eine engere Kategorie als Profiling. Häufige Verwechslungen sind, Artikel 5 Absatz 3 auf Cookies zu beschränken, einen Schalter für berechtigte Interessen als gültige Einwilligung zu behandeln, SDKs und Pixel zu ignorieren, anzunehmen, die Einwilligung des Herausgebers decke jeden nachgelagerten Anbieter, und jedes Werbesegment als Entscheidung nach Artikel 22 zu behandeln. In einem Szenario verfolgen Sie zuerst den Datenfluss und prüfen dann die Einwilligung an jedem Glied.

:::
