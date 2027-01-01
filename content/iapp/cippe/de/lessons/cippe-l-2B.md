---
id: cippe-l-2B
exam: cippe
lang: de
title: "Sicherheit der Verarbeitung: Artikel 32 in der Praxis"
summary: "Erklärt, wie Artikel 32 einen risikobasierten Sicherheitsstandard setzt, wie seine vier gesetzlichen Faktoren die Wahl der Maßnahmen prägen und wie ein Verantwortlicher diese Entscheidungen dokumentiert und begründet."
review:
  expert: { by: "Hermes German technical review AI", date: "2027-01-01" }
  second: { by: "Hermes German editorial review AI", date: "2027-01-01" }
status: published
---

:::brief Vorfall im Serverraum von Marlow Logistics

An einem Dienstagmorgen findet das IT-Team von Marlow Logistics einen Erpresserbrief auf dem Dateiserver, der Scans von Führerscheinen und Lieferroutenlisten enthält. Eine nächtliche Sicherung existiert, aber ihr Verschlüsselungsschlüssel lag auf demselben Server, und der letzte Wiederherstellungstest fand vor einem Jahr statt. Vor der Vorstandssitzung fragt die Betriebsleitung, ob Artikel 32 erfüllt war und welche Nachweise belegen, dass die Maßnahmen angemessen waren. Die Antwort kann keine Produktliste sein. Sie muss die Daten, die Bedrohungen und die vor dem Vorfall getroffenen Entscheidungen verbinden.

:::

## Was Artikel 32 verlangt und was nicht

Artikel 32(1) der DSGVO verlangt von Verantwortlichem und Auftragsverarbeiter, geeignete technische und organisatorische Garantien einzurichten, die ein dem Risiko angemessenes Sicherheitsniveau gewährleisten. Es handelt sich nicht um eine feste Checkliste. Die Verordnung schreibt nicht jeder Organisation vor, dieselben Werkzeuge zu kaufen oder dieselbe Zertifizierung zu erreichen. Sie setzt einen Standard der Angemessenheit und überlässt es der Organisation, darzulegen, wie ihre Maßnahmen ihn erfüllen.

Zwei Wörter tragen viel Gewicht. "Angemessen" verbindet die Maßnahme mit dem Risiko. "Technische und organisatorische" bedeutet, dass die Antwort nie nur Software ist. Der EDSA-Leitfaden für kleine Unternehmen macht denselben Punkt: Verantwortliche und Auftragsverarbeiter müssen ihre Maßnahmen den Umständen anpassen und dabei den aktuellen Stand der Technik und das Risiko für die Personen abwägen. Eine kleine Arztpraxis und eine nationale Bank können beide konform sein und dabei sehr unterschiedliche Programme betreiben.

Artikel 32 bindet auch Auftragsverarbeiter direkt. Anders als manche Pflichten, die nur den Verantwortlichen treffen, ist die Sicherheitspflicht für beide Akteure formuliert. Ein Auftragsverarbeiter, der Lohndaten hostet, muss eigene Maßnahmen umsetzen und dem Verantwortlichen helfen, Artikel 32 zu erfüllen; diese Pflicht wird durch Artikel 28(3)(c) und (f) untermauert. Artikel 32 setzt außerdem den Grundsatz der Integrität und Vertraulichkeit aus Artikel 5(1)(f) um und steht neben der Pflicht aus Artikel 24, Konformität sicherzustellen und nachzuweisen.

## Die vier Faktoren der Risikoberechnung

Artikel 32(1) nennt die Eingaben für die Entscheidung. Lesen Sie sie als Fragen:

1. Stand der Technik: Was ermöglichen aktuelle Standards und verfügbare Technologie, und was behandeln vergleichbare Organisationen als Basis?
2. Implementierungskosten: Was würde die Maßnahme in Geld, Zeit und Störung kosten?
3. Art, Umfang, Kontext und Zwecke: Welche Daten sind betroffen, wie viele, in welchem Umfeld und warum?
4. Risiko, dessen Wahrscheinlichkeit und Schwere für Rechte und Freiheiten der Personen variieren: Was könnte schiefgehen, wie wahrscheinlich ist es und wie schwer würde es die Personen treffen?

Der vierte Faktor wird oft auf einen IT-Risikowert reduziert. Artikel 32(2) führt die abzuwägenden Risiken aus: Daten, die zerstört, verloren oder verändert oder unbefugt offengelegt oder abgerufen werden, ob versehentlich oder unrechtmäßig, und ob die Daten übertragen, gespeichert oder auf andere Weise verarbeitet werden. Ein Verfügbarkeitsausfall, der Klinikern den Zugriff auf eine Patientenakte verwehrt, ist ein Sicherheitsversagen, auch wenn kein Angreifer die Datei gelesen hat.

Ein ausgearbeiteter Vergleich zeigt, wie die Faktoren die Antwort verändern. Ein Marketingteam hält 40.000 E-Mail-Adressen in einem gehosteten Newsletter-Werkzeug. Ein Krankenhaus hält 400.000 Patientenakten auf einem Bildgebungssystem mit Fernwartungszugang. Das Krankenhaus steht vor höherer Schwere, weil Gesundheitsdaten und sicherheitskritische Verfügbarkeit betroffen sind; daher braucht es eine höhere Basis für Zugriffskontrolle, Überwachung, Verschlüsselung im Ruhezustand und getestete Wiederherstellung. Das Marketingteam braucht weiterhin Zugriffskontrolle, Patches und eine Sicherung, aber eine Vorstandsprüfung eines 20-minütigen Newsletter-Ausfalls wäre verschwendeter Aufwand. Dokumentieren Sie die Begründung, nicht nur die Schlussfolgerung.

## Die von Artikel 32 genannten Maßnahmen

Artikel 32(1) nennt vier Beispiele, eingeführt als angemessen und nicht in jedem Fall verpflichtend:

- Pseudonymisierung und Verschlüsselung personenbezogener Daten.
- Die Fähigkeit, die Vertraulichkeit, Integrität, Verfügbarkeit und Belastbarkeit von Verarbeitungssystemen und -diensten dauerhaft zu gewährleisten.
- Die Fähigkeit, nach einem physischen oder technischen Vorfall den Zugang zu personenbezogenen Daten und deren Verfügbarkeit rechtzeitig wiederherzustellen.
- Ein Verfahren, das in regelmäßigen Abständen prüft, bewertet und evaluiert, wie wirksam die technischen und organisatorischen Maßnahmen sind.

Die Liste ist nicht abschließend, und die Wendung "soweit angemessen" hält sie risikobasiert. Sie gibt einem Prüfer einen nützlichen Rahmen. Fragen Sie für jedes Beispiel, was die Organisation tut und woher sie weiß, dass die Maßnahme funktioniert. Verschlüsselung im Ruhezustand ohne Schlüsselverwaltung ist eine Teilantwort. Eine Sicherung ohne Wiederherstellungstest ist eine Hoffnung, keine Kontrolle. Regelmäßige Tests umfassen Penetrationstests, Tischübungen, Wiederherstellungsübungen, Zugriffsüberprüfungen und Kontrollstichproben.

Artikel 32(3) ergänzt eine begrenzte Rolle für externe Instrumente: die Einhaltung eines genehmigten Verhaltenskodex nach Artikel 40 oder der Besitz eines genehmigten Zertifizierungsmechanismus nach Artikel 42 kann als ein Faktor dienen, um die Erfüllung von Artikel 32(1) zu zeigen. Ein Faktor, kein Ersatz. Ein Zertifikat an der Wand beantwortet nicht die Feststellung, dass die Produktionsdatenbank ein gemeinsames Administratorkennwort hat.

Artikel 32(4) betrifft Personen. Verantwortlicher und Auftragsverarbeiter müssen Maßnahmen ergreifen, damit jede Person, die unter ihrer Aufsicht handelt und Zugang zu personenbezogenen Daten hat, diese nur auf Weisung verarbeitet, sofern nicht Unionsrecht oder das Recht der Mitgliedstaaten etwas anderes verlangt. Das umfasst Beschäftigte, Auftragnehmer und temporäre Administratoren. Der EDSA-Leitfaden empfiehlt eindeutige Kennungen, starke Authentifizierung, auf den Bedarf jeder Rolle beschränkten Zugriff, zügige Entfernung der Konten von Ausgeschiedenen und regelmäßige Überprüfungen der Berechtigungen.

## Vom Grundsatz zum Nachweis: ein Sicherheitsentscheidungsprotokoll

Ein belastbarer Nachweis nach Artikel 32 ist kurz und konkret. Schreiben Sie für eine Verarbeitungstätigkeit das Risiko, die Maßnahme, die zuständige Person und den Nachweis auf. Die Tabelle unten zeigt das Muster für Marlows Fahrerdaten.

| Risiko für Personen | Gewählte Maßnahme | Aufbewahrter Nachweis |
|---|---|---|
| Unbefugter Zugriff auf Führerscheinscans | Rollenbasierter Zugriff, starke Authentifizierung, Verschlüsselung im Ruhezustand | Zugriffsmatrix, Schlüsselrotationsprotokoll, vierteljährliche Überprüfung |
| Datenverlust nach Ransomware | Offline-verschlüsselte Sicherung, separater Schlüsseltresor | Bericht zur Wiederherstellungsübung mit Datum und Dauer |
| Wiederverwendung gemeinsamer Administratorkonten durch Beschäftigte | Eindeutige Konten, privilegierter Zugriffstresor | Verzeichnisexport und Ausnahmegenehmigungen |
| Unentdeckte Manipulation von Lieferroutenlisten | Dateiintegritätsüberwachung und Änderungsalarme | Alarmkonfiguration und Stichproben von Tickets |

Die Reihenfolge, die den Nachweis glaubwürdig macht, ist folgende:

1. Beschreiben Sie die Verarbeitung und die Datenkategorien im Verzeichnis nach Artikel 30.
2. Identifizieren Sie die relevanten Bedrohungen für diese Daten, einschließlich Verfügbarkeit und Integrität sowie Offenlegung.
3. Wählen Sie Maßnahmen, die die höchsten Risiken beantworten, und vermerken Sie, warum niedrigere Risiken eine leichtere Kontrolle akzeptieren.
4. Dokumentieren Sie die zuständige Person und das Überprüfungsdatum.
5. Testen Sie die Maßnahme und bewahren Sie das Ergebnis auf.
6. Überdenken Sie die Entscheidung, wenn sich Verarbeitung, Anbieter oder Bedrohung ändern.

Wenn der Vorstand fragt, ob Artikel 32 erfüllt war, kann die Datenschutzleitung mit diesem Nachweis mit Entscheidungen und Testergebnissen antworten. Ohne ihn kann die Organisation nur Absichten beschreiben.

## Organisatorische Maßnahmen wiegen ebenso schwer wie Werkzeuge

Der EDSA-Leitfaden teilt seine Empfehlungen in organisatorische und technische Maßnahmen. Die organisatorische Seite umfasst Sensibilisierungssitzungen für Beschäftigte, die personenbezogene Daten verarbeiten, schriftliche und aktuell gehaltene Arbeitsanweisungen, eine interne Sicherheitsrichtlinie mit bindender Wirkung, ein Informationsklassifizierungsschema, Vertraulichkeitsklauseln in Arbeits- und Lieferantenverträgen sowie regelmäßige Sicherheitsprüfungen, die in einem auf Führungsebene verantworteten Aktionsplan enden. Nichts davon erfordert ein großes Budget. All das ist häufig die Kontrolle, die bei einem Vorfall versagt.

Die technischen Maßnahmen im selben Leitfaden umfassen gehärtete Arbeitsplätze, Patches, Sitzungssperren, Firewalls, kontrollierten Zutritt zu Räumen, Multi-Faktor-Authentifizierung und dokumentierte Berechtigungsprofile. Der Leitfaden behandelt außerdem Pseudonymisierung, Verschlüsselung, Anonymisierung, Telearbeit und BYOD als Situationen, die spezifische Entscheidungen erfordern. Pseudonymisierte Daten bleiben personenbezogene Daten und fallen unter die DSGVO. Ordnungsgemäß anonymisierte Daten nicht, aber die Organisation muss zeigen können, dass eine Re-Identifizierung nicht mit vernünftiger Wahrscheinlichkeit möglich ist.

:::warning Eine Checkliste ohne Risikobegründung

Eine Organisation, die jeden Punkt einer allgemeinen Sicherheitscheckliste übernimmt, kann Artikel 32 dennoch verfehlen, wenn die Maßnahmen nicht zu ihren Risiken passen. Die Checkliste beantwortet, ob das Werkzeug gekauft wurde, nicht, ob das Sicherheitsniveau angemessen ist. Prüfer fragen, warum eine Kontrolle existiert, welches Risiko sie adressiert und wie ihre Wirksamkeit getestet wird. Bewahren Sie die Begründung neben der Kontrolle auf und streichen Sie Kontrollen, die keinem echten Risiko mehr dienen.

:::

:::exam-lens Was Ziel 2B von Ihnen zu trennen verlangt

Ein Szenario zu diesem Ziel kann von Ihnen verlangen zu beurteilen, ob eine gewählte Maßnahme Artikel 32 erfüllt, oder den nächsten Schritt zu wählen, wenn eine Sicherheitsprüfung eine Lücke findet. Trennen Sie den risikobasierten Standard von einer festen Checkliste: Die Frage ist, ob die Maßnahme dem Risiko, dem Stand der Technik und den Kosten angemessen ist, nicht ob ein benanntes Produkt vorhanden ist. Häufige Verwechslungen sind, Artikel 32 als nur für den Verantwortlichen geltend zu behandeln, einen Verhaltenskodex oder eine Zertifizierung als vollständigen Beweis statt als Element zu behandeln und "technisch und organisatorisch" als "nur technisch" zu lesen. Prüfen Sie jedes universelle Werkzeug gegen die vier Faktoren in Artikel 32(1).

:::

## Das Marlow-Ticket schließen

Marlows Lösung ist kein einzelner Einkauf. Das Team stellt aus einer Offline-Kopie wieder her, verschiebt Schlüssel vom Dateiserver, testet eine Wiederherstellung und dokumentiert das Ergebnis, entfernt gemeinsame Administratorkonten und nimmt die Fahrerdaten in die nächste Zugriffsüberprüfung auf. Der Vorstand erhält ein Entscheidungsprotokoll auf einer Seite: Risiken, Maßnahmen, Nachweise und die verbleibende Lücke. Das ist ein angemessenes Sicherheitsniveau und etwas, das ein Prüfer überprüfen kann.
