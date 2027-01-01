---
id: cippe-l-5Db
exam: cippe
lang: de
title: "Cookies, soziale Medien und Dark Patterns"
summary: "Erklärt die ePrivacy-Regel des Artikels 5 Absatz 3 für Cookies und ähnliche Technologien, die EDSA-Leitlinien zu irreführenden Designmustern und zum Social-Media-Targeting sowie die Prüfung eines Cookie-Banners und die Behebung dessen, was es verbirgt."
review:
  expert: { by: "Hermes German technical review AI", date: "2027-01-01" }
  second: { by: "Hermes German editorial review AI", date: "2027-01-01" }
status: published
---

:::brief Fern and Field: Bannerprüfung

Fern and Field verkauft Kleidung online und hat gerade sein Cookie-Banner erneuert. Die erste Schicht hat einen großen grünen Button mit der Aufschrift Alle akzeptieren und einen kleinen grauen Link mit der Aufschrift Verwalten. Besucher, die die zweite Schicht öffnen, finden eine Option Ablehnen unter einer Liste von 940 Werbepartnern, wobei Analyse- und Personalisierungsschalter bereits eingeschaltet sind. Das Schließen-Symbol in der Ecke zählt als Zustimmung, und der Text sagt, dass weiteres Surfen Einwilligung zeigt. Eingebettete Videos und Social-Share-Buttons laden, bevor das Banner erscheint. Die Liste nennt Namen ohne Zweckangaben. Nach der Zustimmung fehlt ein Link zurück zu den Einstellungen. Die Marketingleiterin fragt, ob eine andere Farbe des Ablehnen-Buttons die Einwilligungsrate erhöhen würde.

:::

## Von der Grundlinie des Artikels 5 Absatz 3 zur Oberfläche

Artikel 5 Absatz 3 der ePrivacy-Richtlinie setzt die Grundlinie: vorherige Einwilligung nach klarer und umfassender Information über die Zwecke der Speicherung oder des Zugriffs auf Endeinrichtungen, vorbehaltlich enger Ausnahmen für die Übertragung einer Kommunikation und einen unbedingt erforderlichen, ausdrücklich angeforderten Dienst. Lektion 5Cb behandelt den Regeltext, die Leitlinien 2/2023 des EDSA zum technischen Anwendungsbereich und die DSGVO-Anforderungen an die Qualität der Einwilligung nach Artikel 4 Absatz 11 und Artikel 7. Diese Lektion wendet die Grundlinie auf die Oberfläche an: was die erste Ebene sagt, welche Designmuster die Auswahl verzerren und wie Social-Media-Funktionen laden, bevor ein Besucher entscheidet.

Eine Bannerprüfung beginnt mit einem Inventar. Cookies sind nur ein Punkt. Lokaler Speicher, Tracking-Pixel, Software Development Kits, Gerätekennungen, Videoplayer, Social-Share-Buttons, Schriftlader und Chat-Widgets können alle Informationen auf dem Gerät lesen oder schreiben. Fehlt eines davon im Inventar, ist die Einwilligungsoberfläche unvollständig, bevor ein Besucher einen Button berührt.

## Aufbau eines konformen Banners

Nutzen Sie für Fern and Field diese fünf Gestaltungskriterien. Prüfen Sie die nationalen Vorschriften gesondert. Sie erklärt in klarer Sprache, was auf dem Gerät gespeichert oder gelesen wird und warum. Sie nennt die Zwecke und die Anbieter oder Anbieterkategorien so, dass eine Person sie versteht. Sie bietet ein Zustimmungs- und ein Ablehnungs-Steuerelement mit gleicher Sichtbarkeit und gleichem Aufwand. Sie vermeidet jede vorausgewählte Wahl für nicht wesentliche Zwecke. Sie ermöglicht eine granulare Auswahl, wo mehrere Zwecke genutzt werden.

Die zweite Schicht trägt die Details: Zwecke, Anbieter, Datenkategorien, Aufbewahrung und einen Link zur Datenschutzinformation. Die Zustimmung muss mit genügend Details aufgezeichnet werden, um zu belegen, was wann und unter welcher Textversion vereinbart wurde. Der Widerruf muss so einfach sein wie die Zustimmung. Ein Link zu den Einstellungen auf jeder Seite hilft dabei. Nach einer Ablehnung sollte das Banner nicht auf jeder Seite erneut fragen, und nicht wesentliche Tags sollten ausgeschaltet bleiben.

Einige Designentscheidungen bestehen die Einwilligungsprüfung nicht, auch wenn ein Banner vorhanden ist. Ein vorausgewähltes Kästchen ist keine klare bestätigende Handlung. Weiteres Surfen ist keine Einwilligung. Ein Schließen-Symbol, das Cookies akzeptiert, ist keine Ablehnung. Eine Mauer, die den Zugang zu Inhalten blockiert, bis die Person nicht wesentliche Cookies akzeptiert, wirft die Frage auf, ob die Einwilligung freiwillig ist, besonders wenn der Dienst nicht von Tracking abhängt. Keiner dieser Punkte hängt vom technischen Wissen des Besuchers ab; sie hängen davon ab, was die Oberfläche der Person sagt und was sie leicht macht.

## Dark Patterns in Einwilligungsoberflächen

Die Leitlinien 03/2022 des EDSA zu irreführenden Designmustern in Oberflächen sozialer Medienplattformen beschreiben sechs Familien von Designmustern, die eine freie und informierte Wahl untergraben können. Sie gelten für Einwilligungsbanner und Datenschutzeinstellungen ebenso wie für soziale Feeds.

Overloading überschüttet die Person mit Informationen, Aufforderungen oder Auswahlmöglichkeiten, bis sie aufgibt und die Standardeinstellung wählt. Skipping nutzt visuelle Hierarchie oder vorausgewählte Optionen, um die Person an einer Wahl vorbeizuführen, ohne dass sie es bemerkt. Stirring nutzt emotionale Sprache oder sozialen Druck, um eine Entscheidung zu lenken. Obstructing macht einen Weg, meist Ablehnung oder Widerruf, schwerer zu finden oder länger. Fickle ändert die Oberfläche zwischen Besuchen, sodass sich die Person nicht darauf verlassen kann, wo die Steuerelemente waren. Left in the dark verbirgt oder verschleiert Informationen, etwa durch vage Bezeichnungen oder unerklärte Partner.

Die Tabelle ordnet jede Familie einem Banner-Symptom und einer konformen Alternative zu.

| Muster | Banner-Symptom | Konforme Alternative |
|---|---|---|
| Overloading | Hunderte Partner und wiederholte Pop-ups | Klare Zwecke, zusammengefasste Anbieter, eine ruhige Wahl |
| Skipping | Vorausgewählte Schalter und dominanter Akzeptieren-Button | Leere Schalter, gleichwertige Steuerelemente für Akzeptieren und Ablehnen |
| Stirring | Text, der Besucher beschämt, die ablehnen | Neutrale Formulierung, die Folgen sachlich nennt |
| Obstructing | Ablehnen-Link auf einer zweiten Schicht versteckt | Ablehnen in der ersten Schicht mit gleichem Aufwand |
| Fickle | Buttons verschieben sich oder ändern die Beschriftung bei Rückkehr | Stabiles Layout und stabile Beschriftungen über Besuche |
| Left in the dark | Vager Text über Partner und berechtigtes Interesse | Benannte Zwecke, klare Sprache, zugängliche Details |

## Praktische Prüfung des Banners von Fern and Field

Lesen Sie das Banner in der Reihenfolge, in der ein Besucher ihm begegnet.

1. Die erste Schicht bietet Akzeptieren und Verwalten, aber kein Ablehnen. Ablehnung erfordert eine zweite Schicht, und die Option Ablehnen liegt unter einer Liste von 940 Partnern. Das ist Obstructing, mit Overloading durch die Listenlänge. Korrektur: Ein Ablehnungs-Steuerelement in die erste Schicht mit gleicher Größe und visuellem Gewicht wie Akzeptieren.
2. Analyse- und Personalisierungsschalter sind bereits an. Das ist Skipping durch eine vorausgewählte Wahl. Korrektur: Jeden nicht wesentlichen Schalter ausgeschaltet starten und für jeden Zweck eine ausdrückliche Handlung verlangen.
3. Das Schließen-Symbol akzeptiert Cookies. Ein Besucher, der das Banner loswerden will, kann nicht wissen, dass Schließen Ja bedeutet. Korrektur: Schließen darf keine Einwilligung aufzeichnen; das Banner sollte Akzeptieren und Ablehnen anbieten oder bleiben, bis eine Wahl getroffen ist.
4. Der Text sagt, dass weiteres Surfen Einwilligung zeigt. Surfen ist keine klare bestätigende Handlung. Korrektur: Den Satz entfernen und sich auf die Steuerelemente verlassen.
5. Sperren Sie optionales Tracking eingebetteter Inhalte. Soll ein Klick die Einwilligung ausdrücken, erklären Sie vorher Anbieter, Zwecke und Wahlmöglichkeiten. Die Wiedergabetaste allein fordert das Video an.
6. Es gibt keinen Widerrufslink außerhalb des Banners. Korrektur: Einen dauerhaften Link zu Cookie-Einstellungen hinzufügen und den Widerruf so einfach wie die Zustimmung machen.
7. Die Partnerliste ist lang und unerklärt. Korrektur: Anbieter nach Zweck gruppieren, die wichtigsten Empfänger zeigen und auf die vollständige Liste mit Suche und klaren Beschreibungen verlinken.

Die Frage der Marketingleiterin nach der Buttonfarbe trifft nicht den Kern. Farbkontrast kann eine konforme Wahl klarer machen, aber er kann kein fehlendes Ablehnungs-Steuerelement, vorausgewählte Schalter oder Tracking vor der Einwilligung heilen. Die Korrekturen oben kommen zuerst; die Designpolitur danach.

## Social-Media-Plattformen und eingebettete Inhalte

Verfolgen Sie, welche Daten ein eingebundenes Social Plugin erhebt und übermittelt. Prüfen Sie, welche Vorgänge Website und Plattform gemeinsam bestimmen und welche die Plattform allein festlegt. Lektion 5Cb erklärt, warum eine Plattform Kunden anhand hochgeladener Hashwerte erkennen kann. Nennen Sie vor der Einwilligung alle Verantwortlichen, die sich darauf stützen.

Plattform-Oberflächen fügen eigenen Druck hinzu. Ein soziales Netzwerk kann eine Zielgruppe vorauswählen, das Datenschutz-Steuerelement hinter einer Standardeinstellung verbergen oder eine Formulierung nutzen, die Teilen als einzigen Weg erscheinen lässt, den Dienst zu nutzen. Betreibt eine Organisation eine Seite, eine Gruppe oder eine Kampagne auf dieser Plattform, sind ihre eigenen Beiträge, Werbeaktionen und Gewinnspiele Verarbeitungen, die sie steuert. Sie sollte den Zweck der Seite, die Daten, die sie über Insights, Nachrichten und Lead-Formulare erhält, die Aufbewahrung dieser Daten und den Weg für Zugriff oder Widerspruch beschreiben. Die Leitlinien 03/2022 des EDSA behandeln irreführendes Design in Oberflächen sozialer Medienplattformen, und dieselbe Analyse gilt für die eigenen Kampagnenseiten der Organisation.

Eingebettete Inhalte verdienen eine eigene Prüfung. Eine Karte, ein Video, ein Chat-Widget oder ein Social-Login-Button kann aus einem Drittland laden, Kennungen setzen und die IP-Adresse des Besuchers mit dem Anbieter teilen. Halten Sie nicht wesentliche Widgets hinter einem Klick-zum-Laden-Schritt, der Anbieter und Zweck nennt. Prüfen Sie Conversion-Pixel, die Kauf- oder Buchungsdaten an eine Plattform zurücksenden. Speichert ein Pixel Informationen auf dem Gerät oder greift darauf zu, ist nach Artikel 5 Absatz 3 eine vorherige Einwilligung erforderlich, sofern keine enge Ausnahme gilt. Der Datenfluss braucht außerdem eine Rechtsgrundlage und Information, und der Empfänger muss in der Anbieterliste stehen. Kann die Organisation nicht erklären, was das Widget sendet, sollte es vor der erforderlichen Einwilligung nicht laden.

## Ein Banner in der Praxis prüfen

Eine wiederholbare Prüfung umfasst Oberfläche, Tags und Nachweise.

1. Listen Sie jedes Cookie, jeden lokalen Speicherschlüssel, jeden Pixel und jedes SDK auf, das auf der Website und in der App läuft. Klassifizieren Sie jedes als unbedingt erforderlich oder nicht wesentlich.
2. Öffnen Sie die Website in einem sauberen Browser und beobachten Sie das Netzwerkprotokoll. Bestätigen Sie, dass nicht wesentliche Aufrufe nicht vor einer Auswahl feuern.
3. Lesen Sie die erste Schicht als Besucher. Prüfen Sie auf gleichwertige Steuerelemente für Akzeptieren und Ablehnen, klare Zwecke, neutrale Formulierung und keine vorausgewählte nicht wesentliche Wahl.
4. Öffnen Sie die zweite Schicht. Prüfen Sie Anbieterbeschreibungen, Zwecke, Aufbewahrung, Link zur Datenschutzinformation und Widerrufsweg.
5. Testen Sie Zustimmung, Ablehnung und Widerruf. Bestätigen Sie, dass die Wahl aufgezeichnet wird, die Tags sich richtig verhalten, das Banner nach Ablehnung nicht nachfragt und der Widerruf leicht zu finden ist.
6. Prüfen Sie eingebettete Inhalte: Video, Karten, Social-Plugins, Schriften und Chat-Widgets. Legen Sie nicht wesentliche Widgets hinter einen Klick-zum-Laden-Schritt.
7. Prüfen Sie Nachweise und Verträge. Bewahren Sie das Einwilligungsprotokoll, die Bannerversion, die Anbieterliste und die Bedingungen nach Artikel 26 oder Artikel 28 für die beteiligten Parteien auf.

## Weitere Entscheidungen bei elektronischer Kommunikation

Ein öffentlicher Kommunikationsanbieter richtet ein durchsuchbares Online-Verzeichnis ein. Nach Artikel 12 der ePrivacy-Richtlinie sind natürliche Personen vor dem Eintrag kostenlos über Zwecke und Suchmöglichkeiten zu informieren. Sie entscheiden über die Aufnahme und die einzelnen relevanten Angaben. Ermöglichen Sie kostenlose Prüfung, Berichtigung und Entfernung.

Prüfen Sie danach die Verkehrsdaten. Artikel 6 erlaubt die Verarbeitung der erforderlichen Daten zur Abrechnung nur, solange die Rechnung rechtmäßig angefochten oder die Zahlung eingefordert werden kann. Nach Ablauf dieser Frist löschen oder anonymisieren Sie die Daten, sofern keine andere Vorschrift die Speicherung erlaubt. Kontonummern anstelle von Namen verlängern die Frist nicht.

## Wenn ein Schließen-Symbol Einwilligung aufzeichnet

:::warning Schließen bedeutet keine Einwilligung

Ein Schließen-Symbol, das Einwilligung aufzeichnet, macht die einfachste Handlung zur Zustimmung. Die Person möchte vielleicht nur das Banner aus dem Weg haben. Einwilligung verlangt eine klare bestätigende Handlung, und eine Ablehnung muss so einfach sein wie die Zustimmung. Hat die Oberfläche nur einen offensichtlichen Ausgang und akzeptiert dieser Ausgang Tracking, scheitert das Design am Einwilligungsstandard und an den Dark-Pattern-Leitlinien zu Skipping und Obstructing. Korrigieren Sie den Ausgang, bevor Sie Einwilligungsraten messen.

:::

:::exam-lens Information, Ablehnung und Qualität der Einwilligung trennen

Dieses Lernziel verlangt, eine Oberfläche zu beurteilen, nicht nur eine Regel zu zitieren. Prüfen Sie zuerst die ePrivacy-Grundlinie des Artikels 5 Absatz 3: vorherige Einwilligung nach klarer und umfassender Information über die Zwecke, vorbehaltlich enger Ausnahmen für die Übertragung einer Kommunikation und einen unbedingt erforderlichen, ausdrücklich angeforderten Dienst. Prüfen Sie danach die Qualität der Einwilligung nach der DSGVO: bestätigende Handlung, Spezifität, Nachweisbarkeit und einfacher Widerruf. Suchen Sie anschließend nach irreführenden Designmustern, die eine Ablehnung erschweren oder die Einwilligung weniger informiert machen. Häufige Verwechslungen sind, ein Banner als Beweis für Einwilligung zu behandeln, die Regel auf Cookies zu beschränken, ein Schließen-Symbol als Ablehnung zu verstehen und Social-Plugins allein als Problem der Plattform zu behandeln. Identifizieren Sie in einem Szenario das Muster, nennen Sie die Regel, die es beeinträchtigt, und beschreiben Sie die Designkorrektur.

:::
