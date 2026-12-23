---
exam: lfcs
lang: de
id: lfcs-l-013
title: Datenverkehr an einem Linux-Gateway filtern und übersetzen
summary: Erstellen Sie eine minimale nftables-Richtlinie für weitergeleiteten Datenverkehr, Portumleitung und ausgehende Adressübersetzung.
---

:::brief Kontrollierter Verkehr über ein Standort-Gateway
Ein kleines Verteilzentrum hat ein Linux-Gateway zwischen seinem Workstation-VLAN und einem Uplink. Workstations können das Gateway erreichen, aber keinen freigegebenen Software-Mirror. Im Änderungsauftrag soll das Gateway außerdem einen internen Statusdienst auf TCP-Port 8443 bereitstellen. Sie müssen den Paketpfad ermitteln, nur die erforderliche Weiterleitung erlauben und die Änderungen überprüfbar machen, bevor Sie sie laden.
:::

## Weiterleitung, Filterung und Übersetzung

### Filtern und Übersetzen lösen unterschiedliche Probleme

Die Paketfilterung entscheidet, ob Datenverkehr weitergeleitet werden darf. Die Netzwerkadressübersetzung (NAT) ändert Adress- oder Portfelder, wenn ein Paket eine Grenze überschreitet. Eine Filterregel, die ein Paket akzeptiert, übersetzt es nicht automatisch. Eine NAT-Regel ersetzt keine bewusst festgelegte Filterrichtlinie. Betrachten Sie diese Fragen getrennt: Welche Pakete sind erlaubt, und welche Ziel- oder Quelladresse sollen diese Pakete verwenden?

Der nftables-Regelsatz von Linux gruppiert Regeln in Tabellen und Ketten. Eine Basiskette ist an einen Paketverarbeitungspunkt gebunden, etwa input, forward, output, prerouting oder postrouting. Der input-Hook verarbeitet Pakete, die an den lokalen Rechner zugestellt werden. Der forward-Hook verarbeitet Pakete, die durch den Rechner geroutet werden. Der output-Hook verarbeitet lokal erzeugte Pakete. Prerouting wird vor der Routenentscheidung ausgeführt, postrouting danach. An diesen Positionen lässt sich erkennen, warum die Zielübersetzung im Allgemeinen vor der Weiterleitung und die Quellübersetzung beim Verlassen des Datenverkehrs erfolgt.

Filterketten können als Standardrichtlinie beispielsweise drop verwenden und anschließend gezielte accept-Regeln hinzufügen. NAT-Ketten haben eine andere Aufgabe: Das erste Paket einer Verbindung richtet den Übersetzungsstatus ein, und conntrack wendet die Zuordnung auf spätere Pakete dieser Verbindung an. Deshalb schreibt eine Änderung an einer NAT-Regel Pakete einer bereits bestehenden Verbindung nicht auf dieselbe Weise um, wie ein neuer Datenstrom ausgewertet wird. Verwenden Sie beim Testen einer Änderung eine neue Verbindung und prüfen Sie, sofern verfügbar, Zähler oder den conntrack-Status.

### Portweiterleitung und ausgehender Zugriff

Destination NAT (DNAT) ändert das Ziel eines Pakets vor dem Routing. Eine öffentliche Dienstadresse und ein TCP-Port können einer internen Serveradresse und einem Port zugeordnet werden. Das Gateway benötigt eine Route zu diesem Server, und der Rückweg des Servers muss über das Gateway führen oder anderweitig eine symmetrische Übersetzung sicherstellen. Die Filterrichtlinie muss den weitergeleiteten Datenstrom ebenfalls erlauben. Fehlt eine dieser Voraussetzungen, führt auch eine korrekte DNAT-Regel zu einer fehlgeschlagenen Verbindung.

Source NAT (SNAT) ändert die Quelladresse, wenn Datenverkehr das System verlässt. Verwenden Sie eine explizite SNAT-Adresse, wenn sie stabil und bekannt ist. Masquerade ist eine Form der Quellübersetzung, bei der die aktuelle Adresse der ausgehenden Schnittstelle verwendet wird. Das eignet sich für eine Verbindung mit wechselnder Adresse. Masquerading gehört in eine postrouting-NAT-Kette. Es ist keine allgemeine Methode zur Übersetzung von Zielen oder von Datenverkehr, der für das Gateway selbst bestimmt ist.

Redirect ist eine spezielle Zielübersetzung auf den lokalen Rechner. Damit kann Datenverkehr, der an einem Router eintrifft, an einen lokalen Daemon gesendet werden, etwa an einen Proxy, der auf einem anderen Port lauscht. DNAT wählt stattdessen eine andere Zieladresse aus, häufig die eines separaten Hosts. Entscheidend ist, wo der Dienst läuft. Ein Proxy auf dem Gateway erfordert redirect; ein Anwendungsserver auf einem LAN-Host erfordert DNAT.

### Weiterleitung ist eine Kernel-Einstellung

Ein Host routet Pakete nicht unbedingt zwischen Schnittstellen, nur weil er Adressen und Routen in beiden Netzwerken hat. Die IPv4-Weiterleitung wird durch die Kernel-Einstellung `net.ipv4.ip_forward` gesteuert. Die Kernel-Dokumentation gibt an, dass sie standardmäßig deaktiviert ist. Durch Aktivieren wird die Paketweiterleitung eingeschaltet. Eine Änderung dieser speziellen Variablen setzt verwandte IPv4-Konfigurationsparameter auf Host- oder Router-Standardwerte zurück. Prüfen Sie daher nach der Änderung die verwandten Einstellungen, statt anzunehmen, dass ein einzelner sysctl-Aufruf isoliert wirkt.

Die sysctl-Einstellung ist nicht die Firewall-Richtlinie. Durch Aktivieren der Weiterleitung kann der Kernel geeignete Pakete routen; nftables legt fest, welchen weitergeleiteten Datenverkehr der Regelsatz akzeptiert. Eine dauerhafte Konfiguration wird auf systemd-basierten Distributionen normalerweise unter `/etc/sysctl.d/` gespeichert und anschließend mit dem sysctl-Mechanismus der Distribution angewendet. Überprüfen Sie sowohl den aktuellen Wert als auch die Datei, aus der er nach einem Neustart wiederhergestellt wird. Machen Sie aus einem einzelnen Ausfall keine weitreichende dauerhafte Routing-Änderung, ohne die freigegebenen Schnittstellen und Netzwerke zu bestätigen.

### Der Paketpfad bestimmt die Platzierung der Regeln

Bei einer eingehenden Verbindung zu einem weitergeleiteten Dienst erreicht das Paket zunächst die Eingangschnittstelle des Gateways. Eine prerouting-NAT-Kette kann sein Ziel ändern. Die Routenabfrage wählt dann die interne Schnittstelle aus. Die forward-Filterkette entscheidet, ob dieses geroutete Paket passieren darf. Eine postrouting-Regel kann seine Quelle ändern, falls das Design dies erfordert. Die Antwort kehrt über das Gateway zurück, wo die Verbindungsverfolgung die Übersetzung rückgängig macht.

Bei ausgehendem Workstation-Datenverkehr empfängt das Gateway das Paket an der LAN-Schnittstelle. Eine Routensuche wählt den Uplink aus. Die Forward-Kette prüft die gewählte Schnittstelle, das Ziel und das Protokoll. Anschließend kann Masquerading in Postrouting die private Quelladresse durch die Uplink-Adresse ersetzen. Der empfangende Dienst sieht die übersetzte Adresse. Ist die Route falsch, kann NAT keine Erreichbarkeit herstellen. Verwirft der Filter den Datenstrom, kann NAT ihn nicht zulässig machen.

| Anforderung | Mechanismus | Typischer Hook oder Einstellung |
|---|---|---|
| Nur ausgewählte geroutete Pakete erlauben | Filterregel | Kette `forward` |
| Einen eingehenden Port an einen anderen Host weiterleiten | DNAT | NAT-Kette `prerouting` |
| Datenverkehr an einen lokalen Daemon senden | Redirect | NAT-Kette `prerouting` oder `output` |
| Eine stabile ausgehende Quelladresse übersetzen | SNAT | NAT-Kette `postrouting` |
| Die aktuelle Quelladresse des Uplinks verwenden | Masquerade | NAT-Kette `postrouting` |
| IPv4-Pakete zwischen Schnittstellen zulassen | Kernel-Einstellung für die Weiterleitung | `net.ipv4.ip_forward` |

## Freigegebenes Gateway-Regelwerk prüfen

Angenommen, `lan0` ist `10.24.8.0/24`, `wan0` ist der Uplink und der interne Statusserver ist `10.24.8.40`. Prüfen Sie zuerst Schnittstellen, Routen, aktuelle Regeln und den Weiterleitungsstatus. Speichern Sie den aktuellen Regelsatz im Änderungsprotokoll, bevor Sie ihn bearbeiten. Eine Regeldatei lässt sich sicherer überprüfen als eine Folge undokumentierter Einzelbefehle.

```sh
ip -br address
ip route
nft list ruleset
sysctl net.ipv4.ip_forward
```

Ein minimales Beispiel veranschaulicht die Objekte und ihre Reihenfolge. Der tatsächliche Dienstport, die Adressen, der zuständige Tabellenverwalter und der Firewall-Manager der Distribution müssen bestätigt werden, bevor Sie das Beispiel anpassen. Laden Sie nicht blind einen neuen Regelsatz auf einem Host, der von firewalld oder einem anderen Regelsatzverwalter verwaltet wird.

```nft
 table inet site_filter {
   chain forward {
     type filter hook forward priority filter; policy drop;
     iifname "lan0" oifname "wan0" ip saddr 10.24.8.0/24 ct state established,related accept
     iifname "wan0" oifname "lan0" ip daddr 10.24.8.0/24 ct state established,related accept
     iifname "lan0" oifname "wan0" ip saddr 10.24.8.0/24 ip daddr 198.51.100.60 tcp dport 443 ct state new accept
     iifname "wan0" oifname "lan0" ip daddr 10.24.8.40 tcp dport 8443 ct state new accept
   }
 }
 table ip site_nat {
   chain prerouting {
     type nat hook prerouting priority dstnat; policy accept;
     iifname "wan0" tcp dport 8443 dnat to 10.24.8.40:8443
   }
   chain postrouting {
     type nat hook postrouting priority srcnat; policy accept;
     oifname "wan0" ip saddr 10.24.8.0/24 masquerade
   }
 }
```

Diese Richtlinie beschränkt neue ausgehende Verbindungen im Beispiel bewusst auf TCP 443 und erlaubt etablierte Antworten. Fügen Sie nur im Auftrag aufgeführten Datenverkehr hinzu und überprüfen Sie die Syntax mit den nftables-Werkzeugen des Zielsystems, bevor Sie die Richtlinie anwenden. Behalten Sie den Konsolenzugriff bei und bestätigen Sie, dass ein anderer Port weiterhin geschlossen ist.

Verwenden Sie für einen vorübergehenden Labortest der Weiterleitung ein kontrolliertes Wartungsfenster und prüfen Sie den aktuellen Zustand:

```sh
sysctl -w net.ipv4.ip_forward=1
sysctl net.ipv4.ip_forward
nft list table inet site_filter
nft list table ip site_nat
```

Das Netfilter-Handbuch dokumentiert `nft --check` zur Prüfung von Befehlen ohne Anwendung der Änderung. Die Regel für neue ausgehende HTTPS-Verbindungen ist auf den freigegebenen Mirror unter der Dokumentationsadresse `198.51.100.60` begrenzt. Die Established-Regeln für beide Richtungen lassen weitere Pakete einer zugelassenen Verbindung passieren. Die Routenauswahl bestimmt den Ausgang, bevor der Forward-Filter das Paket prüft. Wende die geprüften Regeln über den zuständigen Firewall-Manager an und teste eine neue Verbindung zum Mirror und zum veröffentlichten Statusdienst samt Antwortpfad. Prüfe zusätzlich ein nicht zugelassenes Ziel.

```console
$ sudo nft --check --file site-gateway.nft
```

## Reihenfolge der Routenauswahl und Antwortverkehr

- **Masquerading in der forward-Kette platzieren.** Es ist eine NAT-Aktion für postrouting. Platzieren Sie sie nach der Routenauswahl auf dem Ausgangspfad.
- **Annehmen, dass eine accept-Regel das Routing aktiviert.** Die Kernel-Einstellung für die Weiterleitung muss IPv4-Weiterleitung ebenfalls erlauben.
- **DNAT ohne Filterfreigabe hinzufügen.** Die Übersetzung ändert das Ziel; der forward-Filter muss den Datenstrom weiterhin erlauben.
- **Redirect für einen separaten Server verwenden.** Redirect sendet das Paket an den lokalen Host. Verwenden Sie DNAT, wenn das Ziel ein anderer Rechner ist.
- **Die Rückroute vergessen.** Die Antwort muss über das übersetzende Gateway zurückkommen, damit conntrack die Zuordnung rückgängig machen kann.
- **Einen verwalteten Regelsatz ersetzen.** Ermitteln Sie zuerst den zuständigen Verwalter. Ein firewalld-Neuladen oder ein Netzwerkmanager kann manuell eingefügte Regeln überschreiben.

:::exam-lens Passenden Paket-Hook wählen
- Ermitteln Sie den Paket-Hook, der einer Filter- oder Übersetzungsanforderung entspricht.
- Unterscheiden Sie DNAT, SNAT, Masquerade und Redirect anhand der geänderten Adresse und des Zielorts.
- Erklären Sie, warum IP-Weiterleitung und eine Freigabe in der forward-Kette getrennte Steuerungen sind.
- Lesen Sie den Paketpfad der Reihenfolge nach und ermitteln Sie, ob eine Route, ein Filter oder eine Übersetzung fehlt.
:::

## Erlaubte und abgewiesene Verbindungen belegen

- Filter erlauben oder verwerfen Datenverkehr; NAT schreibt Paketadressen oder -ports um.
- DNAT ändert normalerweise ein Ziel vor dem Routing, während SNAT und Masquerade beim Verlassen des Systems wirken.
- Redirect zielt auf einen lokalen Dienst; DNAT kann einen anderen Host als Ziel verwenden.
- Laut dokumentiertem Kernel-Verhalten ist IPv4-Weiterleitung standardmäßig deaktiviert.
- Prüfen Sie vor der Bereitstellung die Filterrichtlinie, die Route, den Rückweg, die Persistenz und die Zuständigkeit für den Regelsatz.
