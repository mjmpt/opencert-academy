---
id: cbr-l-4.6
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-4.6]
lang: en
title: "Extracting files from a TCP stream with Wireshark"
summary: "How to find and extract files transferred over a TCP stream in a PCAP with Wireshark: Follow TCP Stream, Export Objects for HTTP, SMB and other protocols, saving raw stream data, verifying the file with hashes, and handling the file safely."
origin: ai-draft
sources:
  - url: https://www.wireshark.org/docs/wsug_html_chunked/ChIOExportSection.html
    title: "Exporting data (Wireshark User's Guide)"
    checked: 2026-11-25
    expect: ["export"]
  - url: https://www.wireshark.org/docs/wsug_html_chunked/ChAdvFollowStreamSection.html
    title: "Following protocol streams (Wireshark User's Guide)"
    checked: 2026-11-25
    expect: ["follow"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An IDS alert reports that a workstation downloaded a Windows executable over plain HTTP from an unfamiliar domain. The SOC's packet capture system still has the traffic. The shift lead hands the analyst a PCAP file of the session and asks for three things: the file itself, its SHA-256 hash for searching across the EDR fleet, and a sandbox verdict. The analyst has Wireshark on an isolated analysis workstation.
:::

## What you need to know

### Why extract files

Files carried in network traffic, such as malware downloads, documents sent out, or tools transferred between hosts, are key evidence. Extracting them lets you hash them, submit them to a sandbox or antivirus engine, compare them with files on endpoints, and show exactly what was transferred. Extraction works when the traffic is **not encrypted**, or when you have decrypted it (for example, with TLS session keys from a lab or inspection device).

### How Wireshark sees a TCP stream

TCP splits application data into segments. Wireshark **reassembles** segments into the original byte stream and dissects application protocols on top (HTTP, SMB, FTP data, and others). Each TCP conversation gets a **stream index** (`tcp.stream`), which you can filter on, for example `tcp.stream eq 7`.

### Method 1: Export Objects

For supported protocols, **File > Export Objects** lists files Wireshark found in the capture, with the packet number, hostname, content type, size and file name. Supported protocols include **HTTP, SMB, TFTP, IMF (email messages), DICOM** and others depending on version. You select one or more objects and save them.

This is the easiest method: Wireshark handles HTTP chunked encoding and compression, and SMB file reads and writes, and writes out the reassembled file.

### Method 2: Follow TCP Stream and save raw data

For protocols Export Objects does not support, or to see the whole conversation:

1. Select a packet of the conversation and choose **Analyze > Follow > TCP Stream** (or right-click, Follow, TCP Stream).
2. Wireshark shows the conversation, with client data and server data in different colors, and applies a filter for that stream.
3. Choose to show only one direction (for example, server to client), set **Show data as** to **Raw**, and click **Save as** to write the bytes to a file.
4. The saved data includes protocol headers (for example the HTTP response headers). Remove everything before the file content, often by finding the file's magic bytes, such as `MZ` for Windows executables or `%PDF` for PDF documents, with a hex editor or command-line tools.

### Verifying the extracted file

- Check the **file type** by its magic bytes or with the `file` command, not by its name or extension.
- Compute **hashes** (SHA-256 at least) and record them.
- Compare the size with the Content-Length or the object list.
- Submit the hash to threat intelligence before uploading the file, and upload the file to a sandbox if policy allows.

### Safe handling

Treat extracted files as live malware. Work on an isolated analysis system, do not open them with normal applications, store them in password-protected archives (a common convention is the password "infected") when sharing, and record chain of custody for files that may become evidence.

### Hashing and sharing the file

After extraction, the analyst calculates a hash of the file so it can be identified without moving the file itself. SHA-256 is the usual choice. The hash goes into the ticket, is checked against threat intelligence and the organization's own detection tools, and can be blocked on endpoints. Sharing the hash instead of the file keeps malware off email and chat systems where someone might open it.

```text
$ sha256sum invoice_0412.doc
3f2a...e91c  invoice_0412.doc
```

### Limits of extraction

Extraction only works when the payload is visible. Files sent over HTTPS, SMB 3 with encryption or other encrypted channels appear as random bytes unless the traffic was decrypted, for example by a TLS inspection proxy or with session keys from an endpoint. A capture that started after the transfer began, or that dropped packets, gives an incomplete file whose hash will not match the original. Note these limits in the report so nobody treats a partial file as clean.

## How it works in practice

The analyst extracts the download.

```text
1. Open alert.pcap in Wireshark (analysis VM, network disabled)
2. Display filter:  http.request
   No.  Source        Destination     Info
   14   10.12.3.44    198.51.100.23   GET /dl/setup_update.exe HTTP/1.1  Host: files.sync-updates.example
3. File > Export Objects > HTTP
   Packet  Hostname                     Content Type                Size      Filename
   212     files.sync-updates.example   application/octet-stream    734,208   setup_update.exe
   -> Save as evidence/setup_update.exe
4. Verify
   $ file setup_update.exe
   setup_update.exe: PE32 executable (GUI) Intel 80386, for MS Windows
   $ sha256sum setup_update.exe
   9a4e0c...e71b  setup_update.exe
   $ ls -l setup_update.exe
   734208 bytes (matches HTTP Content-Length: 734208)
5. Cross-check by stream
   Right-click packet 14 > Follow > TCP Stream  (filter becomes tcp.stream eq 3)
   Server response begins: HTTP/1.1 200 OK ... Content-Type: application/octet-stream
   Data after headers starts with 4D 5A ("MZ")
```

### Using the result

The analyst searches the hash in threat intelligence (no match: possibly new), then submits the file to the sandbox, which reports a remote access trojan. The EDR search for the SHA-256 finds the file on two more workstations, which had downloaded it from the same URL before the IDS signature existed. The investigation now covers three hosts.

### When Export Objects shows nothing

Later, the analyst sees a file sent over a custom protocol on TCP 8081. Export Objects lists nothing, because Wireshark does not know the protocol. Following the TCP stream, the analyst finds the `MZ` header partway through the data, saves the raw server-to-client bytes, cuts everything before `MZ` with a hex editor, and hashes the result. The method is slower, but it works for any unencrypted protocol.

### Record the capture boundary
A second analyst exports the same object from a shorter capture and gets a different digest. Compare capture start and end times, missing segment indications and the object size before questioning the custody record. Preserve both exports with distinct evidence identifiers. The shorter file may simply lack the beginning of the transfer, even if its remaining bytes match the longer export.

:::predict Wireshark Export Objects lists a 734,208-byte HTTP executable, and the response Content-Length is also 734,208 bytes. What should the analyst do before using the file in the investigation?
Save it to the isolated analysis area, verify its file type and SHA-256, record the evidence handling, then use the hash for approved searches and submit the file only under policy.
:::

```oca-lab
{
  "id": "cbrops-l-4.6-case-branch",
  "type": "branch",
  "title": "Validate an extracted network file",
  "prompt": "Use the case evidence at each step. Choose the supported defensive administration action.",
  "start": "assess",
  "nodes": {
    "assess": {
      "prompt": "An approved capture contains a suspicious HTTP object. The examiner needs a file for the case. Which handling step is appropriate?",
      "choices": [
        {
          "label": "Open the executable on the analyst workstation to confirm what it does before hashing it.",
          "verdict": "avoid",
          "outcome": "The analyst workstation is exposed to untrusted content.",
          "explain": "Execution is unnecessary for documenting the captured file and can introduce additional changes."
        },
        {
          "label": "Export the listed HTTP object to the isolated evidence area, then verify its type, size, hash, and handling record.",
          "next": "confirm",
          "verdict": "best",
          "outcome": "The extracted object has a traceable origin.",
          "explain": "An isolated evidence area and recorded digest support later comparison without executing the object."
        }
      ]
    },
    "confirm": {
      "prompt": "The exported object is smaller than the transfer size recorded in the case. What should the examiner report?",
      "choices": [
        {
          "label": "Certify the export as complete because its digest is repeatable.",
          "verdict": "avoid",
          "outcome": "The report confuses reproducibility with completeness.",
          "explain": "A partial export can have the same digest on every repeat."
        },
        {
          "label": "Document the size difference, check capture completeness and retain the original capture.",
          "verdict": "best",
          "outcome": "The extracted file is marked as potentially incomplete.",
          "explain": "A digest identifies the bytes actually collected. It cannot supply bytes absent from the capture."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Trusting file names and extensions.** Check magic bytes and the `file` command output.
- **Saving both directions of a stream.** For a download, save only server-to-client data.
- **Leaving headers in the file.** Strip protocol headers before hashing a raw extraction.
- **Expecting extraction from encrypted traffic.** HTTPS content needs decryption keys first.
- **Handling malware carelessly.** Use an isolated system and safe storage.
:::

:::exam-lens Exam focus
- Use Wireshark's Export Objects to extract files from HTTP, SMB and similar protocols.
- Use Follow TCP Stream and raw save to extract data from other protocols.
- Verify extracted files with file type checks and hashes.
- Explain the limits of extraction with encrypted traffic.
:::

## Summary

- Wireshark reassembles TCP streams and dissects protocols such as HTTP and SMB.
- Export Objects lists and saves files for supported protocols in a few clicks.
- Follow TCP Stream with raw save works for any unencrypted protocol, with manual cleanup.
- Always verify file type and hash the extracted file.
- Handle extracted files as live malware on an isolated system.
