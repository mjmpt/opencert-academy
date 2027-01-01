---
id: cippe-l-5Ac
exam: cippe
lang: de
title: "BYOD, Betriebsräte und Hinweisgebersysteme"
summary: "Erklärt, wie Sie ein BYOD-Programm entwerfen, das persönliche und dienstliche Daten trennt, wie Betriebsräte und Arbeitnehmervertretungen in die Entscheidung eingebunden werden und wie Sie einen Hinweisgeberkanal betreiben, der die Identität der meldenden Person schützt."
review:
  expert: { by: "Hermes German technical review AI", date: "2027-01-01" }
  second: { by: "Hermes German editorial review AI", date: "2027-01-01" }
status: published
---

:::brief Lumen Retail prüft Mobilgeräte und Hotline

Lumen Retail lässt 600 Beschäftigte in der Zentrale und 120 Gebietsleiterinnen und Gebietsleiter persönliche Telefone für dienstliche E-Mails, Freigaben und Filialbesuche nutzen. Das IT-Team möchte Mobile Device Management einsetzen, das Gerätekennungen, installierte Apps und den Standort lesen und bei Verlust das gesamte Telefon löschen kann. Parallel führt das Compliance-Team eine Hinweisgeber-Hotline ein und fragt, ob Meldungen im selben Fallsystem wie HR-Beschwerden gespeichert werden können. Der Betriebsrat hat zu beiden Plänen eine Unterrichtung verlangt.

:::

## Warum BYOD eine Datenschutzentscheidung ist

Bring Your Own Device sieht aus wie ein IT-Sparprojekt und verhält sich wie ein Datenschutzprojekt. Der Arbeitgeber gewinnt Flexibilität und geringere Hardwarekosten. Der Beschäftigte nutzt ein vertrautes Gerät und trägt nicht zwei Telefone mit sich. Das Compliance-Risiko entsteht, wenn dienstliche E-Mails, Kundenunterlagen und Freigabetoken neben persönlichen Fotos, privaten Nachrichten, Banking-Apps und Familienkalendern auf einem Gerät liegen.

Der Arbeitgeber ist in der Regel Verantwortlicher für die dienstlichen Daten. Der Beschäftigte, der diese Daten auf einem persönlichen Telefon verarbeitet, ist kein Auftragsverarbeiter. Ein Beschäftigter, der unter der Autorität des Arbeitgebers handelt, fällt unter Artikel 29 und nicht unter Artikel 28. Artikel 5 Absatz 2 macht den Verantwortlichen dafür verantwortlich, die Einhaltung nachzuweisen, und Artikel 32 verlangt angemessene technische und organisatorische Maßnahmen. Eine Richtlinie, die sagt, Beschäftigte müssen ihr Telefon sicher aufbewahren, ist keine Maßnahme. Verschlüsselung, Bildschirmsperre, Container-Trennung, Zugriffskontrollen und das Fernentfernen dienstlicher Daten sind Maßnahmen.

Die Frage der Rechtsgrundlage braucht eine klare Antwort. Für dienstliche Anwendungen, die der Beschäftigte für die Arbeit nutzen muss, sind Vertrag oder berechtigte Interessen realistischer als Einwilligung. Die Einwilligung in einem Arbeitsverhältnis ist aus denselben Gründen fragil wie in jedem anderen HR-Prozess: Der Beschäftigte sieht sich möglicherweise nicht in der Lage, abzulehnen. Die Leitlinien der Kommission sagen, dass die Einwilligung nicht freiwillig ist, wenn ein klares Ungleichgewicht besteht, und der EDSA-Leitfaden für kleine Unternehmen sagt, dass die Einwilligung frei, bestimmt, informiert und unmissverständlich sein muss. Wenn der Beschäftigte zwischen einem Firmen-Telefon und einem persönlichen Telefon wählen kann, ist die Wahl besser, aber der Weg über das persönliche Gerät braucht weiterhin eine Rechtsgrundlage für die Verarbeitung selbst.

Die Datenminimierung bestimmt das Design. Der Arbeitgeber braucht nicht die persönliche Kontaktliste, die Fotobibliothek oder installierte private Apps des Beschäftigten. Er muss wissen, dass das Gerät den Sicherheitsstandard erfüllt, dass der dienstliche Container verschlüsselt ist und dass dienstliche Daten entfernt werden können, wenn die Person ausscheidet. Erheben Sie nur, was diese Ziele unterstützt.

## Trennung entwerfen: Arbeitsprofil und selektive Löschung

Das technische Design sollte die Grenze zwischen dienstlichen und persönlichen Daten für beide Seiten sichtbar machen. Ein Container oder Arbeitsprofil hält dienstliche Apps und Daten in einem verwalteten Bereich, den der Arbeitgeber kontrollieren kann, während persönliche Apps und Dateien draußen bleiben. Die Tabelle stellt übliche Ansätze gegenüber.

| Designoption | Schwacher Ansatz | Besserer Ansatz |
|---|---|---|
| Geräteverwaltung | Vollständiger Geräteadministratorzugriff auf Apps, Dateien und Standort | Arbeitsprofil, das nur dienstliche Apps und dienstliche Daten verwaltet |
| Löschung bei Verlust | Fernlöschung des gesamten Telefons | Selektive Löschung des dienstlichen Containers, vorher erklärt |
| App-Bestand | Die vollständige Liste installierter Apps erheben | Nur verwaltete dienstliche Apps und die Betriebssystemversion erheben |
| Überwachung | Persönliche Nachrichten oder privates Browsen lesen | Zugriffe nur innerhalb des dienstlichen Containers protokollieren |
| Private Nutzung | Private Nutzung ganz verbieten oder ignorieren | Private Nutzung außerhalb des Containers nach klarer Richtlinie erlauben |
| Austritt | Dienstliche Daten auf dem Gerät lassen | Dienstkonto entfernen und Löschung bestätigen |

Die Richtlinie sollte in klarer Sprache sagen, was die IT sehen und tun kann. Beschäftigte müssen wissen, dass ein verlorenes Telefon das Entfernen dienstlicher E-Mails und Dateien auslöst und dass persönliche Fotos und Nachrichten von einer selektiven Löschung nicht berührt werden. Wenn die Organisation eine selektive Löschung technisch nicht garantieren kann, muss sie das vor der Registrierung sagen und nicht erst nach einem Diebstahl die Grenze entdecken.

Weitere Kontrollen gehören in den Standard: Mindestversion des Betriebssystems, Bildschirmsperre, Verschlüsselung, Multi-Faktor-Authentifizierung für dienstliche Apps, eine genehmigte App-Liste, das Blockieren von Kopieren und Einfügen zwischen Container und privater Seite, das Deaktivieren lokaler Sicherungen dienstlicher Daten und eine Regel, dass verlorene oder gestohlene Geräte innerhalb einer festgelegten Zeit gemeldet werden. Die Zeitgrenze ist eine Richtlinienentscheidung, keine gesetzliche Frist.

Die Richtlinie braucht auch einen Austrittsweg. Am letzten Arbeitstag entfernen Sie das Dienstkonto, bestätigen Sie, dass der Container weg ist, holen Sie Firmenvermögen zurück und sagen Sie der ausgeschiedenen Person, was auf dem Gerät bleibt. Bewahren Sie einen Nachweis der Entfernung auf. Wenn der Beschäftigte eine dienstliche App installiert hat, die Daten lokal außerhalb des Containers speichert, hat die Organisation eine Lücke zu schließen.

## Betriebsräte und Arbeitnehmervertretungen einbeziehen

Betriebsräte und ähnliche Arbeitnehmervertretungen stehen in einer anderen rechtlichen Ebene als die DSGVO. Ihre Rechte stammen aus nationalem Arbeitsrecht und Tarifverträgen. In einigen Mitgliedstaaten haben sie ein Informationsrecht; in anderen müssen sie angehört werden, bevor Überwachungstechnik eingeführt wird, und in einigen haben sie ein Mitbestimmungsrecht, das einer Zustimmung gleichkommt. Die DSGVO schafft diese Rechte nicht, und eine Betriebsvereinbarung liefert nicht von sich aus eine Rechtsgrundlage nach Artikel 6.

Artikel 88 gibt den Mitgliedstaaten Spielraum, spezifischere Regeln für Beschäftigungsverarbeitungen durch Gesetz oder Tarifvertrag zu erlassen. Seine Liste umfasst Einstellung, Erfüllung des Vertrags, Führung und Organisation der Arbeit, Gleichstellung und Vielfalt, Gesundheit und Sicherheit, Schutz des Eigentums des Arbeitgebers oder der Kunden, Beschäftigungsrechte und -leistungen sowie Beendigung. Artikel 88 Absatz 2 verlangt, dass diese Regeln geeignete und spezifische Maßnahmen zum Schutz der Menschenwürde, der berechtigten Interessen und der Grundrechte enthalten, insbesondere hinsichtlich Transparenz, Übermittlungen innerhalb einer Gruppe und Überwachungssystemen am Arbeitsplatz.

Für eine BYOD-Einführung lautet die praktische Abfolge: den Betriebsrat früh informieren, die Folgenabschätzung und den Richtlinienentwurf teilen, erklären, warum die gewählten Kontrollen verhältnismäßig sind und welche Alternativen verworfen wurden, und die Rückmeldungen sowie die vorgenommenen Änderungen dokumentieren. Dasselbe gilt für Standortverfolgung auf persönlichen Telefonen, Geräteverwaltungsagenten, Hotline-Systeme und jedes Überwachungswerkzeug. Eine späte Anhörung verwandelt ein technisches Projekt tendenziell in einen Streit über Vertrauen.

Die nationalen Unterschiede sind real. Ein Betriebsrat kann in einem Land ein gesetzliches Mitbestimmungsrecht bei der Einführung von Überwachungssoftware haben und in einem anderen nur ein Informationsrecht. Prüfen Sie lokales Recht und den anwendbaren Tarifvertrag. In Ländern ohne Betriebsrat können Arbeitnehmervertretungen oder Gewerkschaften dennoch Anhörungsrechte haben. Der DSB kann zur Datenschutzbewertung beraten, ersetzt aber nicht die Arbeitnehmervertretung.

## Hinweisgebersysteme: Eine Verarbeitung mit hohem Risiko

Ein Hinweisgeberkanal erfasst Meldungen über Betrug, Korruption, Sicherheitsversagen, Belästigung, Diskriminierung, Datenpannen und Vergeltung. Die Meldungen enthalten oft besondere Kategorien personenbezogener Daten über die meldende Person, die genannte Person oder Zeugen. Gesundheit, religiöser Glaube, Gewerkschaftszugehörigkeit, sexuelle Orientierung und Vorwürfe von Straftaten können alle in einer E-Mail auftauchen. Das macht den Kanal zu einer Verarbeitung mit hohem Risiko, die ein dokumentiertes Design verdient.

Die Rechtsgrundlage für eine private Hotline sind meist berechtigte Interessen nach Artikel 6 Absatz 1 Buchstabe f, gestützt auf eine Abwägung, die die Erwartung der meldenden Person auf Vertraulichkeit und die Rechte der genannten Person anerkennt. Wo Branchenrecht einen Meldkanal verlangt, kann eine rechtliche Verpflichtung nach Artikel 6 Absatz 1 Buchstabe c gelten. Eine öffentliche Stelle kann sich auf eine Aufgabe im öffentlichen Interesse oder eine rechtliche Verpflichtung stützen. Wenn eine Meldung besondere Kategorien enthält, braucht die Organisation eine Bedingung nach Artikel 9. Je nach nationalem Recht kommen die Bedingung für Rechtsansprüche nach Artikel 9 Absatz 2 Buchstabe f oder die Bedingung eines erheblichen öffentlichen Interesses nach Artikel 9 Absatz 2 Buchstabe g mit einem stützenden Gesetz in Betracht, manchmal auch die Beschäftigungsbedingung nach Artikel 9 Absatz 2 Buchstabe b. Daten über Straftaten in einer Meldung bringen zusätzlich Artikel 10 ins Spiel.

Die EU-Regeln zum Schutz von Personen, die Verstöße gegen Unionsrecht melden, die Richtlinie (EU) 2019/1937, legen Mindeststandards für interne Meldkanäle, Schutz vor Vergeltung und Vertraulichkeit der Identität der meldenden Person fest. Die Mitgliedstaaten haben sie in nationales Recht umgesetzt, und die Einzelheiten unterscheiden sich: Schwellenwerte für Organisationen, die einen Kanal haben müssen, die Stellen, die Meldungen erhalten, die Fristen für Rückmeldungen und die Ausnahmen für Rechts- und Sicherheitsdienste. Prüfen Sie die nationale Umsetzung, statt anzunehmen, der Richtlinientext allein genüge.

## Identität schützen und Meldungen bearbeiten

Identitätsschutz ist eine Designanforderung, kein Versprechen in einer Richtlinie. Eine meldende Person wird keinen Kanal nutzen, der die Meldung an die darin genannte Führungskraft weiterleitet. Nutzen Sie ein Fallmanagementsystem getrennt von der allgemeinen Personalakte, beschränken Sie den Zugriff auf benannte Ermittler, vergeben Sie eine Fallreferenz statt des Namens der meldenden Person in Betreffzeilen und führen Sie ein Protokoll darüber, wer den Datensatz geöffnet hat. Wenn eine Meldung anonym ist, nehmen Sie sie an und prüfen Sie, was untersucht werden kann.

Interessenkonfliktprüfungen zählen. Eine Meldung über eine Finanzdirektorin kann nicht von ihrer Stellvertretung bearbeitet werden. Entscheiden Sie im Voraus, wer übernimmt, wenn die übliche Empfängerperson genannt oder mit der Meldung verbunden ist. Unabhängige Ermittler oder ein externer Anbieter für sensible Fälle können das Risiko senken.

Die Bearbeitungsabfolge sollte schriftlich festgehalten werden:

1. Nehmen Sie die Meldung über den vertraulichen Kanal entgegen und bestätigen Sie den Eingang nach den nationalen Regeln.
2. Führen Sie eine Konfliktprüfung durch und benennen Sie einen Ermittler, der in der Meldung nicht genannt ist.
3. Sortieren Sie nach unmittelbarem Risiko: Sicherheit, Vernichtung von Beweisen, andauernder Schaden oder eine Straftat.
4. Planen Sie die Untersuchung, sammeln Sie nur relevante Beweise und befragen Sie Zeugen nach dem Need-to-know-Prinzip.
5. Halten Sie die meldende Person über den Fortgang auf dem Laufenden, soweit das Gesetz es verlangt und die Vertraulichkeit es erlaubt.
6. Entscheiden Sie über das Ergebnis, ergreifen Sie Abhilfemaßnahmen und dokumentieren Sie die Gründe.
7. Schließen Sie den Fall, legen Sie eine Aufbewahrungsfrist fest und löschen Sie die Akte nach Fristende.
8. Berichten Sie Statistiken an die Geschäftsleitung und den Betriebsrat, ohne Einzelpersonen zu identifizieren.

Die in einer Meldung genannte Person hat auch Rechte. Auskunfts-, Berichtigungs- und Löschungsersuchen müssen nach der DSGVO bearbeitet werden, aber nationales Recht kann diese Rechte während einer Untersuchung beschränken, und die Offenlegung der Identität der meldenden Person kann verweigert werden, wo die Vertraulichkeit geschützt ist. Wägen Sie das Recht auf ein faires Verfahren gegen das Versprechen der Vertraulichkeit ab und holen Sie Rechtsrat ein, bevor Sie Identitäten offenlegen.

## Die drei Themen bei Lumen Retail verbinden

Lumen kann die beiden Projekte auf einem Governance-Pfad führen, ohne die Systeme zusammenzulegen.

1. Ordnen Sie Geräte und Rollen zu. Legen Sie fest, dass der Arbeitgeber Verantwortlicher für dienstliche Daten im Container ist und dass die IT keine persönlichen App-Listen erhebt.
2. Wählen Sie ein containerisiertes Geräteverwaltungswerkzeug mit selektiver Löschung. Legen Sie eine kurze Aufbewahrung für Gerätekonformitätsprotokolle fest.
3. Schreiben Sie die BYOD-Richtlinie und einen Beschäftigtenhinweis, der erklärt, was die IT sehen kann, was eine Löschung entfernt und wie ein verlorenes Telefon gemeldet wird.
4. Erstellen Sie eine Folgenabschätzung für das Geräteverwaltungswerkzeug und für jede Standortfunktion, die Gebietsleiter nutzen.
5. Informieren Sie den Betriebsrat mit der Zusammenfassung der Bewertung, protokollieren Sie seine Fragen und ändern Sie die Richtlinie, wo die Rückmeldung ein reales Risiko zeigt.
6. Entwerfen Sie die Hotline in einem getrennten Fallsystem mit benannten Ermittlern, einer Konfliktregel, verschlüsseltem Zugriff und einer Aufbewahrungsfrist.
7. Schulen Sie Führungskräfte, eine Meldung zu erkennen, an den Kanal weiterzuleiten und sie nicht selbst zu untersuchen.
8. Prüfen Sie beide Systeme nach sechs Monaten anhand von Zugriffsprotokollen, Beschwerden und Fallstatistiken.

Das Ergebnis ist nicht null Risiko. Es ist eine Reihe dokumentierter Entscheidungen: Die IT sieht den dienstlichen Container und den Konformitätsstatus, der Beschäftigte hält persönliche Daten außerhalb der Reichweite des Arbeitgebers, der Betriebsrat hat einen Nachweis der Anhörung, und die Hotline schützt die Identität der meldenden Person mit Zugriffskontrollen, die geprüft werden können.

:::exam-lens Geräte-, Vertretungs- und Meldungsfragen trennen

Dieses Ziel verlangt von Ihnen, drei Entscheidungen zu trennen, die oft in einem Projekt zusammenkommen: was der Arbeitgeber auf einem persönlichen Gerät sehen darf, worüber Arbeitnehmervertretungen mitbestimmen dürfen und wie eine Meldung über Fehlverhalten geschützt wird. BYOD-Fragen drehen sich um Datenminimierung, Transparenz, selektive Löschung und Sicherheitsmaßnahmen. Betriebsratsfragen drehen sich um nationales Arbeitsrecht und Tarifverträge, nicht um die Rechtsgrundlage der DSGVO. Hinweisgeberfragen drehen sich um eine Rechtsgrundlage, Bedingungen nach Artikel 9 und Artikel 10, wenn die Meldung sensible Tatsachen enthält, Vertraulichkeit der meldenden Person und Zugriffskontrollen. Häufige Verwechslungen sind, die Zustimmung des Betriebsrats als Rechtsgrundlage zu behandeln, anzunehmen, die Einwilligung eines Beschäftigten in eine vollständige Telefonlöschung sei freiwillig, und Hotline-Aufzeichnungen im selben System wie gewöhnliche HR-Akten abzulegen.

:::

:::warning Eine Hotline, die die meldende Person identifiziert

Ein Hinweisgeberkanal versagt, wenn die Identität der meldenden Person für die in der Meldung genannte Person oder für die Führungskraft sichtbar ist, die das Postfach verwaltet. Führen Sie die Fallakte in einem getrennten System mit rollenbasiertem Zugriff, nutzen Sie eine Fallreferenz statt eines Namens, wo möglich, und protokollieren Sie, wer die Datei geöffnet hat. Wenn nationales Recht eine Offenlegung während einer Untersuchung verlangt, holen Sie Rechtsrat ein und dokumentieren Sie die Entscheidung. Versprechen Sie Vertraulichkeit nur in dem Umfang, in dem die Organisation sie tatsächlich leisten kann.

:::
