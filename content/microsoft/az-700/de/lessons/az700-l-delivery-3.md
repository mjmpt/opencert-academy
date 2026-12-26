---
id: az700-l-delivery-3
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-3
lang: de
title: Front Door-Routen, Ursprünge, TLS, Caching und Regeln konfigurieren
summary: Einen Front Door-Anfragepfad vom Endpunkt und der Domäne über Routen und Ursprungsgruppen aufbauen und anschließend TLS, Caching, Beschleunigung
  und URL-Regeln anwenden.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/frontdoor/front-door-overview
  title: Azure Front Door overview (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Front Door is an advanced content delivery network
  - Azure Front Door provides efficient content delivery through global
  - Terminate SSL offload at the edge and use integrated certificate management
- url: https://learn.microsoft.com/en-us/azure/frontdoor/how-to-configure-endpoints
  title: Configure an Azure Front Door route (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Configure all URL path patterns that this route accepts
  - Azure Front Door determines the traffic based on exact match first
  - Specify whether HTTPS is enforced for the incoming HTTP requests
- url: https://learn.microsoft.com/en-us/azure/frontdoor/how-to-configure-origin
  title: How to configure an origin for Azure Front Door (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Before you can create an Azure Front Door origin
  - With this value you can set primary, secondary, and backup origins
  - Assign weights to your origins to determine how traffic gets distributed
- url: https://learn.microsoft.com/en-us/azure/frontdoor/standard-premium/how-to-configure-https-custom-domain
  title: Configure HTTPS on a custom domain (Microsoft Learn)
  checked: '2026-12-17'
  expect:
  - an Azure Front Door-managed certificate
  - customer-managed certificate (BYOC)
- url: https://learn.microsoft.com/en-us/azure/frontdoor/front-door-caching
  title: Caching with Azure Front Door (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - When caching is configured on your route, the edge site
  - Static assets such as images, CSS, and JavaScript files
  - Only requests that use the GET request method are cacheable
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
Ein regionales Medienunternehmen verlegt sein Kundenportal hinter Azure Front Door. Das Änderungs-Ticket verlangt einen globalen Hostnamen, zwei Web-Ursprünge in getrennten Regionen, HTTPS für Kunden und eine Umleitung vom alten Hostnamen. Der Release-Manager möchte außerdem, dass statische Ressourcen in Nutzernähe zwischengespeichert werden, während API-Aufrufe weiterhin die Anwendung erreichen. Sie müssen den Anfragepfad vom Endpunkt über die Route bis zur Ursprungsgruppe aufbauen und anschließend TLS und Regeln konfigurieren, ohne das Verhalten am Edge mit dem Verhalten der Anwendung zu verwechseln.
:::

## Was Sie wissen müssen

### Die Rolle von Front Door im Anfragepfad

Azure Front Door ist ein globaler Dienst für die Anwendungsbereitstellung auf HTTP-Ebene. Ein Client löst einen Front Door-Endpunkt auf und verbindet sich mit einem Edge Point of Presence. Front Door wertet die Anfrage anhand der konfigurierten Domänen, Routen, Regeln und Ursprungskonfiguration aus und leitet sie an einen Ursprung weiter, wenn die Anfrage nicht aus dem Cache bedient wird. Der Nutzer sieht den öffentlichen Hostnamen. Das Backend empfängt eine Anfrage, die über den Front Door-Dienst weitergeleitet wurde. Das unterscheidet sich von einem regionalen Layer-4-Lastenausgleich, der TCP- oder UDP-Datenströme verteilt, ohne URL-Pfade oder HTTP-Hostnamen auszuwerten.

Betrachten Sie die Konfiguration als Kette. Ein Endpunkt gibt der Bereitstellung einen global erreichbaren Namen. Eine benutzerdefinierte Domäne ermöglicht dem Dienst, Anfragen für einen Hostnamen zu beantworten, den Ihre Organisation kontrolliert. Eine Route bindet eine oder mehrere Domänen und Pfadmuster an eine Ursprungsgruppe und legt Protokoll-, Weiterleitungs- und Cacheverhalten fest. Ein Regelsatz kann ausgewählte Anfragen vor oder während des Routings ändern. Ein Ursprung ist eine tatsächliche Backend-Adresse. Eine Ursprungsgruppe fasst Ursprünge zusammen und steuert die Auswahl anhand des Zustands. Fehlt ein Glied, kann ein gesundes Backend über den erwarteten Hostnamen unerreichbar sein.

Front Door ist kein Anwendungsserver. Der Dienst repariert keine Anwendungsantwort, macht ein privates Backend nicht automatisch öffentlich und macht einen zustandsbehafteten Dienst nicht zustandslos. Die Anwendung bleibt für Authentifizierung, Autorisierung, Sitzungsdesign und korrekte Antwortcodes zuständig. Front Door kann den Einstieg, die globale Verteilung, die Beschleunigung und Richtlinien am Edge verbessern. Halten Sie diese Zuständigkeiten getrennt, wenn Sie die Architektur darstellen und fehlgeschlagene Anfragen untersuchen.

### Die Ebene anhand der erforderlichen Funktionen auswählen

Der Lernleitfaden erwartet, dass Sie anhand der Anforderungen eine Ebene auswählen. Vergleichen Sie die verlangten Funktionen, statt aus Gewohnheit zu wählen. Standard ist für gängige Anforderungen an die Inhaltsbereitstellung und Anwendungsbeschleunigung vorgesehen. Premium ergänzt Sicherheits- und private Konnektivitätsfunktionen, einschließlich des Ursprungszugriffs über Private Link, sofern unterstützt. Die Premium-Ebene ist relevant, wenn der Ursprung keinen direkten öffentlichen Eingang akzeptieren darf und der Anfragepfad eine verwaltete private Verbindung verwenden muss. Prüfen Sie die Unterstützung für Ursprungstyp und Region, bevor Sie eine bestimmte Kombination privater Ursprünge zusagen.

Die Ebenenwahl wirkt sich auf mehr als den Preis aus. Sie bestimmt, welche Funktionen konfiguriert und welche Sicherheitsgrenzen durchgesetzt werden können. Ein öffentlicher Ursprung kann mithilfe unterstützter Ursprungsschutzfunktionen so eingeschränkt werden, dass er nur Front Door-Datenverkehr akzeptiert. Das ist jedoch nicht gleichbedeutend mit einem privaten Endpunkt. Private Link stellt einen privaten Netzwerkpfad zu einem unterstützten Ursprung bereit. Wenn die Richtlinie verlangt, dass der Dienst keinerlei öffentliche Netzwerkerreichbarkeit hat, dokumentieren Sie diese genaue Anforderung und wählen Sie ein unterstütztes Premium-Design. Wenn sich der Ursprung bereits hinter einem internen Lastenausgleich oder einem unterstützten Plattformdienst im privaten Netzwerk befindet, prüfen Sie vor dem Erstellen der Route die konkrete Ursprungsintegration.

### Ursprünge und Ursprungsgruppen

Ein Ursprung ist das Ziel, zu dem Front Door eine Verbindung herstellt. Je nach unterstütztem Ursprungstyp kann es sich um einen Hostnamen oder eine Adresse für einen Anwendungsdienst, Speicherendpunkt oder ein anderes Backend handeln. Der Hostname des Ursprungs, der Zertifikatsname, der HTTP-Hostheader und der Name des Backend-Listeners hängen zusammen, haben aber unterschiedliche Aufgaben. Bei HTTPS muss das vom Ursprung präsentierte Zertifikat für den Namen gültig sein, den Front Door zur Prüfung der Backendverbindung verwendet. Der an die Anwendung gesendete Hostheader muss außerdem dazu passen, wie die Anwendung Anfragen routet. Eine Abweichung kann zu einem TLS-Fehler, einer Standardwebsite oder einem Anwendungsfehler führen, selbst wenn DNS und Netzwerkerreichbarkeit funktionieren.

Eine Ursprungsgruppe ist eine logische Gruppe von Backends. Sie kann Integritätstests und Einstellungen für den Lastenausgleich enthalten. Integritätsprüfungen helfen Front Door dabei, neue Anfragen nicht an einen nicht fehlerfreien Ursprung zu senden. Sie beweisen nicht, dass jede Kundenaktion funktioniert. Ein Test, der `/health` abfragt, kann erfolgreich sein, während eine vom Datenbankzugriff abhängige Checkout-Route fehlschlägt. Wählen Sie einen leichten Pfad, der aussagekräftige Bereitschaft widerspiegelt, ohne dass ein vorübergehender Ausfall einer Abhängigkeit alle Ursprünge aus dem Verkehr nimmt. Konfigurieren Sie Protokoll, Pfad, Intervall und erwartete Antwort des Tests gezielt und beobachten Sie die Backendprotokolle während eines kontrollierten Tests.

Prioritäten und Gewichtungen lösen unterschiedliche Verteilungsprobleme. Die Priorität gibt die Failover-Reihenfolge an. Die Gewichtung beeinflusst die Verteilung des Datenverkehrs auf berechtigte Ursprünge derselben Priorität. Wenn zwei Ursprünge die normale Last gemeinsam tragen sollen, weisen Sie ihnen die gewünschte Priorität und relative Gewichtungen zu. Wenn einer als Standby vorgesehen ist, verwenden Sie über die unterstützte Prioritätskonfiguration eine niedrigere Präferenz. Der Integritätsstatus bleibt Teil der Auswahlberechtigung. Verlassen Sie sich nicht auf die Gewichtung, damit ein nicht verfügbarer primärer Ursprung Datenverkehr erhält.

### Routen ordnen Anfragen zu

Eine Route ordnet eine Domäne Pfadmustern und einer Ursprungsgruppe zu. Eine Anfrage muss dem konfigurierten Domänen- und Pfadverhalten entsprechen, damit sie wie vorgesehen weitergeleitet wird. Eine Route für `/images/*` kann Bildanfragen an eine Speicher-Ursprungsgruppe leiten, während `/api/*` auf die Anwendungsgruppe verweisen kann. Die Reihenfolge und Überschneidungen von Routen sollten überprüft werden, da ein allgemeines Muster Anfragen erfassen kann, für die ein spezifischeres Verhalten vorgesehen ist. Testen Sie repräsentative URLs, darunter den Stamm-Pfad, einen verschachtelten Pfad, Abfragezeichenfolgen und einen unbekannten Pfad.

Eine Route steuert außerdem die Protokollverarbeitung. Legen Sie fest, ob HTTP-Anfragen zu HTTPS umgeleitet oder angenommen werden, und bestimmen Sie das Weiterleitungsprotokoll zum Ursprung. Bei der HTTPS-Terminierung am Edge ist die Verbindung vom Client zu Front Door verschlüsselt. TLS durchgehend verschlüsselt zusätzlich die Verbindung von Front Door zum Ursprung. Bei Kundenanmeldedaten oder vertraulichen Daten sollten beide Verbindungsabschnitte HTTPS verwenden. Die TLS-Terminierung am Edge bedeutet nicht, dass die Backendverbindung automatisch verschlüsselt ist.

Für benutzerdefinierte Domänen sind ein Nachweis der Kontrolle und eine DNS-Konfiguration erforderlich. Der öffentliche DNS-Eintrag leitet den benutzerdefinierten Namen mithilfe der unterstützten Eintragskonfiguration an den Front Door-Endpunkt weiter. Die Domäne muss dem betreffenden Endpunkt und der Route zugeordnet sein. Die Zertifikatsbereitstellung und die Domänenvalidierung haben jeweils einen eigenen Status. Es kann dauern, bis eine DNS-Änderung in Caches sichtbar wird. Prüfen Sie daher den autoritativen Eintrag und den Status der Front Door-Domäne, statt wiederholt nicht zusammenhängende Routeneinstellungen zu ändern.

### Regeln, Caching und Beschleunigung

Ein Regelsatz verarbeitet Anfrage- oder Antwortänderungen anhand von Bedingungen. Typische Anwendungen sind Umleitungen, URL-Umschreibungen, Headeränderungen und gezielte Änderungen des Routingverhaltens. Eine Umleitung weist den Client an, eine neue Anfrage an eine andere URL zu senden. Eine Umschreibung ändert die URL, die für das Routing zum Ursprung verwendet wird, während die für den Client sichtbare URL gleich bleibt. Entscheiden Sie danach, ob der Browser die neue Adresse anzeigen und anfordern soll. Eine Umleitung kann sich auf Lesezeichen und Client-Caches auswirken. Eine Umschreibung ist nützlich, wenn sich der Backendpfad vom öffentlichen Pfad unterscheidet.

Caching ist geeignet, wenn eine Antwort sicher für spätere Anfragen wiederverwendet werden kann. Statische Bilder, versionierte Skripte und öffentliche Downloads sind typische Kandidaten. Personalisierte Kontoantworten und häufig veränderte Transaktionsdaten sollten im Allgemeinen nicht zwischengespeichert werden, sofern Cache-Schlüssel und Antwortverhalten nicht sorgfältig entworfen wurden. Das Cacheverhalten hängt mit den Antwortheadern des Ursprungs und den Routeneinstellungen zusammen. Ein Cachetreffer kann während eines Tests ein Problem bei der Bereitstellung oder Konfiguration des Ursprungs verbergen. Verwenden Sie beim Prüfen einer geänderten Antwort ein eindeutiges Testobjekt oder eine kontrollierte Cache-Leerung. Nehmen Sie niemals an, dass eine erfolgreiche Antwort vom Edge einen erneuten Abruf vom Ursprung beweist.

Die Datenverkehrsbeschleunigung verringert über das globale Edge-Netzwerk die Entfernung oder Netzwerkkosten zwischen einem Nutzer und der Anwendung. Die Beschleunigung verringert weder die Verarbeitungszeit der Anwendung selbst noch behebt sie eine langsame Datenbankabfrage. Messen Sie den gesamten Pfad, einschließlich Client-DNS, Edge-Antwort, Ursprungszeit und Anwendungsabhängigkeiten. Beschreiben Sie die Beschleunigung nicht als Garantie für eine geringere Latenz bei jedem Nutzer oder jeder Anfrage.

### Entscheidungen vergleichen

| Anforderung | Konfigurationswahl | Grund |
| --- | --- | --- |
| Ein öffentlicher Anwendungseinstieg über mehrere Regionen | Front Door-Endpunkt mit einer Route | Globaler HTTP-Einstieg und Auswahl des Ursprungs |
| URL-Pfade leiten Anfragen an verschiedene Backends | Separate Routen oder Regelverhalten | Front Door kann Eigenschaften von HTTP-Anfragen auswerten |
| Die Browseradresse soll sich zu einer Ersatz-URL ändern | Umleitungsregel | Der Client erhält eine Umleitungsantwort |
| Der Backendpfad ändert sich, während die öffentliche URL gleich bleibt | Umschreibungsregel | Der Client verwendet weiterhin die ursprüngliche URL |
| Der Ursprung darf keinen öffentlichen Eingang haben | Unterstützter Premium Private Link-Ursprung | Verwendet eine private Verbindung für unterstützte Ursprungstypen |
| Ein unveränderliches öffentliches Skript kann wiederverwendet werden | Für diesen Inhalt konfiguriertes Routen-Caching | Wiederholte Anfragen können am Edge bedient werden |
| Eine kundenspezifische API-Antwort | Caching deaktivieren oder streng kontrollieren | Verhindert, dass die Antwort eines Nutzers an einen anderen ausgeliefert wird |

## So funktioniert es in der Praxis

Angenommen, `portal.contoso.example` stellt die Kundenoberfläche bereit. Die Anwendung hat zwei Ursprünge: `portal-east.azurewebsites.net` und `portal-west.azurewebsites.net`. Ein Speicherursprung stellt versionierte Ressourcen unter `/assets/` bereit. Die öffentliche Route leitet `/assets/*` an eine Speicher-Ursprungsgruppe und andere Pfade an die Ursprungsgruppe der Anwendung weiter. Beide Anwendungsursprünge verwenden HTTPS. Der Ursprung im Osten ist primär, der im Westen ist als Failover vorgesehen.

Erstellen Sie zuerst das Front Door-Profil auf der Ebene, die die Anforderungen an Ursprungssicherheit und Bereitstellung erfüllt. Erstellen Sie einen Endpunkt und definieren Sie anschließend die beiden Ursprungsgruppen. Fügen Sie jeden Anwendungsursprung mit dem korrekten Ursprungshostnamen und Backend-Hostheader hinzu. Legen Sie HTTPS als Ursprungsprotokoll fest und prüfen Sie den Zertifikatsnamen. Konfigurieren Sie die Prioritäten der östlichen und westlichen Ursprünge so, dass primäres Verhalten und Failover abgebildet werden. Fügen Sie einen Integritätstestpfad wie `/ready` erst hinzu, nachdem das Anwendungsteam bestätigt hat, dass dieser die Bereitschaft für Kundenverkehr widerspiegelt.

Fügen Sie als Nächstes die benutzerdefinierte Domäne hinzu. Schließen Sie die vom Dienst verlangte Domänenvalidierung ab, erstellen Sie den DNS-Eintrag mit dem Endpunktwert und warten Sie, bis die Domäne akzeptiert wurde. Binden Sie die Domäne an die passende Route. Verwenden Sie keinen Produktions-DNS-Wechsel als ersten Test. Testen Sie mit dem generierten Endpunkt oder einem Staging-Hostnamen, prüfen Sie den Status von Front Door-Domäne und Route und rufen Sie dann mit einem Client sowohl den Stamm-Pfad als auch einen verschachtelten API-Pfad ab.

Erstellen Sie das Routenverhalten als überprüfbare Zuordnung. Die Anwendungsroute enthält die benutzerdefinierte Domäne, die Anwendungs-Ursprungsgruppe und die vorgesehenen Pfadmuster. Die Ressourcenroute enthält `/assets/*`, die Speicher-Ursprungsgruppe und ein für unveränderliche versionierte Dateien geeignetes Cacheverhalten. Aktivieren Sie die HTTPS-Umleitung, wenn Klartext-HTTP immer zur sicheren URL wechseln soll. Erstellen Sie für die Umleitung vom alten Hostnamen einen separaten Regelsatz und bestätigen Sie, dass die Ziel-URL absolut ist und HTTPS verwendet.

Eine hilfreiche Validierungssequenz prüft Antwortheader, Status und Backendprotokolle, statt sich darauf zu verlassen, dass eine Seite einmal gerendert wurde:

```text
curl -I https://portal.contoso.example/
curl -I https://portal.contoso.example/api/status
curl -I https://portal.contoso.example/assets/app.8f31.js
```

Die erste Antwort sollte die Anwendungsroute erreichen. Die API-Antwort sollte nicht unerwartet zwischengespeichert werden. Die versionierte Ressource kann nach wiederholten Anfragen Cache-Header zeigen, abhängig vom konfigurierten Cacheverhalten und der Antwort. Prüfen Sie in den Anwendungsprotokollen den weitergeleiteten Host und Pfad. Vergleichen Sie in der Front Door-Überwachung den Zustand des Ursprungs und die Anfrageergebnisse. Wenn der Ursprung einen Zertifikatsfehler zurückgibt, prüfen Sie den Ursprungshostnamen, den Antragstellernamen des TLS-Zertifikats und den Backend-Hostheader. Wenn der falsche Ursprung Datenverkehr erhält, prüfen Sie zuerst den Routentreffer und die Priorität der Ursprungsgruppe, bevor Sie DNS ändern.

Testen Sie die Umleitung für den älteren Hostnamen separat. Ein permanenter Umleitungseintrag kann von Browsern gespeichert werden. Beginnen Sie daher mit einer temporären Testdomäne oder verwenden Sie einen Client, der den Umleitungsstatus nicht speichert. Bestätigen Sie den `Location`-Wert und prüfen Sie anschließend die Zielroute. Wenn stattdessen eine Umschreibung verwendet wird, bestätigen Sie, dass die Browseradresse unverändert bleibt und der Ursprung den von der Anwendung erwarteten umgeschriebenen Pfad erhält.

:::predict Eine Medienportalroute liefert `/assets/*` aus einer Speicherursprungsgruppe und `/api/*` aus zwei regionalen Anwendungsursprüngen aus. Nach einer Bereitstellung melden Nutzende veraltete Ressourcen, während API-Antworten aktuell sind. Was sollte das Team zuerst untersuchen?
Untersuchen Sie das Cacheverhalten der Ressourcenroute und die Antwortheader der genau versionierten Ressource. Stellen Sie dann fest, ob der Test einen Treffer im Edge-Cache erhält. Front Door kann eine zwischengespeicherte Antwort ohne neuen Abruf vom Ursprung liefern. Eine erfolgreiche Antwort belegt daher nicht, dass der Speicherursprung das neue Objekt enthält. Vergleichen Sie eine eindeutig versionierte Ressource oder verwenden Sie das kontrollierte Cache-Löschverfahren des Teams. Bestätigen Sie, dass die Route `/assets/*` an die vorgesehene Speicherursprungsgruppe sendet. Prüfen Sie das API-Verhalten getrennt, denn API-Antworten sollten nicht nach den Cacheannahmen für statische Ressourcen beurteilt werden. Liefert der Ursprung selbst bei einer direkten kontrollierten Prüfung veraltete Inhalte, untersuchen Sie die Bereitstellung. Ist nur die Edge-Antwort veraltet, prüfen Sie Cachefähigkeit und Routeneinstellungen, bevor Sie Ursprungsprioritäten oder DNS ändern.
:::
```oca-lab
{
  "id": "az700-delivery3-frontdoor-cache-v1",
  "type": "branch",
  "title": "Veraltete Ressourcenantwort nachverfolgen",
  "start": "asset",
  "nodes": {
    "asset": {
      "prompt": "Nach einer Portalbereitstellung erscheint `/assets/app.js` am Front Door-Endpunkt veraltet. Der Speicherursprung enthält einen neuen Build. Was sollte die Fachkraft zuerst untersuchen?",
      "choices": [
        {
          "label": "Die Ursprungspriorität ändern, bevor die Ressourcenroute geprüft wird.",
          "verdict": "avoid",
          "outcome": "Die Failover-Präferenz wird geändert, ohne dass ein Nachweis für ein Problem mit der Ursprungsgesundheit vorliegt.",
          "explain": "Das Symptom betrifft zwischengespeicherte Ressourceninhalte, nicht die Zulässigkeit des Ursprungs."
        },
        {
          "label": "Cacheverhalten der Route, Antwortheader und einen möglichen Treffer im Edge-Cache prüfen.",
          "verdict": "best",
          "outcome": "Das Team kann zwischengespeicherte Auslieferung von einem Bereitstellungsproblem am Ursprung unterscheiden.",
          "explain": "Ein Cachetreffer kann Inhalte ohne neuen Abruf vom Ursprung zurückgeben.",
          "next": "api"
        }
      ]
    },
    "api": {
      "prompt": "Dieselbe Veröffentlichung liefert aktuelle API-Antworten. Wie sollte das Team die API-Route während der Untersuchung des Ressourcen-Caches prüfen?",
      "choices": [
        {
          "label": "Einen API-Pfad testen und dessen Route, Antwortheader und Backendprotokolle getrennt prüfen.",
          "verdict": "best",
          "outcome": "Das API-Routing wird geprüft, ohne ein Cacheverhalten statischer Ressourcen vorauszusetzen.",
          "explain": "Verschiedene Routen und Antwortsemantiken können unterschiedliche Cacheeinstellungen haben."
        },
        {
          "label": "Annehmen, die API-Antwort beweise, dass die Ressourcenanfrage frisch den Speicher erreicht hat.",
          "verdict": "avoid",
          "outcome": "Nachweise einer Route werden auf eine andere Route übertragen.",
          "explain": "Ressourcen- und API-Pfade verwenden unterschiedliche Routen- und Cacheeinstellungen."
        }
      ]
    }
  }
}
```

:::warning Häufige Fehler
- Front Door wie einen Layer-4-Lastenausgleich behandeln. Verwenden Sie Front Door für Routing auf HTTP-Ebene und einen Layer-4-Dienst, wenn die Anforderung die Verteilung von einfachem TCP- oder UDP-Datenverkehr ist.
- Eine Ebene auswählen, bevor die erforderliche Ursprungssicherheit dokumentiert ist. Prüfen Sie, ob Private Link erforderlich ist und ob der gewählte Ursprungstyp unterstützt wird.
- Einen Ursprungshostnamen festlegen, aber einen dazu unpassenden Hostheader für die Anwendung verwenden. Prüfen Sie die TLS-Namensvalidierung und das Virtual-Host-Routing der Anwendung getrennt.
- Einen oberflächlichen Integritätstest verwenden, der die Existenz eines Prozesses meldet, obwohl die Anwendung keine Anfragen bedienen kann. Wählen und testen Sie einen Bereitschaftsendpunkt gemeinsam mit dem Anwendungsverantwortlichen.
- Personalisierte oder transaktionsbezogene Antworten zwischenspeichern. Legen Sie die Cachefähigkeit anhand der Bedeutung der Antwort fest und prüfen Sie Header und Cache-Schlüsselverhalten.
- Umleitung und Umschreibung verwechseln. Eine Umleitung ändert das Ziel der Client-Anfrage. Eine Umschreibung ändert, was Front Door an den Ursprung sendet.
:::

:::exam-lens Prüfungsschwerpunkte
- Globale Anforderungen an die HTTP-Bereitstellung Front Door zuordnen und den Dienst vom regionalen Layer-4-Lastenausgleich unterscheiden.
- Eine Ebene anhand der erforderlichen Sicherheits- und Bereitstellungsfunktionen auswählen, einschließlich unterstützter privater Ursprungskonnektivität.
- Endpunkt, benutzerdefinierte Domäne, Route, Ursprungsgruppe und Ursprung als separate Konfigurationsobjekte nachverfolgen.
- Verhalten für Zustand, Priorität und Gewichtung des Ursprungs auswählen, um Anforderungen an normale Verteilung und Failover zu erfüllen.
- TLS am Edge von durchgehendem TLS unterscheiden und anhand des für den Client sichtbaren Verhaltens zwischen Umleitung und Umschreibung wählen.
- Entscheiden, welche Antworten zwischengespeichert werden dürfen, und erkennen, dass Beschleunigung langsame Anwendungsverarbeitung nicht behebt.
:::

## Zusammenfassung

- Front Door stellt globale HTTP-Anwendungsbereitstellung über Endpunkte, Domänen, Routen, Ursprungsgruppen und Ursprünge bereit.
- Routen ordnen Anfragen zu und wählen Ursprungsgruppen aus. Ursprungsgruppen legen Integritäts- und Auswahlverhalten für Backends fest.
- Die Priorität gibt die Failover-Präferenz an, während die Gewichtung die relative Verteilung auf berechtigte Ursprünge steuert.
- HTTPS vom Client zum Edge verschlüsselt für sich allein nicht die Verbindung vom Edge zum Ursprung.
- Umleitungen ändern das Client-Ziel, während Umschreibungen den Anfragepfad zum Ursprung ändern.
- Zwischenspeichern sollten Sie nur Inhalte, deren Wiederverwendung für die Nutzer und gemäß der Bedeutung der Anwendungsantwort sicher ist.
