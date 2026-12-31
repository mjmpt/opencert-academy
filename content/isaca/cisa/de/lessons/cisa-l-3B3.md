---
id: cisa-l-3B3
exam: cisa
lang: de
title: Systemmigration und Datenkonvertierung steuern
summary: Ein regionaler Versicherer überträgt Vertragsdaten auf eine neue Plattform. Die Migration umfasst Kundendaten, Dokumentbilder,
  Zugriffsrollen sowie Schnittstellen zu Abrechnung und Schadenbearbeitung.
---
:::brief Arbeitssituation
Ein regionaler Versicherer überträgt Vertragsdaten auf eine neue Plattform. Die Migration umfasst Kundendaten, Dokumentbilder, Zugriffsrollen sowie Schnittstellen zu Abrechnung und Schadenbearbeitung.
:::

## Migration ist eine Geschäfts- und Kontrolländerung

Migration überführt Systeme, Daten, Services oder Infrastruktur in einen neuen Zustand. Sie kann Bedeutung, Zugriff, Schnittstellen, Leistung und Supportzuständigkeit verändern. Ein Migrationsplan bestimmt, was wann und wie übertragen sowie validiert wird und wie unvollständiger Zielzustand behandelt wird.

Der Versicherer verschiebt Vertragsdatensätze, Dokumentbilder, Zugriffsrollen und Schnittstellen. Erfolgreicher Dateitransfer beweist nicht Vollständigkeit, Lesbarkeit, korrekte Verknüpfung oder Schutz. Die Prüfung kontrolliert definierte Quell- und Zielpopulationen, Transformationsregeln, Abgleich, Fehlerbehandlung und geschäftliche Abnahme.

:::brief Die Anzahl stimmt, Vertragsverknüpfungen nicht
Der Migrationsbericht zeigt gleich viele Quell- und Zieldatensätze. Eine Stichprobe findet Dokumente, die mit falscher Vertragsnummer verbunden sind. Zeilenzahlen allein reichen nicht. Das Team prüft Beziehungsintegrität, Schlüsselfelder und nachgelagerte Nutzung und bewertet Auswirkungen auf Deckung, Schadenfälle und Kundendienst.
:::

## Migrationsumfang und Verantwortung festlegen

Identifizieren Sie betroffene Systeme, Datensätze, Standorte, Schnittstellen, Nutzer, Anbieter und Geschäftsprozesse. Bestimmen Sie Verantwortliche für Quelle, Transformation, Ziel, Abnahme und Rücksetzung. Migration überschreitet oft Teamgrenzen. Klare Zuständigkeit verhindert, dass jede Gruppe eine Validierung der anderen zuschreibt.

Der Geschäftsverantwortliche legt akzeptable Ergebnisse fest. Technologieteams übertragen Daten und richten Infrastruktur ein, aber Geschäftsmitarbeitende bestimmen, ob Datensätze Vertrags- und Schadenprozesse unterstützen. Sicherheit und Datenschutz prüfen Zugriff und Datenbehandlung. Betrieb ist nach Umstellung für Support und Überwachung zuständig. Die Prüfung bewertet diese Koordination.

Inventarisieren Sie Datenarten und Abhängigkeiten. Vertragsdatensätze können auf Kunden, Deckung, Dokumente, Zahlungen und Schadenhistorie verweisen. Schnittstellen können Codes oder Kennungen nutzen, die sich im Ziel ändern. Erfassen Sie Beziehungen vor Konvertierung und identifizieren Sie nicht automatisch übertragbare Daten.

## Quellqualität und Konvertierungsregeln validieren

Vor Migration bewerten Sie Vollständigkeit, Genauigkeit, Duplikate, veraltete Werte und ungelöste Fehler. Bestimmen Sie maßgebliche Quelle je Feld. Bei Qualitätsproblemen entscheiden Verantwortliche, ob vor Konvertierung korrigiert oder mit dokumentierter Behandlung beibehalten wird.

Konvertierungsregeln müssen genehmigt und testbar sein. Dokumentieren Sie Feldzuordnungen, Codeumwandlungen, Datumsformate, Rundung, Nullwerte, Duplikatauflösung und Beziehungslogik. Eine Transformation erhält vielleicht Datensatzanzahl und ändert dennoch Bedeutung. Prüfen Sie wichtige Felder und Beziehungen, nicht bloß Dateitransfer.

Schützen Sie Daten bei Extraktion, Übertragung, Bereitstellung und Einlesen. Beschränken Sie Zugriff, nutzen genehmigte Übertragungswege, erfassen Datenhandhabende und löschen temporäre Kopien nach Bedarf. Werden Produktionsdaten getestet, bestätigen Sie geeignete Datenschutz- und Sicherheitsmaßnahmen.

## Quelle und Ziel abgleichen

Abgleich vergleicht Quell- und Zieldaten und erkennt fehlende, veränderte, doppelte oder falsch verknüpfte Datensätze. Nutzen Sie Gesamtzahlen und Kontrollsummen und prüfen wichtige Merkmale und Beziehungen. Eine Summe zeigt fehlende Zeilen, aber keine falschen Werte. Eine Stichprobe prüft Attribute, verpasst jedoch möglicherweise systematischen Konvertierungsfehler.

Untersuchen Sie Ausnahmewarteschlangen und Korrekturen. Bestimmen Sie, wer Konvertierungsfehler prüft, wie Korrekturen genehmigt und ob Zielsysteme erneut abgeglichen werden. Eine als „geladen“ markierte Datei kann abgewiesene Zeilen oder Teilausfälle enthalten. Prüfen Sie Protokolle und vergleichen Fehlerzahlen mit Geschäftsdaten.

| Migrationskontrolle | Was sie belegen soll | Nachweise |
| --- | --- | --- |
| Quellenbewertung | Ausgangsdaten sind verstanden und genehmigt | Inventar, Qualitätsberichte, Eigentümerfreigabe |
| Zuordnung | Transformation bewahrt beabsichtigte Bedeutung | Felddefinition, Zuordnungsregeln, Testfälle |
| Übertragung | Daten bleiben geschützt und zuordenbar | Transferprotokolle, Zugriffsaufzeichnungen, Prüfsummen falls genutzt |
| Abgleich | Populationen und Werte von Quelle und Ziel werden verglichen | Summen, Werte, Ausnahmen und Stichproben |
| Abnahme | Geschäftsverantwortliche genehmigen nutzbare Ergebnisse | Kriterien, Freigabe, offene Einschränkungen |
| Rücksetzung | Organisation kann auf fehlgeschlagene Umstellung reagieren | Rücksetzplan, Wiederherstellungstest, Beschluss |

## Infrastrukturbereitstellung planen

Infrastruktur umfasst Rechenleistung, Speicherung, Netz, Identität, Überwachung und Wiederherstellung. Genehmigte Basis und Entwürfe sollten vor Produktion bestehen. Bestätigen Sie, dass Konfiguration, Kapazität und Sicherheitseinstellungen dem freigegebenen Design entsprechen.

Prüfen Sie Abhängigkeiten wie Namensauflösung, Zertifikate, Verbindung, Zeitsynchronisation, Backup, Überwachung und Zugriff. Eine Anwendung besteht vielleicht Tests, obwohl Betriebssteuerung fehlt. Bei Cloud- oder Anbieterplattform bestimmen Sie Zuständigkeitsgrenzen und beschaffbare Nachweise.

Die Bereitstellungsreihenfolge ist wichtig. Infrastruktur muss vor Datenkonvertierung und Geschäftsumschaltung bereit sein. Der Plan umfasst Vorprüfungen, Schritte, Validierung, Kommunikation und Rücksetzschwellen. Eine späte Infrastrukturänderung kann erneute Anwendungstests erfordern.

## Umschalt- und Rücksetzkriterien wählen

Umstellung kann auf einmal, pro Geschäftsbereich oder stufenweise erfolgen. Jede Option trägt Risiken. Eine Komplettumstellung verringert Parallelbetrieb, schafft aber größeres Ausfallfenster. Eine stufenweise Migration erlaubt Lernen, kann Nutzer und Daten jedoch auf mehrere Systeme verteilen. Entscheidung folgt Abhängigkeiten und Geschäftsbedarf.

Definieren Sie erfolgreiche Umstellung. Kriterien können vollständige Konvertierung, abgestimmte Summen, geprüfte Beziehungen, funktionierende Schnittstellen, angemessener Zugriff, Überwachung und Geschäftsabnahme umfassen. Legen Sie möglichst objektive Schwellen fest. Bei kritischem Fehlschlag ist eine befugte Person zum Stopp oder Rücksetzen benannt.

Rücksetzung berücksichtigt neue Transaktionen nach der Umstellung. Das alte System einfach wiederherzustellen kann Daten verlieren oder duplizieren. Der Plan legt fest, wie Transaktionen bewahrt, erneut eingespielt oder abgeglichen werden. Testen Sie das Rücksetzverfahren oder dokumentieren, weshalb ein vollständiger Test nicht möglich ist.

## Versicherungsmigration praktisch prüfen

Der Auditor wählt Vertragsdaten und verfolgt sie von Quellenextraktion bis Transformation, Zielimport und Abrechnungsnutzung. Das Team prüft Zuordnungsregeln, Konvertierungsprotokolle, abgewiesene Einträge, Abgleichergebnisse und Geschäftsabnahme. Dokumentverknüpfungen und Zugriffsrollen werden getrennt geprüft, denn Summen beweisen diese Details nicht.

Das Migrationsteam meldet 100 Prozent geladene Datensätze, doch die Prüfung findet nicht zugeordnete Dokumentreferenzen. Sie bestimmt, ob der Fehler ein Produkt oder alle Verträge betrifft. Sie prüft, ob Schadenpersonal richtige Dokumente findet und Korrekturen genehmigt sind. Der Bericht nennt Population, Test, Auswirkung und Einschränkung, statt die ganze Migration als gescheitert zu bezeichnen.

## Was dieses Lernziel prüft

Achten Sie auf definierten Umfang, Zuständigkeit, genehmigte Transformationsregeln, vollständigen Abgleich, geschützte Übertragung, Betriebsbereitschaft und realistische Rücksetzung. Eine erfolgreiche Transferzahl beweist keine Verlässlichkeit migrierter Daten für das Geschäft.

Wenn mehrere Datenquellen parallel laufen, legen Sie fest, welche Population und Version als Vergleichsbasis gilt. Prüfen Sie Übergangszeitraum, doppelte Eingaben und Änderungen, die nach Umstellung noch im Altsystem eintreffen. Ein erfolgreicher Summenabgleich an einem Tag belegt nicht, dass spätere Nachträge oder Korrekturen übertragen werden. Stichproben aus verschiedenen Zeitpunkten und Ausnahmelisten erhöhen Sicherheit der Beurteilung.

:::exam-lens Bedeutung, Beziehungen und Wiederherstellung testen
Wählen Sie die Antwort, die konvertierte Daten anhand geschäftlicher Kriterien validiert, Schnittstellen und Zugriff prüft und Reaktionsfähigkeit bei fehlgeschlagener Umschaltung bestätigt. Dateibewegung allein ist keine kontrollierte Migration.
:::
