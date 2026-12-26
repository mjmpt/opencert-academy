---
id: az700-l-security-3
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-security-3
lang: de
title: Azure WAF-Richtlinien entwerfen und konfigurieren
summary: WAF-Richtlinien am richtigen HTTP-Durchsetzungspunkt platzieren, verwaltete und benutzerdefinierte Regeln abstimmen und anhand von Protokollen
  von der Erkennung zur Verhinderung wechseln.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/networking/design-guide/web-application-firewall
  title: Web Application Firewall for Azure networks (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - A WAF policy is a standalone Azure resource that contains
  - Deploy WAF as a policy attached to either Azure Application Gateway
  - WAF operates only at Layer 7 and understands HTTP semantics
- url: https://learn.microsoft.com/en-us/azure/web-application-firewall/afds/waf-front-door-policy-settings
  title: Policy settings for Web Application Firewall in Azure Front Door (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - A web application firewall (WAF) policy allows you to control access
  - the WAF doesn't take any actions other than to monitor and log
  - the WAF takes the specified action if a request matches a rule
- url: https://learn.microsoft.com/en-us/azure/web-application-firewall/ag/create-waf-policy-ag
  title: Create Web Application Firewall policies for Application Gateway (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - All new Web Application Firewall's WAF settings
  - In Detection mode, WAF doesn't block any requests
  - matching rules defined in the Microsoft Managed Rulesets you selected are blocked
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
Ein Einzelhandelsunternehmen betreibt einen öffentlichen Online-Shop über Azure Front Door und eine regionale Bestellanwendung hinter Application Gateway. Eine Sicherheitsüberprüfung verlangt verwaltete Schutzmaßnahmen gegen häufige Webangriffe. Das Anwendungsteam verwendet jedoch benutzerdefinierte Abfrageparameter, die falsch positive Ergebnisse auslösen können. Das Team muss den richtigen WAF-Standort auswählen, das Richtlinienverhalten sicher abstimmen und die Richtlinien an den vorgesehenen Listener oder Endpunkt binden.
:::

## Was Sie wissen müssen

### Was ein WAF auswertet

Eine Web Application Firewall prüft HTTP-Anforderungen auf Muster, die mit Angriffen auf der Anwendungsschicht verbunden sind. Azure WAF-Richtlinien enthalten den Betriebsmodus, verwaltete Regelsätze, benutzerdefinierte Regeln und Ausnahmen. Verwaltete Regeln bieten vom Anbieter gepflegte Erkennungslogik für häufige Bedrohungen. Benutzerdefinierte Regeln bilden anwendungsspezifische Bedingungen ab, etwa Einschränkungen für Quell-IP-Adressen oder Anforderungsattribute. Ausnahmen verhindern, dass ausgewählte Anforderungskomponenten von bestimmten verwalteten Regeln geprüft werden, wenn ein bestätigter Fehlalarm legitimen Datenverkehr beeinträchtigt.

Eine Ausnahme ist eine eng begrenzte Abweichung und kein Mittel, um den Schutz global abzuschalten. Ermitteln Sie die genaue Regel, die Übereinstimmungsvariable und den Selektor, die den Fehlalarm verursachen. Bestätigen Sie, dass die Anwendung die ausgenommene Eingabe tatsächlich benötigt. Beschränken Sie die Ausnahme auf die kleinstmögliche geeignete Richtlinie und dokumentieren Sie ihren Grund. Breite Ausnahmen können schädliche Inhalte in Feldern verbergen, die weiterhin geprüft werden müssen.

### Platzierung bei Front Door und Application Gateway

Azure Front Door ist ein globaler Edge-Dienst für internetfähige Anwendungen, die einen globalen HTTP-Einstiegspunkt und Edge-Auslieferung benötigen. Seine WAF-Richtlinie wird abhängig vom Richtlinienumfang Ressourcen von Front Door zugeordnet, etwa einer Domäne oder einem Routenendpunkt. Application Gateway ist ein regionaler Anwendungsbereitstellungsdienst, dessen WAF den über dieses Gateway geleiteten Datenverkehr schützt. Seine WAF-Richtlinie kann dem Gateway, einem Listener oder einer pfadbasierten Regel zugeordnet werden. Der Umfang bestimmt, welche Anforderungen die Richtlinie übernehmen.

Wählen Sie den WAF-Standort passend zum tatsächlichen Anforderungspfad. Wenn Benutzer über Front Door einsteigen und anschließend einen Application-Gateway-Ursprung erreichen, können beide Dienste Teil des Pfads sein. Jede Richtlinie schützt jedoch den Datenverkehr an ihrem eigenen Durchsetzungspunkt. Betrachten Sie eine WAF-Richtlinie nicht als unabhängigen Netzwerkfilter, der ein Backend schützt, das Benutzer über eine andere, ungeschützte Route erreichen können. Beschränken Sie alternative Pfade, wenn die Architektur eine Prüfung erfordert.

### Erkennungs- und Verhinderungsmodus

Im Erkennungsmodus wertet die Richtlinie Anforderungen aus und protokolliert Übereinstimmungen, ohne sie zu blockieren. Verwenden Sie diesen Modus bei der anfänglichen Abstimmung oder bei der Untersuchung eines vermuteten Fehlalarms. Er bietet keinen aktiven Schutz. Im Verhinderungsmodus führt die Richtlinie für übereinstimmende Anforderungen die konfigurierte Aktion aus, die üblicherweise Blockieren und Protokollieren umfasst. Planen Sie einen kontrollierten Übergang: Beobachten Sie den realen Datenverkehr, prüfen Sie die Protokolle, passen Sie nur begründete Ausnahmen oder Regeleinstellungen an und aktivieren Sie anschließend mit Überwachung und Rücksetzplan den Verhinderungsmodus.

Schließen Sie nicht allein daraus, dass eine Richtlinie den Datenverkehr schützt, weil sie existiert. Die Richtlinie muss aktiviert und dem richtigen Ressourcenumfang zugeordnet sein sowie im Datenverkehrspfad liegen. Bestätigen Sie die Diagnoseeinstellungen und prüfen Sie das richtige WAF-Protokollziel. Eine Richtlinie im Erkennungsmodus kann angriffstypische Übereinstimmungen melden und die Anforderung trotzdem an die Anwendung weiterleiten. Dieses Verhalten ist bei der Abstimmung nützlich, erfüllt aber keine Anforderung, solche Anforderungen zu blockieren.

### Verwaltete Regelsätze und benutzerdefinierte Regeln

Die verfügbaren verwalteten Regelsätze und Versionen hängen vom WAF-Produkt und der Tarifstufe ab. Prüfen Sie vor der Auswahl eines Regelsatzes die aktuelle Produktdokumentation. Ein neuerer Regelsatz kann die Abdeckung verbessern, aber auch zu anderen Übereinstimmungen und mehr Fehlalarmen führen. Führen Sie Änderungen am Regelsatz zunächst im Erkennungsmodus ein, prüfen Sie die Protokolle und testen Sie repräsentative Anwendungsabläufe, bevor Sie zum Verhinderungsmodus wechseln.

Verwaltete und benutzerdefinierte Regeln erfüllen unterschiedliche Aufgaben. Verwaltete Regeln erkennen bekannte Angriffsmuster in Anforderungskomponenten. Benutzerdefinierte Regeln bilden lokale Richtlinien ab, etwa das Zulassen eines bekannten Partnerbereichs oder das Blockieren einer nicht zugelassenen Methode. Ihre Auswertungsreihenfolge und Aktion sind wichtig. Je nach Produkt und Regelverhalten kann eine benutzerdefinierte Zulassungsregel beeinflussen, ob eine spätere Prüfung erfolgt. Ziehen Sie die spezifische Regeldokumentation für Front Door oder Application Gateway heran, statt anzunehmen, dass eine gleich bezeichnete Regel in beiden Produkten identisch funktioniert.

### Richtlinienentscheidungen vergleichen

| Bedarf | Front Door WAF | Application Gateway WAF |
| --- | --- | --- |
| Einen globalen HTTP-Einstiegspunkt schützen | Richtlinie dem Front-Door-Umfang zuordnen, der die Domäne oder Route empfängt | Kein globaler Edge-Durchsetzungspunkt |
| Einen regionalen Gateway-Listener schützen | Kann früher am Edge prüfen, ersetzt aber nicht den Gateway-Umfang | Richtlinie je nach Bedarf dem Gateway, Listener oder Pfad zuordnen |
| Mögliche Fehlalarme beobachten | Der Erkennungsmodus protokolliert Übereinstimmungen und lässt Anforderungen zu | Der Erkennungsmodus protokolliert Übereinstimmungen und lässt Anforderungen zu |
| Übereinstimmende Anforderungen blockieren | Der Verhinderungsmodus führt konfigurierte Aktionen aus | Der Verhinderungsmodus führt konfigurierte Aktionen aus |
| Ein bestätigtes Anforderungsfeld ausnehmen | Eine eng begrenzte Ausnahme in der Richtlinie konfigurieren | Eine eng begrenzte Ausnahme in der Richtlinie konfigurieren |

## So funktioniert es in der Praxis

Das Team für den Online-Shop beginnt mit einer Front-Door-WAF-Richtlinie im Erkennungsmodus. Die Bestell-API hinter Application Gateway hat eine eigene Richtlinie, da der regionale Listener auch ein direkter Einstiegspunkt für zugelassenen Partnerdatenverkehr ist. Die Sicherheitsabteilung stellt fest, dass ein Abfrageargument namens `searchText` eine verwaltete Regel für ein dokumentiertes Abfrageformat eines älteren Systems auslöst.

Erstellen Sie die Richtlinie im Portal für das richtige Produkt, wählen Sie einen geeigneten verwalteten Regelsatz aus, der von der bereitgestellten Tarifstufe unterstützt wird, und beginnen Sie im Erkennungsmodus. Ordnen Sie die Front-Door-Richtlinie der vorgesehenen Front-Door-Domäne oder Route zu. Wählen Sie für Application Gateway das Gateway, den Listener oder die Pfadregel aus, die die Anforderung tatsächlich verarbeitet. Wenden Sie eine Richtlinie auf Listenerebene nicht auf einen anderen Host an, wenn dessen Anforderungen abweichen.

Ein sicherer Abstimmungszyklus sieht so aus:

1. Leiten Sie normalen Datenverkehr des Online-Shops und der API über den WAF-Durchsetzungspunkt. Vergewissern Sie sich, dass der Ursprung nicht über einen unbeabsichtigten öffentlichen Pfad erreichbar ist.
2. Aktivieren Sie Diagnoseprotokolle und erfassen Sie für jedes gemeldete Ereignis den Zeitpunkt, den Anforderungspfad, die übereinstimmende Regel, die Aktion und den Richtlinienumfang.
3. Reproduzieren Sie die legitime Anforderung in einer Testumgebung und bestätigen Sie, welche genaue Anforderungskomponente die Übereinstimmung ausgelöst hat.
4. Fügen Sie nur dann eine eng begrenzte Ausnahme für die genaue Variable und den Selektor hinzu, wenn die Anwendung dies erfordert. Nehmen Sie nicht die gesamte Abfragezeichenfolge aus, um eine einzelne Übereinstimmung zu unterdrücken.
5. Testen Sie sowohl die legitime Anforderung als auch repräsentative angriffstypische Anforderungen erneut. Ein Test, der nur die geschäftliche Anforderung bestätigt, kann eine zu weit gefasste Umgehungsmöglichkeit übersehen.
6. Wechseln Sie zum Verhinderungsmodus, nachdem die Verantwortlichen die Protokollnachweise und Ausnahmen akzeptiert haben. Überwachen Sie blockierte Anforderungen und halten Sie ein Rücksetzverfahren bereit.

Eine Application-Gateway-Richtlinie kann über das Portal oder ARM/Bicep-Ressourcen erstellt werden. Eine vereinfachte Ressourcendeklaration veranschaulicht das Zuordnungskonzept. Produktionswerte wie Regelsatztyp und Version müssen den aktuell unterstützten Werten für das bereitgestellte Gateway entsprechen.

```bicep
resource wafPolicy 'Microsoft.Network/ApplicationGatewayWebApplicationFirewallPolicies@2023-09-01' = {
  name: 'storefront-waf'
  location: resourceGroup().location
  properties: {
    policySettings: {
      state: 'Enabled'
      mode: 'Detection'
    }
  }
}
```

Für diese Richtlinienressource ist weiterhin eine Konfiguration verwalteter Regeln und eine Zuordnung zum vorgesehenen Application-Gateway-Umfang erforderlich. Prüfen Sie vor der Bereitstellung die API-Version und das Schema in der aktuellen Microsoft-Dokumentation. Eine unvollständige Richtliniendeklaration ist keine produktionsreife WAF-Konfiguration.

Wenn eine Anforderung nach dem Wechsel zum Verhinderungsmodus blockiert wird, gleichen Sie die Clientanforderung mit dem WAF-Protokoll und der übereinstimmenden Regel ab. Ist das Ereignis legitim, ermitteln Sie die engste sichere Abstimmungsänderung. Ist es schädlich, lassen Sie die Blockierung bestehen und verwenden Sie das Protokoll als Nachweis für den Sicherheitsvorfall. Prüfen Sie die Anwendungsantwort separat, da auch die Anwendungsautorisierung oder ein anderer Proxy eine 403-Antwort verursachen kann.

### Beispielprüfung zur Feinabstimmung von WAF-Regeln

Halten Sie Anfragenachweise genau fest: Produkt, Listener oder Route, Quelle, Zeitstempel, Anfragepfad, passende Regel, Aktion und die im Protokoll genannte Komponente. Front Door und Application Gateway können dieselbe Anfrage prüfen. Ermitteln Sie daher, welcher Durchsetzungspunkt das Ereignis erzeugt hat. Eine erfolgreiche Antwort am Edge belegt nicht, dass ein regionales Gateway dieselbe Anfrage angenommen hat. Auch gilt der Ausschluss einer Richtlinie nicht automatisch für eine andere.

Der Erkennungsmodus kann helfen, Treffer während der Feinabstimmung zu beobachten, blockiert sie aber nicht. Im Präventionsmodus kann eine legitime Anfrage blockiert werden, wenn eine verwaltete Regel ein anwendungsspezifisches Feld als verdächtig einstuft. Wiederholen Sie die Anfrage in einer Testumgebung und klären Sie, ob die Anwendung das Feld benötigt. Begrenzen Sie jede Ausnahme auf den kleinsten Selektor und die kleinste Richtlinie. Testen Sie anschließend eine normale Geschäftsanforderung und eine repräsentative angriffstypische Anfrage. Prüfen Sie das Ergebnis gemeinsam mit den Zuständigen für Anwendung und Sicherheit, bevor Sie die Richtlinienänderung übernehmen. Belegen die Nachweise keinen Fehlalarm, lassen Sie den Schutz bestehen und untersuchen Sie stattdessen das Verhalten der Anwendung.
:::predict Eine WAF-Richtlinie von Application Gateway im Präventionsmodus blockiert einen Partner-Webhook. Anfragen über Front Door an den Shop sind weiterhin erfolgreich. Das WAF-Protokoll nennt eine verwaltete Regel und ein bestimmtes Anfragefeld. Was sollte die zuständige Person vor einer Richtlinienänderung prüfen?
Bestätigen Sie, dass die Anfrage über den vorgesehenen Application-Gateway-Listener einging. Prüfen Sie die passende Regel und das Feld und wiederholen Sie den legitimen Webhook in einer kontrollierten Umgebung. Benötigt die Anwendung dieses Feld, erwägen Sie nur einen gezielten Ausschluss für die bestätigte Variable und den Selektor. Testen Sie danach legitime und angriffstypische Anfragen erneut. Halten Sie die Nachweise von Front Door getrennt, da die Richtlinien unterschiedliche Durchsetzungspunkte schützen. Deaktivieren Sie nicht den gesamten Satz verwalteter Regeln, um eine einzelne Anfrage wieder zuzulassen.
:::

```oca-lab
{
  "id": "az700-waf-false-positive-scope",
  "type": "branch",
  "title": "Einen WAF-Fehlalarm gezielt abstimmen, ohne die Richtlinie zu schwächen",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Im Erkennungsmodus zeigt das WAF-Protokoll von Application Gateway bei einem gültigen Partner-Webhook einen Treffer einer verwalteten Regel auf `searchText`. Was sollte die für die Richtlinie zuständige Person vor dem Aktivieren des Präventionsmodus tun?",
      "choices": [
        {
          "label": "Wiederholen Sie die gültige Anfrage, bestätigen Sie das erforderliche Feld und testen Sie einen gezielten Ausschluss sowie angriffstypische Anfragen.",
          "verdict": "best",
          "outcome": "Die zuständige Person kann den bestätigten Konflikt mit der Anwendung abstimmen und zugleich prüfen, ob bösartige Muster weiterhin erkannt werden.",
          "explain": "Ausschlüsse sollten auf die kleinste bestätigte Variable und den kleinsten Selektor zielen. Prüfen Sie Geschäftsverkehr und repräsentative angriffstypische Eingaben, bevor Sie die Durchsetzung ändern.",
          "next": "second"
        },
        {
          "label": "Deaktivieren Sie den Satz verwalteter Regeln, weil eine gültige Anfrage einen Treffer ausgelöst hat.",
          "verdict": "avoid",
          "outcome": "Die Änderung entfernt weiter gefassten Schutz, ohne zu belegen, dass der gesamte passende Datenverkehr sicher ist.",
          "explain": "Ein einzelner Fehlalarm rechtfertigt nicht, andere verwaltete Erkennungsregeln abzuschalten. Wiederholen Sie die Anfrage und ermitteln Sie zuerst die genaue Regel und Variable."
        }
      ]
    },
    "second": {
      "prompt": "Der Ausschluss wurde getestet. Was muss geprüft werden, bevor der WAF-Schutz für Shop und Partnerroute als bestätigt gilt?",
      "choices": [
        {
          "label": "Verlassen Sie sich auf den Ressourcennamen der Richtlinie und eine erfolgreiche Shop-Antwort als Nachweis für beide Routen.",
          "verdict": "avoid",
          "outcome": "Die Partnerroute kann weiterhin ungeschützt sein, obwohl die Shop-Anfrage erfolgreich ist.",
          "explain": "Das Vorhandensein einer Richtlinie beweist weder ihre Zuordnung noch ihre Durchsetzung für jeden Pfad. Prüfen Sie jeden Produktgeltungsbereich und die zugehörigen Anfragenachweise."
        },
        {
          "label": "Prüfen Sie die Zuordnung der Richtlinie an den tatsächlichen Geltungsbereichen von Front Door und Application Gateway. Bestätigen Sie anschließend, dass kein unbeabsichtigter direkter Pfad die Prüfung umgeht.",
          "verdict": "best",
          "outcome": "Bei der Prüfung wird bestätigt, dass jeder Anfragepfad die für seinen Durchsetzungspunkt vorgesehene Richtlinie erreicht.",
          "explain": "Eine WAF-Richtlinie schützt nur Datenverkehr, der ihren zugeordneten Geltungsbereich erreicht. Prüfen Sie die tatsächliche Route und den Listener und testen Sie jeden alternativen Ursprungspfad."
        }
      ]
    }
  }
}
```

:::warning Häufige Fehler
- **Eine Produktionsrichtlinie im Erkennungsmodus belassen.** Der Erkennungsmodus meldet Übereinstimmungen, lässt die Anforderungen aber zu. Wechseln Sie nach abgeschlossener Abstimmung zum Verhinderungsmodus, wenn aktive Blockierung erforderlich ist.
- **Eine Richtlinie ohne Zuordnung erstellen.** Prüfen Sie den Richtlinienumfang am tatsächlichen Front-Door-Endpunkt oder am Application-Gateway-Listener und an der Route.
- **Annehmen, dass die Edge-Richtlinie den direkten Zugriff auf den Ursprung schützt.** Prüfen Sie alternative öffentliche Routen und schließen Sie Pfade, die den vorgesehenen Durchsetzungspunkt umgehen.
- **Für einen Fehlalarm eine breite Ausnahme hinzufügen.** Nehmen Sie nur die genaue Anforderungskomponente und Regel aus, die überprüft wurden.
- **Eine Regelsatzauswahl zwischen Produkten kopieren, ohne die Unterstützung zu prüfen.** Bestätigen Sie Tarifstufe, Produkt und aktuelle Regelsatzversion.
- **Eine blockierte Anforderung als Beweis ansehen, dass der WAF sie verursacht hat.** Gleichen Sie Zeitstempel, Richtlinie, Regel und Diagnoseprotokolle ab, bevor Sie die Konfiguration ändern.
:::

:::exam-lens Prüfungsfokus
- Front Door oder Application Gateway als WAF-Standort anhand der Datenverkehrsarchitektur auswählen.
- Erkennungsmodus und Verhinderungsmodus unterscheiden und ihre Auswirkungen auf Anforderungen benennen.
- Eine Richtlinie mit verwalteten Regeln, benutzerdefinierten Regeln und eng begrenzten Ausnahmen konfigurieren.
- Einen geeigneten Zuordnungsumfang für Domänen, Gateways, Listener oder Pfade auswählen.
- Einen Fehlalarm anhand von WAF-Protokollen diagnostizieren, bevor die Richtlinie abgestimmt wird.
:::

## Zusammenfassung

- WAF-Richtlinien enthalten Modus, Regeln und Ausnahmen.
- Der Erkennungsmodus beobachtet und protokolliert. Der Verhinderungsmodus setzt konfigurierte Aktionen durch.
- Front Door und Application Gateway schützen unterschiedliche Punkte in einem HTTP-Pfad.
- Der Zuordnungsumfang einer Richtlinie bestimmt, welche Anforderungen geschützt werden.
- Stimmen Sie Fehlalarme anhand von Nachweisen ab und verwenden Sie eng begrenzte Ausnahmen.
- Vergewissern Sie sich, dass direkte Pfade zum Ursprung den vorgesehenen WAF nicht umgehen.
