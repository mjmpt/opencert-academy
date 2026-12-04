---
id: clf-l-1.1
exam: clf-c02
lang: de
title: "Warum Unternehmen zu AWS wechseln: die sechs Vorteile des Cloud-Computing"
summary: "Variable Kosten, Skaleneffekte, keine Kapazitätsschätzungen, Geschwindigkeit, kein Rechenzentrumsbetrieb und globale Reichweite sowie Hochverfügbarkeit, Elastizität und Agilität, jeweils verknüpft mit einer realen Entscheidung."
---

## Szenario

Ein regionaler Einzelhändler betreibt seinen Webshop auf sechs Servern in einem gemieteten Rack. Jedes Jahr im November wird der Shop während des Weihnachtsgeschäfts langsam, und zweimal im letzten Jahr lief die Kassen-Seite eine Stunde lang in einen Timeout. Jeden Februar laufen dieselben Server mit 10 Prozent Auslastung. Der Rack-Mietvertrag und eine Hardware-Erneuerung stehen nächstes Jahr an, und das Angebot des Herstellers für neue Server liegt auf dem Schreibtisch der Finanzdirektorin. Sie eröffnet ein Ticket für die IT-Leitung: „Bevor ich dieses Angebot unterschreibe, erklären Sie mir in einfachen Worten, was sich ändert, wenn der Shop zu AWS wechselt, und welche dieser Änderungen wir messen können.“

Die IT-Leitung muss mit den Vorteilen antworten, die AWS selbst beschreibt, jeden Vorteil einer Position im Budget oder einem früheren Vorfall zuordnen und vermeiden, Dinge zu versprechen, die die Cloud nicht von selbst erledigt.

## Was Sie wissen müssen

### Die sechs Vorteile in einer Tabelle

AWS beschreibt sechs Vorteile des Cloud-Computing in seinem Übersichts-Whitepaper. In der Prüfung wird erwartet, dass Sie jeden Vorteil einer Geschäftssituation zuordnen können. Lernen Sie sie daher als Entscheidungen und nicht als Schlagworte.

| Vorteil | Was es in der Praxis bedeutet | Beispiel des Einzelhändlers |
|---|---|---|
| **Fixe Ausgaben gegen variable Ausgaben tauschen** | Kein Vorabkauf von Servern. Sie zahlen für das, was Sie nutzen, wenn Sie es nutzen | Kein Serverangebot zu unterschreiben; die Rechnung folgt dem Datenverkehr |
| **Von massiven Skaleneffekten profitieren** | AWS kauft und betreibt in einem Maßstab, den kein einzelnes Unternehmen erreicht, sodass der Stückpreis niedriger ist | Rechenleistung pro Stunde kostet weniger, als der Einzelhändler sie selbst bereitstellen könnte |
| **Keine Kapazität mehr schätzen** | Kapazität innerhalb von Minuten hinzufügen oder entfernen, statt für die Spitzenlast zu kaufen | Keine Dimensionierung von sechs Servern für nur einen Monat im Jahr mehr |
| **Geschwindigkeit und Agilität steigern** | Neue Ressourcen sind nur wenige Klicks oder einen Befehl entfernt | Eine Testkopie des Shops für die neue Suchfunktion noch am selben Nachmittag |
| **Kein Geld mehr für Betrieb und Wartung von Rechenzentren ausgeben** | Arbeitszeit verlagert sich von Rack-Montage und Verkabelung hin zu Aufgaben, die Kunden bemerken | Die zwei Mitarbeitenden, die Festplatten tauschen, arbeiten stattdessen am Shop |
| **In Minuten global gehen** | Bereitstellung in AWS Regions auf der ganzen Welt mit wenigen Klicks | Ein Webshop für Kunden in einem anderen Land ohne dortigen Rechenzentrumsvertrag |

### Fixe Ausgaben gegen variable Ausgaben tauschen

Vor Ort (On-Premises) bezahlt der Einzelhändler für sechs Server, unabhängig davon, ob der Shop einen Artikel oder zehntausend verkauft. Das ist eine **fixe Ausgabe** und oft eine **Investitionsausgabe (CapEx)**: Geld, das im Voraus für Vermögenswerte ausgegeben wird, die an Wert verlieren. Auf AWS zahlt der Shop pro Sekunde oder pro Stunde für laufende Instanzen, pro GB für Speicher und pro GB für ausgehende Daten. Das ist eine **variable Ausgabe**, die üblicherweise als **Betriebsausgabe (OpEx)** behandelt wird. Wenn der Datenverkehr im Februar sinkt, sinkt auch die Rechnung. Wenn ein Experiment scheitert, löscht das Team die Ressourcen und zahlt nicht weiter.

### Von massiven Skaleneffekten profitieren

AWS betreibt Millionen von Servern für Hunderttausende von Kunden. Der Einkauf von Hardware, Strom und Netzwerkkapazität in dieser Größenordnung senkt die Stückkosten, und AWS hat diese niedrigeren Preise im Laufe der Zeit weitergegeben. Der Einzelhändler kann einen solchen Preis für sechs Server nicht verhandeln. Beachten Sie, was dieser Vorteil nicht ist: Es geht nicht darum, dass der Einzelhändler weniger Ressourcen verbraucht. Das ist Right-Sizing, ein eigenes Konzept aus der Lektion zur Cloud-Ökonomie.

### Keine Kapazität mehr schätzen

Wenn Sie Hardware kaufen, müssen Sie schätzen. Schätzen Sie zu hoch, zahlen Sie im Februar für ungenutzte Server. Schätzen Sie zu niedrig, läuft der Checkout im November in einen Timeout. In der Cloud können Sie klein starten und bei Bedarf Kapazität hinzufügen, oft automatisch. Das ist der Vorteil, der die beiden Ausfälle im Weihnachtsgeschäft des Einzelhändlers löst.

### Geschwindigkeit und Agilität steigern

Ein neuer Server vor Ort erfordert eine Bestellung, eine Lieferung, Rack-Montage, Verkabelung und eine Betriebssysteminstallation. Das kann Wochen dauern. Auf AWS ist derselbe Server in Minuten bereit. Da Ressourcen günstig zu erstellen und günstig zu löschen sind, probieren Teams mehr Ideen aus. Ein gescheitertes Experiment kostet ein paar Stunden Rechenleistung, nicht einen Server, der vier Jahre lang in der Ecke steht.

### Kein Geld mehr für Betrieb und Wartung von Rechenzentren ausgeben

Der Betrieb eines Rechenzentrums bedeutet Strom, Kühlung, physische Sicherheit, Ersatzteile und Bereitschaftspersonal zum Austausch defekter Festplatten. AWS übernimmt diese Arbeit. Die Mitarbeitenden des Einzelhändlers können ihre Zeit für das Produkt, die Geschwindigkeit des Shops und die Kunden einsetzen. AWS bezeichnet dies als Konzentration auf die Arbeit, die Ihr Unternehmen von anderen unterscheidet.

### In Minuten global gehen

AWS verfügt über Regions auf mehreren Kontinenten. Jede Region enthält mehrere **Availability Zones**, also isolierte Standorte mit eigener Stromversorgung und eigenem Netzwerk. Ein Unternehmen kann dieselbe Anwendung in einer anderen Region bereitstellen, um Nutzer dort mit geringerer Latenz zu bedienen, ohne im Ausland einen Mietvertrag abzuschließen.

### Hochverfügbarkeit, Elastizität und Agilität

Der Aufgabenbereich der Prüfung nennt drei verwandte Vorteile. Sie klingen ähnlich, vergleichen Sie sie daher sorgfältig.

| Vorteil | Frage, die er beantwortet | Wie AWS ihn bereitstellt |
|---|---|---|
| **Hochverfügbarkeit (High Availability)** | Läuft der Workload weiter, wenn eine Komponente ausfällt? | Kopien in mehr als einer Availability Zone, Load Balancer, die Datenverkehr nur an fehlerfreie Server senden |
| **Elastizität (Elasticity)** | Passt sich die Kapazität automatisch nach oben und unten an die Nachfrage an? | Amazon EC2 Auto Scaling fügt bei Spitzenlast Instanzen hinzu und entfernt sie danach wieder |
| **Agilität (Agility)** | Wie schnell kommen wir von der Idee zu einem laufenden Test? | On-Demand-Ressourcen, verwaltete Dienste, Infrastructure as Code |

**Skalierbarkeit (Scalability)** liegt nahe bei Elastizität. Ein skalierbares System kann wachsen, um mehr Last zu bewältigen. Ein elastisches System wächst und schrumpft selbstständig, wenn sich die Last ändert. Jedes elastische System ist skalierbar, aber ein System, das Sie einmal im Jahr manuell skalieren, ist skalierbar und nicht elastisch.

## So funktioniert es in der Praxis

Die IT-Leitung erstellt einen einseitigen Vergleich für die Finanzdirektorin. Die Zahlen sind Planungseinheiten und keine Preise, damit der Vergleich gültig bleibt, wenn sich Preise ändern.

```text
Heute (On-Premises)
  Für Spitzenlast gekaufte Server:  6
  Durchschnittliche Last außerhalb Nov.: 10 Prozent
  Hardware-Erneuerung alle 4 Jahre: 1 Angebot, im Voraus bezahlt
  Personalzeit für Hardware:        etwa 1 Tag pro Woche

Vorschlag (AWS, eine Region, zwei Availability Zones)
  Basis-Webserver:                  2 (einer pro Availability Zone)
  November-Spitzenlast:             bis zu 8, hinzugefügt durch Auto Scaling
  Datenbank:                        verwaltet, mit Standby in der zweiten Zone
  Vorabkosten für Hardware:         keine
  Personalzeit für Hardware:        keine

Was die Finanzabteilung sieht
  Monatliche Rechnung steigt im November, sinkt ab Januar
  Kein Erneuerungsangebot in Jahr 4
```

### Zuordnung jeder Zeile zu einem Vorteil

- Kein Vorabangebot und eine Rechnung, die dem Datenverkehr folgt: **Fixe Ausgaben gegen variable Ausgaben tauschen**.
- Zwei Server den Großteil des Jahres und acht im November: **Keine Kapazität mehr schätzen**, umgesetzt durch **Elastizität**.
- Ein Server in jeder von zwei Availability Zones und eine Standby-Datenbank: **Hochverfügbarkeit**. Wenn eine Zone ein Problem hat, hält die andere den Shop offen.
- Eine Staging-Kopie des Shops, die in Minuten aus einer Vorlage erstellt wird: **Geschwindigkeit und Agilität**.
- Keine Festplattentausche oder Rack-Besuche: **Kein Geld mehr für Betrieb und Wartung von Rechenzentren ausgeben**.

### Überprüfung der globalen Infrastruktur

Die IT-Leitung zeigt der Direktorin, wie die Regions und Zones in einem Konto aussehen. In der AWS Management Console listet die Regionsauswahl in der oberen Leiste die Regions auf. In einem Terminal:

```text
aws ec2 describe-availability-zones --region eu-west-1 --query "AvailabilityZones[].ZoneName"
```

Der Befehl listet die Zonennamen einer Region auf. Jede Zone ist eine separate Fehlerdomäne, die der Shop nutzen kann.

### Was nach dem Wechsel gemessen wird

Die Finanzdirektorin bat um messbare Ergebnisse. Die IT-Leitung legt für das erste Jahr vier Kennzahlen fest: monatliche Kosten pro Bestellung, Minuten an Checkout-Ausfallzeit, Zeit bis zur Erstellung einer Testumgebung und Personalstunden für Hardware. Jede Kennzahl verweist auf einen Vorteil, sodass die Überprüfung nach zwölf Monaten ein Vergleich und keine Meinung ist.

## Häufige Fehler

- **Skaleneffekte mit Einsparungen durch geringeren Verbrauch verwechseln.** Skaleneffekte sind die niedrigeren Stückpreise von AWS. Das Abschalten ungenutzter Server ist Right-Sizing, also Ihre eigene Arbeit.
- **Elastizität und Hochverfügbarkeit vermischen.** Elastizität folgt der Nachfrage. Hochverfügbarkeit übersteht Ausfälle. Ein Design kann das eine ohne das andere haben.
- **Annehmen, dass die Cloud immer günstiger ist.** Ein Server, der das ganze Jahr in voller Größe läuft, kann mehr kosten als geplant. Der Vorteil besteht darin, dass Sie die Kosten an die Nutzung anpassen können, nicht darin, dass Kosten von selbst sinken.
- **Denken, ein einzelner Server in der Cloud sei hochverfügbar.** Hochverfügbarkeit entsteht durch Ihr Design, etwa Kopien in zwei Availability Zones, nicht durch das Wort Cloud.
- **„Global gehen“ so verstehen, als würden Daten standardmäßig ins Ausland verschoben.** Daten bleiben in der von Ihnen gewählten Region. Global zu gehen ist eine Option, keine automatische Kopie.

## Prüfungsschwerpunkt

- Ordnen Sie eine geschäftliche Aussage einem der sechs Vorteile zu, zum Beispiel „keine Vorabinvestition“ den variablen Ausgaben.
- Unterscheiden Sie Elastizität, Skalierbarkeit, Hochverfügbarkeit und Agilität in einem kurzen Szenario.
- Erkennen Sie, dass Skaleneffekte die AWS-Preise senken, während Right-Sizing Ihre eigene Verschwendung reduziert.
- Erklären Sie den Wechsel von CapEx zu OpEx in einfachen Worten.
- Wissen Sie, dass Availability Zones der Baustein für Hochverfügbarkeit innerhalb einer Region sind.

## Zusammenfassung

- AWS nennt sechs Vorteile: variable Ausgaben, Skaleneffekte, keine Kapazitätsschätzungen, Geschwindigkeit und Agilität, kein Rechenzentrumsbetrieb sowie globale Reichweite.
- Variable Ausgaben bedeuten, dass Sie für das zahlen, was läuft, üblicherweise als Betriebsausgaben.
- Elastizität passt Kapazität automatisch an die Nachfrage an. Hochverfügbarkeit hält einen Workload trotz Ausfällen am Laufen.
- Agilität bedeutet kurze Zeit von der Idee bis zum laufenden Experiment bei geringen Kosten im Fehlerfall.
- Regions und Availability Zones ermöglichen globale Reichweite und Hochverfügbarkeit, aber Ihr Design muss sie aktiv nutzen.
