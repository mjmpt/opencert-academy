---
id: cippe-l-2A
exam: cippe
lang: de
title: "Personenbezogene Daten, sensible Daten und besondere Kategorien"
summary: "Definiert personenbezogene Daten und Identifizierbarkeit nach Artikel 4, trennt anonyme von pseudonymisierten Daten und erläutert die besonderen Kategorien in Artikel 9 sowie Daten über Straftaten in Artikel 10."
review:
  expert: { by: "Hermes German technical review AI", date: "2027-01-01" }
  second: { by: "Hermes German editorial review AI", date: "2027-01-01" }
status: published
---

:::brief Datenprüfung im Treueprogramm von Helio Retail

Helio Retail betreibt ein Treueprogramm in 40 Filialen und einem Onlineshop. Bei einer Anbieterprüfung erhält das Datenschutzteam einen Marketingexport, der die E-Mail-Adresse jedes Kunden durch einen Hash mit Schlüssel ersetzt, die Kundenkartennummer beibehält und eine Spalte hinzufügt, die angibt, ob der Kunde eine glutenfreie Geburtstagstorte angefordert hat. Der CRM-Verantwortliche argumentiert, der Export sei anonym, weil die E-Mail-Adressen fehlen. Die Leiterin des Filialbetriebs fragt, ob eine separate Liste der Beschäftigten, die die Grippeimpfstelle des Unternehmens besucht haben, gewöhnliche Personaldaten sind. Beide Antworten hängen davon ab, was als personenbezogene Daten gilt, was als besondere Kategorie personenbezogener Daten gilt und wo Daten über Straftaten einzuordnen sind.

:::

## Der Ausgangspunkt in Artikel 4: Daten, die sich auf eine Person beziehen

Die DSGVO gilt für personenbezogene Daten. Artikel 4 Absatz 1 definiert sie als Informationen, die sich auf eine identifizierte oder identifizierbare natürliche Person beziehen, die betroffene Person. Ein Name ist offensichtlich, aber auch eine Kundenkartennummer, eine Gerätekennung, eine IP-Adresse oder ein Standortverlauf können auf eine Person zeigen. Die Definition umfasst auch Merkmale der physischen, genetischen, psychischen, wirtschaftlichen, kulturellen oder sozialen Identität einer Person. Daher können Postleitzahl, Berufsbezeichnung und Kaufhistorie jemanden identifizieren, auch wenn kein Name erscheint.

Die Frage ist, ob eine Person direkt oder indirekt identifiziert werden kann. Ein benannter CRM-Datensatz ist direkt. Zählerstände, die sich einem Haushalt und den dort lebenden Personen zuordnen lassen, sind indirekt.

Erwägungsgrund 26 ergänzt den praktischen Test: Zu berücksichtigen sind alle Mittel, die vernünftigerweise eingesetzt werden könnten, vom Verantwortlichen oder von einer anderen Person, um die Person direkt oder indirekt zu identifizieren. Der Test betrachtet objektive Faktoren wie Kosten, Zeit und verfügbare Technologie. Identifizierbarkeit ist kontextabhängig. Ein Datensatz, der heute schwer zu reidentifizieren ist, muss es nach dem Auftauchen einer neuen Datenquelle nicht bleiben.

## Anonyme Daten, pseudonymisierte Daten und der Raum dazwischen

Die DSGVO gilt nicht für anonyme Informationen: Informationen, die sich nicht auf eine identifizierte oder identifizierbare Person beziehen, oder personenbezogene Daten, die so anonymisiert wurden, dass die Person nicht mehr identifizierbar ist. Echte Anonymisierung ist eine hohe Hürde.

Die Pseudonymisierung ist etwas anderes. Artikel 4 Absatz 5 beschreibt sie als Verarbeitung, bei der personenbezogene Daten nicht mehr ohne zusätzliche Informationen einer bestimmten betroffenen Person zugeordnet werden können, wobei diese zusätzlichen Informationen getrennt aufbewahrt und durch technische und organisatorische Maßnahmen geschützt werden. Pseudonymisierte Daten bleiben personenbezogene Daten. Erwägungsgrund 26 behandelt Daten, die mit zusätzlichen Informationen einer Person zugeordnet werden können, als Informationen über eine identifizierbare Person.

| Datensatz | Weiterhin personenbezogene Daten? | Warum | Behandlung |
|---|---|---|---|
| Kundenname, Anschrift und Bestellhistorie | Ja | Direkte Identifizierung | Alle Pflichten der DSGVO |
| Treue-ID und gehashter E-Mail-Wert mit Schlüssel, Schlüssel getrennt aufbewahrt | Ja | Der Schlüssel erlaubt die Reidentifizierung | Pseudonymisiert, DSGVO gilt |
| Aggregierte Filialsummen, kleine Zellen unterdrückt | Nein, wenn wirklich anonym | Keine Person kann herausgelöst werden | Außerhalb des Geltungsbereichs der DSGVO, Methode prüfen |

Helios Export steht in der zweiten Zeile. Das Entfernen der E-Mail-Adresse ändert das Risikoprofil, nicht den rechtlichen Status der Datei, solange der Schlüssel existiert und die Treuenummer auf ein Konto zeigt.

## Besondere Kategorien nach Artikel 9

Artikel 9 Absatz 1 verbietet die Verarbeitung besonderer Kategorien personenbezogener Daten, es sei denn, eine Bedingung in Artikel 9 Absatz 2 greift. Die Liste ist abschließend. Sie umfasst Informationen, die die rassische oder ethnische Herkunft, religiöse oder weltanschauliche Überzeugungen, politische Meinungen und die Gewerkschaftszugehörigkeit offenbaren. Sie umfasst auch genetische Daten, biometrische Daten zur eindeutigen Identifizierung, Daten über die Gesundheit sowie Daten über das Sexualleben oder die sexuelle Orientierung einer Person. Der Leitfaden des EDSA für kleine Unternehmen nennt diese besonderen Kategorien sensible Daten und behandelt die Regel als Verbot, nicht als freie Wahl.

Die Kategorie hängt davon ab, was die Daten offenbaren, nicht davon, warum sie erhoben wurden. Eine Essenspräferenz wie „kein Schweinefleisch“ in einem Kantinensystem kann eine religiöse Überzeugung offenbaren. Eine Krankmeldung offenbart die Gesundheit. Ein Foto enthält für sich genommen keine biometrischen Daten; es wird erst zu biometrischen Daten nach Artikel 4 Absatz 14, wenn eine spezifische technische Verarbeitung eine eindeutige Identifizierung ermöglicht oder bestätigt, etwa eine Vorlage zur Gesichtserkennung. Daten über die Gesundheit nach Artikel 4 Absatz 15 umfassen die physische oder psychische Gesundheit, einschließlich der Gesundheitsversorgung, wenn sie den Gesundheitszustand offenbaren.

Artikel 9 Absatz 2 nennt die Bedingungen, die das Verbot aufheben:

1. Ausdrückliche Einwilligung für festgelegte Zwecke, sofern das Recht diesen Weg nicht versperrt.
2. Pflichten im Beschäftigungs- oder Sozialschutzrecht aufgrund von Rechtsvorschriften oder einer Tarifvereinbarung mit Garantien.
3. Lebenswichtige Interessen, wenn die Person nicht einwilligen kann.
4. Rechtmäßige Tätigkeiten einer Organisation ohne Erwerbszweck mit politischem, weltanschaulichem, religiösem oder gewerkschaftlichem Ziel für Mitglieder und regelmäßige Kontakte.
5. Daten, die die betroffene Person offensichtlich öffentlich gemacht hat.
6. Geltendmachung, Ausübung oder Verteidigung von Rechtsansprüchen oder Gerichtsverfahren.
7. Wichtiges öffentliches Interesse aufgrund eines Gesetzes mit Garantien.
8. Arbeitsmedizin, Diagnose, Gesundheitsversorgung oder Verwaltung von Gesundheitssystemen, nach Gesetz oder Vertrag mit einem Angehörigen eines Gesundheitsberufs unter Berufsgeheimnis.
9. Öffentliches Gesundheitsinteresse aufgrund eines Gesetzes mit Garantien.
10. Archivierung, Forschung oder Statistik nach Artikel 89 Absatz 1 mit Garantien.

Mehrere Bedingungen setzen ein Gesetz voraus, und Artikel 9 Absatz 4 erlaubt den Mitgliedstaaten, weitere Bedingungen für genetische, biometrische und Gesundheitsdaten vorzusehen. Dieselbe Verarbeitung kann in einem Land erlaubt und in einem anderen eingeschränkt sein. Prüfen Sie daher nationales Recht.

## Strafrechtliche Verurteilungen und Straftaten: Artikel 10

Artikel 10 behandelt personenbezogene Daten über strafrechtliche Verurteilungen und Straftaten oder damit zusammenhängende Sicherungsmaßregeln. Er schafft kein allgemeines Verbot mit Ausnahmenliste wie Artikel 9. Er steuert den Weg. Eine Verarbeitung auf Grundlage von Artikel 6 Absatz 1 darf nur unter der Kontrolle amtlicher Stellen erfolgen oder wenn das Recht der Union oder eines Mitgliedstaats sie erlaubt und angemessene Garantien für die Rechte und Freiheiten der betroffenen Personen vorsieht. Ein umfassendes Register strafrechtlicher Verurteilungen darf nur unter der Kontrolle amtlicher Stellen geführt werden.

Für einen Arbeitgeber oder einen Händler ist das eine schmale Tür. Einen Bewerber zu bitten, ein polizeiliches Führungszeugnis zu besorgen und das Ergebnis auszuhändigen, ist nicht automatisch rechtmäßig. Eine Prüfung braucht eine Rechtsgrundlage im Recht des Mitgliedstaats und angemessene Garantien, und der Arbeitgeber sollte nur erheben, was die Stelle erfordert.

## Eine Entscheidungsfolge für Helio

Nutzen Sie die Fragen in dieser Reihenfolge.

1. Kann eine Person mit Mitteln identifiziert werden, die vernünftigerweise eingesetzt werden könnten? Wenn nein, gilt die DSGVO nicht. Dokumentieren Sie den Test und prüfen Sie ihn erneut, wenn sich Daten oder Technologie ändern.
2. Sind die Daten pseudonymisiert und nicht anonym? Wenn ja, bleiben sie im Geltungsbereich und der Schlüssel wird zu einer Sicherheitsmaßnahme.
3. Offenbaren die Daten eine besondere Kategorie nach Artikel 9 Absatz 1? Wenn ja, bestimmen Sie eine Rechtsgrundlage nach Artikel 6 und eine Bedingung nach Artikel 9 Absatz 2 und prüfen Sie nationales Recht.
4. Handelt es sich um Daten über strafrechtliche Verurteilungen oder Straftaten nach Artikel 10? Wenn ja, bestätigen Sie den Weg über die amtliche Stelle oder das Gesetz, das ihn mit Garantien erlaubt.
5. Wenden Sie die Grundsätze an: Zweckbindung, Datenminimierung, Richtigkeit, Speicherbegrenzung und Sicherheit. Beim Export von Helio kann die Tortennotiz ein Gesundheitsanliegen offenbaren und ist ein Gesundheitsdatum einer besonderen Kategorie, wenn sie den Gesundheitszustand der Person offenbart; die Treuenummer hält die Datei personenbezogen, und die Impfliste braucht eine Bedingung nach Artikel 9 Absatz 2 wie Arbeitsmedizin oder, wo nationales Recht es erlaubt, Garantien des Beschäftigungsrechts.

Die Tortenspalte zeigt Datenminimierung in der Praxis. Ein Merkmal „Geburtstagstorte angefordert“ genügt; eine Notiz „glutenfrei“ offenbart ein Gesundheitsproblem und zieht den Export in Artikel 9.

:::warning Hashing ist keine Anonymisierung

Ein Hash oder Token ersetzt einen direkten Identifikator durch einen Wert. Bewahrt die Organisation einen Schlüssel, eine Zuordnungstabelle oder einen anderen Datensatz auf, der das Token einer Person zuordnen kann, sind die Daten pseudonymisiert und bleiben personenbezogene Daten. Behandeln Sie den Schlüssel als separates, zugriffsgeschütztes Gut mit eigener Aufbewahrungsfrist. Wird der Schlüssel vernichtet, prüfen Sie erneut, ob die verbleibenden Daten über Kombinationen von Merkmalen noch verknüpft werden können. Nennen Sie eine Datei nicht anonym in einem Vertrag, einer Datenschutzerklärung oder einem Anbieterfragebogen, ohne dass diese Neubewertung dokumentiert ist.

:::

## Die Grenzen richtig lesen

| Frage | Besondere Kategorie nach Artikel 9 | Daten über Straftaten nach Artikel 10 |
|---|---|---|
| Struktur | Verbot, dann Bedingungen in Artikel 9 Absatz 2 | Wegkontrolle durch amtliche Stelle oder erlaubendes Gesetz |
| Beispiele | Gesundheit, biometrische Vorlagen, Religion, Gewerkschaftszugehörigkeit | Verurteilungen, Straftaten, Sicherungsmaßregeln |
| Zusätzlicher Schritt | Rechtsgrundlage nach Artikel 6 plus Bedingung nach Artikel 9 Absatz 2 und Prüfung des Rechts nach Artikel 9 Absatz 4 | Amtliche Stelle oder Gesetz mit Garantien bestätigen |
| Typische Zuständigkeit | Personalwesen, klinische Teams, DSB | Sicherheit, Personalwesen, regulierte Funktionen |

Die Kategorien können sich in einer Datei überschneiden. Ein Protokoll zu einem Sicherheitsvorfall kann Gesundheitsangaben über eine verletzte Person und Notizen zu einer Polizeimeldung enthalten. Behandeln Sie jedes Element nach seiner eigenen Regel.

:::exam-lens Geltungsbereich, Kategorie und Bedingung trennen

Dieses Ziel verlangt, Geltungsbereich, Kategorie und Bedingung zu unterscheiden. Geltungsbereich: Sind die Informationen überhaupt personenbezogene Daten, oder wurden sie anonymisiert? Kategorie: Handelt es sich um gewöhnliche personenbezogene Daten, um besondere Kategorien nach Artikel 9 oder um Daten über Straftaten nach Artikel 10? Bedingung: Welche Rechtsgrundlage nach Artikel 6 und, wo nötig, welche Bedingung nach Artikel 9 Absatz 2 greift? Häufige Verwechslungen sind, einen Hash als anonym zu behandeln, jeden sensibel klingenden Umstand als besondere Kategorie zu behandeln, zu vergessen, dass Artikel 9 ein Verbot und keine Auswahlliste ist, und anzunehmen, eine Einwilligung allein löse eine Frage zu Artikel 10. Gehen Sie in dieser Reihenfolge vor: Prüfen Sie, ob die Information personenbezogen ist, ob Artikel 9 oder Artikel 10 gilt, und bestimmen Sie dann die passende Rechtsgrundlage und Bedingung.

:::
