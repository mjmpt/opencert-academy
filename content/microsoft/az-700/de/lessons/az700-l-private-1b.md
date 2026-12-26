---
id: az700-l-private-1b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-private-1
lang: de
title: Private Endpunkte mit DNS und hybriden Netzwerken integrieren
summary: Private DNS, Resolver-Weiterleitung, Routen und den Zugriff lokaler Netzwerke auf private Endpunkte planen, wobei die Diensthostnamen
  erhalten bleiben.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/private-link/private-endpoint-dns
  title: Azure Private Endpoint DNS configuration (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - correctly configure your DNS settings to resolve the private endpoint IP address
  - A private DNS zone can be linked to your virtual network
  - DNS resolution and access control are independent
- url: https://learn.microsoft.com/en-us/azure/private-link/private-endpoint-overview
  title: What is a private endpoint? (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - network interface that uses a private IP address
  - connections can be established in a single direction only
  - On-premises environments that use VPN or Express Route
- url: https://learn.microsoft.com/en-us/azure/private-link/private-link-overview
  title: What is Azure Private Link? (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Private Link enables you to access Azure PaaS Services
  - the service travels the Microsoft backbone network
  - Access services running in Azure from on-premises over ExpressRoute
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
Ein Hersteller hat einen privaten Endpunkt für ein Azure Storage-Konto in seinem Produktions-VNet. Ein lokales Build-System erreicht Azure über privates ExpressRoute-Peering, doch der Storage-Hostname wird vom Build-Netzwerk weiterhin zu einer öffentlichen Adresse aufgelöst. Das Sicherheitsteam blockiert den öffentlichen Zugriff, daher schlagen Builds trotz funktionierender VNet-Konnektivität fehl. Sie müssen die DNS-Auflösung korrigieren und den vollständigen lokalen Netzwerkpfad überprüfen, ohne die Verbindungszeichenfolgen der Anwendung zu ändern.
:::

## Was Sie wissen müssen

### Die Konnektivität privater Endpunkte hat zwei Ebenen

Der Endpunkt erstellt eine private IP-Schnittstelle in einem Subnetz und verbindet sie mit einem unterstützten Azure-Dienst oder einem Private Link-Dienst. Der Netzwerkpfad transportiert Pakete zu dieser Adresse. DNS teilt dem Client mit, welche Adresse er für den Diensthostnamen verwenden soll. Beides muss stimmen. Ein Client kann eine gültige Route zur privaten IP haben und trotzdem scheitern, weil er die öffentliche Dienstadresse auflöst. Umgekehrt kann DNS die private Adresse zurückgeben, während eine fehlende Route oder ein blockierter Netzwerkpfad die Verbindung verhindert.

Bei vielen Azure-Diensten verwenden Anwendungen weiterhin denselben öffentlichen Dienst-FQDN. Öffentliches DNS gibt eine CNAME-Kette zurück, und eine private DNS-Zone überschreibt die Auflösung in verknüpften virtuellen Netzwerken, sodass die Kette zur Adresse des privaten Endpunkts aufgelöst wird. Dadurch bleiben die Verbindungszeichenfolgen der Anwendung und die TLS-Hostnamenvalidierung erhalten. Ersetzen Sie in der Anwendungskonfiguration keinen Diensthostnamen durch eine IP-Adresse. Das Dienstzertifikat gilt für den Hostnamen, nicht für die private Adresse.

Die private DNS-Zone muss den dienstspezifischen Zonennamen verwenden, den Microsoft dokumentiert. Eine Zonengruppe am privaten Endpunkt kann die Zuordnung zwischen Endpunkt und DNS-Eintrag synchron halten. Wenn Sie die Zone mit einem VNet verknüpfen, erhalten Clients, die die Azure-DNS-Auflösung dieses VNets verwenden, den privaten Eintrag. Die NIC des Endpunkts enthält die FQDN- und privaten Adressdetails, die zur Überprüfung des Eintrags erforderlich sind. Ein Eintrag in der Hosts-Datei eignet sich für einen eng begrenzten Test, ist aber kein DNS-Design für den Produktivbetrieb.

### DNS für hybride Clients planen

Lokale Clients fragen eine private Azure-DNS-Zone nicht automatisch ab. Die DNS-Abfrage muss einen Resolverpfad erreichen, der anhand der verknüpften Azure-Zone antworten kann. Eine Möglichkeit ist Azure DNS Private Resolver mit einem eingehenden Endpunkt in einem über VPN oder ExpressRoute erreichbaren VNet. Das lokale DNS leitet den dienstspezifischen privaten DNS-Suffix bedingt an die eingehende IP-Adresse des Resolvers weiter. Ein anderes unterstütztes Design verwendet DNS-Server in Azure, die die private Zone auflösen können. Die Architektur muss sowohl den Abfragepfad als auch den Datenpfad umfassen.

Halten Sie die Weiterleitung spezifisch. Ein bedingter Weiterleiter für die Private-Link-Zone des Dienstes sollte auf den Azure-Resolver zeigen, der Zugriff auf die verknüpfte Zone hat. Leiten Sie nicht jede öffentliche DNS-Abfrage an einen isolierten Resolver weiter, sofern die DNS-Architektur nicht ausdrücklich Rekursion und öffentliche Auflösung unterstützt. Ersetzen Sie keine öffentliche Zone, die für andere Endpunkte weiterhin benötigt wird, ohne einen Plan für die Weiterleitung dieser Einträge. Eine breit angelegte Überschreibung kann dazu führen, dass andere Clients den Dienst nicht korrekt auflösen können.

DNS-Auflösung und Autorisierung sind voneinander unabhängig. Eine öffentliche Abfrage kann einen CNAME in einen Private-Link-Namespace anzeigen, legt aber weder die Adresse des privaten Endpunkts offen noch gewährt sie Zugriff auf den Dienst. Der Dienst kann eine Verbindung ablehnen, weil der öffentliche Netzwerkzugriff deaktiviert ist, eine Firewall den Aufrufer ausschließt, ein privater Endpunkt nicht genehmigt wurde oder der Anwendungsidentität Berechtigungen fehlen. Diagnostizieren Sie die ausgefallene Ebene, statt DNS als Zugriffskontrolle zu behandeln.

### Lokaler Netzwerkpfad

Für hybriden Zugriff benötigt das Clientnetzwerk eine Route zur IP des privaten Endpunkts über das verbundene Azure-VNet. VPN oder ExpressRoute stellt den Transport bereit, während Routenankündigungen, benutzerdefinierte Routen und Firewallrichtlinien die Erreichbarkeit bestimmen. Peered VNets bieten möglicherweise Transit, wenn das Design dies unterstützt. Peering stellt nicht automatisch beliebigen Transit durch ein anderes VNet bereit. Prüfen Sie die effektive Route vom Clientnetzwerk und vergewissern Sie sich, dass die Sicherheitsrichtlinie das Ziel und den Dienstport zulässt.

Ein privater Endpunkt verwendet eine IP-Adresse aus dem Subnetz seines VNets. Planen Sie den Adressbereich so, dass er erreichbar ist und sich nicht mit lokalen Netzwerken überschneidet. Sind mehrere Endpunkte vorhanden, müssen ihre Adressen im angekündigten VNet-Präfix liegen. Stellen Sie sicher, dass das Routing das Ziel nicht an einen anderen Standort sendet. Ein Verbindungstest von einer Azure-VM im selben VNet reicht nicht als Nachweis, dass ein lokaler Client dieselbe Route oder DNS-Antwort hat.

Die Richtlinien für private Endpunkte und die Netzwerksicherheitskontrollen des Zielsubnetzes und -dienstes müssen bekannt sein. Der Endpunkt stellt private Konnektivität bereit, aber die Netzwerkeinstellungen des Dienstes und die Genehmigung der Endpunktverbindung sind weiterhin relevant. Ein deaktivierter öffentlicher Endpunkt ist mit erfolgreichem privatem Zugriff vereinbar, sobald privater Endpunkt, DNS, Route und Anwendungsautorisierung korrekt eingerichtet sind.

### Fehler schichtweise beheben

Beginnen Sie mit dem genauen Dienst-FQDN, den die Anwendung verwendet. Fragen Sie ihn vom betroffenen lokalen Host ab und protokollieren Sie die vollständige CNAME-Kette sowie die endgültige Adresse. Vergleichen Sie diese Antwort mit der Adresse der NIC des privaten Endpunkts. Wird eine öffentliche Adresse zurückgegeben, prüfen Sie die bedingte Weiterleitung, die Erreichbarkeit des Resolvers, den Verknüpfungsstatus der privaten Zone und den Eintrag der Zonengruppe. Legen Sie nicht zuerst einen statischen Hosteintrag an, der das zugrunde liegende Resolverproblem verdeckt.

Wird der Name privat aufgelöst, testen Sie Route und Transport. Prüfen Sie, ob die Routingtabelle des lokalen Netzwerks das Subnetz des privaten Endpunkts über die Azure-Verbindung enthält. Überprüfen Sie gegebenenfalls Firewalls und NSGs. Testen Sie anschließend den Dienstport und prüfen Sie den Verbindungsstatus des Endpunkts. Testen Sie zuletzt Authentifizierung und Dienstautorisierung mit dem üblichen Hostnamen. Diese Reihenfolge trennt Fehler bei DNS, Routing, Endpunktgenehmigung, Dienstenetzwerkrichtlinie und Identität voneinander.

| Symptom | Wahrscheinliche Ebene | Erste Prüfung |
| --- | --- | --- |
| Host wird zu einer öffentlichen IP aufgelöst | DNS-Weiterleitung oder Zonenverknüpfung | Abfrage vom betroffenen Client ausführen und bedingten Weiterleiter prüfen |
| Host wird zu einer privaten IP aufgelöst, Zeitüberschreitung | Route oder Netzwerkfilterung | Effektive Route, VPN- oder ExpressRoute-Pfad und Firewallrichtlinie |
| TCP-Verbindung wird hergestellt, Dienst verweigert den Zugriff | Endpunktgenehmigung, Dienstrichtlinie oder Identität | Verbindungsstatus, Dienstfirewall und Anwendungsberechtigungen |
| TLS-Hostname stimmt nicht überein | Anwendung verwendet eine IP oder den falschen Hostnamen | Dienst-FQDN wiederherstellen und Zertifikatsnamen prüfen |
| Azure-VM funktioniert, lokaler Zugriff schlägt fehl | Hybrides DNS oder Routing | Resolverantwort und Route vom lokalen Netzwerk aus vergleichen |

## So funktioniert es in der Praxis

Das Build-System verbindet sich mit `stbuild01.blob.core.windows.net`. Der private Endpunkt befindet sich im Subnetz `snet-private` in `vnet-prod`. Der Endpunkt hat eine private Adresse im Bereich `10.50.8.0/24`. Die dienstspezifische private DNS-Zone ist mit `vnet-prod` verknüpft, und die DNS-Zonengruppe des Endpunkts erstellt den erwarteten Eintrag. Die Azure-VM in diesem VNet löst den Storage-Hostnamen zur Adresse des privaten Endpunkts auf.

Das DNS-Team stellt einen eingehenden Endpunkt von Azure DNS Private Resolver in einem erreichbaren Resolver-Subnetz bereit. Das Team erfasst dessen private IP und bestätigt, dass sie vom lokalen Netzwerk über privates ExpressRoute-Peering erreichbar ist. Das lokale DNS richtet einen bedingten Weiterleiter für das entsprechende Private-Link-Suffix zu diesem eingehenden Endpunkt ein. Das Team leitet nicht alle Internetnamen dorthin weiter. Nach der Replikation fragt der Build-Host seinen konfigurierten DNS-Server ab und bestätigt, dass das Ergebnis die private IP des Endpunkts ist.

Das Netzwerkteam prüft, ob das Präfix des Subnetzes des privaten Endpunkts zum Rechenzentrum angekündigt oder anderweitig geroutet wird und sich nicht mit einem anderen lokalen Bereich überschneidet. Die Firewall erlaubt dem Build-Subnetz den Zugriff auf den Storage-Dienst über das dokumentierte Protokoll und den dokumentierten Port. Die Verbindung zum privaten Endpunkt ist genehmigt, und die Netzwerkrichtlinie des Storage-Kontos ist für den vorgesehenen privaten Zugriff konfiguriert. Das Build-Tool verwendet weiterhin den ursprünglichen Storage-Hostnamen, sodass die TLS-Validierung erhalten bleibt.

Bei der Überprüfung werden alle Schritte erfasst:

```text
nslookup stbuild01.blob.core.windows.net
# Prüfen Sie, ob die endgültige Antwort die Adresse des privaten Endpunkts ist.

tracert 10.50.8.12
# Prüfen Sie, ob der Pfad die erwartete private Azure-Route nimmt.

curl -I https://stbuild01.blob.core.windows.net/
# Prüfen Sie, ob der Dienst über den Hostnamen und gemäß der Richtlinie antwortet.
```

Die Befehle sind Diagnosebeispiele. Die Storage-API kann für eine nicht authentifizierte Anfrage eine Autorisierungsantwort zurückgeben, auch wenn DNS und Transport funktionieren. Diese Antwort unterscheidet sich von einer Zeitüberschreitung oder einem Fehler bei der Namensauflösung. Protokollieren Sie Resolver, zurückgegebene Adresse, TCP-Ergebnis, Endpunktgenehmigung und Ergebnis der Anwendungsidentität im Änderungs-Ticket. Ist DNS korrekt, aber die Route schlägt fehl, wenden Sie sich an die verantwortliche Stelle für den Netzwerkpfad. Funktioniert der Transport, verweigert der Dienst aber den Zugriff, prüfen Sie die Dienstfirewall, den Verbindungsstatus des Endpunkts und die Berechtigungen der Identität.

:::predict Ein Hybridclient kann das Subnetz des privaten Endpunkts erreichen. `nslookup` für den Speicherdienst liefert über den lokalen Resolver jedoch weiterhin eine öffentliche Adresse. Was sollte das Netzwerteam als Nächstes prüfen?
Verfolgen Sie den DNS-Pfad vom lokalen Client über den konfigurierten Resolver und dessen Weiterleitungsregeln bis zu den privaten DNS-Daten in Azure. Prüfen Sie, ob der Client die Einträge der privaten Zone und die Resolververknüpfungen sehen kann. Vergleichen Sie die Antwort anschließend mit einer Abfrage aus dem verbundenen VNet. Eine Route zum privaten Endpunkt bewirkt nicht, dass der Diensthostname privat aufgelöst wird. Tragen Sie die IP-Adresse des Endpunkts nicht fest ein, anstatt den unterstützten Entwurf für die Namensauflösung zu verwenden.
:::

:::warning Häufige Fehler
- Annehmen, dass eine private DNS-Zone eines VNets für lokales DNS automatisch sichtbar ist. Richten Sie einen erreichbaren Resolver und bedingte Weiterleitung ein.
- Die private IP in einer Anwendung fest codieren. Verwenden Sie für TLS und das Dienstrouting weiterhin den Diensthostnamen.
- Einen öffentlichen CNAME als Nachweis dafür ansehen, dass der Datenverkehr den öffentlichen Dienstpfad nutzt. Verfolgen Sie die vollständige Auflösungskette und prüfen Sie das endgültige Ergebnis.
- Erfolgreiche DNS-Auflösung mit Autorisierung gleichsetzen. Prüfen Sie Endpunktgenehmigung, Dienstenetzwerkrichtlinie und Identität getrennt.
- Nur von einer Azure-VM aus testen. Wiederholen Sie DNS- und Routentests im tatsächlichen lokalen Clientnetzwerk.
- Eine aktive öffentliche DNS-Zone durch eine private Zone ersetzen, ohne andere Einträge und Clients zu berücksichtigen.
:::

:::exam-lens Prüfungsschwerpunkte
- Verknüpfungen privater DNS-Zonen und Zonengruppen für die Namensauflösung von Endpunkten planen.
- Lokales DNS über einen unterstützten Resolver und bedingte Weiterleitung mit privaten Azure-Zonen verbinden.
- Die Route vom hybriden Client zur Adresse des privaten Endpunkts über VPN oder ExpressRoute nachverfolgen.
- DNS-Fehler, Routenfehler, Endpunktgenehmigung, Dienstfirewall und Identitätsverweigerung unterscheiden.
- Den Dienst-FQDN beibehalten, damit TLS und das Verbindungsverhalten der Anwendung gültig bleiben.
:::

## Zusammenfassung

- Ein privater Endpunkt benötigt sowohl eine private Netzwerkroute als auch eine korrekte DNS-Antwort.
- Private DNS-Zonen stellen die private Adresse bereit, während Clients den üblichen Dienst-FQDN verwenden.
- Lokale Clients benötigen eine DNS-Weiterleitung zu einem Azure-Resolver, der Zugriff auf die verknüpfte Zone hat.
- VPN oder ExpressRoute, Routen und Firewallrichtlinien transportieren den Datenverkehr zum Subnetz des Endpunkts.
- Die Namensauflösung genehmigt weder den Endpunkt noch autorisiert sie den Datenzugriff.
