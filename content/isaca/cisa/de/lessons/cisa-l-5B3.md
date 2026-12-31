---
id: cisa-l-5B3
exam: cisa
lang: de
title: Sicherheitstestwerkzeuge und -verfahren bewerten
summary: Ein Schwachstellenscan findet wenig, weil wichtige Server keine Authentifizierung zulassen. Leitung deutet die geringe Zahl als abgeschlossene Behebung.
---
:::brief Arbeitssituation
Ein Schwachstellenscan meldet wenige Befunde, weil er sich bei wichtigen Servern nicht authentifizieren kann. Die Leitung wertet die geringe Anzahl als Beleg abgeschlossener Behebung. Scanumfang, Zugangsdaten, Ausnahmen und Assetinventar wurden nicht abgeglichen.
:::
## Test für eine konkrete Frage wählen
Sicherheitstests bewerten Kontrollen, Schwächen und Exposition. Ein Werkzeug liefert innerhalb konfigurierter Fähigkeiten und Grenzen Belege, aber nicht automatisch ein Gesamturteil. Definieren Sie zuerst Prüfungsfrage, Assets, Kriterien, Genehmigung und zulässige Auswirkung.

Verschiedene Methoden beantworten unterschiedliche Fragen. Konfigurationsprüfung vergleicht Einstellungen mit Anforderungen. Schwachstellenscan sucht unter festgelegten Bedingungen bekannte Schwächen. Penetrationstest untersucht, ob ausgewählte Schwächen zu Wirkung verbunden werden können. Codeprüfung untersucht Implementierung. Soziale Tests bewerten ausgewählte menschliche Abläufe. Gespräche und Dokumente schaffen Kontext, belegen aber allein keinen technischen Betrieb.

Wählen Sie Methode nach Risiko, Kritikalität, Umgebung und Änderungstoleranz. Produktionstests müssen möglicherweise koordiniert werden, um Ausfall zu vermeiden. Testumgebung kann von Produktion abweichen. Dokumentieren Sie Grenzen, Annahmen und ausgeschlossene Assets, damit die Aussagekraft klar ist.
## Genehmigung und Umfang steuern
Tests brauchen schriftliche Freigabe, klare Grenzen, Kontakte, Zeit, erlaubte Methoden, Datenbehandlung und Abbruchbedingungen. Legen Sie Systeme, Konten, Netze, Anbieter und Umgebungen fest. Bestätigen Sie Befugnis für Dritt- oder Hostingdienste und Beachtung der Anbieterregeln.

Vergleichen Sie Testumfang mit Assetinventar und Geschäftsservicekarte. Prüfen Sie Ausnahmen, unerreichbare Ziele, ungetestete Segmente und Zugangsdatenbedarf. Im Fall wurden wichtige Server nicht authentifiziert getestet. Diese Begrenzung muss erkennbar sein, bevor Leitung geringe Befundzahl nutzt.

Testergebnisse können sensible Architektur oder ausnutzbare Schwächen zeigen. Prüfen Sie Speicherung, Verteilung, Aufbewahrung, Zugriff und sichere Vernichtung. Kritische Befunde sind zeitnah zu eskalieren. Der Testplan klärt außerdem Umgang mit möglicher Produktionswirkung.
## Werkzeuge und Durchführung validieren
Prüfen Sie Werkzeugwahl, Konfiguration, Updates, Kennungen, Plugins, Signaturen, Profile und Ausgabe. Sind Bedienende kompetent und Werkzeuggrenzen bekannt? Vergleichen Sie Konfiguration mit Genehmigung und untersuchen Sie Fehler, unerreichbare Assets und übersprungene Tests.

Bewerten Sie beim Scan authentifizierte und nicht authentifizierte Abdeckung, Netzstandorte, Asset-Erkennung, Ausnahmen und Häufigkeit. Zugangsdaten müssen sicher und mit angemessenen Rechten bereitgestellt werden. Ohne Kennungen können lokale Konfiguration und Patchstand fehlen. Zu weitgehende Scanrechte schaffen umgekehrt unnötiges Risiko.

Testen Sie ausgewählte Befunde und Nichtbefunde. Prüfen Sie Ergebnisse manuell oder mit unabhängigen Belegen. Untersuchen Sie Fehlalarme, übersehene Schwächen, Duplikate, Schweregradzuordnung und Behebungsstatus. Als geschlossen markierte Befunde müssen erneut getestet oder durch Nachweis der Behebung gestützt sein.
## Ergebnisse im Kontext deuten
Schweregrad ist Eingabe für Priorisierung, kein vollständiges Risiko. Berücksichtigen Sie Ausnutzbarkeit, Exposition, Daten, Kritikalität, kompensierende Kontrollen und Bedrohung. Eigentümer und Termine müssen feststehen. Ausnahmen sind zu genehmigen und regelmäßig neu zu bewerten.

Ein sauberer Bericht kann wirksame Schutzmaßnahmen, unvollständigen Umfang, schwache Erkennung oder ungeeigneten Test bedeuten. Vergleichen Sie Ergebnisse mit Inventar, Konfiguration, Vorfällen, Änderungen und anderen Beurteilungen. Suchen Sie unerklärte Lücken. Berichte zeigen Abdeckung und Grenzen, nicht nur Summen.
| Testnachweis | Unterstützt Aussage über | Belegt allein nicht |
| --- | --- | --- |
| Scanübersicht | Befunde im konfigurierten Umfang | Vollständige Abdeckung aller Assets |
| Authentifizierungsprotokoll | Zugriff auf ausgewählte lokale Details | Richtige Prüfung jeder Konfiguration |
| Penetrationstest | Ergebnisse definierter Pfade | Fehlen weiterer ausnutzbarer Pfade |
| Behebungsticket | Korrektur wurde erfasst | Änderung wurde installiert und geprüft |
| Nachtest | Ausgewählter Fehler trat nicht erneut auf | Verwandte Schwächen sind behoben |
## Beleggestützte Schlussfolgerung ziehen
Gleichen Sie Serverziele mit Inventar ab und prüfen Sie erfolgreiche Authentifizierung. Untersuchen Sie Fehler und Ausnahmen. Wählen Sie repräsentative Systeme zur Konfigurationsprüfung und vergleichen Sie Behebungsakten mit aktivem Zustand. Was sollte die geringe Zahl laut Leitung zeigen, und wurden Grenzen mitgeteilt?

Berichten Sie, ob Testprogramm genehmigt, risikobasiert, technisch zuverlässig und mit Behebung verbunden ist. Bei Lücken benennen Sie betroffene Systeme und Entscheidungswirkung. Empfehlungen können authentifizierte Tests, Umfangsabgleich, transparente Berichte und unabhängige Prüfung umfassen. Nachprüfung bestätigt Test der Zielsysteme und Bearbeitung der Befunde.
## Behebungspriorität und Abschluss bewerten
Tests helfen nur, wenn Befunde zu fundiertem Handeln führen. Prüfen Sie Eigentümer, Schweregrad, Termine, Risikoannahme und Eskalation. Vergleichen Sie Warteschlange mit Kritikalität und Exposition. Niedriger Wert an exponiertem Service kann vor höherem Wert isolierten Systems zu beheben sein.

Ziehen Sie geschlossene Befunde heran und prüfen Sie Änderung im Zielsystem. Wurde unter gleichen Bedingungen nachgetestet und wurden weitere Vorkommen erkannt? Bei Risikoannahme untersuchen Sie Freigabe, Assets, Ablauf oder Neubewertung und kompensierende Kontrollen. Überfällige hohe Risiken müssen Leitung erreichen.

Beim Scan ohne Anmeldung prüfen Sie, ob die Organisation Behebung wegen falscher Annahmen verzögerte. Vergleichen Sie Bericht mit Anmeldeerfolg, Eigentümern und bekanntem Patchzustand. „Kein Befund“ darf nicht mit „keine Schwäche“ verwechselt werden.
## Testergebnisse Eigentümern zuordnen
Berichte sollen Assets in verständlicher Form nennen. Vergleichen Sie Hostnamen, Adressen, Cloudkennungen und Zeitpunkte mit aktuellem Inventar. Lösen Sie Duplikate und stillgelegte Assets auf und prüfen Sie dynamische Adressen. Befunde müssen dem Team zugewiesen sein, das ändern kann.

Schützen Sie Kennungen für Testwerkzeuge. Zugangsdaten müssen beschränkt, genehmigt gespeichert, erforderlichenfalls rotiert und nach Nutzung entfernt werden. Prüfen Sie Zugriffsprotokoll und Testkonfiguration auf Geheimnisse in Berichten oder Skripten. Ein vollständiger Scan schafft ein neues Risiko, wenn Zugangsdaten offengelegt werden.
## Testumfang und Vertrauen klar berichten
Bericht nennt Datum, Umgebung, Methode, Ausnahmen, Anmeldestatus und wesentliche Grenzen. Eigentümer sollen betroffene Systeme erkennen, ohne dass unbeschränkte Leserschaft sensible Ausnutzungsdetails erhält. Trennen Sie bestätigte Schwäche, Verdacht und ungetesteten Bereich. So wird eine Teilprüfung nicht als vollständige Zusicherung verstanden.
Bei einem begrenzten Penetrationstest sollten Zielsysteme, Testfenster, erlaubte Techniken und Abbruchbedingungen schriftlich feststehen. Eine Testperson, die in ein Drittanbietersystem gelangt, kann eine vereinbarte Grenze überschreiten, selbst wenn der Weg technisch möglich ist. Prüfen Sie deshalb Genehmigungen und Kontaktwege vor dem Start. Während der Durchführung sichern Sie Zeit, Werkzeugversion, Ziel und reproduzierbare Beobachtung, ohne unnötige produktive Daten zu kopieren. Ein reproduzierbarer Befund wird mit Eigentümer und Geschäftsrisiko verbunden. Nach der Behebung bestätigt ein gezielter Retest, dass der konkrete Fehler geschlossen ist und kein unerwünschter Nebeneffekt entstand.
:::exam-lens Den Test selbst prüfen
Bewerten Sie Ziel, Genehmigung, Umfang, Konfiguration, Kompetenz, Belegqualität, Grenzen und Nachverfolgung. Werkzeugausgabe trägt nur dann Prüfungssicherheit, wenn Methode und Abdeckung verstanden sind.
:::
