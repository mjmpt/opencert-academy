---
id: aplus-l-1-5.6
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-5.6]
lang: en
title: "Troubleshooting printers: quality, jams, connectivity and queues"
summary: "How to solve common printer problems: streaks, faded or ghosted prints, toner not fusing, paper jams, multiple pages feeding, garbled output, offline printers and stuck print queues."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows-hardware/drivers/print/
    title: "Printing (Windows drivers, Microsoft Learn)"
    checked: 2026-11-24
    expect: ["print"]
  - url: https://learn.microsoft.com/en-us/universal-print/fundamentals/universal-print-whatis
    title: "What is Universal Print (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["universal print"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ping
    title: "ping (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["ping"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A busy law office reports printer trouble all morning. Contracts from the laser printer have vertical black lines and toner that smudges when touched. A paralegal's documents print as pages of random symbols. Another user's print jobs sit in the queue with "Error: Printing" and block everyone else's. And the second-floor printer shows "Offline" on every PC even though its display looks normal. Each symptom points to a different part of the printer or the print path.
:::

## What you need to know

### Print quality symptoms (laser)

| Symptom | Likely cause |
|---|---|
| Vertical lines or streaks | Scratched drum, dirty or damaged wiper blade, dirty charge roller |
| Repeating marks at regular intervals | Damaged roller or drum; the distance between marks matches the roller's circumference |
| Faded prints | Low toner, toner density setting, economy mode |
| Ghost images (faint copy of earlier image) | Drum or cleaning problem, fuser issue |
| Toner smears or rubs off | Fuser not reaching temperature or failing |
| Speckles | Toner leak, dirty paper path |
| Blank pages | Empty or sealed toner (tape not removed), transfer failure |
| Creased or wrinkled paper | Fuser, damp paper, wrong paper type |

For inkjets, streaks and missing colors usually mean clogged nozzles: run cleaning and alignment. For thermal printers, faded or blank labels mean the wrong media, the media loaded upside down, or a dirty head.

### Paper handling

- **Jams**: wrong paper type, damp or curled paper, overfilled trays, worn pickup rollers, or torn pieces left from an earlier jam.
- **Multiple pages feeding**: worn separation pad, paper not fanned, paper too thin.
- **Paper not feeding**: worn pickup rollers, tray not seated, size mismatch between tray setting and paper.

### Garbled output

Pages of random characters almost always mean the **wrong driver** or a corrupted job. The printer receives data in a language it does not understand, for example PostScript sent to a PCL-only printer. Install the correct driver, clear the queue and print again.

### Connectivity and "offline"

A printer shown as "Offline" may have:

- Changed IP address (no DHCP reservation).
- Network or Wi-Fi disconnected.
- SNMP status checking that fails, making Windows mark it offline even though it can print.
- Sleep mode that does not wake on network traffic.

Check the printer's IP on its display, ping it, and compare with the port configured in Windows.

### Print queues and the spooler

On Windows, the **Print Spooler** service holds jobs in the queue. A corrupted job can block all later jobs. Fix by cancelling the job; if it will not cancel, stop the spooler, clear the spool folder, and start it again.

### Network printers and security settings

Some printer problems come from security changes rather than faults. When a firewall rule, VLAN change or new switch configuration blocks the ports a printer uses (TCP 9100 for raw printing, IPP on TCP 631, SMB on 445 for shared printers, SNMP on UDP 161 for status), the printer shows as offline or jobs stall. When the print server's certificate or the printer's TLS settings change, clients that print over IPPS may fail with security errors. Check recent changes in the change log before replacing parts. Driver installation is also restricted on modern Windows: standard users may not be able to install a printer driver from a share without an administrator, which shows up as a prompt for admin credentials when they add a printer. Deploy printers and drivers through group policy, MDM or the cloud print service to avoid this.

### Using the printer's logs

Business printers keep an event log on their web page with jam locations, error codes and consumable changes. Reading it before you open any doors often tells you which roller or tray is failing, how often the problem happens and whether it started after a supply change.

## How it works in practice

**Vertical lines and smudging on the laser printer.** Print the printer's own configuration page from its menu. The same lines appear, so the fault is in the printer, not the PC. Smudging means the fuser is not fusing. The maintenance page shows the fuser at end of life: install the maintenance kit (fuser and rollers) and a new toner cartridge with drum, then reset the counter.

**Random symbols.**

```text
PS> Get-Printer -Name "Paralegal-Laser" | Select DriverName, PortName
DriverName: Generic PostScript   PortName: 10.0.3.44
```

The printer supports only PCL. Change the driver to the vendor's PCL universal driver and print a test page.

**Stuck queue.**

```text
PS> Get-PrintJob -PrinterName "Floor1-MFP"
PS> Stop-Service Spooler
PS> Remove-Item C:\Windows\System32\spool\PRINTERS\* -Force
PS> Start-Service Spooler
```

Then resend the user's job. On a print server, do this out of hours or warn users, because it clears all queued jobs on that server.

**Second-floor printer offline.**

```text
- Printer display shows 10.0.3.61; PCs use port 10.0.3.25
- Printer had no DHCP reservation and changed address after a power cut
- Create reservation for 10.0.3.25 (or update the port), restart printer, test
```

### Narrowing down: printer, path or PC

A useful habit is to split the print path into three parts and test each one. Print a **configuration or test page from the printer's own menu**: if it is wrong, the printer hardware or consumables are at fault. If it is right, print a **test page from Windows** (printer properties): if that fails, look at the driver, port and network. If the Windows test page works but one application fails, the problem is in the application or document. This sequence avoids replacing toner to fix a driver problem, or reinstalling drivers to fix a worn fuser. Record the result of each test in the ticket.

### Diagnose the whole print path

Separate the printer engine, connection, driver and application. Start with the printer's own configuration page. If it has the same lines or smears, focus on consumables and the print mechanism. If it is clean, send a Windows test page. A failed Windows test page points toward the driver, port or network path. If it prints correctly but one document is garbled, compare another application before changing shared settings.

Use the printer's event log and displayed address as evidence. A reachable IP address does not prove that the configured Windows port targets the same address, and a successful ping does not prove that the print service accepts a job. Compare the printer display with the configured port and submit a test page. A single affected client points toward its queue, driver or application.

:::predict The printer's internal configuration page is clean, and a Windows test page prints correctly. Only one user's PDF produces random symbols. Which part of the path should you investigate first?
Investigate that user's document or application path and compare it with another simple document. The clean internal page argues against the print engine, and the successful Windows test page shows that a basic driver and connection path can work. Check the selected driver and document behavior for this user before changing settings for everyone.
:::

For an offline printer, compare its current address with the configured client or server port. If the address changed after a power event, correct the port or arrange a reservation. Test printing from an affected workstation and record the final address and port.

:::warning Common pitfalls
- **Treating a successful ping as a successful print test.** Submit a test page from an affected client.
- **Replacing toner for every quality problem.** Many are drum, fuser or roller faults.
- **Clearing the spooler folder on a print server during business hours** without warning users.
- **Reinstalling drivers when the printer's own test page shows the defect.** That is a hardware issue.
- **Ignoring IP address changes.** Use DHCP reservations for printers.
- **Forgetting to remove the shipping seal** from a new toner cartridge, which causes blank pages.
:::

:::exam-lens Exam focus
- Diagnose laser, inkjet and thermal print quality problems from symptoms.
- Fix paper jams, multiple feeds and paper not feeding.
- Identify garbled output as a driver problem.
- Resolve offline printers and stuck queues, including restarting the print spooler.
:::

## Summary

- Print the printer's own test page to separate hardware from software faults.
- Lines and streaks: drum or blade; smudging: fuser.
- Garbled pages: wrong driver.
- Offline printers: check IP, network and reservations.
- Stuck queues: cancel the job or restart the spooler and clear the spool folder.
