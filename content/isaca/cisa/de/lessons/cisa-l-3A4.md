---
id: cisa-l-3A4
exam: cisa
lang: de
title: Kontrollen vor Freigabe in Systeme einplanen
summary: Eine Universität entwickelt ein Stipendienportal. Anforderungen erwähnen faire Prüfung und geschützte Datensätze,
  doch der Entwurf definiert weder Genehmigungsnachweise noch Zugriffsrollen oder Ausnahmebehandlung.
---
:::brief Arbeitssituation
Eine Universität entwickelt ein Stipendienportal. Anforderungen erwähnen faire Prüfung und geschützte Datensätze, doch der Entwurf definiert weder Genehmigungsnachweise noch Zugriffsrollen oder Ausnahmebehandlung.
:::

## Kontrollen aus Risiken statt Funktionsliste ableiten

Kontrollerkennung beginnt bei Geschäftszielen, Risiken, Pflichten und Systemgrenzen. Eine Funktionsliste sagt, was das Portal tun soll. Kontrollgestaltung erklärt, wie System und Personen Fehler oder Missbrauch bei der Leistungserbringung verhindern, erkennen und korrigieren.

Das Stipendienportal muss faire Beurteilung und Schutz von Studierendendaten unterstützen. Das Projekt identifiziert Risiken wie unbefugte Einsicht, Interessenkonflikte bei Prüfern, verlorene Anträge, geänderte Bewertungen und unvollständige Entscheidungen. Für jedes Risiko wird Kontrollziel und passende Kontrolle festgelegt. „Rollenbasierten Zugriff hinzufügen“ ist eine Gestaltungsentscheidung. „Nur zugewiesene Prüfer sehen einen Antrag und Bewertungsänderungen sind zuordenbar und prüfbar“ ist ein überprüfbares Ziel.

:::brief Das Portal hat Rollen, aber keine Zuweisungsregel
Der Entwurf definiert Rollen „Prüfer“ und „Administrator“, aber nicht, wer Prüfer zuweist, wie Konflikte geprüft und wann Zugriffe beendet werden. Eine Rollenliste allein garantiert keinen fairen oder beschränkten Zugriff. Das Projekt braucht Zuweisungsprozess, Konfliktprüfung, Genehmigungsnachweise und Entzug nach Ende eines Prüfzyklus.
:::

## Risiken in prüfbare Kontrollziele übersetzen

Beschreiben Sie, was gelten muss. Ein Ziel kann verlangen, dass Anträge vor Prüfung vollständig sind, Prüferzugriff auf zugewiesene Fälle begrenzt ist, Bewertungsänderungen zuordenbar sind und endgültige Entscheidungen mit Belegen aufbewahrt werden. Ziele müssen mit Risiken und Anforderungen verknüpft sein, damit das Projekt ausreichende Kontrollen bewerten kann.

Berücksichtigen Sie präventive, detektive und korrektive Tätigkeiten. Eingabeprüfung verhindert vielleicht unvollständige Anträge. Eine Konfliktprüfung blockiert möglicherweise ungeeignete Prüfer. Ein Auditprotokoll erkennt spätere Änderungen. Ein dokumentiertes Korrekturverfahren behandelt Fehler. Die Gestaltung zeigt Zusammenwirken und Zuständigkeit.

Kontrollziele müssen manuelle Schritte berücksichtigen. Das System kann Prüferzuweisung durchsetzen, aber ein Mensch genehmigt vielleicht die Zuordnung. Der Entwurf legt fest, wer diese Genehmigung ausführt, welche Nachweise bleiben und was bei fehlender Genehmigung passiert. Ein Bildschirmstatus „genehmigt“ beweist keine Befugnis der genehmigenden Person.

## Systemgrenze und Datenfluss berücksichtigen

Kontrollen decken den ganzen Prozess einschließlich externer Services, Schnittstellen, Speicherung, Administratoren und nachgelagerter Berichte ab. Bestimmen Sie, wo Daten eintreten, sich ändern und weitergegeben werden. Klären Sie, welche Komponenten Zugriff durchsetzen, Ereignisse protokollieren und Ausnahmen untersuchen.

Bei Stipendienbewertung schützt der Entwurf Eingabe, bewahrt Änderungsverlauf auf und beschränkt Finalisierung. Authentifiziert ein externer Identitätsanbieter, braucht das Portal dennoch korrekte Rollenvergabe und Sitzungssteuerung. Hostet ein Anbieter die Datenbank, gehören Vertragsbedingungen und Anbieternachweise zur Gestaltungsprüfung.

Schnittstellen brauchen Kontrollen. Eine Nachricht kann scheitern, doppelt eintreffen oder in falscher Reihenfolge ankommen. Definieren Sie Validierung, Fehlerwarteschlangen, Abgleich und Zuständigkeit. Werden Antragsstatus und Entscheidung in eine Berichtsplattform synchronisiert, prüfen Sie, ob Bedeutung bei der Übertragung erhalten bleibt.

## Kontrollstärke und Bedienbarkeit abwägen

Zu schwache Kontrollen lassen Risiken offen. Übermäßige Kontrollen blockieren legitime Arbeit und fördern Umgehungen. Das Designteam berücksichtigt Risiko, Volumen, Wirkung, Rollen, Supportkapazität und Betriebsgrenzen. Eine manuelle Doppelprüfung passt vielleicht zu einer wichtigen Entscheidung, wäre aber bei jeder kleinen Aktualisierung zu aufwendig.

Prüfen Sie Funktionstrennung. Wer eine Bewertung eingibt, sollte vielleicht nicht allein den endgültigen Zuschlag genehmigen können. In einer kleinen Abteilung ist vollständige Trennung vielleicht nicht praktikabel. Eine kompensierende Prüfung kann unabhängige Kontrolle bieten, wenn sie zeitnah, nachweisbasiert und dokumentiert ist. Die Kontrolle beschreibt Konfliktbehandlung.

Gestalten Sie Fehlerpfade. Ist der Identitätsanbieter nicht verfügbar, darf das System nicht unbemerkt breiten Zugriff gewähren. Ist das Auditprotokoll voll, muss es Verantwortliche alarmieren oder sensible Vorgänge dem Risiko entsprechend blockieren. Wird ein Antrag doppelt eingereicht, soll ein klarer Datensatz bleiben. Ausnahmewege sind zu entwerfen und testen, nicht am Start zu improvisieren.

| Risiko | Kontrollziel | Gestaltungsnachweise |
| --- | --- | --- |
| Unbefugte Einsicht | Datensätze nur berechtigten, zugewiesenen Prüfern zeigen | Rollenmodell, Zuweisungsregeln, Zugriffstests |
| Interessenkonflikt | Konfliktbehaftete Zuweisung verhindern oder erkennen | Konfliktkriterien, Erklärung, Prüfaufzeichnung |
| Bewertungsänderung | Änderungen zuordnen und autorisiert prüfen | Auditprotokoll, Änderungsfreigabe, Integritätstest |
| Verlorener Antrag | Eingang bestätigen und Bearbeitung abgleichen | Empfangskennung, Warteschlangenüberwachung, Abgleich |
| Unzulässiger Abschluss | Vor Entscheidung definierte Freigaben verlangen | Workflowkriterien, Rollentrennung, Testfälle |

## Kontrollen zu Anforderungen und Tests verfolgen

Kontrollgestaltung ist in Anforderungen, Architektur, Entwicklungsaufgaben und Testplänen sichtbar. Jedes wichtige Kontrollziel braucht Test oder Prüfverfahren. Eine Anforderung ohne Test kann vergessen werden. Ein Test ohne Anforderung prüft möglicherweise eine Funktion ohne relevantes Risiko zu senken.

Bei Prüferzuweisung testen Sie Normalfälle, Konflikte, abgelaufenen Zugriff und Notfallausnahmen. Bestätigen Sie, dass unzulässige Zuweisungen blockiert und genehmigende Personen bei Ausnahmen protokolliert werden. Bei Bewertungsänderungen prüfen Sie Aufbewahrung alter Werte und Gründe sowie mögliche Protokolländerungen. Testen Sie auch Ausfall von Komponenten oder unvollständige Daten.

Bewahren Sie Verbindung von Risiko zu Kontrolle und Test. Ändert sich eine Anforderung, prüfen Sie betroffene Kontrollen. Scheitert ein Test, beheben Sie Fehler oder holen vor Start eine genehmigte Risikoentscheidung ein. Projektstatus darf einen fehlgeschlagenen Test nicht ohne Nachweis grün markieren.

## Kontrolleigentum und Betrieb bewerten

Jede Kontrolle braucht eine verantwortliche Person für Betrieb, Überwachung, Ausnahmen und regelmäßige Prüfung. Das Entwicklungsteam implementiert vielleicht eine automatisierte Regel. Der Geschäftsverantwortliche legt Entscheidungskriterien und Ausnahmebefugnis fest. Sicherheits- und Datenschutzrollen beraten zu Schutzmaßnahmen. Betrieb verwaltet Service. Dokumentieren Sie Übergabe, damit Kontrollen nach Auflösung des Projektteams fortbestehen.

Kontrollgestaltung umfasst Kennzahlen und Nachweise. Eine Zuweisungskontrolle braucht einen prüfbaren Datensatz. Ein Alarm braucht Reaktionsverantwortung und Abschlussverfahren. Rollen sind bei Zuständigkeitsänderungen zu prüfen. Hängt eine Kontrolle von einem Anbieter ab, bestimmen Sie Nachweisbeschaffung und Reaktion bei Lücken.

Berücksichtigen Sie Wartbarkeit. Konfigurationswerte, Rollenabbildungen, Regeln und Schnittstellen ändern sich. Der Entwurf muss genehmigte, getestete und dokumentierte Änderung festlegen. Eine schwer wartbare Kontrolle verliert nach Freigabe möglicherweise Wirksamkeit. Planen Sie Schulung und Support ein.

## Eine Stipendienbewertung praktisch prüfen

Der Auditor wählt eine Anforderung zum Schutz von Bewertungsintegrität. Laut Entwurf dürfen Prüfer vor Einreichung Bewertungen ändern, doch alte Werte müssen nicht aufbewahrt werden. Das Team prüft Datenmodell, Änderungsverlauf, Rollenrechte und geplante Tests. Es fragt, ob Administratoren nach Abschluss ändern können und ob Änderungen einen Alarm auslösen.

Kann der Entwurf nicht erkennen lassen, wer einen Wert änderte, ist die Lücke vor Freigabe zu eskalieren. Ein kompensierender Bericht kann nur helfen, wenn er vollständig, unabhängig geprüft und schnell genug zur Erkennung und Korrektur ist. Das Projekt entscheidet, ob Kontrolle neu gestaltet oder ein befugtes Risiko dokumentiert akzeptiert wird.

## Gestaltungslücken genau berichten

Beschreiben Sie, welches Risiko kein Kontrollziel hat oder welche Gestaltung es verfehlt. Unterscheiden Sie fehlendes Design von Implementierungsfehler. Eine noch nicht gebaute Kontrolle ist ein Projektrisiko; eine implementierte Kontrolle, die den Test nicht besteht, ist ein anderer Zustand. Erläutern Sie betroffenen Prozess und Nachweise.

Empfehlungen können Zuständigkeit klären, Ausnahmebehandlung ergänzen, Prüfbarkeit stärken oder fehlende Tests verlangen. Verordnen Sie kein bestimmtes Produkt, wenn ein Kontrollergebnis gebraucht wird. Die Nachprüfung bestätigt Umsetzung und vorgesehenes Verhalten.

## Was dieses Lernziel prüft

Achten Sie auf risikobasierte Kontrollziele, Abdeckung von Schnittstellen und Ausnahmen, klare Zuständigkeit und Rückverfolgbarkeit von Gestaltung zu Test. Die stärkste Antwort bewertet vor Freigabe Eignung und Prüfbarkeit statt einer Funktionsliste zu vertrauen.

Im Stipendienportal kann eine Kontrolle formal vorhanden sein und trotzdem ihr Ziel verfehlen. Eine Berechtigungsprüfung am Monatsende erkennt zu weit gefasste Rollen nur, wenn der Prüfer eine verständliche Liste erhält und Abweichungen nachverfolgt. Vergleichen Sie deshalb Anforderung, implementierte Regel, Testfall, Ergebnis und betrieblichen Eigentümer. Ein Test, der nur einen normalen Antrag einreicht, deckt weder konkurrierende Änderungen noch unzulässigen Zugriff auf fremde Anträge ab. Prüfen Sie einen positiven und einen negativen Fall mit geeigneten Testdaten. Wenn die Kontrolle von einer manuellen Freigabe abhängt, untersuchen Sie Stichproben auf nachvollziehbare Genehmigung und zeitgerechte Entscheidung.
:::exam-lens Kontrolle von Risiko bis Test verfolgen
Wählen Sie die Antwort, die Risiko nennt, erforderliches Kontrollergebnis beschreibt, Zuständigkeit und Ausnahmen prüft und Testabdeckung verifiziert. Eine Rolle oder Konfiguration allein belegt kein erfülltes Kontrollziel.
:::
