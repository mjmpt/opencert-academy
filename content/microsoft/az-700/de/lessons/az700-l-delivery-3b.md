---
id: az700-l-delivery-3b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-3
lang: de
title: Sichern von Front Door-Ursprüngen mit Private Link
summary: Verwenden Sie Front Door Premium Private Link für unterstützte Ursprünge, schließen Sie die Genehmigung ab, überprüfen Sie TLS und den
  Integritätsstatus und verhindern Sie die direkte Umgehung des Ursprungs.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/frontdoor/private-link
  title: Secure your origin with Private Link in Azure Front Door Premium (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Front Door Premium can connect to your origin using Private Link
  - You must approve the private endpoint connection before traffic can pass
  - After you enable an origin for Private Link and approve
- url: https://learn.microsoft.com/en-us/azure/frontdoor/how-to-configure-origin
  title: How to configure an origin for Azure Front Door (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Before you can create an Azure Front Door origin
  - With this value you can set primary, secondary, and backup origins
  - Assign weights to your origins to determine how traffic gets distributed
- url: https://learn.microsoft.com/en-us/azure/frontdoor/front-door-overview
  title: Azure Front Door overview (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Front Door is an advanced content delivery network
  - Azure Front Door provides efficient content delivery through global
  - Terminate SSL offload at the edge and use integrated certificate management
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
Das Sicherheitsteam genehmigt Front Door für ein Kundenportal nur, wenn die Web-App keinen öffentlichen Eingangsweg hat. Der aktuelle App Service-Hostname nimmt direkte Anforderungen an, sodass ein Aufrufer die Front Door-Richtlinie umgehen könnte. Das Team hat Front Door Premium ausgewählt und bittet Sie, den Ursprung über Private Link anzubinden und anschließend nachzuweisen, dass die private Verbindung genehmigt ist und der öffentliche Hostname nicht zur Umgehung des Edge verwendet werden kann.
:::

## Was Sie wissen müssen

### Ein privater Ursprung verändert die Vertrauensgrenze

Ein öffentlicher Front Door-Endpunkt und ein privater Ursprung bedienen unterschiedliche Seiten der Verbindung. Clients erreichen Front Door weiterhin über dessen öffentlichen Edge. Front Door Premium stellt über Azure Private Link eine private Verbindung zu einem unterstützten Ursprung her. Der Ursprung muss keinen beliebigen öffentlichen Anwendungsdatenverkehr annehmen, damit der Front Door-Pfad funktioniert. Dies kann die exponierte Angriffsfläche verringern und den Datenverkehr zum Ursprung auf dem Microsoft-Backbone halten, ersetzt jedoch keine Authentifizierung oder Autorisierung der Anwendung.

Die Ursprungsintegration folgt einem Anbieter- und Verbraucherworkflow. Front Door fordert für den Ursprung eine Private Link-Verbindung an. Die Zielressource empfängt eine Anforderung für eine Private Endpoint-Verbindung, die den Status „Genehmigt“ erreichen muss. Bis Genehmigung und Bereitstellung abgeschlossen sind, kann die Route Ursprungsfehler melden, selbst wenn Profil- und Routenkonfiguration korrekt erscheinen. Die Genehmigung ist eine ausdrückliche Sicherheitsentscheidung. Der Dienstverantwortliche sollte das anfordernde Profil und die Ressource prüfen, bevor eine unerwartete Anforderung angenommen wird.

Die Unterstützung von Private Link hängt vom Ursprungstyp und der regionalen Verfügbarkeit ab. Die Konfiguration der Ursprungsgruppe gibt den Private Link-Standort und die Zieldetails an, die für die unterstützte Integration erforderlich sind. Übernehmen Sie keine Konfiguration von einem nicht verwandten Ressourcentyp. Prüfen Sie die aktuelle Front Door-Dokumentation für das genaue Ziel, etwa App Service, Storage oder einen anderen unterstützten Dienst, sowie die regionalen Einschränkungen. Ein Private Endpoint, der mit einem Dienst in einem anderen Kontext verbunden ist, entspricht nicht automatisch der verwalteten Ursprungsverbindung von Front Door.

### Konfigurieren Sie den Ursprung mit Bedacht

Ein Front Door-Ursprung hat einen Backend-Hostnamen und einen Ursprungs-Hostheader. Der Hostname gibt an, wohin Front Door die Verbindung herstellt. Der Hostheader teilt der Anwendung mit, welche Website oder welcher Mandant die Anforderung verarbeiten soll. Die TLS-Überprüfung des Zertifikatsnamens prüft, ob das Ursprungszertifikat zum erwarteten Host passt. Diese Werte stimmen häufig überein, aber für benutzerdefiniertes Anwendungsrouting kann ein anderer Hostheader erforderlich sein. Halten Sie beide Werte im Änderungsplan fest und testen Sie sie gemeinsam mit dem Anwendungsverantwortlichen.

Wenn Sie Private Link für einen Ursprung aktivieren, wählen Sie das unterstützte Ziel und die Region aus, speichern Sie die Konfiguration und warten Sie auf die entsprechende Verbindungsanforderung beim Ziel. Ein Administrator mit den erforderlichen Ressourcenberechtigungen prüft und genehmigt sie. Anschließend stellt Front Door den verwalteten privaten Pfad bereit. Behandeln Sie die Abfolge als asynchron. Eine gespeicherte Ursprungskonfiguration ist kein Nachweis für eine genehmigte Verbindung, und eine genehmigte Verbindung ist kein Nachweis dafür, dass die Anwendung korrekt antwortet.

Integritätsprüfungen des Ursprungs müssen das Backend über den konfigurierten Ursprungspfad erreichen. Eine Prüfung, die einen Hostheader oder Pfad verwendet, den die App ablehnt, kann den Ursprung als fehlerhaft markieren. Umgekehrt kann eine allgemeine Antwort von einer Standardseite fälschlich Erfolg melden. Richten Sie einen Bereitschaftspfad ein, der nur dann gezielt einen Erfolgsstatus zurückgibt, wenn die Instanz die vorgesehene Arbeitslast bedienen kann. Hat die Anwendung regionale Abhängigkeiten, sollten Sie vermeiden, dass der Ausfall einer einzelnen regionalen Abhängigkeit alle Ursprünge als fehlerhaft markiert, sofern dies nicht als Failover-Signal beabsichtigt ist.

### Verhindern Sie eine Umgehung

Private Link schützt den Pfad von Front Door zum Ursprung, doch die Einstellungen für den öffentlichen Netzwerkzugriff auf dem Ursprung bleiben Teil des Entwurfs. Konfigurieren Sie bei einem App Service-Ursprung die Zugriffsbeschränkungen oder unterstützten Netzwerksteuerungen so, dass Aufrufer den öffentlichen App-Hostname nicht als alternativen Pfad verwenden können. Überprüfen Sie dies mit einer Anforderung aus einem Netzwerk außerhalb von Front Door. Das erwartete Ergebnis sollte der Richtlinie entsprechen, üblicherweise wird die direkte Verbindung abgelehnt. Deaktivieren Sie während der Einrichtung nicht den gesamten Ursprungszugriff, bevor die verwaltete Verbindung von Front Door genehmigt wurde, da dies einen falschen Ausfall verursachen kann.

Halten Sie die DNS-Aufgaben klar getrennt. Der öffentliche DNS-Eintrag für den Kundennamen verweist auf Front Door. Der App Service-Hostname kann weiterhin öffentlich aufgelöst werden, selbst wenn der Anwendungszugriff eingeschränkt ist. Namensauflösung gewährt keinen Zugriff. Bei der Sicherheitsprüfung müssen sowohl die Auflösung als auch ein Verbindungsversuch getestet werden. Prüfen Sie bei einem privaten Ursprung den Front Door-Integritätsstatus und das Anwendungsverhalten über den Kundennamen und testen Sie anschließend den direkten Zugriff auf den Ursprung von einem externen Client.

Führen Sie die Einführung schrittweise durch. Erstellen Sie das Front Door-Profil und den Ursprung in einer Nichtproduktionsumgebung, initiieren und genehmigen Sie die Verbindung, überprüfen Sie den Integritätsstatus des Ursprungs und testen Sie die öffentliche Route. Erzwingen Sie danach die Ursprungseinschränkungen und wiederholen Sie die positiven und negativen Tests. Beobachten Sie während der Produktionsumstellung den Verbindungsstatus, den Integritätsstatus, den TLS-Status und die Anwendungsprotokolle. Halten Sie einen Rollbackplan bereit, der die vorherige Route oder Ursprungsrichtlinie wiederherstellt, ohne einen weitgehend öffentlich zugänglichen Ursprung auf unbestimmte Zeit offen zu lassen.

### Optionen zum Schutz des Ursprungs vergleichen

| Anforderung | Option | Was sie ermöglicht |
| --- | --- | --- |
| Der Ursprung darf öffentlich bleiben, soll aber nur Front Door-Datenverkehr annehmen | Unterstützte Einschränkungen für den Ursprung | Filtert direkte Anforderungen mithilfe des dokumentierten Front Door-Verfahrens |
| Der Ursprung soll über Front Door eine private Netzwerkverbindung erhalten | Premium Private Link-Ursprung | Verwendet für unterstützte Ursprungstypen eine genehmigte private Verbindung |
| Backend-TLS muss die Dienstidentität überprüfen | HTTPS-Ursprungsprotokoll und Zertifikatsüberprüfung | Schützt und authentifiziert die Verbindung zum Ursprung |
| Die Anwendung wird in mehreren Regionen betrieben | Ursprungsgruppe mit Prüfungen und Priorität oder Gewichtung | Steuert die Eignung anhand des Integritätsstatus sowie die Verteilung oder das Failover |
| Die App muss direkte Anforderungen ablehnen | Netzwerkzugriffssteuerungen des Ursprungs plus negativer Test | Verhindert, dass ein öffentlicher Hostname den vorgesehenen Einstiegspunkt umgeht |

## So funktioniert es in der Praxis

Ein Änderungsantrag betrifft `app-prod` in West Europe. Die App stellt `portal.contoso.example` über Front Door bereit. Das Front Door-Profil verwendet Premium, weil die Sicherheitsanforderung privaten Zugriff auf den Ursprung vorsieht. Der Techniker erstellt eine Ursprungsgruppe und konfiguriert den App Service-Ursprung mit dem dokumentierten Private Link-Ziel und einer unterstützten Private Link-Region. Der Techniker aktiviert HTTPS zum Backend und hält den von der App verwendeten Ursprungs-Hostheader fest.

Der Profilverantwortliche speichert den Ursprung. Der App Service-Verantwortliche prüft die ausstehende Private Endpoint-Verbindung in der Zielressource und bestätigt, dass die Anforderung zum genehmigten Front Door-Profil und zur vorgesehenen Umgebung gehört. Der Verantwortliche genehmigt sie. Der Netzwerkadministrator wartet, bis sich Verbindungs- und Bereitstellungsstatus des Ursprungs stabilisiert haben, und prüft dann den Integritätsstatus der Ursprungsgruppe. Falls die Prüfung fehlschlägt, vergleicht der Techniker das konfigurierte Prüfprotokoll, den Pfad, den Hostheader und die Antwort mit einem direkten Bereitschaftstest der Anwendung. Als ersten Schritt zur Fehlerbehebung lockert der Techniker die Zugriffsbeschränkungen nicht.

Als Nächstes konfiguriert der Techniker die Kundenroute und ordnet ihr die überprüfte benutzerdefinierte Domäne zu. Der öffentliche DNS-Eintrag leitet den Kundendatenverkehr an Front Door. HTTPS ist sowohl vom Client zu Front Door als auch von Front Door zum Ursprung erforderlich. Der Techniker testet den normalen Pfad sowie einen gezielten Versuch, den Ursprung direkt aus einem kontrollierten externen Netzwerk aufzurufen. Die direkte Anforderung muss abgelehnt werden, während die Front Door-Anforderung die erwartete Seite zurückgibt und die weitergeleitete Anforderung in den App-Protokollen erfasst wird.

Eine kleine Anforderungsmatrix erleichtert eine eindeutige Abnahme:

```text
Test 1: https://portal.contoso.example/ über Front Door -> erwartet: 200
Test 2: öffentlicher App-Service-Hostname von externem Client -> Zugriff erwartungsgemäß verweigert
Test 3: Integritätsprüfung des Front Door-Ursprungs -> erwartungsgemäß fehlerfrei
Test 4: HTTP-Anfrage an den Kundennamen -> erwartete HTTPS-Umleitung
```

Der Testbericht enthält Zeitstempel, Quellnetzwerk, Hostname, Status und den Integritätsstatus von Front Door. Ein Statuscode allein reicht nicht aus, wenn eine gestaltete Fehlerseite einen Ursprungsfehler verbirgt. Vergleichen Sie die Antwortheader und App-Protokolle. Schlägt Test 1 fehl und ist Test 3 fehlerhaft, untersuchen Sie die Verbindung zum Ursprung, die Genehmigung, die Prüfeinstellungen und TLS. Ist Test 3 fehlerfrei, gibt Test 1 aber die falsche Website zurück, untersuchen Sie den Hostheader und die Zuordnung der Routendomäne. Ist Test 2 unerwartet erfolgreich, sind die Ursprungseinschränkungen unvollständig, selbst wenn der primäre Kundenpfad funktioniert.

Prüfen Sie bei einem Ausfall, ob die Verbindung noch genehmigt und bereitgestellt ist, bevor Sie Ressourcen neu erstellen. Beim erneuten Erstellen eines Ursprungs kann eine andere ausstehende Verbindung entstehen und es können veraltete Genehmigungen zurückbleiben. Halten Sie die genehmigte Ursprungsidentität im Änderungsdatensatz fest und verwenden Sie den Verbindungsstatus des Dienstes als Nachweis. Löschen Sie während der Störungsbehebung keine funktionierende Verbindung, sofern der Reaktionsplan dies nicht erfordert.

:::predict Eine Private-Link-Verbindung von Front Door ist genehmigt und die Ursprungssonde ist fehlerfrei. Ein externer Test mit dem öffentlichen Hostnamen von App Service liefert jedoch weiterhin die Anwendungsseite. Ist der Ursprung wie vorgesehen geschützt?
Nein. Ein fehlerfreier Pfad über Front Door beweist nicht, dass der direkte Zugriff auf den Ursprung gesperrt ist. Prüfen Sie die Zugriffsbeschränkungen von App Service oder die unterstützten Netzwerksteuerungen. Wiederholen Sie dann eine erfolgreiche Anfrage über den Kundenhostnamen und eine abgewiesene Anfrage aus einem externen Netzwerk. Sichern Sie beide Ergebnisse mit Quelle, Zeitpunkt, Host und Zustand des Ursprungs. Lassen Sie die Anwendungsauthentifizierung aktiviert, denn ein privater Ursprungspfad steuert keine Benutzerberechtigungen.
:::

:::warning Häufige Fallstricke
- Davon ausgehen, dass ein gespeicherter Front Door-Ursprung bereits verbunden ist. Warten Sie auf die Genehmigung und den Bereitstellungsstatus der Zielverbindung.
- Private Link als Anwendungsfirewall behandeln. Behalten Sie die Identitäts- und Autorisierungssteuerungen der App bei.
- Einen öffentlichen Ursprungspfad offen lassen, nachdem der private Pfad funktioniert. Testen Sie den direkten Zugriff von außerhalb des Front Door-Pfads.
- Ursprungs-Hostname, Zertifikatsname und HTTP-Hostheader verwechseln. Überprüfen Sie TLS und das Anwendungsrouting getrennt.
- Einen Integritätspfad auswählen, den die App mit dem tatsächlichen Hostheader nicht bereitstellt. Testen Sie die Prüfanforderung wie konfiguriert.
- Eine Region oder einen Ursprungstyp verwenden, ohne die aktuelle Unterstützung zu prüfen. Bestätigen Sie die dokumentierte Integration vor dem Wartungsfenster.
:::

:::exam-lens Prüfungsschwerpunkte
- Front Door Premium als relevante Ebene für unterstützte Private Link-Szenarien mit Ursprüngen erkennen.
- Die asynchrone Abfolge aus Anforderung, Genehmigung und Bereitstellung für einen privaten Ursprung nachvollziehen.
- Ursprungs-Hostname, Hostheader, Prüfverhalten und TLS-Zertifikatsüberprüfung voneinander unterscheiden.
- Den Ursprung gegen direkte Umgehung absichern und dabei den Front Door-Pfad erhalten.
- Fehlerhafte Ursprünge durch Prüfung der Verbindungsfreigabe, Integritätsprüfungen, Routenzuordnung und Backend-TLS diagnostizieren.
:::

## Zusammenfassung

- Front Door Private Link bietet einen privaten Pfad vom Edge zu einem unterstützten Ursprung.
- Die Zielressource muss die Verbindung genehmigen, bevor sich die Route darauf verlassen kann.
- Private Konnektivität ersetzt weder die Anwendungsauthentifizierung noch die Zugriffsbeschränkungen des Ursprungs.
- Überprüfen Sie Ursprungs-Hostname, Hostheader, Prüfung und TLS-Einstellungen unabhängig voneinander.
- Testen Sie die erwartete Front Door-Route und eine nicht autorisierte direkte Anforderung an den Ursprung.
