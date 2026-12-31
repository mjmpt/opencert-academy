---
id: cism-l-3.b2
exam: cism
lang: de
title: Prüfen, ob Kontrollen wie vorgesehen entworfen sind und funktionieren
summary: Legen Sie Prüfungen fest, bewerten Sie Belege und verfolgen Sie Feststellungen bis zur bestätigten Behebung.
---

## Prüfen Sie das Kontrollziel, nicht nur den Vorgang

Eine Kontrollprüfung liefert Belege dazu, ob eine Schutzmaßnahme angemessen entworfen wurde und im Betrieb funktioniert. Genehmigungsnachweise sind wichtig. Sie zeigen jedoch nicht, dass die bereitgestellte Konfiguration der Entscheidung entspricht oder das Kontrollziel erreicht. Eine Prüfung braucht klaren Umfang, Methode, Zeitraum und Bewertungskriterien.

Die Firewalländerung ist genehmigt und das Ticket geschlossen. Das belegt Aktivitäten im Arbeitsablauf. Der Ausfall der Partnerverbindung deutet darauf hin, dass die Umsetzung den Servicebedarf möglicherweise nicht erfüllt. Vergleichen Sie genehmigte Regel, aktuelle Konfiguration, benötigten Datenverkehr und beobachtetes Verhalten. Ursache kann ein Umsetzungsfehler, ein falscher Entwurf, eine Prüflücke oder eine genehmigte Einschränkung sein, die dem Serviceverantwortlichen nicht bekannt war.

Beschreiben Sie zuerst, was die Kontrolle leisten soll. Hier könnte das Ziel sein, einen bestimmten Partnerdienst zuzulassen und andere Wege zu sperren. Ermitteln Sie Quelle, Ziel, Protokoll, Eigentümer und Geschäftszweck. Bestimmen Sie dann, welche Belege sowohl den vorgesehenen Zugriff als auch die Sperre nicht genehmigten Verkehrs zeigen.

## Trennen Sie Entwurfs- und Betriebswirksamkeit

Die Entwurfswirksamkeit fragt, ob eine Kontrolle das Risiko mindern kann, wenn sie wie beschrieben umgesetzt wird. Die Betriebswirksamkeit fragt, ob sie tatsächlich umgesetzt und im relevanten Zeitraum konsistent ausgeführt wurde. Eine Kontrolle kann eine Prüfung bestehen und die andere nicht.

Eine Firewallregel kann sinnvoll sein, aber an der falschen Schnittstelle liegen. Die Konfiguration kann stimmen und später ohne Freigabe geändert werden. Sie kann wie vorgesehen arbeiten, aber einen zweiten Pfad nicht abdecken. Legen Sie fest, welche Frage die Prüfung beantwortet. Melden Sie nicht pauschal „wirksam“, wenn nur ein Konfigurationsbeispiel untersucht wurde.

Begrenzen Sie die Prüfung auf Service, Umgebung, Personen, Zeitraum und Kontrollinstanzen. Ist die Grundgesamtheit groß, dokumentieren Sie Stichprobenverfahren und Grenzen. Beziehen Sie Änderungen, Ausnahmen und fehlgeschlagene Vorgänge ein, soweit sie relevant sind. Ein einzelner erfolgreicher Test belegt einen möglichen Pfad, aber keinen konsistenten Betrieb.

| Prüfschritt | Möglicher Beleg | Häufige Grenze |
| --- | --- | --- |
| Anforderung bestätigen | Genehmigte Regelabsicht und Servicebedarf | Die Genehmigung kann auf unvollständigen Anforderungen beruhen |
| Umsetzung prüfen | Aktuelle Konfiguration des bereitgestellten Geräts | Eine Momentaufnahme zeigt nicht den früheren Betrieb |
| Verhalten testen | Erfolgreiche Partnertransaktion und blockierter unzulässiger Pfad | Die Testumgebung kann von Produktion abweichen |
| Änderungshistorie prüfen | Protokolle und Tickets des Zeitraums | Einträge können Änderungen außerhalb des Prozesses auslassen |
| Korrektur bestätigen | Wiederholungstest nach Behebung | Ticketabschluss ist kein erneuter Test |

## Wählen Sie eine verlässliche Methode

Prüfungen können Inspektion, Beobachtung, Befragung, Wiederholung, Konfigurationsanalyse und Nachverfolgung von Transaktionen umfassen. Wählen Sie eine Methode passend zum Ziel. Die Frage an einen Betreiber, ob eine Kontrolle funktioniert, ist eine Befragung. Sie kann nützlich sein, doch unabhängige Belege stärken die Aussage. Verhindert fehlender Zugriff eine Inspektion, melden Sie die Einschränkung, statt Erfolg oder Scheitern zu unterstellen.

Sammeln Sie für die Partnerverbindung die genehmigte Anforderung, aktuelle Regel, Bereitstellungshistorie und Serviceprotokolle. Bestätigen Sie, dass der Test die richtige Umgebung nutzt und den erwarteten Verkehr erkennt. Wiederholen Sie mit dem Serviceverantwortlichen eine repräsentative Transaktion. Prüfen Sie, ob Verkehr außerhalb des genehmigten Zwecks gesperrt bleibt. Vermeiden Sie während der Beweiserhebung weitreichende Änderungen.

Bewahren Sie die Integrität der Belege. Notieren Sie, wer sie wann und aus welchem System erhoben hat und wie sie zur Prüfung passen. Schützen Sie sensible Konfigurationen und Protokolle. Ein Screenshot braucht genug Kontext für Quelle und Zeitpunkt. Ein beschnittenes Bild ohne Herkunftsnachweis stützt eine Feststellung kaum.

## Bewerten Sie Ergebnisse angemessen

Ein Prüfergebnis nennt Beleg, Schlussfolgerung, Umfang, Grenzen und Folgeschritte. Ist die Partnerverbindung blockiert, kann die Kontrolle zu restriktiv oder falsch konfiguriert sein. Ist ein nicht genehmigter Pfad offen, erfüllt sie ihr Sicherheitsziel möglicherweise nicht. Ist ein System während der Prüfung nicht verfügbar, kann das Ergebnis offenbleiben. Wählen Sie eine Kategorie, die den bestätigten Sachverhalt beschreibt.

Machen Sie nicht jede Abweichung automatisch zu einem hohen Risiko. Ermitteln Sie betroffenen Service, Daten, Dauer, vorhandene Schutzmaßnahmen und mögliche Geschäftsfolgen. Spielen Sie wiederkehrende Abweichungen aber auch nicht herunter. Ein isoliert geringes Problem kann auf einen systemischen Fehler im Änderungsverfahren hinweisen.

Besprechen Sie Feststellungen mit Kontroll- und Risikoeigentümer. Betreiber können technischen Kontext erklären. Der Risikoeigentümer entscheidet im Rahmen seiner Befugnis über Behandlung. Prüfer sollten ihre Unabhängigkeit bei der Schlussfolgerung bewahren. Ein Widerspruch wird mit Belegen und dokumentierter Prüfung geklärt, nicht durch Anpassung des Ergebnisses an einen Projekttermin.

## Verfolgen Sie Korrekturen bis zum Beleg

Eine Feststellung braucht einen benannten Eigentümer, Termin, Behebungsplan und gegebenenfalls eine vorläufige Schutzmaßnahme. Legen Sie fest, welcher Beleg die Korrektur bestätigt. Ein als erledigt markiertes Ticket reicht nicht, wenn die Kontrolle weiter fehlschlägt. Testen Sie den betroffenen Pfad erneut und bestätigen Sie die benötigte Geschäftsfunktion.

Kann eine Feststellung nicht rechtzeitig behoben werden, bewertet der Eigentümer das Restrisiko und beantragt eine Entscheidung. Nach Governance-Regeln kann eine befristete Ausnahme passen. Sie braucht Begründung, Schutzmaßnahmen, Freigabe und einen Prüfauslöser. Verknüpfen Sie den Prüfdatensatz mit dieser Entscheidung.

Untersuchen Sie wiederkehrende Probleme. Mehrere Firewallfeststellungen können auf schwachen Änderungsentwurf, unvollständiges Inventar oder unklare Verantwortung hinweisen. Beheben Sie die gemeinsame Ursache, statt jedes Ticket isoliert zu schließen. Managementberichte sollten offene Feststellungen mit hoher Wirkung, Alter, fehlgeschlagene Wiederholungstests und Abhängigkeiten zeigen.

## Planen Sie ein ausgewogenes Prüfprogramm

Ein Prüfplan priorisiert Kontrollen nach Risiko, Änderungen, früheren Ergebnissen und benötigter Sicherheit. Er sollte Kontrollarten und Servicegrenzen abdecken. Prüfungen können geplant, ereignisgesteuert oder beides sein. Große Änderungen, Vorfälle, neue Anbieter oder wiederholte Fehler können zusätzliche Prüfung auslösen.

Stimmen Sie Tests mit dem Betrieb ab, damit kritische Services nicht unterbrochen werden. Legen Sie sichere Zeitfenster und Rückfallpläne fest. Unabhängigkeit und Zugriff müssen belastbare Belege ermöglichen. Führt der Kontrollverantwortliche eine Selbstprüfung durch, kann für sensible Kontrollen weiterhin eine unabhängige Prüfung nötig sein.

Nutzen Sie Ergebnisse, um Entwurf, Betrieb und Schulung zu verbessern. Findet eine Prüfung wiederholt dasselbe Problem, ist die Kontrolle vielleicht nicht praktikabel. Müssen Betreiber sie umgehen, um Servicebedarf zu erfüllen, überarbeiten Sie den Entwurf mit dem Geschäftsverantwortlichen, statt jeden Umweg als persönliches Fehlverhalten zu behandeln.

## Wenden Sie die Prüfungsperspektive an

Wenn gefragt wird, wie eine Kontrolle bewertet werden soll, bestimmen Sie Ziel und Umfang, erheben Sie Belege, trennen Sie Entwurf von Betrieb und bewerten Sie das Ergebnis samt Grenzen. Bestätigen Sie die Behebung durch erneuten Test. Halten Sie die Rollen von Prüfer, Betreiber und Risikoeigentümer auseinander.

Die beste Antwort ist beleggestützt und verhältnismäßig. Sie verwechselt Genehmigung nicht mit Betrieb, einen erfolgreichen Test nicht mit vollständiger Abdeckung und Ticketabschluss nicht mit Behebung. Sie verbindet die Feststellung mit Eigentümer und Geschäftsentscheidung zum Risiko.

:::brief Regelprüfung
Das Team vergleicht genehmigte Regel, Produktivkonfiguration und Partnerprotokolle. Es stellt fest, dass die Regel auf der falschen Schnittstelle lag. Der Betrieb korrigiert die Umsetzung. Eine unabhängige prüfende Person testet danach genehmigten und unzulässigen Verkehr, bevor die Feststellung geschlossen wird.
:::

## Bewahren Sie die Unabhängigkeit der Prüfung

Der Kontrollverantwortliche kann den Entwurf erläutern und Belege liefern. Die prüfende Person sollte ihre Schlussfolgerung dennoch selbst aus den Belegen ableiten. Bei sensiblen Kontrollen sollte, soweit möglich, jemand prüfen, der nicht für die Umsetzung zuständig ist. Legen Sie erforderliche Zugriffsrechte vorher fest und schützen Sie Produktionsdaten. Zusätzliche Berechtigungen müssen auf die Aufgabe begrenzt, protokolliert und danach entfernt werden. So verändert die Beweiserhebung nicht unbemerkt die zu prüfende Kontrolle und legt keine sachfremden Informationen offen.
