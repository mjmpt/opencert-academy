---
id: cissp-l-3.7
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-3.7]
lang: en
title: "Methods of cryptanalytic attacks"
summary: "Brute force, ciphertext and plaintext attacks, frequency analysis, implementation and side-channel attacks, fault injection, timing, MITM, pass the hash, Kerberos exploitation and ransomware."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/side_channel_attack
    title: "Side-channel attack (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["side-channel"]
  - url: https://csrc.nist.gov/glossary/term/replay_attack
    title: "Replay attack (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["replay"]
  - url: https://datatracker.ietf.org/doc/html/rfc4120
    title: "RFC 4120, The Kerberos Network Authentication Service (V5) (IETF)"
    checked: 2026-11-23
    expect: ["kerberos"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A security team at a mid-size company receives three reports in a week. A penetration tester recovered a plaintext password from timing differences in a login function. A researcher shows that two different documents can produce the same hash under a legacy signature scheme the company still accepts for contracts. A threat intelligence feed says criminals are collecting encrypted traffic today in the hope of decrypting it with quantum computers later. The architect has to explain how each attack works, which part of the cryptographic system it targets and what the company should change.
:::

## What you need to know

### Attack the system, not just the math

Cryptanalysis is the study of breaking cryptographic systems. In practice, attackers target the weakest part: the key handling, the implementation, the protocol, the human. Breaking a modern algorithm by pure math is rare. Knowing attack classes helps you spot weak designs.

### Attack models by attacker knowledge

| Model | The attacker has |
|---|---|
| Ciphertext-only | Only encrypted messages |
| Known plaintext | Some plaintext and its ciphertext |
| Chosen plaintext | Ability to get chosen plaintexts encrypted |
| Chosen ciphertext | Ability to get chosen ciphertexts decrypted |
| Related-key | Ciphertexts under keys that have a known relation |

Good ciphers resist all of these. Weak designs fall to the stronger models.

### Attacks on keys and algorithms

- **Brute force**: try all keys. Longer keys make it infeasible. A 128-bit key is beyond reach with classical computing.
- **Dictionary and rainbow table attacks**: against password hashes. Salts defeat precomputed tables, and slow hashes limit guessing rates.
- **Frequency analysis**: breaks simple substitution ciphers, a classic attack against old systems.
- **Birthday attack**: finds collisions in hash functions with far fewer attempts than brute force, about the square root of the space. This is why hash outputs must be long. Collisions in MD5 and SHA-1 are practical.
- **Meet-in-the-middle**: reduces the cost of double encryption, which is why double DES gave little gain and triple DES was used.
- **Differential and linear cryptanalysis**: study how differences or linear relations pass through a cipher. Modern ciphers are designed against them.
- **Factoring and discrete logarithm attacks**: threaten RSA and Diffie-Hellman if keys are short. Large quantum computers would make both easy.

### Attacks on implementations

- **Side-channel attacks** extract secrets from physical behavior: timing, power use, electromagnetic emissions, cache access patterns, sound. Defenses include constant-time code, blinding, shielding and noise.
- **Fault injection** causes errors, for example with voltage glitches, to reveal keys.
- **Weak random number generators** produce predictable keys or nonces.
- **Padding oracle** and similar attacks use error messages to decrypt data without the key. Use authenticated encryption and uniform errors.
- **Key reuse and nonce reuse** in stream or counter modes can reveal plaintext.

### Attacks on protocols and use

| Attack | Idea | Defense |
|---|---|---|
| Man-in-the-middle | Attacker relays and alters traffic between parties | Authentication of endpoints, certificates, mutual TLS |
| Replay | Attacker re-sends captured valid messages | Nonces, timestamps, sequence numbers, session tokens |
| Downgrade | Attacker forces weaker algorithm or protocol version | Disable weak versions, signed negotiation |
| Chosen-prefix collision | Constructs two messages with the same hash for forgery | Retire weak hashes |
| Birthday collision on small block sizes | Leaks data when too much is sent under one key | Rotate keys, use 128-bit block ciphers |
| Key exposure | Keys stolen from memory, storage or backups | HSMs, access control, memory protection |
| Social engineering | Tricks a person into revealing keys or passwords | Training, procedures |

Kerberos, for example, uses timestamps to limit replays of tickets, and requires clocks to be synchronized within a small window.

### Quantum threat and "harvest now, decrypt later"

An adversary can store encrypted traffic today and decrypt it when a capable quantum computer exists. Data with a long confidentiality life, such as health or state secrets, needs protection now through hybrid or post-quantum key establishment and through ensuring symmetric keys are 256 bits.

### Rainbow tables and passwords

A rainbow table trades storage for time to reverse unsalted hashes. Unique salts make each password need its own computation. Stretching algorithms such as PBKDF2, bcrypt, scrypt and Argon2 raise the cost per guess.

### Detecting and responding

Monitor for unusual certificate use, abnormal authentication failures and downgrade attempts. Maintain an inventory of cryptographic algorithms and key sizes (a cryptographic bill of materials) so retiring one is possible. Have a plan to rotate keys and migrate algorithms quickly.

## How it works in practice

### Addressing the three reports

| Report | Attack | Fix |
|---|---|---|
| Password recovered via timing | Side channel in comparison code | Use constant-time comparison, rate limit, store only salted slow hashes |
| Two documents with the same hash under legacy scheme | Collision attack on a weak hash | Stop accepting the legacy hash, re-sign with SHA-256 or stronger, review contracts signed under it |
| "Harvest now, decrypt later" | Future quantum decryption of recorded traffic | Prioritize long-life data, enable hybrid key exchange where available, plan migration to NIST post-quantum standards |

### Example of weak comparison

```
# Vulnerable: stops at first mismatch, response time leaks position
def check(secret, guess):
    for i in range(len(secret)):
        if secret[i] != guess[i]:
            return False
    return True

# Safer: compare in constant time using a library function
import hmac
def check(secret, guess):
    return hmac.compare_digest(secret, guess)
```

Constant-time comparison does not depend on where the first difference occurs, so timing reveals nothing about the position.

### Estimating a birthday bound

```
Hash output 128 bits  -> collisions expected after about 2^64 inputs
Hash output 256 bits  -> collisions expected after about 2^128 inputs
```

This is why 128-bit hashes are no longer acceptable for signatures, while 256-bit outputs keep a comfortable margin.

### Protocol hardening checklist

- Disable obsolete protocol versions and weak cipher suites.
- Require forward secrecy so that stolen long-term keys do not expose past sessions.
- Validate certificates and names strictly.
- Reject repeated messages with nonces or counters.
- Log negotiation failures and alert on downgrade patterns.

:::predict Evidence: a login comparison leaks timing differences, a legacy signature accepts a collision-prone hash, and sensitive traffic may need protection for years. What is the first defensible response?
First remove the variable-time login comparison with a vetted constant-time operation and retest the authentication path. Separately plan migration away from the collision-prone hash with dependency inventory and a tested compatibility window. Classify long-lived sensitive traffic and track the approved post-quantum migration; none of those steps substitutes for correcting the immediate implementation leak.
:::
```oca-lab
{
  "id": "cissp-3-7-crypto-review-v1",
  "type": "branch",
  "title": "Triage cryptographic findings",
  "start": "timing",
  "nodes": {
    "timing": {
      "prompt": "A review finds login response time varies when a submitted secret matches more characters. What should the team change?",
      "choices": [
        {
          "label": "Increase the password length requirement only.",
          "verdict": "avoid",
          "outcome": "The response-time signal remains in the code.",
          "explain": "A stronger user password does not correct a variable-time comparison."
        },
        {
          "label": "Use a vetted constant-time comparison and retest the login path.",
          "verdict": "best",
          "outcome": "The secret comparison no longer exposes match progress through timing.",
          "explain": "The finding concerns implementation behavior, so address the comparison and validate its use.",
          "next": "legacy"
        }
      ]
    },
    "legacy": {
      "prompt": "A contract service still accepts signatures made with a collision-prone legacy hash. What is the sound migration action?",
      "choices": [
        {
          "label": "Keep accepting the legacy hash without an end date.",
          "verdict": "avoid",
          "outcome": "The known weakness remains an accepted trust path.",
          "explain": "Compatibility needs a controlled deadline and risk owner."
        },
        {
          "label": "Inventory dependencies and move verification to an approved stronger hash with a tested cutover.",
          "verdict": "best",
          "outcome": "The service retires the weak option while preserving a managed transition.",
          "explain": "A staged compatibility plan limits disruption and removes the weak acceptance path."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Focusing on algorithm strength while ignoring key handling.** Keys are the usual target.
- **Believing proprietary algorithms are safer.** Secrecy of design is not protection.
- **Detailed error messages.** They give attackers oracles.
- **Accepting legacy algorithms for compatibility.** Downgrade attacks exploit them.
- **No algorithm inventory.** You cannot retire what you cannot find.
- **Ignoring physical access.** Side channels need proximity or shared hardware.
:::

:::exam-lens Exam focus
- Name the attack from its description: birthday, meet-in-the-middle, replay, man-in-the-middle, side channel, downgrade.
- Choose the defense that fits, such as nonces for replay, long hashes for collisions, mutual authentication for man-in-the-middle.
- Know the attack models: ciphertext-only, known plaintext, chosen plaintext, chosen ciphertext.
- Understand salting and key stretching against dictionary and rainbow attacks.
- Recognize the quantum risk and the harvest now, decrypt later concern.
:::

## Summary

- Attackers go after keys, implementations, protocols and people before the math.
- Brute force depends on key length. Birthday attacks depend on hash length.
- Side channels leak secrets through timing, power and similar signals.
- Replay, man-in-the-middle and downgrade attacks need protocol-level defenses.
- Salting and slow hashing defeat precomputed and fast guessing attacks.
- Keep an inventory of algorithms and a plan to migrate when one weakens.
