---
id: aplus-l-2-2.8
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-2.8]
lang: en
title: "Data destruction and disposal methods"
summary: "How to choose between deleting, wiping, cryptographic erase, degaussing and physical destruction for drives and devices, how NIST SP 800-88 sanitization levels apply, and why certificates of destruction and chain of custody matter."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/88/r1/final
    title: "NIST SP 800-88 Rev. 1 Guidelines for Media Sanitization"
    checked: 2026-11-24
    expect: ["sanitization"]
  - url: https://environment.ec.europa.eu/topics/waste-and-recycling/waste-electrical-and-electronic-equipment-weee_en
    title: "Waste from electrical and electronic equipment (European Commission)"
    checked: 2026-11-24
    expect: ["weee"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/format
    title: "format (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["format"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A clinic is replacing 30 PCs, 4 laptops, a NAS with eight drives, two multifunction printers coming off lease and a box of old USB sticks. Some PCs will be donated to a school, the leased printers go back to the leasing company, and the rest go to recycling. All of them may hold patient data. The practice manager asks: "Is it enough to format them?" It is not, and the right method depends on what happens to each device next.

## What you need to know

### Why deleting and formatting are not enough

**Deleting** a file removes its entry from the file system; the data stays on the disk until overwritten. A **quick format** creates a new empty file system but leaves most data in place. Recovery tools can bring both back. A **standard (full) format** in current Windows writes zeros to the volume, which is better, but does not cover areas outside the volume or the spare areas of SSDs.

### Sanitization categories (NIST SP 800-88)

- **Clear**: overwrite user-addressable storage with logical techniques (for example a full overwrite). Protects against simple recovery tools. Suitable when media stays inside the organization.
- **Purge**: makes recovery infeasible even with laboratory techniques. Methods include the drive's built-in **secure erase** commands, **cryptographic erase** (destroying the encryption key of a self-encrypting or BitLocker-protected drive), and **degaussing** for magnetic media.
- **Destroy**: physical destruction (shredding, disintegrating, pulverizing, incinerating) so the media cannot be used again.

### Methods by media type

| Media | Reuse inside org | Leaves the organization | End of life |
|---|---|---|---|
| HDD | Overwrite (clear) | Secure erase or degauss (purge) | Shred, drill, degauss and destroy |
| SSD / NVMe | Secure erase or crypto erase | Vendor secure erase, crypto erase | Shred to small particle size |
| USB sticks, SD cards | Overwrite (less reliable) | Destroy | Shred |
| Phones and tablets | Factory reset with encryption on | Factory reset (crypto erase) | Destroy if very sensitive |
| Printers and MFPs | Vendor data overwrite feature | Vendor secure wipe, or remove drive | Destroy internal drive |
| Optical discs | Not reusable | Shred | Shred |

**Degaussing** uses a strong magnetic field to erase magnetic media; it usually also destroys the HDD's ability to work. Degaussing does **not** work on SSDs or flash memory.

**Drilling** holes through HDD platters is a common field method but leaves parts of platters intact; for high sensitivity, use shredding.

### Overwrite tools and settings

- **Windows**: `format X: /fs:NTFS /p:1` writes zeros once to every sector of the volume; `cipher /w:X:\` overwrites free space. Drive vendors provide secure erase utilities, and many firmware setups include a secure erase option.
- **BitLocker** makes crypto erase simple: delete the volume and its keys, then reformat.
- **Linux**: `blkdiscard` for SSDs and `shred` for files (less reliable on SSDs and journaling file systems).

### Outsourcing and documentation

Disposal vendors offer pickup, on-site shredding and recycling. Keep:

- An **asset list** of every device and drive serial number.
- **Chain of custody** records from collection to destruction.
- A **certificate of destruction** or sanitization from the vendor listing serial numbers, method and date.
- Recycling in line with electrical waste rules (such as the EU WEEE directive).

### Data destruction policy essentials

A short policy removes guesswork. It should state which data classifications require which sanitization level, who may approve disposal, which vendors are approved, what records must be kept and for how long, and how devices are stored while they wait for disposal (in a locked cage or cabinet, not an open storeroom). It should also cover devices returned under warranty or lease, since those leave the organization's control. Review the policy when new device types appear, such as phones with eSIMs or printers with large internal storage, and train technicians on it once a year.

### Verifying the result

After a wipe, verify it. Many secure erase tools produce a report; keep it with the asset record. For overwrites, spot-check by trying to read the drive with a recovery tool, which should find nothing. For outsourced destruction, compare the vendor's certificate with your asset list before closing the disposal ticket, and follow up on any serial number that is missing.

## How it works in practice

Plan for the clinic:

```text
30 PCs (BitLocker on):
  - 10 donated to school: vendor secure erase (purge), reinstall clean OS, record serials
  - 20 recycled: remove drives, shred via certified vendor; certificate of destruction
4 laptops (NVMe, BitLocker): reissue internally -> crypto erase + reinstall image
NAS with 8 HDDs: drives shredded on site; vendor certificate lists all 8 serials
2 leased MFPs: run vendor "secure data erase" from the admin menu before pickup;
  confirm with the leasing company; record in the ticket
USB sticks: shred
All: update asset register (status "disposed", date, method, certificate number)
```

On a PC to be donated, after secure erase:

```text
C:\> diskpart
DISKPART> list disk
DISKPART> select disk 0
DISKPART> clean all      (writes zeros to every sector; very slow on large drives)
```

`clean all` is a clear-level overwrite. Prefer the drive's secure erase for SSDs.

### Choosing based on risk

Ask two questions: how sensitive is the data, and where will the device go? Patient records leaving the organization need purge or destroy. A laptop moving from one employee to another in the same team may only need a clear and reimage. Write these rules in a short data destruction policy so technicians do not decide case by case.

Keep certificates and the asset list together for the period the policy sets.

## Common pitfalls

- **Quick formatting and donating.** Data is easily recovered.
- **Degaussing SSDs.** It does nothing to flash memory.
- **Forgetting printers, phones and network devices.** They store data too.
- **No serial-level records.** A certificate without serial numbers proves little.
- **Throwing devices in general waste.** Follow electrical waste and battery rules.

## Exam focus

- Choose between clear, purge and destroy for a scenario.
- Know physical destruction methods: shredding, drilling, degaussing, incineration.
- Know overwrite, secure erase and crypto erase, and which work on HDDs and SSDs.
- Explain certificates of destruction, chain of custody and outsourcing.

## Summary

- Delete and quick format leave data recoverable.
- Clear for internal reuse; purge for media leaving; destroy at end of life.
- Degaussing works only on magnetic media.
- Crypto erase is fast and effective on encrypted drives.
- Keep serial-level records and certificates of destruction.
