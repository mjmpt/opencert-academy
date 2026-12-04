---
id: netp-l-1.7
exam: netplus
lang: de
title: "IPv4-Adressierung und Subnetting"
summary: "Adressklassen, private und spezielle Bereiche, CIDR-Notation, Subnetzmasken und die Berechnung zur Aufteilung eines Netzes in Subnetze."
---

## Szenario

Ein wachsendes Unternehmen hat den Adressblock `192.168.10.0/24` für sein Büro erhalten und benötigt vier getrennte Netze: 50 Mitarbeitende, 25 Server und Drucker, 12 Gäste sowie ein Management-Netz mit 6 Geräten. Die Netzwerktechnik muss das einzelne `/24`-Netz ohne Überschneidung in passend große Subnetze aufteilen und dabei Platz für Wachstum lassen. Ein Fehler führt dazu, dass Geräte einander nicht erreichen können oder der Adressblock in sechs Monaten erschöpft ist.

## Was Sie wissen müssen

### Aufbau einer IPv4-Adresse

Eine IPv4-Adresse besteht aus 32 Bits, geschrieben als vier dezimale Oktette, zum Beispiel `192.168.10.37`. Die **Subnetzmaske** gibt an, welche Bits das Netz und welche den Host identifizieren. `255.255.255.0` hat 24 Einsen gefolgt von 8 Nullen, geschrieben als **/24** in der CIDR-Notation (Classless Inter-Domain Routing, RFC 4632). Alles im Netzanteil muss übereinstimmen, damit sich zwei Hosts im selben Subnetz befinden. Ein Host, dessen Ziel außerhalb seines Subnetzes liegt, sendet das Paket an sein Standard-Gateway.

### Klassen und private Bereiche

Klassenbasierte Adressierung ist historisch, die Bezeichnungen bleiben jedoch prüfungsrelevant.

| Klasse | Erstes Oktett | Standardmaske | Zweck |
|---|---|---|---|
| A | 1 bis 126 | /8 | Sehr große Netze |
| B | 128 bis 191 | /16 | Mittelgroße Netze |
| C | 192 bis 223 | /24 | Kleine Netze |
| D | 224 bis 239 | n/a | Multicast |
| E | 240 bis 255 | n/a | Reserviert |

`127.0.0.0/8` ist Loopback (`127.0.0.1` verweist auf den lokalen Host).

**Private Adressen** (RFC 1918) werden im öffentlichen Internet nicht geroutet und von jeder Organisation wiederverwendet:

| Bereich | CIDR | Adressen |
|---|---|---|
| 10.0.0.0 bis 10.255.255.255 | 10.0.0.0/8 | 16.777.216 |
| 172.16.0.0 bis 172.31.255.255 | 172.16.0.0/12 | 1.048.576 |
| 192.168.0.0 bis 192.168.255.255 | 192.168.0.0/16 | 65.536 |

Weitere spezielle Bereiche: `169.254.0.0/16` ist Link-Local und wird automatisch zugewiesen, wenn DHCP fehlschlägt (APIPA, RFC 3927). `100.64.0.0/10` ist Shared Address Space für Carrier-Grade NAT. `224.0.0.0/4` ist Multicast. `0.0.0.0` steht für "dieser Host" oder "beliebig", und `255.255.255.255` ist der Limited Broadcast.

### Die Subnetting-Methode

Für jede Präfixlänge `n` gilt:

- **Host-Bits** = 32 minus n.
- **Adressen pro Subnetz** = 2^(Host-Bits).
- **Nutzbare Hosts** = 2^(Host-Bits) minus 2 (Netzwerkadresse und Broadcast-Adresse sind reserviert).
- **Blockgröße** (Schrittweite) = 256 minus das relevante Oktett der Maske.

| Präfix | Maske | Blockgröße | Nutzbare Hosts |
|---|---|---|---|
| /24 | 255.255.255.0 | 256 | 254 |
| /25 | 255.255.255.128 | 128 | 126 |
| /26 | 255.255.255.192 | 64 | 62 |
| /27 | 255.255.255.224 | 32 | 30 |
| /28 | 255.255.255.240 | 16 | 14 |
| /29 | 255.255.255.248 | 8 | 6 |
| /30 | 255.255.255.252 | 4 | 2 |
| /31 | 255.255.255.254 | 2 | 2 (Punkt-zu-Punkt, RFC 3021) |

So bestimmen Sie Netz, Broadcast und nutzbaren Bereich für einen Host wie `192.168.10.77/26`: Die Blockgröße beträgt 64, daher beginnen die Subnetze bei 0, 64, 128 und 192. 77 liegt im Block ab 64. Die Netzwerkadresse ist `192.168.10.64`, der Broadcast ist `192.168.10.127` (nächster Block minus 1), und der nutzbare Bereich reicht von `.65` bis `.126`.

## So funktioniert es in der Praxis

Sortieren Sie die Anforderungen vom größten zum kleinsten Bedarf und weisen Sie jeder Anforderung den kleinsten passenden Block zu (Variable Length Subnet Masking, VLSM).

| Netz | Benötigte Hosts | Präfix | Block | Subnetz |
|---|---|---|---|---|
| Mitarbeitende | 50 | /26 (62 nutzbar) | 64 | 192.168.10.0/26 |
| Server | 25 | /27 (30 nutzbar) | 32 | 192.168.10.64/27 |
| Gäste | 12 | /28 (14 nutzbar) | 16 | 192.168.10.96/28 |
| Management | 6 | /29 (6 nutzbar) | 8 | 192.168.10.112/29 |

Prüfen Sie, dass keine Überschneidung vorliegt: Mitarbeitende belegen .0 bis .63, Server .64 bis .95, Gäste .96 bis .111, Management .112 bis .119. Der Rest von `192.168.10.120` bis `.255` bleibt frei für Wachstum. Beachten Sie, dass das Management-Netz genau 6 Hosts plus eine Gateway-Adresse benötigt; 6 nutzbare Hosts reichen also nicht mehr aus, sobald das Gateway mitgezählt wird. Eine sorgfältige Planung wählt stattdessen /28 mit 14 nutzbaren Adressen.

Prüfen Sie nun das Ergebnis auf einem Host. Unter Windows:

```
C:\> ipconfig
Ethernet adapter Ethernet:
   IPv4 Address. . . . . . . . . . . : 192.168.10.37
   Subnet Mask . . . . . . . . . . . : 255.255.255.192
   Default Gateway . . . . . . . . . : 192.168.10.1
```

`192.168.10.37` mit der Maske `.192` liegt im Block ab 0, das Netz ist also `192.168.10.0` und das Gateway `.1` befindet sich im selben Subnetz. Wäre das Gateway `192.168.10.65`, könnte der Host es nicht direkt erreichen.

Unter Linux erscheinen dieselben Informationen mit:

```
$ ip -br addr
eth0   UP   192.168.10.37/26
$ ip route
default via 192.168.10.1 dev eth0
192.168.10.0/26 dev eth0 proto kernel scope link src 192.168.10.37
```

Eine schnelle Formel für die Anzahl der Subnetze: Das Ausleihen von `b` Bits aus dem Host-Anteil ergibt 2^b Subnetze. Die Aufteilung von `/24` in `/26` leiht 2 Bits aus und liefert somit 4 Subnetze zu je 64 Adressen.

### Gleiches Subnetz oder nicht?

| Host A | Host B | Maske | Gleiches Subnetz? |
|---|---|---|---|
| 10.1.1.30 | 10.1.1.40 | /27 | Nein (30 in .0 bis .31, 40 in .32 bis .63) |
| 172.16.5.10 | 172.16.6.10 | /23 | Nein (172.16.4.0 bis 172.16.5.255 ist ein /23, 6.10 liegt außerhalb) |
| 192.168.1.200 | 192.168.1.250 | /26 | Ja (beide in .192 bis .255) |

Achten Sie auf die zweite Zeile: Bei /23 sind die Blöcke 4.0 bis 5.255 sowie 6.0 bis 7.255, sodass 5.10 und 6.10 in verschiedenen Subnetzen liegen, obwohl sie nah beieinander wirken. Berechnen Sie immer den Block und raten Sie niemals.

## Häufige Fehler

- **Das Abziehen von zwei Adressen vergessen.** Die Netzwerk- und die Broadcast-Adresse dürfen keinen Hosts zugewiesen werden (außer bei /31 Punkt-zu-Punkt).
- **Überlappende Subnetze.** Weisen Sie zuerst den größten Bedarf zu und prüfen Sie, dass jeder Block bei einem Vielfachen seiner Größe beginnt.
- **Das falsche Gateway verwenden.** Das Gateway muss innerhalb des Subnetzes des Hosts liegen.
- **Nur für heute dimensionieren.** Planen Sie 25 bis 50 Prozent Wachstum ein.
- **Private Adressen und APIPA-Adressen verwechseln.** Eine `169.254.x.x`-Adresse bedeutet, dass DHCP fehlgeschlagen ist, nicht, dass das Netz absichtlich privat ist.
- **Masken falsch lesen.** `255.255.255.224` ist /27, nicht /28. Prägen Sie sich die Tabelle ein oder zählen Sie die Bits.

## Prüfungsschwerpunkt

- Bestimmen von Netz-, Broadcast-, erster und letzter nutzbarer Adresse aus IP und Maske.
- Auswählen einer Subnetzmaske für eine gegebene Anzahl an Hosts oder Subnetzen.
- Erkennen von RFC-1918-, APIPA-, Loopback- und Multicast-Adressen.
- Entscheiden, ob sich zwei Hosts im selben Subnetz befinden.
- Umrechnen zwischen dezimaler Punktnotation und CIDR-Notation.

## Zusammenfassung

- Eine IPv4-Adresse hat 32 Bits, die durch die Maske in Netz- und Host-Anteil geteilt werden.
- Nutzbare Hosts entsprechen 2^(Host-Bits) minus 2, und die Blockgröße entspricht 256 minus dem relevanten Oktett der Maske.
- RFC 1918 definiert 10/8, 172.16/12 und 192.168/16 als privaten Adressraum.
- VLSM gibt jedem Netz den kleinsten passenden Block, beginnend mit dem größten.
- `169.254.0.0/16` signalisiert ein fehlgeschlagenes DHCP, und 127.0.0.0/8 ist Loopback.
