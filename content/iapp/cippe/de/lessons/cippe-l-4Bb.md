---
id: cippe-l-4Bb
exam: cippe
lang: de
title: "Datenschutz durch Technikgestaltung und durch datenschutzfreundliche Voreinstellungen"
summary: "Erklärt Artikel 25 und die Leitlinien 4/2019 des EDSA, trennt Gestaltungsmaßnahmen von schützenden Voreinstellungen und arbeitet eine Produktgestaltungsprüfung durch, die testet, was geschieht, wenn eine Nutzerin nichts ändert."
review:
  expert: { by: "Hermes German technical review AI", date: "2027-01-01" }
  second: { by: "Hermes German editorial review AI", date: "2027-01-01" }
status: published
---

:::brief Trellis Health: die Buchungs-App

Trellis Health betreibt 12 Kliniken und führt eine Buchungs-App für Patienten ein. Im ersten Stand sind neue Patientenprofile standardmäßig für andere Patienten sichtbar, die App lässt die Standortverfolgung nach dem Check-in eingeschaltet, und Marketingnachrichten sind vorausgewählt. Der Produktmanager sagt, das Team werde zum Start eine Datenschutzerklärung und in der nächsten Version eine Einstellungsseite ergänzen. Der Datenschutzbeauftragte verlangt eine Gestaltungsprüfung vor dem Pilotbetrieb, weil die Voreinstellungen bereits entscheiden, wie viele Daten die App erhebt und wer sie sehen kann.

:::

## Artikel 25(1): Garantien in die Gestaltung einbauen

Artikel 25(1) verlangt vom Verantwortlichen, geeignete technische und organisatorische Maßnahmen wie Pseudonymisierung umzusetzen, die darauf ausgelegt sind, die Grundsätze des Datenschutzes wirksam zu machen. Die Maßnahmen müssen sowohl bei der Festlegung der Mittel der Verarbeitung als auch bei der Verarbeitung selbst umgesetzt werden. Die Pflicht ist nicht durch ein nach dem Start geschriebenes Dokument erfüllt.

Die Faktoren in Artikel 25(1) sind der Stand der Technik, die Implementierungskosten, die Art, der Umfang, die Umstände und die Zwecke der Verarbeitung sowie die Risiken mit unterschiedlicher Wahrscheinlichkeit und Schwere für natürliche Personen. Eine Buchungs-App, die Gesundheitsdaten verarbeitet, braucht stärkere Kontrollen als ein öffentlicher Veranstaltungskalender. Die Maßnahmen sollten Grundsätze wie Datenminimierung umsetzen und Garantien in die Verarbeitung integrieren, damit die Anforderungen der Verordnung erfüllt werden.

Die Leitlinien 4/2019 des EDSA zu Artikel 25 erklären, dass es beim Datenschutz durch Technikgestaltung darum geht, wie der Verantwortliche Architektur, Prozesse und Einstellungen wählt. Pseudonymisierung, Zugriffskontrollen, getrennte Datenbanken, automatische Löschung und klare Datenmodelle sind Gestaltungsentscheidungen. Das gilt auch für die Entscheidung, ein Feld überhaupt zu erheben.

## Artikel 25(2): standardmäßig nur das Notwendige

Artikel 25(2) behandelt, was geschieht, wenn die betroffene Person nichts tut. Der Verantwortliche muss Maßnahmen umsetzen, damit standardmäßig nur die für den jeweiligen Zweck notwendigen personenbezogenen Daten verarbeitet werden. Das gilt für die Menge der erhobenen Daten, den Umfang der Verarbeitung, die Speicherdauer und die Zugänglichkeit. Insbesondere dürfen personenbezogene Daten standardmäßig nicht einer unbestimmten Zahl von Personen ohne Eingreifen der betroffenen Person zugänglich gemacht werden.

Hier finden viele Produktprüfungen das eigentliche Problem. Eine Einstellungsseite, mit der ein Patient sein Profil verbergen kann, erfüllt Artikel 25(2) nicht, wenn das Profil öffentlich bleibt, bis der Patient handelt. Die Voreinstellung muss die schützende Einstellung sein. Die Standortverfolgung muss enden, wenn sie nicht mehr nötig ist, Marketingoptionen müssen abgehakt sein, und die Aufbewahrung muss nach einem Plan laufen und nicht durch manuelles Aufräumen.

Voreinstellungen wirken auch auf Sicherheit und Zugriff. Ein Mitarbeiterportal, das jede Patientenakte jedem Empfangsmitarbeiter zeigt, bis jemand eine Rolle ändert, ist kein Datenschutz durch Voreinstellungen. Rollenbasierter Zugriff, minimal notwendige Felder und kurze Standard-Speicherdauern sind Gestaltungsmaßnahmen, die ohne Handeln der Nutzer greifen.

## Was die Leitlinien 4/2019 des EDSA erwarten

Die Leitlinien 4/2019 des EDSA behandeln Artikel 25 als fortlaufende Pflicht über den gesamten Lebenszyklus. Verantwortliche sollten in der Gestaltungsphase handeln, bevor die Verarbeitung beginnt, und weiter prüfen, wenn sich Verarbeitung oder Risiko ändern. Die Leitlinien verbinden Artikel 25 mit dem Grundsatz der Rechenschaftspflicht: Der Verantwortliche muss zeigen können, warum eine Maßnahme gewählt wurde und wie sie wirkt.

Zwei Unterscheidungen zählen. Durch Technikgestaltung betrifft die Fähigkeiten des Systems: was es erheben, verknüpfen, offenlegen oder aufbewahren kann. Durch Voreinstellungen betrifft die tatsächliche Konfiguration, die ein Nutzer vorfindet: was erhoben, sichtbar und aufbewahrt wird, wenn keine Wahl getroffen wird. Ein gut gestaltetes System kann an den Voreinstellungen scheitern, wenn die ausgelieferten Einstellungen freizügig sind.

Artikel 25(3) erlaubt, einen genehmigten Zertifizierungsmechanismus nach Artikel 42 als Element für den Nachweis der Einhaltung von Artikel 25(1) und (2) zu nutzen. Die Zertifizierung ersetzt nicht die eigene Beurteilung des Verantwortlichen. Sie ergänzt Nachweise.

## Eine Gestaltungsprüfungstabelle für Trellis

Die Tabelle übersetzt den ersten Stand in konkrete Entscheidungen. Jede Zeile nennt den betroffenen Grundsatz und die vor dem Pilotbetrieb nötige Änderung.

| Funktion | Voreinstellung im ersten Stand | Betroffener Grundsatz | Erforderliche Änderung |
|---|---|---|---|
| Sichtbarkeit des Patientenprofils | Für alle Patienten sichtbar | Datenminimierung, Vertraulichkeit | Standardmäßig privat, Freigabe je Kontakt mit Einwilligung |
| Standortverfolgung | Nach dem Check-in eingeschaltet | Datenminimierung, Speicherbegrenzung | Bei Bedarf fragen, nach dem Termin beenden, kurze Aufbewahrung |
| Marketingnachrichten | Vorausgewählt | Fairness, Einwilligung | Abgehakt, getrennte Wahl von Servicenachrichten |
| Terminverlauf | Unbegrenzt aufbewahrt | Speicherbegrenzung | Aufbewahrungsplan mit automatischer Löschung |
| Analyse-SDK | Erhebt Kontakte und Gerätekennungen | Datenminimierung | Kontaktzugriff entfernen, Kennungen minimieren |

Die erste Zeile ist das deutlichste Versagen. Ein Patient, der die Einstellungsseite nie öffnet, hat nicht gewählt, Gesundheitsinformationen mit anderen Patienten zu teilen. Die Lösung ist keine bessere Information, sondern eine andere Voreinstellung. Dieselbe Logik gilt für das Analyse-SDK: Braucht die App die Kontaktliste nicht, um einen Termin zu buchen, sollte die Gestaltung sie nicht anfordern.

## Technische und organisatorische Maßnahmen

Der Kleinunternehmensleitfaden des EDSA zur Sicherung personenbezogener Daten beschreibt Sicherheit als geeignete technische und organisatorische Maßnahmen, die ein dem Risiko angemessenes Schutzniveau gewährleisten, angepasst an den Kontext, den Stand der Technik und das Risiko für natürliche Personen. Artikel 25 verwendet für die Gestaltung eine ähnliche Gruppe von Faktoren.

Technische Maßnahmen umfassen Verschlüsselung, Pseudonymisierung, Zugriffskontrolle, Protokollierung, Sicherung und automatische Löschung. Organisatorische Maßnahmen umfassen Richtlinien, Schulung, klare Zuständigkeit für Einstellungen, Änderungskontrolle und Anbieterprüfung. Eine Gestaltungsprüfung sollte beides prüfen. Eine verschlüsselte Datenbank mit einem gemeinsamen Administratorkonto erlaubt weiterhin übermäßigen Zugriff. Eine strenge Zugriffsrichtlinie ohne Protokollierung kann nicht zeigen, wer eine Akte angesehen hat.

## Gestaltungsentscheidungen belegen

Der Verantwortliche muss belegen, dass die Maßnahmen bewusst gewählt wurden und noch wirken. Nützliche Nachweise sind die Gestaltungsdokumentation, das Dateninventar für die Funktion, der Rat des DSB, eine etwaige DSFA, die Konfigurationsgrundlinie, Testergebnisse für ein frisches Konto und das Änderungsprotokoll späterer Versionen.

Testen Sie die Voreinstellungen, nicht nur die Einstellungsseite. Legen Sie ein neues Patientenkonto an, ändern Sie nichts und halten Sie fest, was sichtbar, erhoben und aufbewahrt wird. Wiederholen Sie den Test nach jeder Version, die Berechtigungen oder Aufbewahrung berührt. Wird eine Zertifizierung nach Artikel 25(3) genutzt, bewahren Sie die Geltungsbereichserklärung auf und prüfen Sie, ob die zertifizierten Funktionen mit dem laufenden Stand übereinstimmen.

:::predict Eine Klinik-App lässt Patienten wählen, wer ihre Termindetails sehen kann. Standardmäßig lautet die Einstellung „für alle Patienten sichtbar". Ein Patient öffnet die Einstellungsseite nie. Erfüllt die Gestaltung Artikel 25(2)?

Nein. Standardmäßig sollten personenbezogene Daten nicht einer unbestimmten Zahl von Personen ohne Eingreifen der betroffenen Person zugänglich sein. Das Schweigen des Patienten ist kein Eingreifen. Die Voreinstellung sollte privat sein, mit Freigabe erst nach einer bewussten Wahl.

:::

## Durchgearbeitete Entscheidungsfolge für Trellis

1. Listen Sie die Daten auf, die die Funktion erhebt, den Zweck jedes Feldes und wer sie sehen kann. Entfernen Sie Felder, die für die Buchung oder die Versorgung nicht nötig sind.
2. Setzen Sie die Voreinstellungen: privates Profil, Standort aus, sofern nicht nötig, Marketing aus, kürzeste praktikable Aufbewahrung.
3. Ergänzen Sie technische Kontrollen: rollenbasierten Zugriff, Verschlüsselung, Audit-Protokollierung und automatische Löschung.
4. Testen Sie ein neues Konto, ohne Einstellungen zu ändern, und halten Sie fest, was geschieht.
5. Schreiben Sie die Gestaltungsdokumentation: Grundsatz, gewählte Maßnahme, Grund, Zuständige, Prüfdatum.
6. Öffnen Sie die Prüfung neu vor jeder Version, die eine Datenquelle, einen Empfänger oder einen neuen Zweck hinzufügt.

:::exam-lens Gestaltung, Voreinstellung und Nachweis

Dieses Lernziel verlangt, Datenschutz durch Technikgestaltung von Datenschutz durch Voreinstellungen zu trennen und zu erkennen, wann eine Einstellung und nicht eine Richtlinie das Problem schafft. Durch Technikgestaltung betrifft, wie das System gebaut ist und welche Grundsätze die Maßnahmen umsetzen. Durch Voreinstellungen betrifft, was geschieht, wenn der Nutzer nichts tut: wie viel erhoben wird, wie lange es aufbewahrt wird und wer es sehen kann. Häufige Verwechslungen sind: eine Datenschutzerklärung oder eine Einstellungsseite als Ersatz für eine schützende Voreinstellung zu behandeln, anzunehmen, Einwilligung heile übermäßige Erhebung, und Artikel 25 als einmalige Aufgabe zum Start zu betrachten. Ein Fall kann eine Produktentscheidung nennen und fragen, welche Änderung Artikel 25 erfüllt; wählen Sie die Änderung am System oder an der Voreinstellung, nicht die Änderung am Wortlaut.

:::
