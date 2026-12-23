---
id: netp-l-1.7
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.7]
lang: de
title: "IPv4-Adressierung und Subnetting"
summary: "Adressklassen, private und spezielle Bereiche, CIDR-Notation, Subnetzmasken und die Berechnung zur Aufteilung eines Netzes in Subnetze."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc1918
    title: "RFC 1918, Address Allocation for Private Internets (IETF)"
    checked: 2026-11-23
    expect: ["private internets"]
  - url: https://www.rfc-editor.org/rfc/rfc4632
    title: "RFC 4632, Classless Inter-domain Routing (CIDR) (IETF)"
    checked: 2026-11-23
    expect: ["prefix"]
  - url: https://www.rfc-editor.org/rfc/rfc3927
    title: "RFC 3927, Dynamic Configuration of IPv4 Link-Local Addresses (IETF)"
    checked: 2026-11-23
    expect: ["169.254"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Neues Stockwerk hat keine freien IPv4-Adressen im flachen /24-Netz
Ein wachsendes Unternehmen hat den Adressblock `192.168.10.0/24` für sein Büro erhalten und benötigt vier getrennte Netze: 50 Mitarbeitende, 25 Server und Drucker, 12 Gäste sowie ein Management-Netz mit 6 Geräten. Die Netzwerktechnik muss das einzelne `/24`-Netz ohne Überschneidung in passend große Subnetze aufteilen und dabei Platz für Wachstum lassen. Ein Fehler führt dazu, dass Geräte einander nicht erreichen können oder der Adressblock in sechs Monaten erschöpft ist.
:::

## IPv4-Subnetzmasken, CIDR-Blöcke und nutzbare Hosts berechnen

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

```oca-lab
{
  "id": "netp-l-1-7-subnet-26",
  "type": "subnet",
  "title": "Ein IPv4-/26-Filialsubnetz berechnen",
  "prompt": "Berechnen Sie Subnetzmaske, Netzwerkadresse, Broadcast-Adresse und nutzbare Hostanzahl für den Zielblock.",
  "trademark": "Simuliertes Browser-Labor ausgerichtet an den Themen des CompTIA Network+ (N10-009) Prüfungsplans. CompTIA und Network+ sind eingetragene Marken von CompTIA, Inc. OpenCert Academy ist nicht mit CompTIA verbunden.",
  "cidr": "192.168.10.64/26",
  "questions": [
    {
      "field": "mask",
      "label": "Subnetzmaske (dezimal mit Punkten)",
      "answer": "255.255.255.192",
      "explain": "26 Netzbits belegen 2 Bits im letzten Oktett: 128 + 64 = 192."
    },
    {
      "field": "network",
      "label": "Netzwerkadresse",
      "answer": "192.168.10.64",
      "explain": "Blockgröße ist 64, daher startet das zweite /26-Netz bei .64."
    },
    {
      "field": "broadcast",
      "label": "Broadcast-Adresse",
      "answer": "192.168.10.127",
      "explain": "Das nächste Subnetz beginnt bei .128, also ist .127 Broadcast."
    },
    {
      "field": "hosts",
      "label": "Nutzbare Hostadressen",
      "answer": "62",
      "explain": "64 Adressen abzüglich Netz (.64) und Broadcast (.127) ergeben 62."
    }
  ]
}
```

## Verify network IDs, broadcast addresses, and host ranges

Sort the requirements from largest to smallest and give each the smallest block that fits (variable length subnet masking, VLSM).

| Network | Hosts needed | Prefix | Block | Subnet |
|---|---|---|---|---|
| Staff | 50 | /26 (62 usable) | 64 | 192.168.10.0/26 |
| Servers | 25 | /27 (30 usable) | 32 | 192.168.10.64/27 |
| Guests | 12 | /28 (14 usable) | 16 | 192.168.10.96/28 |
| Management | 6 | /29 (6 usable) | 8 | 192.168.10.112/29 |

Verify there is no overlap: Staff covers .0 to .63, servers .64 to .95, guests .96 to .111, management .112 to .119. The remaining `192.168.10.120` to `.255` is free for growth. Note the management network needs exactly 6 hosts plus a gateway address, so 6 usable hosts is not enough once the gateway is counted. A careful engineer would choose /28 instead, giving 14 usable.

Now check the result on a host. On Windows:

```
C:\> ipconfig
Ethernet adapter Ethernet:
   IPv4 Address. . . . . . . . . . . : 192.168.10.37
   Subnet Mask . . . . . . . . . . . : 255.255.255.192
   Default Gateway . . . . . . . . . : 192.168.10.1
```

`192.168.10.37` with mask `.192` is in the block starting at 0, so the network is `192.168.10.0` and the gateway `.1` is in the same subnet. If the gateway were `192.168.10.65`, the host would not be able to reach it directly.

On Linux the same information appears with:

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

Prüfen Sie Blockgröße und Maskengrenze vor dem Anlegen neuer DHCP-Scopes, um Überlappungen zu vermeiden.

:::predict Wie viele nutzbare IPv4-Hostadressen bietet ein /26-Subnetz?
Ein /26 lässt 6 Hostbits (64 Adressen gesamt). Abzüglich Netz- und Broadcast-Adresse bleiben 62 nutzbare Hosts.
:::

:::warning Netzwerk- oder Broadcast-Adresse nie einem Interface zuweisen
- **Das Abziehen von zwei Adressen vergessen.** Die Netzwerk- und die Broadcast-Adresse dürfen keinen Hosts zugewiesen werden (außer bei /31 Punkt-zu-Punkt).
- **Überlappende Subnetze.** Weisen Sie zuerst den größten Bedarf zu und prüfen Sie, dass jeder Block bei einem Vielfachen seiner Größe beginnt.
- **Das falsche Gateway verwenden.** Das Gateway muss innerhalb des Subnetzes des Hosts liegen.
- **Nur für heute dimensionieren.** Planen Sie 25 bis 50 Prozent Wachstum ein.
- **Private Adressen und APIPA-Adressen verwechseln.** Eine `169.254.x.x`-Adresse bedeutet, dass DHCP fehlgeschlagen ist, nicht, dass das Netz absichtlich privat ist.
- **Masken falsch lesen.** `255.255.255.224` ist /27, nicht /28. Prägen Sie sich die Tabelle ein oder zählen Sie die Bits.
:::

:::exam-lens CIDR- und Hostberechnungen schnell und fehlerfrei durchführen
- Bestimmen von Netz-, Broadcast-, erster und letzter nutzbarer Adresse aus IP und Maske.
- Auswählen einer Subnetzmaske für eine gegebene Anzahl an Hosts oder Subnetzen.
- Erkennen von RFC-1918-, APIPA-, Loopback- und Multicast-Adressen.
- Entscheiden, ob sich zwei Hosts im selben Subnetz befinden.
- Umrechnen zwischen dezimaler Punktnotation und CIDR-Notation.

Wichtige Punkte:

- Eine IPv4-Adresse hat 32 Bits, die durch die Maske in Netz- und Host-Anteil geteilt werden.
- Nutzbare Hosts entsprechen 2^(Host-Bits) minus 2, und die Blockgröße entspricht 256 minus dem relevanten Oktett der Maske.
- RFC 1918 definiert 10/8, 172.16/12 und 192.168/16 als privaten Adressraum.
- VLSM gibt jedem Netz den kleinsten passenden Block, beginnend mit dem größten.
- `169.254.0.0/16` signalisiert ein fehlgeschlagenes DHCP, und 127.0.0.0/8 ist Loopback.
:::
