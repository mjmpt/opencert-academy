---
id: az700-l-connectivity-2
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-2
lang: de
title: Punkt-zu-Standort-VPN-Zugriff planen
summary: Kompatible Punkt-zu-Standort-Tunnel- und Authentifizierungsoptionen auswählen und Adresspools, Clientprofile, Routen und DNS überprüfen.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Select an appropriate virtual network gateway SKU for point-to-site VPN requirements
  - Select and configure a tunnel type
  - Select an appropriate authentication method
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/point-to-site-about
  title: About point-to-site VPN (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - lets you create a secure connection to your virtual network
  - A P2S connection is established by starting it from the client computer
  - Install the client certificate on each connecting client computer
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
Ein Beratungsunternehmen muss seinen Ingenieuren ermöglichen, von verwalteten Laptops aus auf private Azure-Subnetze zuzugreifen, während sie unterwegs sind. Das Sicherheitsteam verlangt individuelle Authentifizierung, eine kontrollierte Clientkonfiguration und ein klares Verfahren zur Zertifikatserneuerung. Ein Pilot stellt von einem Laptop aus erfolgreich eine Verbindung her, scheitert aber auf einem anderen, weil der Client ein anderes Betriebssystem und eine inkompatible Tunneloption verwendet. Sie müssen ein Punkt-zu-Standort-Design auswählen und einen wiederholbaren Client-Rollout erstellen.
:::

## Was Sie wissen müssen

### Den Punkt-zu-Standort-Pfad verstehen

Ein Punkt-zu-Standort-VPN (P2S) erstellt eine verschlüsselte Verbindung zwischen einem einzelnen Client und einem Azure-Netzwerkgateway. Der Client erhält eine VPN-Adresse aus dem konfigurierten Adresspool. Azure leitet den Datenverkehr von diesem Client gemäß den Gateway- und Netzwerkrouten zum ausgewählten VNet und den verbundenen Netzwerken. Der Pool darf sich nicht mit dem VNet, lokalen Netzwerken oder anderen Clientpools überschneiden, die an derselben Routingumgebung teilnehmen.

P2S-Zugriff eignet sich für mobile oder Remotebenutzer, die private Netzwerkkonnektivität ohne dediziertes Site-to-Site-Edgegerät benötigen. Er ersetzt nicht automatisch Zugriffskontrollen auf Anwendungsebene. Ein verbundener Client benötigt weiterhin Routen, DNS-Auflösung und die Berechtigung, den vorgesehenen Dienst zu erreichen. Beschränken Sie Adressbereiche und Netzwerkregeln auf den geschäftlichen Bedarf und überwachen Sie Gateway- und Clientanmeldeereignisse.

Die Gateway-SKU und die Gatewaykonfiguration bestimmen, welche Tunneltypen und Funktionen aktiviert werden können. Prüfen Sie die aktuelle Azure VPN Gateway-Supportmatrix für die ausgewählte SKU, Betriebssysteme und Authentifizierungsmethode. Leiten Sie die Unterstützung nicht allein aus einer Client-App ab. Ein für einen Tunneltyp generiertes Clientpaket enthält möglicherweise nicht die passende Konfiguration für einen anderen.

### Tunneltyp und Authentifizierung gemeinsam auswählen

Azure P2S unterstützt mehrere Tunnelprotokolle. Die Unterstützung variiert je nach Plattform und Gatewaykonfiguration. OpenVPN verwendet TLS und eignet sich häufig, wenn Clients eine breite Plattformunterstützung oder Entra ID-Authentifizierung benötigen. IKEv2 ist eine IPsec-basierte Option mit Anforderungen an die Betriebssystemunterstützung. SSTP hat eigene Einschränkungen für Clients und Plattformen. Wählen Sie anhand der erforderlichen Clients, der Authentifizierungsmethode, der Netzwerkrichtlinie und der Gatewayfunktionen und prüfen Sie anschließend die aktuelle Supporttabelle.

Die Authentifizierung legt fest, wie Azure den verbindenden Benutzer oder das Gerät überprüft. Bei der Zertifikatauthentifizierung verwendet das Gateway ein konfiguriertes vertrauenswürdiges Stammzertifikat und auf jedem Gerät ein installiertes Clientzertifikat. Das Clientzertifikat muss auf das vertrauenswürdige Stammzertifikat zurückführbar und gültig sein. Diese Methode erfordert sichere Verfahren für Ausstellung, Verteilung, Erneuerung und Sperrung. Ein kopiertes Clientprofil ohne gültiges Zertifikat reicht nicht aus.

Die Microsoft Entra ID-Authentifizierung ermöglicht eine identitätsbasierte Anmeldung für unterstützte OpenVPN-Konfigurationen. Sie erfordert die passende Gatewaykonfiguration, Mandanteneinstellungen und einen kompatiblen VPN-Client. Administratoren sollten die dokumentierten Anforderungen an Zielgruppe und Client überprüfen, statt anzunehmen, dass sich jedes Entra-verbundene Gerät verbinden kann. Conditional Access und Benutzerzuweisungen sollten gemeinsam mit der Identitätskonfiguration geplant werden, ersetzen aber keine Netzwerksegmentierung.

Die RADIUS-Authentifizierung delegiert die Benutzerauthentifizierung an einen RADIUS-Server. Das Azure-Gateway muss so konfiguriert sein, dass es den RADIUS-Endpunkt erreichen kann, und die Client- und Servereinstellungen müssen übereinstimmen. Das lässt sich in eine bestehende Authentifizierungsplattform integrieren, schafft jedoch eine Abhängigkeit von der Serververfügbarkeit und Netzwerkerreichbarkeit. Planen Sie einen redundanten RADIUS-Dienst und testen Sie vor dem Rollout die gesamte Kette einschließlich der Verwaltung des gemeinsamen Geheimnisses.

### Clientkonfiguration und Routing

Nachdem Sie P2S konfiguriert haben, laden Sie das VPN-Clientprofil über den unterstützten Portal-, PowerShell- oder CLI-Ablauf herunter oder erstellen es. Das Paket kann Konfigurationen für unterstützte Clientbetriebssysteme und Tunneltypen enthalten. Verteilen Sie nur das relevante Profil. Schützen Sie private Schlüssel und Clientzertifikate und stellen Sie Installationsschritte bereit, die zur Plattform des verwalteten Geräts passen.

Clientrouten bestimmen, welche Ziele das VPN verwenden. Je nach Design kann der Client Datenverkehr für Azure-Präfixe durch den Tunnel senden, während gewöhnlicher Internetdatenverkehr lokal bleibt, oder einen größeren Teil des Datenverkehrs über Azure leiten. Prüfen Sie das Split-Tunneling bewusst. Wenn DNS-Namen nicht aufgelöst werden, obwohl die IP-Konnektivität funktioniert, prüfen Sie die DNS-Konfiguration des Clients und die über den Tunnel erreichbaren DNS-Server. Ein funktionierender Tunnel garantiert nicht, dass der Client das erwartete DNS-Suffix oder den erwarteten Resolver erhalten hat.

Wenn sich ein VNet- oder ein Präfix eines verbundenen Netzwerks ändert, aktualisieren Sie das Gateway und generieren Sie die Clientkonfiguration neu oder verteilen Sie sie erneut, sofern der dokumentierte Ablauf dies erfordert. Ältere Profile enthalten möglicherweise keine neuen Routen oder verweisen auf eine veraltete Gatewaykonfiguration. Versionieren Sie Clientpakete und dokumentieren Sie das Datum, den unterstützten Tunnel und die Richtlinie zum Ablauf von Zertifikaten. Senden Sie keine privaten Schlüssel per E-Mail und speichern Sie sie nicht in einem öffentlich zugänglichen freigegebenen Ordner.

### Anhand einer Anforderungsmatrix entscheiden

| Anforderung | Designfrage | Nachweis vor der Bereitstellung |
| --- | --- | --- |
| Verwaltete Windows- und macOS-Clients | Welche Tunnelprotokolle werden von den einzelnen Betriebssystemen unterstützt? | Aktuelle Azure-Supportmatrix für Clients und Gateways |
| Individuelle Identität und zentrale Richtlinie | Wird die Entra-Authentifizierung für den ausgewählten Tunnel unterstützt? | Anforderungen an Mandanten-, Client- und Gatewaykonfiguration |
| Vorhandene Authentifizierungsinfrastruktur | Kann das RADIUS-Gateway den Server zuverlässig erreichen? | Erreichbarkeit, Redundanz und Verfahren für gemeinsame Geheimnisse |
| Gerätespezifisches Vertrauen | Können Zertifikate sicher ausgestellt und gesperrt werden? | Verfahren für Stammvertrauen, Erneuerung und Sperrung |
| Nur Azure-Zugriff | Welche VNet-Präfixe und DNS-Einstellungen müssen Clients erhalten? | Generiertes Profil und Ende-zu-Ende-Test der Namensauflösung |
| Umfassende Datenverkehrsüberwachung | Soll der aus dem Internet kommende Clientdatenverkehr über Azure laufen? | Routendesign, Firewallkapazität und betriebliche Zuständigkeit |

## Funktionsweise in der Praxis

Das Beratungsunternehmen unterstützt Windows-Laptops und eine kleinere macOS-Flotte. Zuerst erfasst das Team die erforderlichen Azure-Subnetze, lokalen Präfixe, den Clientadresspool und die DNS-Server. Es prüft, dass `172.30.240.0/24` in allen verbundenen Umgebungen ungenutzt ist. Der Administrator überprüft, ob die ausgewählte VPN-Gateway-SKU die gewählte OpenVPN- und Entra-Authentifizierungskonfiguration in der Zielregion unterstützt. Erst dann aktiviert das Team P2S und konfiguriert den Adresspool und die Authentifizierungseinstellungen.

Der Ablauf im Portal sieht so aus: Öffnen Sie das virtuelle Netzwerkgateway, wählen Sie Point-to-site configuration, konfigurieren Sie den Adresspool, wählen Sie einen unterstützten Tunneltyp und eine Authentifizierungsmethode, speichern Sie die Einstellungen und laden Sie anschließend das Clientprofil herunter. Die genauen Bezeichnungen können sich ändern. Folgen Sie bei einer produktiven Änderung dem aktuellen Learn-Leitfaden. Das generierte Profil wird auf je einem verwalteten Gerät pro Betriebssystem getestet, bevor es über die Endpunktverwaltung bereitgestellt wird.

Eine Pilotcheckliste trennt den Verbindungsaufbau vom Zugriff auf Dienste:

```text
1. Installieren Sie den genehmigten VPN-Client und das aktuelle Profil.
2. Authentifizieren Sie sich mit der zugewiesenen Identität oder dem ausgestellten Zertifikat.
3. Prüfen Sie, ob der Client eine Adresse aus 172.30.240.0/24 erhält.
4. Prüfen Sie, ob die erwartete private Azure-Route die VPN-Schnittstelle verwendet.
5. Lösen Sie den Namen des internen Dienstes mit dem vorgesehenen Resolver auf.
6. Stellen Sie eine Verbindung zum genehmigten Anwendungsport her.
7. Trennen Sie die Verbindung und prüfen Sie, ob die Clientroute entfernt wurde.
```

Wenn die Benutzerauthentifizierung erfolgreich ist, aber der Anwendungsname nicht aufgelöst wird, prüfen Sie die DNS-Servereinstellungen und die Route zu diesem Resolver. Wenn DNS den Namen auflöst, die Verbindung aber eine Zeitüberschreitung verursacht, prüfen Sie NSGs, Firewallregeln, effektive Routen und den Listener der Anwendung. Wenn ein Gerät keinen Tunnel aufbauen kann, vergleichen Sie Betriebssystemversion, Clientversion, ausgewählten Tunnel, Zertifikatsgültigkeit und Zeitstempel des generierten Profils mit dem funktionierenden Gerät.

Stellen Sie bei der Zertifikatauthentifizierung ein individuelles Clientzertifikat über die genehmigte PKI der Organisation aus. Installieren Sie das ausstellende Stammzertifikat in der Gatewaykonfiguration, laden Sie die öffentliche Clientzertifikatskette gemäß dem unterstützten Ablauf hoch und installieren Sie das Clientzertifikat samt privatem Schlüssel auf dem verwalteten Gerät. Bewahren Sie Aufzeichnungen über Ausstellung und Sperrung auf. Gewähren Sie bei der Entra-Authentifizierung nur den benötigten Benutzern Zugriff und überprüfen Sie die Anmeldung mit dem offiziellen Client und der Mandantenkonfiguration. Testen Sie bei RADIUS die Erreichbarkeit vom Gateway zum Server und die Authentifizierungsprotokolle, bevor Sie den Pilot ausweiten.

Wenn das Team ein Adresspräfix aktualisiert, erstellt es eine neue Profilversion, testet sie auf Pilotgeräten und stellt sie anschließend für die gesamte Flotte bereit. Es kündigt das Außerkraftsetzungsdatum des älteren Profils an und entfernt veraltete Pakete aus der Verteilung. Das Betriebshandbuch enthält einen Rollbackpfad und eine Supportkontaktstelle, veröffentlicht jedoch keine gemeinsamen Anmeldedaten oder privaten Schlüssel.

:::predict Ein verwalteter Laptop stellt per P2S eine Verbindung her, während ein zweites Betriebssystem wegen einer inkompatiblen Tunneloption scheitert. Was sollte für den Rollout als Standard festgelegt werden?
Wählen Sie einen Tunneltyp, den jede Clientplattform unterstützt, und kombinieren Sie ihn mit der erforderlichen Authentifizierungsmethode. Veröffentlichen Sie ein geprüftes Profil mit dem genehmigten Adresspool, den Routen, DNS und Anweisungen zur Erneuerung. Testen Sie es dann im Pilotbetrieb unter jedem Betriebssystem.
:::

:::warning Häufige Fehler
- **Einen Tunnel nur nach persönlicher Präferenz auswählen.** Prüfen Sie die Unterstützung für die Gateway-SKU, die Authentifizierungsoption und jedes Clientbetriebssystem.
- **Den Clientpool überlappen lassen.** Prüfen Sie ihn auf Überschneidungen mit Azure-, Rechenzentrums-, Zweigstellen- und anderen Remotezugriffsbereichen.
- **Eine erfolgreiche Anmeldung mit Netzwerkautorisierung gleichsetzen.** Testen Sie Routen, DNS, NSGs, Firewalls und Anwendungsberechtigungen unabhängig voneinander.
- **Veraltete Profile verteilen.** Versionieren Sie die generierte Konfiguration und stellen Sie sie erneut aus, wenn sich Gatewayeinstellungen oder Routenanforderungen ändern.
- **Zertifikate ohne Lebenszykluskontrollen verwenden.** Legen Sie Ausstellung, Schutz, Ablauf, Erneuerung und Sperrung fest, bevor Sie die Bereitstellung ausweiten.
- **Annehmen, dass die Entra-Authentifizierung mit jedem Clientprotokoll funktioniert.** Prüfen Sie den genauen unterstützten Tunnel und Clientablauf in der aktuellen Microsoft-Dokumentation.
:::

:::exam-lens Prüfungsschwerpunkte
- Einen P2S-Tunneltyp anhand der Anforderungen an Clientplattform und Funktionen auswählen.
- Die Authentifizierung mit Zertifikat, Microsoft Entra ID und RADIUS sowie ihre Abhängigkeiten vergleichen.
- Die Kompatibilität von Gateway-SKU und Betriebssystem als Designvorgaben erkennen.
- Den Clientadresspool, Routen, DNS und das generierte Konfigurationsprofil verstehen.
- Clientseitige Fehler getrennt von Fehlern bei Authentifizierung, Gateway und Anwendungspfad diagnostizieren.
:::

## Zusammenfassung

- P2S bietet einzelnen Remoteclients einen verschlüsselten Pfad zu einem Azure-VPN-Gateway.
- Bei der Planung des Clientadresspools müssen alle gerouteten Netzwerke berücksichtigt werden.
- Tunneltyp, Gateway-SKU, Authentifizierung und Clientbetriebssystem müssen kompatibel sein.
- Zertifikat-, Entra ID- und RADIUS-Authentifizierung erfordern jeweils andere Konfigurationen und Betriebsabläufe.
- Generierte Profile, Routen, DNS und Anwendungsrichtlinien beeinflussen gemeinsam die Benutzererfahrung.
- Testen Sie vor einem breiten Rollout jede Clientplattform und den vollständigen Dienstpfad.
