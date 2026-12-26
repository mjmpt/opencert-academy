---
id: az700-l-connectivity-1b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-1
lang: de
title: Site-to-Site-VPN-Routen und -Richtlinien beheben
summary: Probleme bei der Aushandlung von Site-to-Site-Tunneln, IPsec-Richtlinien, Routing, Rückpfaden und dem Azure-Extended-Network-Design eingrenzen.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Create and configure an IPsec/Internet Key Exchange (IKE) policy
  - Diagnose and resolve virtual network gateway connectivity issues
  - Implement Azure Extended Network Design, implement, and manage
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/vpn-gateway-about-vpn-gateway-settings
  title: VPN Gateway configuration settings (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - The gateway VMs contain routing tables and run specific gateway services
  - Route-based VPN gateways are built on a different platform
  - The gateway type determines how the virtual network gateway is used
- url: https://learn.microsoft.com/en-us/windows-server/manage/windows-admin-center/azure/azure-extended-network
  title: Extend your on-premises subnets into Azure using extended network for Azure (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - stretch an on-premises subnet into Azure
  - keep their original on-premises private IP addresses
  - a bidirectional VXLAN tunnel between two Windows Server 2019 VMs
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
Ein Hersteller verfügt über einen stabilen Azure-VPN-Tunnel, doch Benutzer melden, dass ein Subnetz eine neue Anwendung im Rechenzentrum nicht erreichen kann. Eine Paketerfassung zeigt, dass Datenverkehr in den Tunnel gelangt, aber keine Antwort zurückkommt. Das Netzwerkteam plant außerdem den Austausch einer Firewall und muss den Dienst während der Änderung aufrechterhalten. Sie sind dafür verantwortlich, den Fehler nach Ebenen einzugrenzen, die IPsec-Richtlinie zu bestätigen und den Failover-Plan messbar zu machen.
:::

## Was Sie wissen müssen

### Den Tunnel als Abfolge von Zuständen überprüfen

Eine VPN-Verbindung umfasst mehrere unabhängige Bedingungen. Das Gateway muss bereitgestellt sein, der Peer-Endpunkt muss erreichbar sein, die IKE-Aushandlung muss abgeschlossen sein, IPsec-Sicherheitszuordnungen müssen installiert sein und der Datenverkehr muss mit den ausgehandelten Selektoren oder Routen übereinstimmen. Ein Status der Steuerungsebene allein beweist nicht, dass der Workload-Pfad fehlerfrei ist. Halten Sie den Status und den Zeitpunkt jedes Tests fest, damit sich ein vorübergehender Aushandlungsfehler von einem dauerhaften Routingfehler unterscheiden lässt.

Beginnen Sie mit dem Verbindungsstatus und den Diagnoseereignissen in Azure. Prüfen Sie auf dem Kundengerät den entsprechenden Zustand der IKE- und IPsec-Sicherheitszuordnungen. Meldet die Azure-Seite „Getrennt“, vergleichen Sie Peeradressen, gemeinsam verwendete Schlüssel, IKE-Version, Vorschläge und das Datum der Rotation des vorab gemeinsam vereinbarten Schlüssels. Meldet sie „Verbunden“, prüfen Sie Routen und Paketzähler, bevor Sie die Kryptografie ändern. Vergewissern Sie sich, dass sich die öffentliche Adresse des Kundengeräts nicht geändert hat und dass zwischengeschaltete Firewalls den erforderlichen IPsec-Datenverkehr zulassen.

Führen Sie für Prüfungen der Datenebene einen Test von einer bekannten Quelle zu einem bekannten Ziel durch und halten Sie Quelladresse, Zieladresse, Protokoll und Zeitpunkt fest. Prüfen Sie die effektiven Routen der VM, um zu bestätigen, dass das Präfix des Rechenzentrums das Gateway des virtuellen Netzwerks auswählt. Prüfen Sie die Routingtabelle des Remotegeräts, um zu bestätigen, dass das Azure-Präfix das VPN auswählt. Prüfen Sie anschließend NSGs, Azure Firewall, Kundenfirewallregeln und die Hostfirewall des Ziels. Der Rückverkehr muss einer gültigen Route folgen. Asymmetrisches Routing kann zustandsbehaftete Inspektion beeinträchtigen, selbst wenn der Hinweg korrekt ist.

### IPsec- und IKE-Parameter abgleichen

Internet Key Exchange (IKE) handelt die sichere Zuordnung aus, die von IPsec verwendet wird. Beide Peers benötigen kompatible Einstellungen für die IKE-Version, Verschlüsselungs- und Integritätsalgorithmen, die Diffie-Hellman-Gruppe und die Lebensdauerwerte. Die genau unterstützten Werte hängen von der Gateway-SKU und der Konfiguration ab. Verwenden Sie die aktuelle Tabelle der von Azure unterstützten Richtlinien sowie die Anweisungen des Geräteherstellers auf Kundenseite. Übernehmen Sie keine Kryptografierichtlinie von einem nicht zugehörigen Tunnel in der Annahme, sie werde unterstützt.

Eine benutzerdefinierte IPsec/IKE-Richtlinie ist nützlich, wenn ein Partner einen festgelegten Satz von Algorithmen oder Zeitgebern verlangt. Sie muss auf die Azure-Verbindung und das Kundengerät gleichermaßen angewendet werden. Eine Abweichung kann die Aushandlung vollständig verhindern. Wird keine benutzerdefinierte Richtlinie benötigt, verringert die Standardrichtlinie die Konfigurationsabweichungen. Koordinieren Sie bei einer Richtlinienänderung beide Seiten und erstellen Sie vor der Anwendung eine Konfiguration für das Rollback.

Richtlinienbasierte Datenverkehrsselektoren sind eine weitere mögliche Ursache für Verwirrung. Die Selektoren legen die lokalen und entfernten Adressbereiche fest, die durch den Tunnel geschützt werden. Ein routenbasiertes Gateway leitet die Verarbeitung des Datenverkehrs im Allgemeinen aus den Routen ab, während ein richtlinienbasiertes Design explizite Selektorpaare verwendet. Schlägt nur eine Teilmenge von Präfixen fehl, vergleichen Sie Selektoren und angekündigte oder konfigurierte Routen mit dem tatsächlichen Adressplan. Schlägt bei der Aushandlung der gesamte Datenverkehr fehl, untersuchen Sie zuerst IKE und die Erreichbarkeit des Peers.

### Routen und Präfixe untersuchen

Ein veraltetes Präfix im lokalen Netzwerkgateway kann Azure-Datenverkehr falsch weiterleiten. Vergleichen Sie es mit der Routingtabelle des Kunden und der offiziell genehmigten Liste der Standortpräfixe. Prüfen Sie auf Überschneidungen mit Azure-VNet-Bereichen, mittels Peering verbundenen Netzwerken und anderen VPN-Standorten. Prüfen Sie auf der Azure-VM die effektiven Routen und nicht nur die Subnetz-Routingtabellenressource. Eine spezifischere Route oder eine über BGP gelernte Route kann Vorrang vor einer allgemeineren erwarteten Route haben.

Wenn BGP verwendet wird, prüfen Sie den Peerstatus, angekündigte Präfixe und die ausgewählten Routen auf beiden Seiten. Ein hergestellter BGP-Peer garantiert nicht, dass die richtigen Netzwerke angekündigt werden. Prüfen Sie, ob ein Kundengerät Azure-Präfixe filtert oder ob bei einem Failover eine Route zurückgezogen wird. Wird BGP nicht verwendet, aktualisieren Sie das lokale Netzwerkgateway und die Kundenrouten über die Änderungskontrolle. Validieren Sie nach jeder Änderung beide Richtungen.

### Azure Extended Network als klar definierte Erweiterung planen

Azure Extended Network ist eine Teilkompetenz im Lernleitfaden, aber eine eigenständige Lösung mit Voraussetzungen und unterstützten Bereitstellungsmustern. Behandeln Sie sie nicht als allgemeine Funktion jeder VPN-Verbindung und verwenden Sie sie nicht als Rechtfertigung für ungeplante überlappende Adressräume. Prüfen Sie die aktuelle Azure-Extended-Network-Dokumentation zu unterstützten Szenarien, Komponenten und Betriebsgrenzen, bevor Sie die Lösung vorschlagen. Benennen Sie die konkrete Anforderung, die sie erfüllt, etwa die Erweiterung eines bestehenden Netzwerkdesigns. Prüfen Sie anschließend, ob sie für die Topologie und den Änderungsplan der Organisation unterstützt wird.

Dokumentieren Sie die Zuständigkeitsgrenzen. Das Azure-VPN-Gateway und der VPN-Endpunkt des Kunden müssen weiterhin unabhängig voneinander überwacht werden. Das Microsoft-Learn-Design beschreibt die Erweiterung eines lokalen Subnetzes nach Azure, damit ausgewählte virtuelle Computer während einer Migration ihre ursprünglichen privaten Adressen behalten können. Es verwendet zwei virtuelle Windows-Server-Appliances, eine lokal und eine in Azure, die über einen bidirektionalen VXLAN-Tunnel verbunden sind. Jedes erweiterte Subnetz benötigt ein eigenes Appliance-Paar. Microsoft dokumentiert eine Grenze von bis zu 250 IP-Adressen und einem aggregierten Durchsatz von etwa 700 Mbps. Der tatsächliche Durchsatz variiert je nach CPU der Appliances. Auf derselben Learn-Seite steht, dass die Windows-Admin-Center-Erweiterung im Erweiterungsfeed für Version 2410 derzeit nicht verfügbar ist. Prüfen Sie vor der Bereitstellungsplanung, ob die Erweiterung aktuell verfügbar ist, und behandeln Sie die Lösung als begrenzte Migrationsbrücke statt als allgemeines Netzwerkdesign. Prüfen Sie, wie Routen, Namensauflösung und Wiederherstellung nach einem Ausfall in der gewählten Architektur funktionieren. Erstellen Sie Tests für geplante Wartungsarbeiten und den Verlust des Remote-Endpunkts. Eine Designbezeichnung ersetzt kein getestetes Pfaddiagramm.

## So funktioniert es in der Praxis

Ein Lagersubnetz `10.51.12.0/24` kann den Datacenter-Dienst `10.20.44.18` nicht erreichen. Der VPN-Status lautet „Verbunden“. Der Techniker erfasst zuerst die effektive Route der VM für `10.20.44.18`. Sie verweist auf das Gateway des virtuellen Netzwerks. Der Remote-Administrator bestätigt, dass `10.51.0.0/16` in der Routingtabelle des Rechenzentrums fehlt. Die Lösung besteht darin, das Azure-Präfix auf dem Kundengerät anzukündigen oder hinzuzufügen und anschließend den Rückpfad zu überprüfen. Eine Änderung der IKE-Richtlinie ist nicht erforderlich.

Bei einem zweiten, zeitweise auftretenden Problem zeigen beide Peers nach einer Firewalländerung wiederholte Fehler bei der IKE-Aushandlung. Der Änderungsdatensatz zeigt, dass der öffentliche Remote-Endpunkt aktualisiert wurde, das lokale Netzwerkgateway aber noch die alte Adresse enthält. Aktualisieren Sie den Endpunkt über eine genehmigte Änderung, bestätigen Sie die Erreichbarkeit und vergleichen Sie die IKE-Richtlinienwerte auf beiden Seiten. Erfassen Sie nach erfolgreicher Aushandlung den Verbindungsstatus und die Tests der Datenebene.

Ein praktischer Testdatensatz kann während eines Wartungsfensters als strukturierter Text geführt werden:

```text
Test: Lager-zu-Bestand
Quelle: 10.51.12.25
Ziel: 10.20.44.18:443
Effektive Azure-Route: Gateway des virtuellen Netzwerks
Kundenroute zu 10.51.0.0/16: VPN-Schnittstelle
IKE/IPsec-Status: hergestellt
Anwendungsergebnis: TCP-Verbindungsaufbau erfolgreich
Rückweg: symmetrisch über VPN
```

Dieser Datensatz macht aus „VPN ist aktiv“ eine überprüfbare Aussage. Schlägt der Dienst später fehl, vergleichen Sie die effektive Route, den Peerstatus und die Paketzähler mit dieser Baseline. Nehmen Sie keine Geheimnisse oder vollständigen Paketnutzdaten in das Ticket auf. Begrenzen Sie eine Paketerfassung auf die erforderlichen Metadaten und schützen Sie sie gemäß den Regeln der Organisation zum Umgang mit Daten.

Ermöglicht das Design einen parallelen Aufbau, konfigurieren Sie das neue Gerät parallel zum Austausch der Firewall. Validieren Sie seinen öffentlichen Endpunkt und die übereinstimmende IPsec-Richtlinie und koordinieren Sie Tunneländerungen mit der Azure-Konfiguration. Ändert das neue Gerät seine öffentliche IP-Adresse oder die unterstützten Vorschläge, aktualisieren Sie während des Wartungsfensters das lokale Azure-Netzwerkgateway oder die Verbindungsrichtlinie. Halten Sie die vorherige Konfiguration bereit, bis Anwendungsprüfungen für eingehenden und ausgehenden Datenverkehr erfolgreich sind. Bestätigen Sie bei einem kontrollierten Test mit absichtlich deaktiviertem primärem Pfad, dass Überwachungswarnungen ausgelöst werden.

### Symptom und wahrscheinliche Ebene vergleichen

| Symptom | Zuerst zu erfassender Nachweis | Wahrscheinlicher Bereich |
| --- | --- | --- |
| Verbindung getrennt | Erreichbarkeit des Peers und IKE-Protokolle | Endpunkt, Schlüssel oder IKE-Aushandlung |
| Verbunden, kein Subnetz funktioniert | Effektive Routen und beide Routingtabellen | Präfix oder Rückpfad |
| Ein Präfix funktioniert nicht | Selektoren, BGP-Ankündigungen, spezifische Routen | Präfixfilterung oder veraltete Konfiguration |
| Ein Anwendungsport funktioniert nicht | NSG, Firewall- und Hostregeln | Sicherheitsrichtlinie oder Dienstlistener |
| Datenverkehr fällt während des Failovers aus | Zustände beider Tunnel und Routenkonvergenz | Redundanzkonfiguration oder Remote-Edge |

:::predict Der Tunnel ist aktiv und Datenverkehr gelangt hinein, aber ein neues Rechenzentrums-Subnetz erhält keine Antwort. Außerdem ist der Austausch einer Firewall geplant. Was sollte die Fachkraft untersuchen und nachweisen?
Prüfen Sie die angekündigten und gelernten Präfixe, die effektiven Routen und den Rückweg für das neue Subnetz. Bestätigen Sie dann passende IKE/IPsec-Einstellungen und Firewallrichtlinien. Halten Sie die Erreichbarkeit als Ausgangswert fest und testen Sie während des Austauschs beide Tunnelpfade, damit das Failover gemessen und nicht nur angenommen wird.
:::
```oca-lab
{
  "id": "az700-connectivity-1b-route-failover",
  "type": "branch",
  "title": "Das fehlende Rechenzentrums-Subnetz nachverfolgen und die Firewallwartung erproben",
  "start": "route",
  "nodes": {
    "route": {
      "prompt": "Das VPN ist aufgebaut und Pakete gelangen hinein, aber das neue Rechenzentrums-Subnetz antwortet nicht. Was sollte die Fachkraft zuerst überprüfen?",
      "choices": [
        {
          "label": "Vergleichen Sie das neue Präfix in den von Azure gelernten Routen mit der Rückwegankündigung des Rechenzentrums und prüfen Sie anschließend die effektiven Routen.",
          "verdict": "best",
          "outcome": "Bei der Untersuchung wird geprüft, ob für dieses bestimmte Subnetz in beiden Richtungen eine gültige Route vorhanden ist.",
          "explain": "Ein aktiver Tunnel belegt die Erreichbarkeit der Steuerungsebene. Er beweist nicht, dass jedes neue Präfix angekündigt wird oder einen Rückweg hat. Prüfen Sie Routennachweise an beiden Enden.",
          "next": "maintenance"
        },
        {
          "label": "Erstellen Sie das VPN-Gateway sofort neu, weil der Tunnel bereits aufgebaut ist.",
          "verdict": "avoid",
          "outcome": "Eine weitreichende Gatewayänderung kann einen funktionierenden Tunnel unterbrechen, ohne den fehlenden Pfad des Subnetzes zu ermitteln.",
          "explain": "Das Symptom betrifft ein einzelnes Präfix, während der Tunnel aktiv ist. Verfolgen Sie Ankündigungen und effektive Routen, bevor Sie ein Gateway austauschen."
        }
      ]
    },
    "maintenance": {
      "prompt": "Die Route funktioniert nach der Korrektur, und eine Edge-Firewall wird ersetzt. Was muss der Änderungsnachweis verlangen?",
      "choices": [
        {
          "label": "Nehmen Sie an, dass der alternative Tunnel funktioniert, weil er in der Konfiguration erscheint, und schließen Sie dann die Änderung ab.",
          "verdict": "avoid",
          "outcome": "Der Plan enthält keinen beobachteten Nachweis dafür, dass der Datenverkehr erfolgreich weitergeleitet wird, wenn das primäre Edge-Gerät nicht verfügbar ist.",
          "explain": "Ein Eintrag in der Konfiguration belegt weder die Routenanpassung noch die Erreichbarkeit der Anwendung. Messen Sie den Pfad während der geplanten Wartung."
        },
        {
          "label": "Halten Sie die Erreichbarkeit als Ausgangswert fest und testen Sie während des genehmigten Wartungsfensters den alternativen Tunnel, die Rückrouten und den Anwendungspfad.",
          "verdict": "best",
          "outcome": "Das Team überprüft das tatsächliche Failover-Verhalten und kann den Dienst wiederherstellen, falls der alternative Pfad unvollständig ist.",
          "explain": "Ein konfigurierter zweiter Pfad beweist kein funktionierendes Failover. Testen Sie während einer kontrollierten Änderung die Routen in beide Richtungen und die Anwendung über das verbleibende Edge-Gerät."
        }
      ]
    }
  }
}
```

:::warning Häufige Fehler
- **Den Status „Verbunden“ als Nachweis der Anwendungserreichbarkeit behandeln.** Überprüfen Sie eine echte Quelle, ein echtes Ziel, einen Port und den Rückpfad.
- **Verschlüsselungseinstellungen ändern, bevor die Routen geprüft werden.** Stellen Sie zuerst fest, ob IKE hergestellt wurde und ob die richtige Route ausgewählt wird.
- **Nur die Azure-Seite aktualisieren.** Peer-Endpunkte, Richtlinienparameter und Routen müssen in den Änderungsplänen beider Administratoren übereinstimmen.
- **Rückrouten ignorieren.** Zustandsbehaftete Firewalls können asymmetrischen Datenverkehr verwerfen, selbst wenn die Anfrage das Remotenetzwerk erreicht.
- **Azure Extended Network als universelle Lösung für Adressüberschneidungen annehmen.** Bestätigen Sie das genaue unterstützte Szenario und die Designgrenzen anhand der aktuellen Learn-Dokumentation.
- **Standby-Pfade nicht testen.** Ein redundantes Diagramm beweist nicht, dass Failover, Routenkonvergenz und Anwendungswiederherstellung funktionieren.
:::

:::exam-lens Prüfungsschwerpunkte
- Arbeiten Sie sich von der Tunnelaushandlung über die Routenauswahl und Sicherheitsfilterung bis zur Anwendungsantwort vor.
- Erkennen Sie, wann eine Abweichung der IPsec/IKE-Richtlinie plausibel ist und wann Routennachweise auf eine andere Ursache hindeuten.
- Unterscheiden Sie zwischen veralteten Präfixen, Selektorproblemen und Rückpfadfehlern.
- Betrachten Sie Azure Extended Network als klar abgegrenzte Teilkompetenz, für die eine Prüfung der aktuellen Dokumentation erforderlich ist.
- Wählen Sie Diagnosen aus, mit denen sich der Verbindungsstatus der Steuerungsebene von der tatsächlichen Integrität der Datenebene unterscheiden lässt.
:::

## Zusammenfassung

- Bei der S2S-Fehlerbehebung werden Erreichbarkeit des Peers, IKE/IPsec-Aushandlung, Routing, Filterung und Anwendungsintegrität getrennt geprüft.
- Ein verbundener Tunnel kann wegen Routenankündigungen oder fehlender Rückrouten trotzdem ausfallen.
- Benutzerdefinierte IPsec/IKE-Richtlinienwerte müssen unterstützt werden und mit der Konfiguration des Peers übereinstimmen.
- Vergleichen Sie effektive Routen und Routingtabellen auf der Remote-Seite, bevor Sie Kryptografieeinstellungen ändern.
- Prüfen Sie Voraussetzungen und Topologie von Azure Extended Network anhand der aktuellen offiziellen Dokumentation.
- Ein geplanter Failover-Test sollte einen Anwendungspfad nachweisen, nicht nur den Status eines zweiten Tunnels.
