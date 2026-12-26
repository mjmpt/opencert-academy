---
id: acnt-l-1.4
exam: hpe3-u01
exam_version: "Exam Preparation Guide Revision 6 (date shown as 'January 0001' in the PDF footer, to confirm)"
objective_ids: [u01-1.4]
lang: en
title: "Numbering systems and conversions"
summary: "Binary weights 128 down to 1 build every octet. Slash prefixes count one bits in the mask. Subnet step sizes are powers of two derived from the interesting octet. Hex packs four bits per digit, two digits per octet. Write the bit row, operate, then read the answer back."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc1918.txt
    title: "RFC 1918, Address Allocation for Private Internets (IETF)"
    checked: 2026-12-09
    expect: ["Address Allocation for Private Internets"]
  - url: https://www.rfc-editor.org/rfc/rfc791.txt
    title: "RFC 791, Internet Protocol (IETF)"
    checked: 2026-12-09
    expect: ["Internet Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A trainee technician is handed a subnet plan written in mixed formats: one document shows a mask as 255.255.255.0, another shows the same mask in binary, and a vendor sheet lists a port number in hexadecimal. The trainee is told to verify all three by hand before configuring anything, because one wrong bit turns a usable address into a network address. The task is pure numbering work, and it must be right before a single cable is tested.
:::

## What you need to know

### Binary: bits and weights

Binary uses two symbols, 0 and 1, and each position carries a weight that doubles: 1, 2, 4, 8, 16, 32, 64 and 128. An octet is eight bits, so its range runs from 00000000 to 11111111, which is decimal 0 to 255. Converting to decimal means adding the weights of the 1 bits. The pattern 11000000 adds 128 and 64 to give 192. Converting from decimal means subtracting the largest weights that fit. Networks use binary because masks and addresses are bit patterns first and numbers second. A mask of 255.255.255.0 is really a row of 24 ones followed by 8 zeros. A subnet boundary is any place where a one meets a zero when you scan left to right. Practise until octet conversions are instant: 128 plus 64 is 192, plus 32 is 224, plus 16 is 240, plus 8 is 248, then 252, 254 and 255. Those eight values cover most subnet masks you will meet, and each one is a row of ones followed by zeros.

### Decimal and dotted notation

Decimal is the base 10 system humans use for IP addresses, written as four octets separated by dots. Each octet is decimal 0 to 255 because eight bits cannot hold more. The exam expects fluent reading of dotted decimal in both directions: seeing 255.255.255.128 as 25 ones and 7 zeros, and seeing a binary mask written out as a slash prefix such as /25. Subnetting questions are conversion questions in disguise. Given 192.168.10.0 with a /26 mask, you must know 26 ones means the last octet steps by 64, giving networks at 0, 64, 128 and 192. Given an address and mask, you must AND them bit by bit to find the network. Decimal fluency also covers port numbers, which run 0 to 65535 in sixteen bits, and private ranges such as 192.168.0.0 to 192.168.255.255. When a stem mixes formats, convert everything to binary octets first, solve, then convert back. Guessing in decimal is where off by one subnet errors are born.

### Hexadecimal: two digits per octet

Hexadecimal uses sixteen symbols, 0 to 9 then A to F, where A is 10 and F is 15. One hexadecimal digit holds four bits, called a nibble, so one octet is exactly two hexadecimal digits. This compactness is why MAC addresses are written in hex: six octets, twelve hex digits, often grouped with colons or dashes. Converting means splitting the octet into high nibble and low nibble. Decimal 174 is 10101110 in binary, which splits as 1010 and 1110, giving A and E, so 174 is AE in hex. Working backward, C0 is 1100 0000, which is 192. Hex skills matter for MAC addresses, for reading the memory style notation in some logs, and for spotting patterns such as EUI-64 interface identifiers derived from MAC addresses in IPv6. The exam rarely asks for long hex arithmetic, but it does ask whether you can read a MAC address as six octets and convert a single octet between bases. Master the nibble table for 0 to 15 and conversions become mechanical.

### A reliable conversion method

Use the same steps every time so pressure cannot scramble the order. Step one: write the value as bits, eight per octet, using weights 128 down to 1. Step two: perform the operation, whether that is adding weights, subtracting to fit a decimal value, or ANDing address with mask. Step three: read the result back in the format the question wants. For decimal to binary, subtract weights greedily from 128 downward and mark 1 where the subtraction fits. For binary to decimal, add the weights of the 1 bits. For hex, group bits in fours from the right and translate each nibble. Check plausibility at the end: an octet above 255 means an arithmetic slip, a mask with zeros before ones is invalid, and a subnet step size must be a power of two. Write the steps on paper in the exam if scratch space allows. Fundamentals questions reward method over speed, and a written bit row is far harder to misread than a mental one.

## How it works in practice

The trainee verifies the three documents with the weight method. The working below mirrors the steps used in the exam hall.

```text
Verify mask 255.255.255.0
  255 = 128+64+32+16+8+4+2+1 -> bits 11111111
  three octets of 255 plus one octet of 0 -> /24

Verify subnet step for /26 on 192.168.10.0
  last octet mask 192 = 11000000
  step = 256 - 192 = 64
  networks: .0  .64  .128  .192

Verify hex octet C0 (first MAC octet example)
  C = 12 -> 1100, 0 = 0 -> 0000
  11000000 -> 128+64 = 192

Port check: values run 0 to 65535 (16 bits, two octets)
```

All three documents agree after conversion, so configuration can proceed. The mask check confirms /24. The step calculation confirms four /26 networks inside the plan. The hex check confirms the MAC vendor prefix reading. Notice that no step needed advanced maths, only the weight table and the step formula 256 minus the interesting octet. That is the whole skill the objective tests, applied calmly and in writing.

### Comparison

| System | Base | Digits | Where it appears |
| --- | --- | --- | --- |
| Binary | 2 | 0 and 1, eight bits per octet | Masks, slash prefixes, bit operations |
| Decimal | 10 | 0 to 9, octet range 0 to 255 | IPv4 addresses and port numbers |
| Hexadecimal | 16 | 0 to 9 then A to F, two digits per octet | MAC addresses and compact notation |
| Slash notation | Count of one bits | Example /24 means 24 ones | CIDR masks in documents and configs |

Convert to binary whenever a mask or boundary is involved. Decimal and hex are reading formats; binary is the working format.

:::warning Common pitfalls
- Reading 255.255.255.0 as four unrelated numbers instead of 24 one bits plus 8 zero bits.
- Computing a subnet step from the wrong octet when the mask crosses an octet boundary.
- Treating hex letters as variables instead of values 10 to 15.
- Accepting an octet above 255 or a mask with a zero bit before a one bit.
- Doing conversions mentally under time pressure instead of writing the bit row.
:::

:::exam-lens Exam focus
- Convert decimal octets to binary and back using bit weights.
- Translate masks between dotted decimal and slash prefix forms.
- Read MAC addresses in hex and convert single octets between bases.
- Compute subnet step size as 256 minus the interesting mask octet.
:::

```oca-lab
{
  "type": "branch",
  "id": "hpe3u01-14-subnet-boundary-branch",
  "title": "Validate a subnet allocation",
  "prompt": "Use binary block size and host evidence to resolve the address assignment.",
  "start": "mask",
  "nodes": {
    "mask": {
      "prompt": "A ticket requests 172.16.4.130/25. The current subnet record says 172.16.4.0/25. Is the requested address in that recorded subnet?",
      "choices": [
        {
          "label": "Yes, because the first three octets match and the requested host ends in 130.",
          "verdict": "avoid",
          "outcome": "The prefix boundary is skipped",
          "explain": "A /25 divides the last octet into blocks 0 to 127 and 128 to 255. Matching the first three octets is insufficient; .130 belongs to the second block."
        },
        {
          "label": "No. The address belongs to 172.16.4.128/25, so check the allocation record before assigning it.",
          "verdict": "best",
          "next": "capacity",
          "outcome": "The address is matched to its actual block",
          "explain": "The /25 block size is 128. Since 130 falls in the 128 to 255 block, the network address is 172.16.4.128 and the original record does not cover it."
        }
      ]
    },
    "capacity": {
      "prompt": "The corrected 172.16.4.128/25 block has 126 usable IPv4 host addresses. The inventory shows 124 assigned hosts and the request needs three. What should the administrator do?",
      "choices": [
        {
          "label": "Assign all three immediately because the subnet contains 128 total addresses.",
          "verdict": "avoid",
          "outcome": "Network and broadcast addresses are counted as hosts",
          "explain": "The 128 addresses include the subnet identifier and directed broadcast address, leaving 126 usable host addresses. With 124 already assigned, only two remain."
        },
        {
          "label": "Do not allocate all three in this block. Reserve the two remaining usable addresses and request an approved larger or separate subnet for the third host.",
          "verdict": "best",
          "outcome": "Capacity is respected and the plan remains traceable",
          "explain": "The usable range is .129 through .254, which provides 126 addresses. After 124 assignments, three new hosts exceed the remaining capacity by one."
        }
      ]
    }
  }
}
```

:::predict A technician must verify that 172.16.4.128 belongs to the correct /25 subnet. What is the subnet boundary and usable host range?
A /25 has a 128-address block in the last octet. The subnet is 172.16.4.128, the broadcast is 172.16.4.255, and usable hosts are 172.16.4.129 through 172.16.4.254.
:::

## Summary

- Binary weights 128 down to 1 build every octet.
- Slash prefixes count one bits in the mask.
- Subnet step sizes are powers of two derived from the interesting octet.
- Hex packs four bits per digit, two digits per octet.
- Write the bit row, operate, then read the answer back.
