---
exam: lfcs
lang: de
id: lfcs-l-029
title: TLS-Zertifikate mit OpenSSL untersuchen und validieren
summary: Zertifikatsidentität, Gültigkeit und Fehler in der Vertrauenskette diagnostizieren, bevor ein kontrollierter Dienstneustart
  durchgeführt wird.
---

:::brief TLS-Erneuerung für den Payroll-Dienst vorab prüfen
Ein regionaler Gehaltsabrechnungsdienstleister erhält ein Ticket, weil das Mitarbeiterportal nach einer geplanten Zertifikatsrotation eine Zertifikatswarnung anzeigt. Der Listener präsentiert ein Zertifikat, aber das Team hat noch nicht festgestellt, ob das Problem auf einen Ablauf, eine Abweichung beim Hostnamen oder ein fehlendes Ausstellerzertifikat zurückzuführen ist. Sie untersuchen die bereitgestellte Datei und validieren deren Kette, bevor Sie die Dienstkonfiguration ändern.
:::

## Zertifikatsidentität, Gültigkeit und Vertrauenskette

### Ein Zertifikat ist mehr als ein Datum

Ein X.509-Zertifikat bindet einen öffentlichen Schlüssel für einen bestimmten Zeitraum an Namen und andere Identitätsdaten und trägt die Signatur eines Ausstellers. Ein TLS-Client prüft mehrere Eigenschaften. Das Zertifikat muss innerhalb seines Gültigkeitszeitraums liegen, zum Namen passen, den der Client aufrufen wollte, und über akzeptierte Ausstellerzertifikate zu einem Vertrauensanker führen, dem der Client vertraut. Eine Datei kann syntaktisch lesbar sein und trotzdem eine oder mehrere dieser Prüfungen nicht bestehen.

OpenSSL unterscheidet zwischen der Untersuchung eines Zertifikats und der Überprüfung seiner Kette. Der Befehl `openssl x509` liest Zertifikatsfelder ein und zeigt sie an. Optionen wie `-subject`, `-issuer`, `-dates`, `-serial`, `-fingerprint` und `-text` ermöglichen verschiedene Ansichten. `-checkhost` prüft, ob ein Zertifikat mit einem angegebenen DNS-Hostnamen übereinstimmt. `-checkip` prüft eine IP-Identität. Diese gezielten Prüfungen helfen, die Abweichung zu erkennen, ohne davon auszugehen, dass allein der Common Name eines Zertifikats über die akzeptierten Namen entscheidet. Untersuchen Sie bei der Diagnose, welche Identitäten eingetragen sind, die Erweiterung Subject Alternative Name in der dekodierten Ausgabe.

Die Systemuhr ist wichtig. Ein Zertifikat kann auf einem Host gültig sein und auf einem Host mit falscher Uhr als noch nicht gültig oder abgelaufen erscheinen. Vergleichen Sie die Felder `notBefore` und `notAfter` mit einer vertrauenswürdigen Zeitquelle, bevor Sie Dateien ersetzen. Die Option `-checkend` kann melden, ob ein Zertifikat innerhalb einer angegebenen Anzahl von Sekunden abläuft. Sie beantwortet eine Frage zu einem Zeitfenster, nicht dazu, ob dem Zertifikat vertraut wird oder ob es zu einem Hostnamen passt.

### Kettenbildung und Vertrauen

Das Serverzertifikat, oft als Leaf bezeichnet, wird normalerweise von einer Zwischenzertifizierungsstelle signiert. Die Zwischenstelle kann von einer weiteren Zertifizierungsstelle signiert sein, und die Kette muss einen Stamm- oder sonstigen Vertrauensanker im Trust Store des Prüfers erreichen. Server senden normalerweise das Leaf und die erforderlichen Zwischenzertifikate. Clients stellen normalerweise Vertrauensanker bereit. Wenn der Server ein Stammzertifikat sendet, wird dieses dadurch nicht automatisch für den Client vertrauenswürdig.

`openssl verify` prüft eine Zertifikatskette anhand der konfigurierten Vertrauensquellen. `-CAfile` gibt für diesen Aufruf eine Datei mit vertrauenswürdigen Zertifikaten an. `-untrusted` gibt Zertifikate an, die beim Aufbau einer Kette helfen können, selbst aber keine vertrauenswürdigen Anker sind. Dieser Unterschied ist im Betrieb wichtig: Ein Zwischenzertifikat als nicht vertrauenswürdiges Kettenmaterial hinzuzufügen, ist etwas anderes, als es als vertrauenswürdig einzustufen. Verwenden Sie `-show_chain`, um die von OpenSSL aufgebaute Kette anzuzeigen, wenn die Überprüfung erfolgreich ist. Eine Fehlermeldung kann auf einen nicht auffindbaren Aussteller, ein Gültigkeitsproblem oder eine andere Validierungsregel hinweisen.

Trust Stores unterscheiden sich je nach Betriebssystem und Anwendung. Ein Ergebnis von OpenSSL mit einer bestimmten CA-Datei beschreibt genau diese Prüfgrundlage. Es beweist nicht, dass jeder Browser, Container, jede Java-Laufzeitumgebung oder Anwendung denselben Trust Store verwendet. Halten Sie bei einer Diagnose fest, welche Vertrauensquelle verwendet wurde. Deaktivieren Sie die Überprüfung nicht und fügen Sie ein Zertifikat nicht einem weit gefassten Trust Store hinzu, nur um eine Warnung zum Verschwinden zu bringen. Eine solche Änderung kann aus einem Identitätsproblem ein akzeptiertes Risiko für andere Dienste machen.

### Private Schlüssel und betrieblicher Umgang

Der private Schlüssel, der zu einem Serverzertifikat gehört, ist weder zur Untersuchung des Zertifikats noch zur Überprüfung seiner Kette erforderlich. Halten Sie Schlüsselmaterial aus Tickets und Terminalprotokollen heraus. Zertifikatsdateien sind im Allgemeinen öffentlich, aber interne Hostnamen und Organisationsnamen können nach lokalen Richtlinien dennoch vertraulich sein. Verwenden Sie beim Lesen von Dienstverzeichnissen nur die erforderlichen Berechtigungen und bewahren Sie beim Ersetzen von Dateien Eigentümer und Berechtigungsmodus.

Eine Zertifikatsrotation umfasst mindestens drei getrennte Prüfungen: Identität und Datumsangaben des Zertifikats, die vom Dienst präsentierte Kette und die Fähigkeit des Dienstes, die konfigurierten Dateien zu laden. Ein erfolgreiches Offline-`openssl verify` beweist nicht, dass der Daemon die neue Datei geladen hat. Ein erfolgreicher Neustart des Daemons beweist nicht, dass Clients die Kette akzeptieren. Validieren Sie jede Ebene anhand geeigneter Nachweise.

| Prüfung | Nützlicher Befehl oder Nachweis | Was damit festgestellt wird |
|---|---|---|
| Zertifikatsfelder | `openssl x509 -in site.pem -noout -subject -issuer -dates` | Die dekodierte Identität und die Gültigkeitsdaten in dieser Datei |
| Hostidentität | `openssl x509 -in site.pem -noout -checkhost portal.example.net` | Ob dieses Zertifikat zum angeforderten Hostnamen passt |
| Vertrauenskette | `openssl verify -CAfile roots.pem -untrusted intermediates.pem site.pem` | Ob sich aus dieser Eingabe eine Kette bis zur angegebenen Vertrauensdatei bilden lässt |
| Laufender Dienst | TLS-Client-Prüfung nach dem Neustart | Was der Listener einem Client derzeit präsentiert |

## Erneuertes Zertifikat separat validieren

Das Gehaltsteam hat drei Dateien: `portal-leaf.pem`, `issuer-chain.pem` und die genehmigte Datei `org-roots.pem`. Im Ticket wird `payroll.example.net` genannt. Beginnen Sie mit einer nicht verändernden Untersuchung und notieren Sie den genauen Pfad und Fingerabdruck, damit der Änderungsdatensatz die Kandidatendatei von der bereitgestellten Datei unterscheiden kann.

```sh
openssl x509 -in portal-leaf.pem -noout -subject -issuer -serial -dates
openssl x509 -in portal-leaf.pem -noout -checkhost payroll.example.net
openssl x509 -in portal-leaf.pem -noout -fingerprint -sha256
```

Wenn die Hostnamenprüfung eine Abweichung meldet, untersuchen Sie den vollständigen Zertifikatstext und die Erweiterung Subject Alternative Name. Bestätigen Sie, dass auf die Anwendung unter dem im Ticket genannten Hostnamen zugegriffen wird und nicht unter einem Load-Balancer-Alias oder einer direkten IP-Adresse. Ändern Sie nicht den angezeigten Betreff des Zertifikats. Ein Zertifikat besteht aus signierten Daten, daher würde eine Änderung eines Feldes seine Signatur ungültig machen.

Prüfen Sie anschließend den Kettenaufbau anhand der festgelegten Stammzertifikate der Organisation. Das Zwischenzertifikat-Bundle ist eine nicht vertrauenswürdige Ketteneingabe und kein neuer Vertrauensanker.

```sh
openssl verify -show_chain \
  -CAfile org-roots.pem \
  -untrusted issuer-chain.pem \
  portal-leaf.pem
```

Ein erfolgreiches Ergebnis bedeutet, dass dieses Zertifikat anhand dieser Eingaben und der verwendeten OpenSSL-Überprüfungsregeln validiert wurde. Wenn die Prüfung mit einem Fehler bei der Suche nach einem Aussteller scheitert, bestätigen Sie, dass das Zwischenzertifikat-Bundle den vom Leaf genannten Aussteller enthält und dass die genehmigte Stammzertifikatdatei die richtige ist. Scheitert die Prüfung wegen der Zeit, kontrollieren Sie sowohl die Hostzeit als auch die Zertifikatsdaten. Reagieren Sie nicht darauf, indem Sie ein beliebiges Stammzertifikat hinzufügen oder ein Flag verwenden, das Zeitprüfungen in einem Produktionsabnahmetest überspringt.

Wenn ein Zertifikat bis zu einem geplanten Wartungsfenster gültig bleiben muss, wandeln Sie den verbleibenden Zeitraum in Sekunden um und verwenden Sie `-checkend`. 30 Tage entsprechen beispielsweise 2.592.000 Sekunden.

```sh
openssl x509 -in portal-leaf.pem -noout -checkend 2592000
```

Der Befehl gibt einen Status ungleich null zurück, wenn das Zertifikat innerhalb des angeforderten Zeitraums abläuft. Die Automatisierung sollte diesen Status als Anlass zur Untersuchung oder Erneuerung behandeln, nicht als Beweis für eine intakte Kette. Ein nützliches Skript erfasst neben dem Befehlsstatus den Betreff und das Ablaufdatum des Zertifikats, ohne Inhalte privater Schlüssel offenzulegen.

Vergleichen Sie vor einem Neustart den Fingerabdruck des Kandidaten mit dem genehmigten Bereitstellungsartefakt und prüfen Sie in der Dienstkonfiguration die Pfade zum Zertifikat und Schlüssel. Verwenden Sie das dokumentierte Validierungs- und Neustartverfahren des Daemons. Fragen Sie anschließend den aktiven Listener unter Verwendung des Diensthostnamens ab und überprüfen Sie das tatsächlich präsentierte Zertifikat. Wenn ein Reverse Proxy TLS beendet, untersuchen Sie dessen Endpunkt und nicht ein Anwendungs-Backend, das kein TLS bereitstellt. Halten Sie im Ticket den beobachteten Fingerabdruck, die Uhrzeit, den Hostnamen, die verwendete Vertrauensquelle für die Überprüfung und das Ergebnis des Neustarts fest.

OpenSSL 3.5 kann bei der Zertifikatspfadprüfung die vorgesehene TLS-Server-Verwendung und den Hostnamen prüfen. Gib die zugelassenen Produktions-Vertrauensanker mit `-CAfile` an und übergib Zwischenzertifikate mit `-untrusted` als Material für den Kettenaufbau. Das Beispiel prüft lokale Zertifikatsdateien für einen Dokumentations-Hostnamen. Teste nach der Installation den Dienst von einem freigegebenen Client, um die für diesen Namen gelieferte Kette zu bestätigen.

```console
$ openssl verify -purpose sslserver -verify_hostname payroll.example.net \
    -CAfile org-roots.pem -untrusted issuer-chain.pem portal-leaf.pem
```

## Unvollständige Host- und Vertrauensprüfung

- **Nur das Ablaufdatum prüfen.** Ein aktueller Gültigkeitszeitraum belegt weder eine Übereinstimmung mit dem Hostnamen noch eine vertrauenswürdige Kette. Führen Sie alle drei Prüfungen durch.
- **Eine lesbare PEM-Datei für gültig halten.** Erfolgreiches Einlesen bedeutet nur, dass OpenSSL die Eingabe dekodiert hat. Überprüfen Sie Kette und erwartete Identität getrennt.
- **Ein Zwischenzertifikat versehentlich als vertrauenswürdig einstufen.** Verwenden Sie `-untrusted` für Material zum Kettenaufbau, wenn sich der genehmigte Vertrauensanker an anderer Stelle befindet. Fügen Sie Zwischenzertifikate nicht leichtfertig einem Stammzertifikatsspeicher hinzu.
- **Den falschen Hostnamen testen.** Verwenden Sie den von Clients angeforderten Namen einschließlich Proxy- oder Virtual-Host-Namen und nicht die Adresse eines Backends.
- **Lokale Validierung mit dem Live-Zustand verwechseln.** Eine Offline-Prüfung der Datei zeigt nicht, was ein laufender Listener derzeit bereitstellt. Prüfen Sie nach dem kontrollierten Neustart.
- **Zum Debuggen eines Zertifikats einen privaten Schlüssel weitergeben.** Für die Untersuchung eines Zertifikats und die Überprüfung seiner Kette muss der private Schlüssel nicht offengelegt werden.

:::exam-lens Zertifikat lesen, vergleichen und verifizieren
- Zwischen der Anzeige von Zertifikatsfeldern und der Überprüfung einer Zertifikatskette unterscheiden.
- Mit einer Hostnamenprüfung eine Identitätsabweichung diagnostizieren und mit Datumsfeldern die Gültigkeit untersuchen.
- Den Unterschied zwischen einer Eingabe mit vertrauenswürdigen CAs und nicht vertrauenswürdigen Zwischenzertifikaten erklären.
- Prüfgrundlagen bewusst auswählen und ein erfolgreiches Ergebnis innerhalb des jeweiligen Vertrauenskontexts interpretieren.
- Nach einer Konfigurationsänderung das vom laufenden Dienst präsentierte Zertifikat bestätigen.
:::

## Identitäts- und Kettenprüfung erfassen

- `openssl x509` untersucht Zertifikatsfelder und kann Hostidentität und Ablaufzeiträume prüfen.
- `openssl verify` validiert eine Kette anhand ausdrücklich ausgewählter Vertrauenseingaben.
- Zwischenzertifikate können beim Aufbau einer Kette helfen, ohne Vertrauensanker zu sein.
- Eine gute Rotationsprüfung umfasst Dateiidentität, Gültigkeitsdaten, Kettenvertrauen und den aktiven Listener.
- Schützen Sie private Schlüssel und dokumentieren Sie den genauen Zertifikatsfingerabdruck und die verwendete Vertrauensquelle.
