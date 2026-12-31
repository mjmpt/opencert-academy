---
id: cism-l-3.a1
exam: cism
lang: de
title: Sicherheitsarchitektur an Vertrauen und Informationswegen ausrichten
summary: Übersetzen Sie Dienstrisiken in Architekturentscheidungen zu Identität, Daten, Grenzen und Wiederherstellung.
---
## Entwerfen Sie aus Dienst und Information

Sicherheitsarchitektur beschreibt Schutz von Systemen und Informationen in Technik, die Geschäftsdienste unterstützt. Sie übersetzt Ziele in Muster, Grenzen und Kontrollorte. Gute Architektur passt zu Unternehmensarchitektur und Dienstrisiko. Produkte oder Netzzonen reichen nicht, wenn Identität, Datennutzung, Verantwortung und Fehlerverhalten unklar bleiben.

Die Universitätsplattform enthält Informationen mit verschiedenen Zwecken. Studierendendaten dienen Verwaltung, Gesundheitsdaten Forschung, Partnerdateien kommen von extern. Architektur zeigt, welche Nutzer und Arbeitslasten zugreifen, wie Daten fließen und wie verhindert wird, dass Forschung Akten einem fremden Dienst offenlegt.

Beginnen Sie mit Dienstergebnis und Grenzen. Identifizieren Sie Geschäftseigentümer, Nutzergruppen, Informationswerte, Pflichten, technische Abhängigkeiten und Verfügbarkeit. Bilden Sie Ist- und Zielzustand ab. Bei neuem System beschreiben Sie Lebenszyklus und Annahmen. Wählen Sie keine Kontrollen, bevor Wege verstanden sind.

## Ordnen Sie Identität und Vertrauensgrenzen

An Vertrauensgrenzen müssen Identität, Berechtigung, Schutz und Zuständigkeit neu geprüft werden. Sie können zwischen Internet und Dienst, Forschungsteams, Universität und Partner oder Arbeitslast und Verwaltung liegen. Grenze ist sichtbar und hat Verantwortliche.

Fragen Sie an jeder Grenze, wer Zugriff startet, wie Identität bestätigt wird, welche Rechte nötig und wie Aktion protokolliert ist. Nutzer- und Arbeitslastidentitäten benötigen verschiedene Kontrollen. Ein Datenjob sollte nicht aus Bequemlichkeit dauerhafte Menschenanmeldung verwenden. Partner dürfen nicht mehr Zugriff bekommen als für vereinbarten Austausch nötig.

Netzzone allein beweist kein Vertrauen. Prüfen Sie Dienstidentität, starke Authentisierung, Berechtigungsprüfung und Datenbegrenzung. Rollen folgen Aufgabe und Freigabe. Kritische Administration ist von normaler Forschung zu trennen. Ausnahmen haben Grund, Eigentümer und Kontrolle.

## Folgen Sie Daten und Schutzbedarf

Datenfluss zeigt Erhebung, Ablage, Nutzung, Übertragung, Ableitung, Export und Löschung. Erfassen Sie Zweck und Empfänger an jedem Schritt. Datenklassifizierung und Pflicht bestimmen Schutz. Verschiedene Datensätze dürfen nicht allein deshalb vermischt werden, weil eine Plattform sie technisch verarbeiten kann.

Legen Sie fest, wo Partnerdateien geprüft und isoliert werden, bevor Forschung sie nutzt. Validieren Sie Format und Inhalt, begrenzen Sie Malware und kennzeichnen Herkunft. Export kann neue Offenlegung erzeugen. Eigentümer genehmigt Ziel und Empfänger, Protokolle zeigen, was freigegeben wurde. Löschregeln gelten auch für Arbeitskopien und abgeleitete Daten.

Schutzbedarf verändert sich, wenn Daten gesammelt, kombiniert, exportiert oder gelöscht werden. Legen Sie Klassifizierung, zulässige Nutzung, Aufbewahrung und Löschung fest. Verschiedene Datensätze brauchen möglicherweise getrennte Speicher, Rollen und Protokolle. Prüfen Sie, ob eine abgeleitete Analyse weiterhin identifizierbare Angaben enthält und ob sie für den vorgesehenen Forschungszweck verwendet werden darf.

## Planen Sie Fehlerverhalten ein

Architektur zeigt sichere Reaktion auf Ausfall oder Kompromittierung. Wenn Identität nicht erreichbar ist, darf ein Ersatzweg nicht automatisch jede Anmeldung erlauben. Wenn Protokollierung ausfällt, entscheidet der Eigentümer, ob Dienst pausiert, begrenzt oder mit späterem Nachweis fortgeführt wird. Wiederherstellung muss Berechtigungen und Datenintegrität prüfen, nicht nur Systeme starten.

| Architektursicht | Zu klärende Frage | Beispielnachweis |
| --- | --- | --- |
| Identität | Welche Nutzer und Arbeitslasten greifen zu? | Identitätsfluss und Rollenmodell |
| Daten | Was überschreitet Grenze und warum? | Datenfluss und Klassifizierung |
| Betrieb | Wer ändert, überwacht und unterstützt? | Rollenkarte und privilegierter Weg |
| Ausfall | Was ist sichere Reaktion? | Szenario und Wiederherstellungstest |
| Anbieter | Wer betreibt Komponente und Kontrolle? | Dienstgrenze und Vertrag |

## Erstellen Sie nutzbare Architekturentscheidungen

Architektur zeigt, welche Dienste Prozesse stützen. Forschung braucht fristgerechte Verarbeitung, Verwaltung kontrollierten Zugriff, Partner definierten Austausch. Abhängigkeiten können Identität, Speicher, Netz, Anbieter, Schlüssel und Personal umfassen. Für jede kritische Fähigkeit nennen Sie Eigentümer, Ausfallfolge und Alternativen.

Nutzen Sie verschiedene Sichten. Führung benötigt Fähigkeiten und wesentliches Risiko. Technik braucht Identitäten, Schnittstellen, Kontrollen und Fehlerwege. Entscheider sehen Zielkonflikte. Eine knappe, datierte Sicht mit Umfang ist hilfreicher als ein Bild ohne Eigentümer.

Dokumentieren Sie bedeutende Entscheidungen: Kontext, Optionen, Einschränkungen, Folgen und Freigabe. Weicht Entwurf von Standard ab, begründen und genehmigen Sie Ausnahme. Eine temporäre Abweichung erhält Ablauf und Prüfauslöser. Notfalllösung darf nicht zur undokumentierten Dauerarchitektur werden.

Architekturentscheidungen verschieben Risiko. Zentralisierte Identität verbessert Konsistenz, erzeugt aber gemeinsame Abhängigkeit. Getrennte Forschungs- und Verwaltungsumgebung senkt Exposition, steigert aber Betriebskomplexität. Partneranalyse spart Infrastruktur und erhöht Lieferantenaufsicht. Legen Sie Zielkonflikt dem Eigentümer vor, statt ein Muster generell sicher zu nennen.

## Prüfen Sie Architektur an realen Wegen

Verfolgen Sie einen repräsentativen Ablauf: Partnerupload, Identitätsprüfung, Quarantäne, Validierung, genehmigter Speicher, Analyse, Export und Löschung. Vergleichen Sie Entwurf mit Umsetzung und nennen Sie Kontrollverantwortliche. So finden Sie Grenzen, die ein statisches Diagramm verbirgt.

Nutzen Sie Bedrohungsszenarien. Was, wenn Partnerkonto kompromittiert, Akten auf Privatgerät exportiert, Identität bei Frist ausfällt oder Protokollierung nicht verfügbar ist? Der Entwurf zeigt, welche Schutzmaßnahmen wirken und wann ein Mensch entscheiden muss.

Vor Start prüfen Sie wichtige Kontrollen: Zugriffswege, genehmigte Speicherorte, Überwachung und Wiederherstellung. Danach prüfen Sie wesentliche Änderung. Neue Daten, Partner oder Abläufe können Annahmen entkräften.

## Wenden Sie die Prüfungsperspektive an

Bei Architektur bestimmen Sie Dienstziel, Werte, Datenwege, Identitäten, Grenzen, Abhängigkeiten und Fehlerverhalten. Sie muss zu Fähigkeiten und genehmigten Pflichten passen. Kontrolle ist sinnvoll, wenn Ort und Eigentümer ein bestimmtes Risiko behandeln.

Die beste Antwort klärt Annahmen und validiert Arbeitsablauf. Netzzonen sind keine vollständige Zugriffssteuerung und Diagramm kein Betriebsnachweis. Betrifft Zielkonflikt Geschäftsrisiko, legen Sie Optionen befugten Verantwortlichen vor und dokumentieren Entscheidung.

:::brief Prüfung der Forschungsplattform
Die Universität trennt Identität für Verwaltung und Forschung, prüft Partnerdateien vor Analyse und begrenzt Export auf genehmigte Prüfung. Wiederherstellungsübung testet Pipeline und Rechte. Architektur nennt Eigentümer jeder Grenze und Bedingungen für Neugestaltung.
:::

Die Architekturprüfung braucht klare Daten über Eigentümerschaft und Änderungen. Wenn ein Partner eine Schnittstelle aktualisiert oder ein neues Forschungsfeld hinzukommt, prüft die zuständige Person, ob Identität, Datenzweck und Exportregeln weiter passen. Der Change-Eintrag nennt betroffene Grenzen, Nachweise und Freigabe. So wird eine Änderung nicht allein als technische Versionserhöhung behandelt.

Bewahren Sie eine kurze Betriebskarte für Vorfallteams auf. Sie nennt Dienste, Eigentümer, wichtige Abhängigkeiten, sichere Ersatzwege und Kontakte. Detaillierte Informationen über Schutzmaßnahmen können beschränkt bleiben. Prüfen Sie nach einer Wiederherstellungsübung, ob die Karte den tatsächlichen Ablauf beschreibt. Eine veraltete Sicht kann die falsche Komponente als Ursache benennen und die Wiederherstellung verzögern.

Ein genehmigter Exportweg sollte auch eine Ausnahme oder einen Fehler behandeln. Kann der Zielbereich die Daten nicht verarbeiten, bleibt die Datei in geschützter Quarantäne und wird nicht automatisch an persönliche Speicherorte weitergeleitet. Benennen Sie eine fachliche Kontaktperson, die Freigabe und sichere Rückgabe steuert.

Der Eigentümer dokumentiert die Freigabe und den Prüfzeitpunkt.

Der Nachweis bleibt auffindbar.

Der Nachweis bleibt auffindbar, und die fachliche Freigabe benennt den Prüfzeitpunkt.
