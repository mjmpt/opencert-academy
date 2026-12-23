---
exam: lfcs
lang: de
id: lfcs-l-009
title: Vorhersehbare Adressierung und Namensauflösung wiederherstellen
summary: Diagnostizieren Sie einen Server mit funktionierendem Verbindungsstatus, aber falscher Adressierung, falschen Routen
  oder fehlerhaftem DNS. Beheben Sie das Problem anschließend dauerhaft über seinen Netzwerkmanager.
---

:::brief Neue Adresse und veraltete DNS-Daten
Ein kleines Abrechnungsbüro im medizinischen Bereich verschiebt einen Anwendungsserver nach dem Austausch eines Switches auf eine reservierte Adresse. Der Server erreicht sein Gateway, aber die Mitarbeiter können den internen Anwendungsnamen nicht auflösen, und nach einem Neustart erhält er wieder die alte DHCP-Lease. Sie haben Konsolenzugriff und müssen feststellen, welche Ebene fehlerhaft ist, bevor Sie das persistente Profil ändern.
:::

## Aktive Adressen, Routen und Resolver-Konfiguration

### Die Ebenen unterscheiden

Eine Schnittstelle kann administrativ aktiv sein, ohne eine nutzbare Adresse zu haben. Eine Adresse kann gültig sein, während die Routingtabelle Datenverkehr außerhalb des lokalen Subnetzes an das falsche Gateway sendet. Die IP-Konnektivität kann funktionieren, während DNS fehlschlägt. Testen Sie diese Punkte getrennt, statt „das Netzwerk ist ausgefallen“ als einen einzigen Zustand zu behandeln.

Beginnen Sie mit `ip link` und `ip address`. Der erste Befehl meldet Schnittstellenstatus und Verbindungseigenschaften; der zweite zeigt zugewiesene Adressen und Präfixlängen. Eine Präfixlänge legt fest, welche Ziele direkt erreichbar sind. Beispielsweise behandelt `192.0.2.34/24` `192.0.2.0` bis `192.0.2.255` als lokales Subnetz. Ein falsches `/16` ändert die Routenentscheidung des Hosts für viele Ziele.

Verwenden Sie `ip route`, um die Kernel-Routingtabelle zu prüfen. Eine Standardroute wird verwendet, wenn keine spezifischere Route zutrifft. Bestätigen Sie, dass ihr nächster Hop im verbundenen Netzwerk erreichbar ist. Eine in der Tabelle angezeigte Route beweist nicht, dass der vorgeschaltete Router über einen funktionierenden Pfad verfügt; sie beschreibt lediglich die lokale Weiterleitungsentscheidung.

### Adresszuweisung und Persistenz

Linux-Hosts erhalten Adressen häufig dynamisch oder verwenden eine statische Adresse. Das Dynamic Host Configuration Protocol (DHCP) kann eine Adresse, ein Präfix, ein Gateway, DNS-Server und Suchdomänen bereitstellen. Bei einer statischen Konfiguration müssen die Werte angegeben werden, die das lokale Design erfordert. Der Wert `auto` für `ipv4.method` von NetworkManager aktiviert die automatische IPv4-Konfiguration. `manual` aktiviert die statische Konfiguration und erfordert mindestens eine Adresse und ein Präfix. Auf einem Host mit NetworkManager ist normalerweise das Profil die persistente maßgebliche Konfiguration und nicht ein vorübergehender Befehl wie `ip address add`.

Gehen Sie nicht davon aus, dass jedes Linux-System NetworkManager verwendet. Manche Hosts nutzen systemd-networkd, eine distributionsspezifische Konfiguration oder einen anderen Manager. Ermitteln Sie vor dem Bearbeiten von Dateien, welcher Manager aktiv zuständig ist. Zwei Dienste, die dieselbe Schnittstelle konfigurieren, können sich gegenseitig überschreiben oder miteinander konkurrieren. Prüfen Sie gegebenenfalls `systemctl is-active NetworkManager` und `systemctl is-active systemd-networkd` und sehen Sie `nmcli device status` ein, wenn NetworkManager aktiv ist.

IPv6 ist eine separate Adressfamilie. Ein Host kann automatisch eine Link-Local-Adresse erhalten und je nach Netzwerkrichtlinie und Clientkonfiguration außerdem über Router Advertisements oder DHCPv6 eine globale Adresse beziehen. Eine IPv6-Link-Local-Adresse ist im lokalen Netzwerksegment nützlich, ersetzt jedoch keine routbare Adresse für den Zugriff auf entfernte Netzwerke. Prüfen Sie `ip -6 address` und `ip -6 route` unabhängig von IPv4. Deaktivieren Sie IPv6 nicht als erste Reaktion auf ein IPv4-Problem.

### Namensauflösung ist kein Routing

Ein Resolver übersetzt Namen in Adressen. `/etc/hosts` kann lokale statische Zuordnungen bereitstellen. DNS-Server beantworten Abfragen für Namen in ihren Zonen, während eine Suchdomäne dabei helfen kann, einen Namen ohne Domänenangabe zu ergänzen. Der Pfad der Resolver-Konfiguration hängt vom System ab. Auf einem System mit systemd-resolved kann `/etc/resolv.conf` auf einen Stub-Resolver verweisen, während resolved und dessen Integration mit dem Netzwerkmanager die DNS-Daten pro Schnittstelle verwalten. Allein durch das Lesen dieser Datei werden möglicherweise nicht alle wirksamen Einstellungen pro Schnittstelle sichtbar.

Verwenden Sie `getent ahosts app.internal.example`, um den Systempfad für Namensdienste zu testen, den Anwendungen im Allgemeinen verwenden. Vergleichen Sie das auf Systemen mit systemd-resolved mit `resolvectl status`. Testen Sie eine IP-Adresse separat mit `ping` oder `ip route get`. Ein erfolgreicher Ping an eine bekannte Adresse bei gleichzeitig fehlgeschlagener Namensauflösung deutet auf ein Auflösungsproblem hin. Schlagen beide Tests fehl, kann dies auf Probleme mit Adressierung, Routing, Firewall oder Remotedienst hinweisen. ICMP kann gefiltert werden; behandeln Sie einen fehlgeschlagenen Ping daher als Indiz und nicht als endgültige Diagnose.

Suchdomänen können überraschende Ergebnisse verursachen. Ein Kurzname wie `app` kann je nach Resolver-Konfiguration als `app.office.example` ausprobiert werden. Vollqualifizierte Namen verringern bei der Diagnose Mehrdeutigkeiten. „Beheben“ Sie ein Problem mit der Namensauflösung niemals, indem Sie eine Adresse in `/etc/hosts` fest eintragen, es sei denn, das vorgesehene Design verlangt eine lokale statische Zuordnung. Ein solcher Eintrag kann eine DNS-Reparatur verdecken und veralten.

### Reparaturmethoden vergleichen

| Methode | Am besten geeignet für | Persistenz und Vorsicht |
| --- | --- | --- |
| DHCP über den aktiven Manager | Adressierung wird zentral zugewiesen | Der Manager erneuert die Konfiguration. Prüfen Sie, welche DHCP-Optionen empfangen wurden. |
| NetworkManager-Profil mit `manual` | Ein Host benötigt eine geplante statische Adresse | Speichern Sie Adresse, Präfix, Gateway und DNS im Profil. Prüfen Sie, dass kein Adresskonflikt vorliegt. |
| Befehl `ip address` oder `ip route` | Eine kurze Diagnose oder vorübergehende Änderung | Änderungen zur Laufzeit können beim erneuten Verbinden oder Neustart verloren gehen. |
| Eintrag in `/etc/hosts` | Eine gezielte kleine lokale Überschreibung | Gilt nur für einen Host und kann leicht veralten. Behebt keinen DNS-Dienst. |

## Netzwerkprofil der Niederlassung prüfen

Ein Helpdesk-Ticket besagt, dass der Server `ledger01` die Adresse `192.0.2.45/24`, das Gateway `192.0.2.1` und den Resolver `192.0.2.53` verwenden soll. Das Beispielprofil heißt `Wired connection 1`. Erfassen Sie zunächst den aktuellen Zustand und bestätigen Sie den Schnittstellennamen. Übernehmen Sie diese Dokumentationsadressen nicht in ein Produktionsnetzwerk; es handelt sich um reservierte Beispieladressen.

```text
nmcli device status
nmcli connection show
ip -4 address
ip -4 route
ip -6 address
ip -6 route
resolvectl status
```

Wenn das richtige Profil von NetworkManager verwaltet wird, konfigurieren Sie die vorgesehenen Werte in diesem Profil. Eine Verbindungsänderung kann den Fernzugriff kurzzeitig unterbrechen. Verwenden Sie vor der Aktivierung auf einem Remoteserver eine separate Konsole oder ein genehmigtes Wartungsfenster.

```text
sudo nmcli connection modify "Wired connection 1" \
  ipv4.method manual \
  ipv4.addresses 192.0.2.45/24 \
  ipv4.gateway 192.0.2.1 \
  ipv4.dns 192.0.2.53 \
  ipv4.ignore-auto-dns yes
sudo nmcli connection up "Wired connection 1"
```

Die Einstellung `ignore-auto-dns` verhindert, dass automatisch bereitgestellte DNS-Daten mit der expliziten Resolverliste kombiniert werden, wenn die IPv4-Methode auf automatisch eingestellt ist. In diesem Beispiel lautet die Methode manuell. Eine ausdrückliche Angabe der DNS-Einstellungen im Profil erleichtert jedoch die Überprüfung. Bestätigen Sie, dass der Befehl die vorgesehene Verbindung geändert hat und nicht ein ähnlich benanntes, inaktives Profil.

Prüfen Sie das Ergebnis auf jeder Ebene:

```text
ip -4 address show dev enp1s0
ip -4 route
ip route get 198.51.100.20
getent ahosts ledger.internal.example
resolvectl status
```

Der Schnittstellenname im ersten Befehl ist ein Beispiel. Ersetzen Sie ihn durch den von `nmcli device status` gemeldeten Namen. Bestätigen Sie Präfix und Gateway. Prüfen Sie, ob die Routensuche den erwarteten nächsten Hop auswählt. Prüfen Sie den Resolver und die Namensauflösung anhand des vollqualifizierten internen Namens. Wenn die Adresse funktioniert, aber der Name nicht, untersuchen Sie die DNS-Erreichbarkeit, Suchdomänen, Resolver-Integration und Zoneneinträge, statt die Standardroute zu ändern.

Gehen Sie bei einem ausschließlich IPv6 betreffenden Problem genauso schrittweise vor: mit `ip -6 address`, `ip -6 route` und einem Resolver-Test. Das Verhalten von Router Advertisements und DHCPv6 ist nicht austauschbar. Behalten Sie die vorgesehene IPv6-Methode des Netzwerks bei. Fügen Sie nicht einfach ein vermutetes Gateway oder einen öffentlichen DNS-Server hinzu, nur damit ein lokaler Test erfolgreich ist.

Auf einem Host mit systemd-resolved zeigt `resolvectl status LINK` laut systemd 257 die DNS-Einstellungen der Schnittstelle. Prüfe nach der Profilaktivierung, welche DNS-Server und Routing-Domains der Resolver übernommen hat. Eine Domain mit dem Präfix `~` steuert die Weiterleitung der DNS-Abfrage, ohne das Suffix bei kurzen Namen anzuhängen. Nutzt der Host einen anderen Resolver-Dienst, verwende dessen Prüfwerkzeug. In der Terminalübung sind die Schnittstelleneinstellungen simuliert.

```oca-lab
{
  "id": "lfcs-009-branch",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "DNS der geänderten Schnittstelle prüfen",
  "prompt": "Schreibgeschützte Terminalsimulation mit einem kurzen Auszug aus dem Resolver-Status.",
  "promptText": "[learner@branch ~]$",
  "hostTitle": "learner@branch:~",
  "envBadge": "Simulation",
  "welcome": "Schreibgeschützte Terminalsimulation mit einem kurzen Auszug aus dem Resolver-Status.",
  "tasks": [
    {
      "id": "link-dns",
      "prompt": "systemd-resolved-Status für enp1s0 anzeigen.",
      "hint": "resolvectl status mit dem Schnittstellennamen ausführen.",
      "accept": [
        "^resolvectl\\s+status\\s+enp1s0$"
      ]
    }
  ],
  "commands": {
    "resolvectl status enp1s0": "Link 2 (enp1s0)\n    Current DNS Server: 192.0.2.53\n           DNS Servers: 192.0.2.53\n            DNS Domain: ~example.test"
  }
}
```

## Risiken bei Profilaktivierung und Namensauflösung

- **Die aktive Adresse ändern, bevor der Manager geprüft wurde.** Ermitteln Sie, wer die Schnittstelle verwaltet, und ändern Sie dessen persistentes Profil.
- **Ein DNS-Problem als IP-Problem behandeln.** Testen Sie Adresse, Route und Namen getrennt.
- **Davon ausgehen, dass nur die Standardroute wichtig ist.** Eine spezifischere Route kann das Ziel an einen anderen Ort leiten.
- **Bei der Diagnose einen Kurzhostnamen verwenden.** Testen Sie einen vollqualifizierten Namen, um Mehrdeutigkeiten in der Suchliste zu vermeiden.
- **`/etc/resolv.conf` auf einem verwalteten System bearbeiten.** Prüfen Sie zuerst die Resolver-Integration; eine generierte Datei kann ersetzt werden.
- **IPv6 deaktivieren, um einen nicht damit zusammenhängenden Fehler auszublenden.** Prüfen Sie IPv6-Adressen und -Routen unabhängig davon.

:::exam-lens Adresse, Route und Namensauflösung auswählen
- Schnittstellenstatus, Adresszuweisung, Routing und Namensauflösung unterscheiden.
- Dynamische oder statische Konfiguration anhand der angegebenen Netzwerkanforderung auswählen.
- Erkennen, warum ein Laufzeitbefehl zur Adresszuweisung einen erneuten Verbindungsaufbau möglicherweise nicht übersteht.
- IPv4 und IPv6 unabhängig voneinander diagnostizieren und dabei die konfigurierte Methode beibehalten.
- Das Resolver-Verhalten über den tatsächlichen Namensdienstpfad des Systems überprüfen.
:::

## Erreichbarkeit des Hosts in der Niederlassung belegen

- Vor dem Bearbeiten der Konfiguration den aktiven Netzwerkmanager ermitteln.
- Adressen und Routen für IPv4 und IPv6 getrennt prüfen.
- Eine gültige Adresse beweist nicht, dass Standardroute oder DNS korrekt sind.
- Die persistente Konfiguration im Manager speichern, der die Schnittstelle verwaltet.
- Vollqualifizierte Namen verwenden und die Systemauflösung so testen, wie es Anwendungen tun.
