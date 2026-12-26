---
id: aplus-l-1-2.6
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-2.6]
lang: de
title: "Netzwerkkonfigurationskonzepte: IPv4, IPv6, DNS-Einträge, DHCP und VLANs"
summary: "Wie die IP-Adressierung bei IPv4 und IPv6 funktioniert, was APIPA- und Link-Local-Adressen aussagen, welche DNS-Einträge für E-Mails und Websites wichtig sind, wie DHCP-Optionen und Reservierungen arbeiten und was VLANs sowie VPNs leisten."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc4291
    title: "RFC 4291 IP Version 6 Addressing Architecture"
    checked: 2026-11-24
    expect: ["ipv6"]
  - url: https://www.rfc-editor.org/rfc/rfc1034
    title: "RFC 1034 Domain Names: Concepts and Facilities"
    checked: 2026-11-24
    expect: ["domain"]
  - url: https://www.rfc-editor.org/rfc/rfc2131
    title: "RFC 2131 Dynamic Host Configuration Protocol"
    checked: 2026-11-24
    expect: ["dynamic host configuration protocol"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ipconfig
    title: "ipconfig (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["ipconfig"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Eine Marketingagentur meldet drei Probleme, nachdem ihr IT-Dienstleister das Unternehmen verlassen hat. Ein PC zeigt die Adresse 169.254.12.44 an und hat keinen Internetzugang. Kunden-E-Mails, die von der neuen Domain gesendet werden, landen im Spam-Ordner. Und das Webteam möchte, dass die neue Website sowohl unter „agency.example“ als auch unter „www.agency.example“ erreichbar ist. Jedes Problem geht auf ein anderes Konfigurationskonzept zurück: IP-Adressierung, DNS-Einträge oder DHCP.
:::

## Was Sie wissen müssen

### IPv4-Adressierung

Eine IPv4-Adresse besteht aus 32 Bits, die als vier Dezimalzahlen geschrieben werden (192.168.20.15). Die **Subnetzmaske** (255.255.255.0 oder /24 in CIDR-Notation) teilt sie in einen Netzwerkanteil und einen Hostanteil. Hosts im selben Subnetz kommunizieren direkt miteinander; um andere Netzwerke zu erreichen, senden sie den Datenverkehr an das **Standardgateway**, die Adresse des Routers in ihrem Subnetz.

Adresstypen:

- **Privat** (RFC 1918): 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16. Werden im Internet nicht geroutet.
- **Öffentlich**: weltweit eindeutig, vom ISP zugewiesen.
- **Loopback**: 127.0.0.1, der Host selbst.
- **APIPA** (Automatic Private IP Addressing): 169.254.0.0/16. Windows weist eine solche Adresse zu, wenn kein DHCP-Server erreichbar ist. Eine APIPA-Adresse bedeutet fast immer „DHCP ist fehlgeschlagen“.

### IPv6-Adressierung

IPv6-Adressen umfassen 128 Bits und werden in hexadezimalen Gruppen geschrieben: 2001:db8:acad:1::15. Führende Nullen in einer Gruppe dürfen weggelassen werden, und eine zusammenhängende Folge von Nullgruppen lässt sich durch `::` ersetzen. Typen:

- **Global Unicast** (2000::/3): öffentlich, routingfähig.
- **Link-Local** (fe80::/10): wird automatisch auf jeder Schnittstelle erstellt; nur auf der lokalen Verbindung gültig.
- **Unique Local** (fc00::/7): privat, im Zweck ähnlich zu RFC 1918.
- **Loopback**: ::1.

Clients können IPv6 über **SLAAC** (Stateless Address Autoconfiguration anhand von Router Advertisements) oder **DHCPv6** konfigurieren. Ein Host kann IPv4 und IPv6 gleichzeitig nutzen (**Dual Stack**).

### Statische versus dynamische Adressierung

Server, Drucker und Netzwerkgeräte benötigen in der Regel **statische** Adressen oder **DHCP-Reservierungen**, damit andere Systeme sie zuverlässig finden. Client-PCs und Smartphones verwenden **dynamische** Adressen über DHCP. Eine statische Adresse muss außerhalb des DHCP-Bereichs liegen oder davon ausgeschlossen sein.

### DHCP-Details

DHCP-Clients und -Server tauschen **Discover, Offer, Request, Acknowledge (DORA)** aus. Der Server vergibt ein **Lease** mit einer Gültigkeitsdauer; Clients erneuern es nach etwa der Hälfte der Lease-Zeit. Zur Konfiguration gehören:

- **Bereich (Scope)**: die Spanne der angebotenen Adressen.
- **Ausschlüsse (Exclusions)**: Adressen innerhalb des Bereichs, die niemals vergeben werden.
- **Reservierungen**: eine feste Adresse für eine bestimmte MAC-Adresse.
- **Optionen**: Standardgateway (Router), DNS-Server, Domainname und weitere Parameter.

Befinden sich Clients in einem anderen Subnetz als der DHCP-Server, benötigt der Router ein **DHCP Relay** (IP Helper), um Anfragen weiterzuleiten.

### DNS-Einträge

| Eintrag | Zweck | Beispiel |
|---|---|---|
| A | Name zu IPv4-Adresse | agency.example -> 203.0.113.10 |
| AAAA | Name zu IPv6-Adresse | agency.example -> 2001:db8::10 |
| CNAME | Alias auf einen anderen Namen | www -> agency.example |
| MX | Mailserver für die Domain | agency.example -> mail.provider.example |
| TXT | Freitext, genutzt für Verifizierung und E-Mail-Sicherheit | SPF, DKIM, DMARC |

Die E-Mail-Sicherheit nutzt TXT-Einträge:

- **SPF** listet die Server auf, die E-Mails für die Domain versenden dürfen.
- **DKIM** veröffentlicht einen öffentlichen Schlüssel, damit Empfänger signierte E-Mails prüfen können.
- **DMARC** teilt Empfängern mit, was bei fehlgeschlagenen SPF- oder DKIM-Prüfungen zu tun ist und wohin Berichte gesendet werden sollen.

Fehlende SPF-, DKIM- oder DMARC-Einträge sind ein häufiger Grund dafür, dass legitime E-Mails im Spam landen.

### VLANs und VPNs

Ein **VLAN** teilt einen physischen Switch in getrennte logische Netzwerke (Broadcast-Domänen), die jeweils ein eigenes Subnetz besitzen. Ein **VPN** erstellt einen verschlüsselten Tunnel über das Internet, entweder von einer Remote-Benutzerin oder einem Remote-Benutzer ins Büro (Remote Access) oder zwischen zwei Standorten (Site-to-Site).

### Subnetting in der Praxis

Ein /24-Netzwerk (255.255.255.0) hat 256 Adressen, von denen 254 für Hosts nutzbar sind, weil die erste die Netzwerkadresse und die letzte die Broadcast-Adresse ist. Ein /25-Netz teilt es in zwei Subnetze mit jeweils 126 nutzbaren Hosts und ein /26-Netz in vier Subnetze mit je 62 Hosts. Kleine Büros benötigen selten mehr als ein /24 pro VLAN, aber Sie sollten eine Maske lesen und beurteilen können, ob zwei Hosts im selben Subnetz liegen. Zum Beispiel befinden sich 192.168.20.15/24 und 192.168.20.200/24 im selben Subnetz, während 192.168.20.15/25 und 192.168.20.200/25 dies nicht tun, weil die /25-Grenze bei .128 liegt. Wenn zwei Hosts, die direkt kommunizieren sollten, sich nicht erreichen, ist eine falsche Subnetzmaske auf einem der Geräte eine häufige Ursache. Die Maske entscheidet, ob ein Host Datenverkehr direkt oder über das Gateway sendet; daher kann eine falsche Maske lokale Server unerreichbar machen, während das Internet weiterhin funktioniert.

### Gateways und Routing in Kürze

Jeder Host besitzt eine Routing-Tabelle. Auf einem typischen PC besagt sie: „Mein eigenes Subnetz ist lokal, alles andere geht an das Standardgateway.“ Sie können sie unter Windows mit `route print` oder unter Linux mit `ip route` anzeigen. Ein fehlendes oder falsches Standardgateway verursacht ein klassisches Symptom: Lokale Geräte antworten, aber nichts außerhalb des Subnetzes ist erreichbar.

## So funktioniert es in der Praxis

**Der APIPA-PC.** Prüfen Sie das Kabel oder WLAN, dann den DHCP-Server, und erneuern Sie anschließend die Adresse:

```text
C:\> ipconfig /release
C:\> ipconfig /renew
C:\> ipconfig /all
   Autoconfiguration IPv4 Address. . : 169.254.12.44(Preferred)
```

Bleibt es bei APIPA, testen Sie ein anderes Gerät am selben Port. Hier war der DHCP-Bereich erschöpft: 50 Adressen für 70 Geräte. Erweitern Sie den Bereich oder verkürzen Sie die Lease-Zeiten, und erneuern Sie danach die Adresse.

**E-Mails im Spam.** Fügen Sie DNS-TXT-Einträge gemäß der Dokumentation des E-Mail-Anbieters hinzu:

```text
agency.example.       TXT  "v=spf1 include:spf.mailprovider.example -all"
selector1._domainkey  TXT  "v=DKIM1; k=rsa; p=MIIBIjANBg..."
_dmarc.agency.example TXT  "v=DMARC1; p=quarantine; rua=mailto:dmarc@agency.example"
```

**Website-Namen.** Erstellen Sie einen A-Eintrag für agency.example, der auf den Webhost zeigt, und einen CNAME für www, der auf agency.example verweist. Prüfen Sie dies mit `nslookup www.agency.example`.

### DHCP- und DNS-Fehler anhand von Belegen eingrenzen

Richten Sie die Diagnose an der beobachteten Adresse aus. Eine APIPA-Adresse zeigt, dass der Client seine übliche DHCP-Konfiguration nicht erhalten hat, erklärt aber noch nicht die Ursache. Prüfen Sie, ob ein anderes Gerät am selben Access Point oder im selben Switch-Segment eine gültige Lease hat. Sind mehrere Geräte betroffen, prüfen Sie Bereich, Servererreichbarkeit und gegebenenfalls den Relay-Pfad zu einem Server in einem anderen Subnetz. Ist nur ein Gerät betroffen, untersuchen Sie dessen Verbindung, WLAN-Zuordnung und lokale Konfiguration. Erfassen Sie mit `ipconfig /all` Adresse, Maske, Gateway und DNS. Nur die Adresse allein reicht für eine vollständige Diagnose nicht aus.

Angenommen, der betroffene PC zeigt 169.254.12.44 und kein Standardgateway. Ein anderer PC auf derselben Etage hat 192.168.20.63, Gateway 192.168.20.1 und den erwarteten DNS-Server. Eine Verlängerung der Lease ändert die APIPA-Adresse des ersten PCs nicht. Dieser Vergleich lenkt die Prüfung eher auf das Gerät oder seinen DHCP-Pfad, beweist aber nicht, dass der gesamte Bereich erschöpft ist. Verbinden Sie den PC testweise mit einer nachweislich funktionierenden Dose oder einem bekannten WLAN. Erhält er dort eine normale Lease, untersuchen Sie den ursprünglichen Port oder Zugangsweg. Bleibt APIPA bestehen, prüfen Sie Client und DHCP-Dienst weiter. Vergeben Sie keine beliebige statische Adresse: Damit könnten Sie den DHCP-Fehler verdecken und eine doppelte Adresse erzeugen.

Trennen Sie bei DNS die Namensauflösung von der Erreichbarkeit der Anwendung. Liefert `nslookup www.agency.example` den vorgesehenen Alias oder die Adresse, lädt der Browser die Website aber nicht, ist der DNS-Eintrag nicht die erste Änderung. Prüfen Sie Zielserver und Netzwerkpfad. Läuft die Abfrage in einen Timeout, vergleichen Sie den betroffenen PC mit einem funktionierenden Gerät und prüfen Sie den eingetragenen DNS-Server. Liefert die Abfrage eine alte Adresse, kontrollieren Sie den autoritativen Eintrag und das beabsichtigte Ziel, bevor Sie etwas ändern. Eine erfolgreiche Abfrage bedeutet nur, dass eine Antwort auf den Namen vorliegt. Sie beweist nicht, dass der Webserver funktioniert.

Auch beim E-Mail-Problem sind konkrete Belege nötig. Erfassen Sie alle Dienste, die E-Mails für die Domain versenden, und vergleichen Sie die Anbieteranweisungen mit den veröffentlichten SPF-, DKIM- und DMARC-TXT-Einträgen. Die Beispielwerte dieser Lektion sind Platzhalter und dürfen nicht in eine echte Domain kopiert werden. Veröffentlichen Sie keine strenge SPF-Regel, bevor alle legitimen Absender erfasst sind. Bestätigen Sie Selektor und öffentlichen Schlüssel beim E-Mail-Anbieter und wählen Sie eine DMARC-Richtlinie passend zum Prüfstand der Organisation. Dokumentieren Sie den genauen Eintragsnamen und Wert des Anbieters und testen Sie anschließend den Versand über die vorgesehenen Dienste.

### Diagnoseübung: Adresse, Gateway und Namensauflösung

Eine Mitarbeiterin kann die Website der Agentur nicht öffnen. Der PC liefert folgende Belege:

| Test | Ergebnis |
|---|---|
| IPv4-Adresse und Maske | 192.168.20.63/24 |
| Standardgateway | 192.168.20.1 |
| Ping zum Gateway | Antworten |
| Ping zu 1.1.1.1 | Antworten |
| `nslookup www.agency.example` | DNS request timed out |
| Anderer PC auf derselben Etage | Löst den Namen erfolgreich auf |

Der betroffene PC hat eine plausible lokale Adresse und erreicht Gateway sowie externe IP-Adresse. Das beweist nicht, dass jeder Dienst funktioniert, macht aber einen grundlegenden Fehler bei Verbindung oder Standardroute weniger wahrscheinlich. Der Timeout betrifft gezielt die Namensauflösung; der PC in der Nähe ist ein nützlicher Vergleich. Prüfen Sie den konfigurierten DNS-Server und vergleichen Sie ihn mit dem funktionierenden PC. Verweist der betroffene PC auf einen stillgelegten Server, stellen Sie die genehmigte, per DHCP bereitgestellte DNS-Konfiguration wieder her und wiederholen Sie die Abfrage. Ändern Sie den A-Eintrag der Website nicht aufgrund eines clientseitigen Timeouts.

:::predict Welche Konfiguration sollte zuerst verglichen werden, und welcher Beleg zeigt, dass der Website-Eintrag nicht unmittelbar die Ursache ist?
Vergleichen Sie den DNS-Server des betroffenen PCs mit dem des funktionierenden PCs. Die erfolgreiche Auflösung am Vergleichsgerät zeigt, dass der Name im Netzwerk aufgelöst werden kann. Prüfen Sie daher zuerst die Resolver-Einstellung des betroffenen Clients.
:::

:::warning Häufige Fehler
- **APIPA als gültige Adresse behandeln.** Sie bedeutet, dass DHCP fehlgeschlagen ist; beheben Sie das DHCP-Problem, statt überall statische Adressen einzutragen.
- **Statische Adressen innerhalb des DHCP-Bereichs.** Dies führt zu Konflikten durch doppelte Adressen.
- **CNAME am Zone-Apex.** Standard-DNS erlaubt keinen CNAME auf der reinen Domain; verwenden Sie dort einen A- oder AAAA-Eintrag.
- **DHCP Relay vergessen.** Clients in anderen Subnetzen erreichen den Server sonst nie.
- **SPF mit „-all“ veröffentlichen, bevor alle Absender aufgelistet sind.** Legitime E-Mails von einem vergessenen Dienst werden sonst abgelehnt.
:::

:::exam-lens Prüfungsschwerpunkt
- Private, öffentliche, Loopback-, APIPA- und Link-Local-Adressen identifizieren.
- IPv4- und IPv6-Adressen lesen sowie statische und dynamische Nutzung unterscheiden.
- DHCP-Bereiche, Ausschlüsse, Reservierungen, Leases und Optionen konfigurieren.
- DNS-Eintragstypen (A, AAAA, CNAME, MX, TXT) einschließlich SPF, DKIM und DMARC den passenden Aufgaben zuordnen.
- VLANs und VPNs auf grundlegender Ebene erklären.
:::

## Zusammenfassung

- 169.254.x.x bedeutet, dass der Client keinen DHCP-Server erreichen konnte.
- IPv6 verwendet 128-Bit-Adressen; fe80:: ist Link-Local.
- Reservierungen und statische Adressen halten Server und Drucker auf festen Adressen.
- A-, AAAA-, CNAME-, MX- und TXT-Einträge decken die meisten DNS-Anforderungen kleiner Unternehmen ab.
- SPF, DKIM und DMARC verbessern die E-Mail-Zustellbarkeit und schützen vor Spoofing.
