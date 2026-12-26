---
id: acnt-l-6.1
exam: hpe3-u01
exam_version: "Exam Preparation Guide Revision 6 (date shown as 'January 0001' in the PDF footer, to confirm)"
objective_ids: [u01-6.1]
lang: en
title: "802.11 standards and amendments"
summary: "n, ac, ax and be correspond to WiFi 4, 5, 6 and 7. 6E carries ax features into the 6 GHz band. Channel widths grew from bonding to 320 MHz. OFDMA defines ax efficiency for dense cells. Client capability limits usable generation features."
origin: ai-draft
sources:
  - url: https://standards.ieee.org/ieee/802.11/7028/
    title: "IEEE 802.11, Wireless LAN (IEEE)"
    checked: 2026-12-09
    expect: ["Wireless LAN"]
  - url: https://www.wi-fi.org/discover-wi-fi/wi-fi-certified-6
    title: "Wi-Fi CERTIFIED 6 (Wi-Fi Alliance)"
    checked: 2026-12-09
    expect: ["Wi-Fi 6"]
  - url: https://www.wi-fi.org/discover-wi-fi/wi-fi-certified-7
    title: "Wi-Fi CERTIFIED 7 (Wi-Fi Alliance)"
    checked: 2026-12-09
    expect: ["Wi-Fi 7"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A college refresh replaces access points bought a decade ago, and the tender lists three generations side by side with confusing names: WiFi 5, WiFi 6 and WiFi 7 hardware at three prices. The committee asks what each generation actually buys beyond marketing numbers. The technician answers with bands, channel widths and multi user features, then maps each generation to the college device mix that will use it.
:::

## What you need to know

### Generation names and base standards

WiFi marketing generations map to IEEE 802.11 amendments. WiFi 4 corresponds to 802.11n, WiFi 5 to 802.11ac, WiFi 6 to 802.11ax, WiFi 6E extends WiFi 6 into the 6 GHz band, and WiFi 7 corresponds to 802.11be. Older roots matter for legacy questions: 802.11b at 2.4 GHz, 802.11a and legacy g at 5 and 2.4 GHz respectively, with single stream speeds far below modern rates. Each generation kept backward compatibility expectations so older clients still associate, usually at reduced features. Exam stems pair generation names with amendments and ask which band or feature defines the era. Memorise the pairing chain cold: n is 4, ac is 5, ax is 6, be is 7. The E suffix of 6E marks 6 GHz operation with the ax feature set. Knowing that chain converts most standards questions into recognition tasks before any speed figure enters the discussion.

### Bands and channel widths

Generations differ visibly in spectrum. WiFi 4 (n) introduced wider channels and MIMO at 2.4 and 5 GHz. WiFi 5 (ac) centred on 5 GHz with channels up to 160 MHz wide and multi user MIMO for downlink. WiFi 6 (ax) refined efficiency in both main bands and added 6 GHz in the E variant, typically using 20, 40 and 80 MHz roomy channels in 6 GHz with optional 160 MHz. WiFi 7 (be) expands to 320 MHz channels where regulation allows, multi link operation across bands simultaneously, and richer modulation. Wider channels raise peak rates and also raise interference exposure, which is why enterprise designs often prefer narrower channels at capacity. Exam items ask which band a generation opened: ac gains were 5 GHz centric, 6E opened 6 GHz, be exploits wide channels and multi band links. Device reality matters too: 6 GHz needs WiFi 6E or 7 clients, a common tender trap when old laptops cannot use the new band.

### Features that define each era

Feature lists separate generations better than peak speed claims. 802.11n brought MIMO spatial streams and channel bonding. 802.11ac added mandatory 5 GHz focus, wider channels, 256-QAM and downlink multi user MIMO. 802.11ax introduced OFDMA, allowing one channel to serve many clients in slices, plus uplink multi user features and target wake time for battery life, aimed at dense environments. WiFi 7 (be) adds multi link operation, 4096-QAM under strong signal conditions, and wider 320 MHz channels, pushing latency and throughput in favourable spectrum. Rates quoted in marketing assume ideal conditions, widest channels, best modulation and many spatial streams, so real campus throughput sits far below headline figures. Exam stems respect that gap by asking feature ownership. OFDMA belongs to ax. 320 MHz channels and multi link operation belong to be. Downlink multi user MIMO debuted at scale with ac. Match feature to amendment and the generation follows.

### Choosing hardware by client reality

Refresh decisions start from the client fleet, not the catalogue. A building full of WiFi 5 laptops gains little from 6 GHz radios they cannot hear, though ax efficiency in 5 GHz still helps dense rooms. A tablet heavy venue gains from OFDMA scheduling under contention. A stadium or lecture hall gains from every efficiency feature combined. Backward compatibility keeps mixed fleets working while APs serve older clients at their limits. Band steering, roaming support and management platform fit also enter real tenders. For the exam, the transferable skill is definitional: name the amendment behind the generation, the band or channel advance associated, and the headline feature. A stem giving a feature, such as OFDMA or multi link operation, expects the matching amendment in return. A stem giving a mixed client list expects efficiency and compatibility reasoning rather than peak rate arithmetic, because shared radio time, not radio maxima, governs user experience in crowded cells.

## How it works in practice

The tender comparison is reduced to generation, band advance and headline feature. Price discussion comes after definitions settle.

```text
Tender generations decoded
 WiFi 4 = 802.11n : 2.4 and 5 GHz, MIMO, channel bonding
 WiFi 5 = 802.11ac: 5 GHz focus, up to 160 MHz,
                     high modulation, downlink MU-MIMO
 WiFi 6 = 802.11ax: OFDMA efficiency in 2.4 and 5 GHz,
                     target wake time, dense client handling
 WiFi 6E        : ax feature set extended into 6 GHz
 WiFi 7 = 802.11be: 320 MHz channels where allowed,
                     multi link operation, 4096-QAM at top rates
College fleet check: current laptops stop at WiFi 5,
 new tablets support WiFi 6, few clients yet support 6 GHz
Decision: ax APs for efficiency now, 6 GHz ready radios
 where the price gap is small, be where budget allows
```

The committee stops comparing headline gigabit figures, which no classroom will see, and starts comparing features against the actual fleet. OFDMA earns its place in dense lecture halls. The 6 GHz band is bought as future readiness only where cost is trivial, because few current clients can use it. Generation literacy turns a marketing tender into an engineering decision with dated assumptions.

### Comparison

| Generation | Amendment | Band advance | Headline feature |
| --- | --- | --- | --- |
| WiFi 4 | 802.11n | 2.4 and 5 GHz MIMO era | Spatial streams, bonding |
| WiFi 5 | 802.11ac | 5 GHz centred, wide channels | MU-MIMO downlink, 256-QAM |
| WiFi 6 | 802.11ax | Efficiency in 2.4 and 5 GHz | OFDMA, target wake time |
| WiFi 6E | 802.11ax in 6 GHz | New 6 GHz band | Clean spectrum, wide channels |
| WiFi 7 | 802.11be | 6 GHz wide channels | Multi link operation, 320 MHz |

Name to amendment to feature is the recall chain. Peak rates are marketing context, not design truth.

Keep the generation mapping separate from the sales name. 802.11ac is WiFi 5, 802.11ax is WiFi 6, and 802.11be is WiFi 7. The access point does not upgrade a client radio’s supported amendments. A WiFi 7 AP can still serve older compatible clients, but they use only features both sides support. In a crowded room, scheduling efficiency can matter more than a single client’s maximum rate. Compare measurements by device class and location, then check channel utilization and signal quality before widening channels. This evidence supports a capacity decision tied to the fleet instead of assuming every device benefits from the newest radio.

:::predict A WiFi 7 access point serves mostly WiFi 5 laptops and some WiFi 6 tablets. Tablets improve in a crowded hall, but the older laptops cannot use 6 GHz. What explains the difference?
Client capability and airtime efficiency explain it. WiFi 5 clients cannot use 6 GHz, while WiFi 6 clients can use ax features such as OFDMA in a dense cell.
:::

:::warning Common pitfalls
- Confusing WiFi 6E with a separate amendment instead of ax in 6 GHz.
- Buying 6 GHz hardware for a fleet with no 6 GHz clients.
- Quoting peak PHY rates as expected classroom throughput.
- Forgetting backward compatibility mixes old clients into new cells.
- Matching OFDMA to ac or multi link operation to ax.
:::

:::exam-lens Exam focus
- Map WiFi generations to 802.11 amendments.
- Name the band and channel advances per generation.
- Attribute OFDMA, MU-MIMO and multi link operation correctly.
- Judge hardware by the client fleet that must use it.
:::

## Summary

- n, ac, ax and be correspond to WiFi 4, 5, 6 and 7.
- 6E carries ax features into the 6 GHz band.
- Channel widths grew from bonding to 320 MHz.
- OFDMA defines ax efficiency for dense cells.
- Client capability limits usable generation features.
