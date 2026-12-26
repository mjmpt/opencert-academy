---
id: az700-l-delivery-2b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-2
lang: de
title: 'Application Gateway: TLS- und Rewrite-Verhalten konfigurieren'
summary: Lege fest, wo TLS terminiert, sichere Verschlüsselung zum Backend bei Bedarf erhalten bleibt und Rewrite-Regeln an der richtigen Stelle
  der Anfrageverarbeitung greifen.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/application-gateway/configuration-http-settings
  title: Azure Application Gateway HTTP settings configuration (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - for layer 7 proxy configurations that support HTTP and HTTPS protocols
  - for layer 4 proxy (preview) configurations that support TLS
  - host name application gateway allows for the connection
  - pick host name from backend address
- url: https://learn.microsoft.com/en-us/azure/application-gateway/rewrite-http-headers-url
  title: Rewrite HTTP headers and URL on your application gateway (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - add, remove, or update HTTP request and response headers
  - rewrite the host name, path, and query string of the request URL
  - routing rule can have only one rewrite associated with it
  - application gateway evaluates the contents of the http(s) requests and responses
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Szenario
Ein Gesundheitsportal hat seinen öffentlichen TLS-Endpunkt zu Application Gateway verlagert. Bei einer Compliance-Prüfung stellt sich heraus, dass der Datenverkehr vom Gateway zum Dienst für Patientenakten weiterhin HTTP verwendet. Außerdem muss eine Legacy-Anwendung einen Antwortheader erhalten und einen alten URL-Pfad auf eine neue Route abbilden. Der Netzwerkingenieur muss die Transportsicherheit korrigieren und die Rewrites zugleich so eng begrenzen, dass keine anderen Anfragen verändert werden.
:::

## Was Sie wissen müssen

### TLS wird auf beiden Seiten des Gateways konfiguriert

Ein HTTPS-Listener nimmt verschlüsselten Clientdatenverkehr entgegen und verwendet ein Zertifikat, um TLS bei Application Gateway zu terminieren. Durch die Terminierung kann das Gateway HTTP-Anfrageattribute für Routing- und Richtlinienentscheidungen auswerten. Die Backend-Verbindung wird unabhängig davon in den Backend-Einstellungen konfiguriert. Verwendet das Backend ebenfalls HTTPS, bleibt die Verbindung vom Gateway zum Server verschlüsselt. Das ist Ende-zu-Ende-TLS über zwei getrennte TLS-Sitzungen hinweg, kein einzelner, ununterbrochener Handshake vom Client bis zum Backend.

Das Listener-Zertifikat muss zum öffentlichen Hostnamen passen und für Clients vertrauenswürdig sein. Für HTTPS zum Backend muss Application Gateway die Backend-Verbindung gemäß seiner Konfiguration und den Plattformanforderungen herstellen und validieren können. Die Handhabung des Hostnamens ist wichtig, da das Backend eine Site anhand von TLS SNI oder des HTTP Host-Headers auswählen kann. Legen Sie das Backend-Hostname-Verhalten bewusst fest, wenn die Pooladresse eine IP-Adresse oder ein interner Name ist, der sich vom öffentlichen Site-Namen unterscheidet. Beheben Sie eine Zertifikatsabweichung nicht dadurch, dass Sie die Validierung ohne genehmigtes Sicherheitskonzept deaktivieren.

Die HTTP-Einstellungen definieren außerdem den Backend-Port, das Anfrage-Timeout, die Affinität, das Connection Draining und weiteres Verbindungsverhalten. Frontend-Port und Backend-Port müssen nicht übereinstimmen. Ein öffentlicher Listener kann beispielsweise 443 annehmen und eine Verbindung zum Backend auf 8443 herstellen, sofern Dienst und Netzwerksicherheitsregeln dies unterstützen. Dokumentieren Sie beide Verbindungsabschnitte getrennt, damit nicht angenommen wird, dass Listener-TLS den Backend-Datenverkehr automatisch verschlüsselt.

### Rewrite-Sets ändern HTTP-Daten

Rewrite-Regeln können Anfrage- und Antwortheader hinzufügen, entfernen oder aktualisieren sowie URL-Pfad- oder Abfragezeichenfolgenwerte umschreiben. Ein Rewrite-Regelsatz wird einer Routingregel zugeordnet. Bedingungen prüfen Anfrage- oder Antwortdaten und legen fest, ob eine Aktion ausgeführt wird. Das eignet sich zum Hinzufügen eines Korrelationsheaders, zum Entfernen eines Headers mit Serverinformationen oder zum Abbilden eines Legacy-Pfads auf eine Backend-Route, ohne die clientseitige URL zu ändern.

Rewrites sind nicht mit Weiterleitungen gleichzusetzen. Ein Rewrite ändert, was Application Gateway innerhalb des Anfrageablaufs sendet. Eine Weiterleitung gibt eine Antwort zurück, die den Client auffordert, eine neue Anfrage an eine andere URL zu senden. Das wirkt sich auf die Adresszeile des Browsers, Caches, relative Links und das Anwendungsverhalten aus. URL-Rewrite-Ausdrücke und Bedingungen müssen mit codierten Pfaden, Abfragezeichenfolgen und möglicherweise fehlenden Headern getestet werden. Vermeiden Sie allgemeine Muster, die unerwartet statische Dateien oder Integritätsprüfungen umschreiben.

Die Reihenfolge der Vorgänge beeinflusst das Ergebnis. Eine Bedingung sollte den vorgesehenen ursprünglichen oder aktuellen Wert auswerten, und das Ziel-Backend muss den umgeschriebenen Pfad akzeptieren. Ein Rewrite für Antwortheader kann keinen TLS-Handshake mit dem Backend beheben, da er erst greift, nachdem eine Backend-Antwort vorliegt. Ebenso ändert ein URL-Rewrite weder die DNS-Auflösung noch erstellt er einen Endpunkt. Verknüpfen Sie jede Transformation mit einer bestimmten Routingregel und verwenden Sie eine Testmatrix für passende und nicht passende Anfragen.

### TLS- und URL-Aktionen vergleichen

| Anforderung | Konfiguration | Wirkung |
| --- | --- | --- |
| Browser bis zum Gateway verschlüsseln | HTTPS-Listener mit Zertifikat | TLS endet am Gateway |
| Gateway bis zum Backend verschlüsseln | HTTPS-Backend-Einstellung | Eine separate TLS-Verbindung schützt den Backend-Abschnitt |
| Backend-Site benötigt einen bestimmten Host | Backend-Hostname-Verhalten | Stimmt die Verbindungsidentität und die Host-Behandlung der Anwendung aufeinander ab |
| Einen Header vor der Weiterleitung ändern | Rewrite für Anfrageheader | Das Backend erhält den geänderten Header |
| Einen an den Client gesendeten Header ändern | Rewrite für Antwortheader | Der Client sieht den geänderten Antwortheader |
| Backend-URL ohne Browsernavigation ändern | URL-Rewrite | Das Gateway leitet einen geänderten Pfad oder eine geänderte Abfrage weiter |
| Browser zu einer anderen URL senden | Weiterleitungsaktion | Der Client sendet eine neue Anfrage an das Ziel |

## So funktioniert es in der Praxis

Der Listener des Portals nimmt HTTPS für `records.fabrikam.example` auf Port 443 an. Das Zertifikat ist an den Listener gebunden. Der Backend-Dienst lauscht mit HTTPS auf Port 8443 und präsentiert ein Zertifikat für `records.internal.fabrikam.example`. Der Betreiber konfiguriert HTTPS zum Backend auf Port 8443 und legt das Backend-Hostname-Verhalten so fest, dass es dem internen Hostnamen entspricht, den der Dienst erwartet. Die Netzwerksicherheitsgruppe erlaubt dem Gateway-Subnetz den Zugriff auf Port 8443, und der Probe verwendet dasselbe Protokoll und dieselben Host-Anforderungen.

Das Gateway gilt nicht allein deshalb als fehlerfrei, weil der VM auf Ping antwortet. Der Ingenieur validiert die Zertifikatskette und den Namen des Backends, prüft den konfigurierten Hostwert und bestätigt, dass die Integritätsprobe den vorgesehenen Bereitschaftsendpunkt erreicht. Verwendet der Dienst eine private Zertifizierungsstelle, folgt das Team der unterstützten Vertrauenseinstellung für die Gateway-Generation und SKU. Es wechselt nicht stillschweigend zu unverschlüsseltem HTTP, nur damit die Probe erfolgreich ist.

Die Legacy-Anwendung erhält von älteren Clients `/member/records/v1?id=42`, während das Backend jetzt `/records?id=42` bereitstellt. Eine URL-Rewrite-Bedingung erkennt das alte Pfadpräfix und ändert nur den Pfadanteil. Die Abfragezeichenfolge bleibt erhalten. Die Routingregel bleibt demselben Backend-Pool und derselben Backend-Einstellung zugeordnet. Der Ingenieur testet den alten Pfad, einen modernen Pfad, eine Abfragezeichenfolge mit mehreren Parametern und eine Anfrage ohne den optionalen Parameter.

Ein zusätzlicher Antwortheader wird eingefügt, um ein nachgelagertes Überwachungssystem zu unterstützen. Die Regel prüft den Antwortstatus oder eine andere relevante Bedingung, bevor sie den Header festlegt. Das Team verifiziert, dass die Aktion nicht unbeabsichtigt einen vorhandenen Sicherheitsheader überschreibt. Nach den HTTP-Semantiken sind Headernamen nicht von der Groß- und Kleinschreibung abhängig. Für Prüfungen sollte die konfigurierte Regel dennoch eine einheitliche Schreibweise verwenden. Der Editor für Rewrite-Regelsätze im Portal stellt Bedingungen und Aktionen bereit. Bereitstellungsvorlagen können dieselben Ressourcenbeziehungen für wiederholbare Rollouts abbilden.

Die Validierungsmatrix umfasst einen externen TLS-Handshake, die Prüfung von Zertifikatshostname und Ablaufdatum, den Status der Backend-Probe, ein passendes Rewrite, eine nicht passende Anfrage und den Zugriffslog der Anwendung mit dem endgültigen Backend-Pfad. Während des Rollouts verwendet ein Canary-Hostname den neuen Regelsatz. Leitet ein Rewrite gültigen Datenverkehr an eine nicht vorhandene Route weiter, entfernen Sie die Zuordnung des Rewrites oder stellen Sie den vorherigen Regelsatz wieder her, während Listener und Backend-Pool erhalten bleiben. So beschränkt sich das Rollback auf das geänderte Verhalten.

:::predict Der Listener für `records.fabrikam.example` schließt das TLS des Clients ab, doch Anfragen an den Records-Dienst schlagen fehl, seit die Verbindung vom Gateway zum Backend auf HTTPS über Port 8443 geändert wurde. Das Backendzertifikat nennt `records.internal.fabrikam.example`. Welche Prüfungen unterscheiden ein TLS-Identitätsproblem von einem Umschreibungsproblem?
Prüfen Sie zuerst die Nachweise zum Backend-TLS: Bestätigen Sie, dass das Backend-Setting HTTPS über 8443 verwendet, das konfigurierte Verhalten für den Backend-Hostname zum Zertifikat und zur Diensterwartung passt und der Probe den erforderlichen Host und Bereitschaftspfad verwendet. Stellen Sie sicher, dass das Gateway-Subnetz diesen Port erreichen kann. Prüfen Sie danach das Anwendungsprotokoll für den Backendpfad und vergleichen Sie eine alte Anfrage mit einer Anfrage, die die Bedingung nicht erfüllt. Eine Umschreibung betrifft nur Anfragen, die ihrer Bedingung entsprechen. Eine Antwortheaderaktion kann keinen Handshake reparieren, der fehlschlug, bevor eine Backendantwort vorlag. Wenn die Regel nur den Pfad ändert, muss die Abfragezeichenfolge erhalten bleiben. So lässt sich feststellen, ob der Fehler beim Aufbau der Backendverbindung oder erst nach Eingang der Anfrage bei der Anwendung auftritt.
:::

:::warning Häufige Fehler
- Annehmen, dass ein HTTPS-Listener den Abschnitt vom Gateway zum Backend automatisch verschlüsselt.
- HTTPS zum Backend konfigurieren, ohne Hostname, Zertifikat, Port und Anforderungen der Probe aufeinander abzustimmen.
- Ein URL-Rewrite verwenden, obwohl der Client zu einer neuen Adresse navigieren soll.
- Einen Antwortheader ändern, um einen Fehler zu beheben, der auftritt, bevor eine Backend-Antwort vorliegt.
- Ein breites Pfadmuster umschreiben, das auch Integritätsprüfungen oder statische Ressourcen erfasst.
- Vergessen, Abfrageparameter bei einem URL-Rewrite beizubehalten oder bewusst umzuwandeln.
:::

:::exam-lens Prüfungsschwerpunkte
- Listener-TLS und Backend-TLS als unabhängige Konfigurationsentscheidungen behandeln.
- Backend-Hostname und Port auf das Backend-Zertifikat und die Anwendung abstimmen.
- Ein internes URL-Rewrite von einer für den Client sichtbaren Weiterleitung unterscheiden.
- Anwendungsfälle und Bedingungen für Rewrites von Anfrage- und Antwortheadern erkennen.
- Rewrites sowohl mit passendem als auch mit nicht passendem Datenverkehr validieren.
:::

## Zusammenfassung

- Ein HTTPS-Listener terminiert die TLS-Sitzung des Clients bei Application Gateway.
- HTTPS-Backend-Einstellungen erstellen eine separate verschlüsselte Verbindung vom Gateway zum Server.
- Hostname, Zertifikat, Port und Probe müssen für fehlerfreie TLS-Backends aufeinander abgestimmt sein.
- Rewrite-Sets können Header und URL-Komponenten innerhalb einer Routingregel ändern.
- Weiterleitungen fordern den Client zu einer neuen Anfrage auf, Rewrites tun das nicht.
- Eng gefasste Bedingungen und eine gezielte Testmatrix verringern unbeabsichtigte Änderungen.
