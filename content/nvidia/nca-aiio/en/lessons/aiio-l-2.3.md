---
id: aiio-l-2.3
exam: nca-aiio
exam_version: "not stated on the page"
objective_ids: [aiio-2.3]
lang: en
title: "Power and cooling in the AI data center"
summary: "Explain rack power density, UPS and distribution, air and liquid cooling, thermal monitoring, and failure consequences for AI halls."
origin: ai-draft
sources:
  - url: https://www.nvidia.com/en-us/data-center/dgx-systems/
    title: "NVIDIA DGX Systems (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "inference", "power", "cooling"]
  - url: https://www.nvidia.com/en-us/data-center/gb200-nvl72/
    title: "NVIDIA GB200 NVL72 (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "inference", "cooling", "power"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A hall designed for general server racks refuses a new training row because the power strips and cooling capacity were sized for a different era. The facilities team must translate accelerator draw into rack density, cooling method, and monitoring points before the hardware order is placed. Your note must show the arithmetic and the failure mode each control protects against.
:::

## What you need to know

### Core ideas for this decision

**Rack power density**: AI racks draw far more power per rack than general purpose rows because accelerators concentrate compute in a small volume. Planning in average building load hides the local limit that actually trips first, so density per rack and per row is the planning unit. Plan power per rack and per row, not per building.

**Power distribution and protection**: Utility feed, UPS, switchgear, and rack PDUs must carry the accelerated load with headroom for peaks and for the loss of one feed. Training jobs that vanish mid run on a power event lose hours of work, so distribution design is job protection as well as safety. Design feeds for peaks and for single feed loss.

**Air cooling limits**: Forced air cooling suits moderate densities where airflow volume and aisle containment can carry the heat away. Beyond those densities the required air volume becomes impractical and hot spots form even when average temperatures look acceptable. Match the cooling method to rack density.

| Density band | Typical method | Watch point |
|---|---|---|
| Moderate racks | Contained air cooling | Hot spots at row ends |
| High racks | On demand air plus monitoring | Air volume limits |
| Very high racks | Direct liquid cooling | Leak detection and coolant care |

### How the pieces fit together

**Liquid cooling**: Direct liquid cooling routes coolant to cold plates on hot components and removes heat with far less air movement, enabling the densest racks. It adds manifolds, leak detection, and coolant maintenance to facilities work, so the method choice is an operations commitment. Treat liquid cooling as an operating system, not an accessory.

**Thermal monitoring and throttling**: Sensors track inlet, device, and coolant temperatures, and devices reduce clocks when limits approach, protecting hardware at the cost of throughput. A workload that slows without errors often needs a thermal explanation checked before software theories. Read temperature and clocks together under load.

## How it works in practice

The arithmetic is deliberately transparent: eight devices at an illustrative draw plus host and overhead gives the rack figure, and the row budget then yields a rack count. Replace the constants with vendor figures for the actual hardware during design.

```bash
python3 - <<'PY'
devices=8; watts_per_device=700; host_watts=800; other_watts=400
rack_watts=devices*watts_per_device+host_watts+other_watts
print('illustrative rack draw watts:', rack_watts)
print('racks on 100 kW row budget:', 100000//rack_watts)
PY
nvidia-smi --query-gpu=temperature.gpu,power.draw,clocks.sm --format=csv
```

The facilities error in the ticket was planning from building averages while the binding constraint sat at rack and row level. The calculation forces the conversation into kilowatts per rack, where cooling method and distribution choices become unavoidable. The device query adds the operational half: temperature, power draw, and clocks together show whether the installed system is protecting itself by slowing down. Procurement should therefore freeze the power and cooling design before the hardware arrival date, because retrofitting a hall around delivered racks is the expensive path.

:::warning Common pitfalls
- **Planning from building averages.** Rack and row density trip before totals do.
- **Sizing for idle draw.** Peaks under training load decide feed and cooling capacity.
- **Ignoring throttling signals.** Slow clocks with high temperature point at cooling, not code.
- **Adding liquid cooling without operations.** Coolant care and leak response become permanent duties.
- **Forgetting single feed loss.** Distribution must survive the failure it is meant to absorb.
:::

:::exam-lens Exam focus
A hall average can conceal a hot rack. Match inlet conditions and per-device telemetry to the location and time of the slowdown. Ask facilities to compare the loaded rack with its neighbours. A local airflow problem and an enforced power limit can both reduce clock rates, so check the recorded limiting condition and power draw before recommending a cooling change.
:::

## Case review: distinguish capacity from a device fault

During a two hour training window, the facilities dashboard shows the row at 68 percent of its electrical limit, but the job reports a 19 percent drop in completed steps per minute. The first competing explanation is that the software update changed kernel efficiency. The second is that one rack reaches a local thermal limit even while the row average looks safe. The ticket also records that inlet temperature is stable, GPU temperature rises across the run, and SM clocks fall at the same time that power draw approaches the configured cap. These readings support a local thermal or power constraint more strongly than a general code regression. A row average cannot dismiss a hot rack, and a temperature reading without a clock trend cannot establish throttling.

The administrator compares the same workload before and after the slowdown, on the same node count and software image. Device power and temperature are sampled with `nvidia-smi`; rack PDU readings and cooling telemetry are aligned to the same timestamps. If PDU draw remains within allocation while device temperature rises and clocks fall, inspect airflow, coolant delivery, and the affected rack before changing application settings. If clocks remain stable but the PDU reaches its protective limit, review peak sizing and feed design with facilities. If both remain normal, the software hypothesis deserves a controlled test. This ordering avoids turning a facilities incident into an unmeasured software change.

The practical resolution is a bounded change ticket: name the rack, record ambient and device readings, state the expected clock and temperature behaviour, and validate during representative load. A single cool idle reading is not proof because throttling appears under sustained demand. Do not infer a building expansion requirement from one node either. Compare the affected rack with a peer rack under equivalent work, then escalate only the measured difference. The case demonstrates why power, cooling, workload throughput, and clock behaviour need a common timeline before an owner is assigned.

:::predict A rack shows rising GPU temperature and falling clocks under training, while the hall average stays within its limit. What evidence should determine whether facilities or software owns the first investigation?
Compare timestamped device temperature, clocks, power draw, rack PDU load, and cooling telemetry against an equivalent peer rack under the same workload. The co-occurring temperature rise and clock reduction support a local thermal constraint; the hall average does not rule it out. Escalate to facilities first if the local readings diverge, then revisit software only if the physical evidence remains normal.
:::

## Summary

- Rack power density: Plan power per rack and per row, not per building.
- Power distribution and protection: Design feeds for peaks and for single feed loss.
- Air cooling limits: Match the cooling method to rack density.
- Liquid cooling: Treat liquid cooling as an operating system, not an accessory.
- Thermal monitoring and throttling: Read temperature and clocks together under load.
