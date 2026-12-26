---
id: aplus-l-2-2.4
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-2.4]
lang: de
title: "Social Engineering, Bedrohungen und Schwachstellen"
summary: "Wie Phishing, Vishing, Smishing, Whaling, Identitätsmissbrauch, Tailgating, Shoulder Surfing und Dumpster Diving funktionieren, welche technischen Bedrohungen (DoS, On-Path, Brute Force, SQL Injection, XSS, Zero-Day, Supply Chain) ein Techniker erkennen muss und wie Schwachstellen wie ungepatchte oder abgekündigte Systeme Risiken schaffen."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/social_engineering
    title: "Social engineering (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["social engineering"]
  - url: https://www.cisa.gov/secure-our-world/recognize-and-report-phishing
    title: "Recognize and report phishing (CISA)"
    checked: 2026-11-24
    expect: ["phishing"]
  - url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
    title: "NIST SP 800-61 Rev. 3 Incident Response Recommendations"
    checked: 2026-11-24
    expect: ["incident response"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Eine Mitarbeiterin in der Buchhaltung erhält einen Anruf von jemandem, der sich als Helpdesk ausgibt: „Wir sehen Malware auf Ihrem PC, bitte lesen Sie mir den Code aus Ihrer Authenticator-App vor, damit wir ihn bereinigen können.“ Zuvor hatte der Finanzvorstand eine E-Mail erhalten, die scheinbar vom Geschäftsführer stammte und um eine dringende Überweisung an einen neuen Lieferanten bat. Die Mitarbeiterin zögert und ruft den echten Helpdesk an. Ihre Aufgabe ist es zu erklären, um welche Angriffe es sich handelt, wie man sie erkennt und was der Helpdesk als Nächstes tut.
:::

## Was Sie wissen müssen

### Angriffe durch Social Engineering

Social Engineering manipuliert Menschen statt Systeme. Angreifer nutzen Zeitdruck, Autorität, Angst, Neugier und Hilfsbereitschaft.

| Angriff | Funktionsweise |
|---|---|
| Phishing | Betrügerische E-Mails, die Benutzer zum Klicken auf Links, Öffnen von Anhängen oder Eingeben von Zugangsdaten verleiten |
| Spear Phishing | Phishing gegen eine bestimmte Person unter Nutzung persönlicher Details |
| Whaling | Spear Phishing gegen Führungskräfte |
| Vishing | Sprach-Phishing per Telefonanruf |
| Smishing | Phishing per SMS oder Messaging-Apps |
| QR-Code-Phishing | Bösartige QR-Codes auf Plakaten, in E-Mails oder an Parkautomaten |
| Business Email Compromise (BEC) | Vortäuschen von Führungskräften oder Lieferanten zur Umleitung von Zahlungen |
| Impersonation (Identitätsmissbrauch) | Sich als IT, Dienstleister, Kurier oder Führungskraft ausgeben |
| Pretexting | Eine glaubwürdige Geschichte konstruieren, um Informationen zu erlangen |
| Tailgating / Piggybacking | Jemandem durch eine gesicherte Tür folgen |
| Shoulder Surfing | Jemandem beim Eingeben eines Passworts oder einer PIN über die Schulter schauen |
| Dumpster Diving | Abfall nach Dokumenten und Geräten durchsuchen |
| Evil Twin | Gefälschter WLAN-Access-Point, der den Namen eines echten Netzes kopiert |

### Technische Bedrohungen

- **Denial of Service (DoS)** und **Distributed DoS (DDoS)**: überlasten einen Dienst, sodass legitime Benutzer ihn nicht mehr erreichen können.
- **On-Path-Angriff** (früher Man-in-the-Middle): Abfangen von Datenverkehr zwischen zwei Parteien, zum Beispiel in einem fremden WLAN.
- **Brute-Force-** und **Wörterbuchangriffe**: Erraten von Passwörtern; **Password Spraying** probiert gängige Passwörter über viele Konten hinweg aus.
- **Credential Stuffing**: Wiederverwendung von Passwörtern, die auf anderen Websites geleakt wurden.
- **SQL Injection**: bösartige Eingaben, die eine Datenbankabfrage verändern.
- **Cross-Site Scripting (XSS)**: Einschleusen von Skripten in Webseiten, die andere Benutzer ansehen.
- **Zero-Day**: ein Angriff auf eine Schwachstelle, für die es noch keinen Patch gibt.
- **Supply-Chain-Angriff**: Kompromittierung der Software oder eines Updates eines Herstellers, um dessen Kunden zu erreichen.
- **Insider-Bedrohung**: ein aktueller oder ehemaliger Mitarbeiter, der Zugriffe missbraucht.
- **Spoofing**: Fälschen einer E-Mail-Adresse, Anruferkennung, IP- oder MAC-Adresse.

### Schwachstellen

- **Ungepatchte Systeme** und **End-of-Life-Betriebssysteme (EOL)** ohne Sicherheitsupdates.
- **Nicht konforme Systeme**, die gegen Richtlinien verstoßen (keine Verschlüsselung, deaktivierter Virenschutz).
- **Ungeschützte Systeme**: fehlender Virenschutz oder fehlende Firewall.
- **BYOD-Geräte** außerhalb der zentralen Verwaltung.
- **Standard- oder schwache Passwörter**, **offene Ports und Dienste**, **Fehlkonfigurationen**.

### Physische und Insider-Bedrohungen

Nicht jede Bedrohung kommt über den Posteingang. Verlorene oder gestohlene Laptops, angemeldet zurückgelassene Bildschirme in gemeinsam genutzten Räumen, auf Druckern vergessene Dokumente und auf dem Parkplatz gefundene USB-Sticks sind weitere Wege, über die Daten eine Organisation verlassen. Ein **USB-Drop-Angriff** platziert infizierte Datenträger dort, wo Mitarbeitende sie aus Neugier finden und einstecken; die Regel ist einfach: Niemals unbekannte Datenträger anschließen, sondern bei der IT abgeben. **Insider-Bedrohungen** umfassen neben böswilligen auch nachlässige Mitarbeitende: Wer Mandantendateien an sein privates Postfach sendet, um zu Hause zu arbeiten, schafft dasselbe Risiko wie ein Angreifer. Klare Richtlinien, DLP-Regeln und Least Privilege verringern beide Risiken.

### Reaktion, wenn jemand geklickt hat

Hat ein Benutzer auf einen Phishing-Link geklickt oder Zugangsdaten eingegeben, handeln Sie schnell: Passwort zurücksetzen, Sitzungen widerrufen, MFA-Methoden prüfen und zurücksetzen, Postfachregeln kontrollieren (Angreifer legen oft Regeln an, die E-Mails weiterleiten oder verbergen), das Gerät scannen und in anderen Postfächern nach derselben Nachricht suchen. Dokumentieren Sie den Vorfall im Ticket einschließlich des Klickzeitpunkts und der Uhrzeit jedes erledigten Schritts.

## So funktioniert es in der Praxis

**Der Vishing-Anruf.** Die Mitarbeiterin hat genau richtig gehandelt. Der Helpdesk:

```text
1. Bestätigt: Der Helpdesk fragt niemals nach MFA-Codes oder Passwörtern
2. Protokolliert einen Sicherheitsvorfall; notiert Rufnummer, Uhrzeit und verwendetes Gesprächsskript
3. Prüft die Anmeldeprotokolle des Kontos auf MFA-Abfragen oder Anmeldungen von unbekannten Standorten
4. Warnt die Belegschaft über den Sicherheitskanal: „Anrufe angeblicher IT-Mitarbeitender nach Codes sind gefälscht“
5. Meldet die Nummer dem Telefonanbieter, sofern die Richtlinie dies vorsieht
```

**Die Überweisungsanfrage des Geschäftsführers.** Der Finanzvorstand prüft die E-Mail-Header und sieht, dass der Anzeigename zwar der Geschäftsführer ist, die Antwortadresse jedoch auf eine täuschend ähnliche Domain verweist. Die Richtlinie verlangt, Zahlungsänderungen telefonisch über eine bekannte Rufnummer zu verifizieren. Der Finanzvorstand ruft den Geschäftsführer an, der nichts davon weiß. Der Helpdesk:

```text
- Meldet die E-Mail über die Schaltfläche „Phishing melden“
- Blockiert die ähnlich aussehende Domain am Mail-Gateway
- Sucht in anderen Postfächern nach derselben E-Mail und entfernt sie
- Prüft die DMARC-Einstellungen, damit Spoofing der eigenen Unternehmensdomain abgelehnt wird
```

### Phishing erkennen

Anzeichen sind unerwartete Dringlichkeit, Abweichungen zwischen Anzeigename und E-Mail-Adresse, ähnlich aussehende Domains (rn statt m), unpersönliche Anreden, Aufforderungen zu Zugangsdaten oder Zahlungsänderungen, Links, deren tatsächliches Ziel vom angezeigten Text abweicht (zum Prüfen mit der Maus darüberfahren), sowie Anhänge mit doppelten Dateiendungen oder Makros. Verifizieren Sie im Zweifel über einen separaten Kanal, dem Sie bereits vertrauen.

### Eine Meldekultur aufbauen

Mitarbeitende, die schnell melden, begrenzen den Schaden. Machen Sie das Melden einfach (eine Schaltfläche im E-Mail-Client, eine Rufnummer), bedanken Sie sich bei jedem Hinweis einschließlich Fehlalarmen und stellen Sie niemanden bloß, der geklickt hat. Führen Sie simulierte Phishing-Übungen mit anschließender kurzer Schulung durch und teilen Sie echte Beispiele aus den eigenen Postfächern des Unternehmens.

Teilen Sie die Erkenntnisse mit dem Team, damit alle daraus lernen.

### Durchgearbeitetes Beispiel: Aus einer verdächtigen Anfrage einen eingedämmten Vorfall machen

Der Anruf der Mitarbeiterin beim echten Helpdesk ist eine sinnvolle Prüfung über einen unabhängigen Kanal. Der Techniker dokumentiert behauptete Identität, Rückrufnummer, Uhrzeit und angeforderte Handlung, ohne die Mitarbeiterin weiter mit dem Anrufer interagieren zu lassen. Eine vertraut wirkende Rufnummer beweist keine Identität. Weisen Sie darauf hin, kein Passwort und keinen MFA-Code offenzulegen. Folgen Sie dann dem Vorfallprozess, prüfen Sie Anmeldeprotokolle und informieren Sie die Sicherheitsverantwortung. Hat die Person bereits einen Code geteilt, behandeln Sie dies als mögliche Kontooffenlegung und widerrufen Sitzungen, setzen Zugangsdaten zurück und prüfen MFA gemäß Verfahren.

Bei der Zahlungs-E-Mail sind Anzeigename und verifizierte Berechtigung ebenfalls getrennt zu betrachten. Der Finanzvorstand verwendete eine bekannte Rufnummer aus dem Firmenverzeichnis, nicht die Nummer oder Antwortadresse der E-Mail. Die Prüfung bestätigte, dass der Geschäftsführer die Anfrage nicht gestellt hatte. Der Helpdesk kann die Nachricht melden, Kopien in anderen Postfächern suchen und die genehmigte Mail-Gateway-Maßnahme anwenden. Bewahren Sie Nachricht und relevante Header für den Vorfallnachweis auf. Antworten Sie nicht auf die verdächtige Nachricht und öffnen Sie ihren Link nicht zum Test. Wurden Zahlungsdaten geändert oder eine Überweisung gestartet, eskalieren Sie sofort gemäß Finanzvorfallprozess.

Hat ein Benutzer geklickt, Zugangsdaten eingegeben oder einen Anhang geöffnet, fragen Sie ohne Vorwurf nach Zeitpunkt und genauer Handlung. Wurden Zugangsdaten eingegeben, eine MFA-Abfrage bestätigt oder eine Datei geöffnet? Folgen Sie dem Reaktionsplan zum Kontoschutz und Endpunkt-Scan und prüfen Sie, ob weitere Personen dieselbe Nachricht erhielten. Ein Klick beweist keine Kompromittierung, reicht aber für Meldung und Untersuchung. Ist der Ablauf unklar, dokumentieren Sie die Unsicherheit, statt zu raten.

Dokumentieren Sie zum Abschluss Nachweise, Eindämmung, Verantwortlichen und nächsten Prüftermin. Teilen Sie eine kurze Warnung über den genehmigten Sicherheitskanal, wenn weitere Mitarbeitende betroffen sein könnten. Bedanken Sie sich bei der meldenden Person und erklären Sie den sicheren nächsten Schritt. Eine Meldekultur funktioniert, wenn Beschäftigte Bedenken rasch ansprechen können, ohne für einen ehrlichen Fehler beschuldigt zu werden.

Bewahren Sie die Meldung der betroffenen Person nach Möglichkeit in deren eigenen Worten auf und trennen Sie sie von den Schlussfolgerungen des Technikers. Halten Sie Meldeschaltfläche, Rückrufweg und Eskalationsverantwortung im Ticket leicht auffindbar. So kann eine andere Fachkraft anhand der Nachweise handeln, ohne den verdächtigen Link erneut zu öffnen oder einem ungeprüften Anrufer zu vertrauen.

:::predict Ein Mitarbeiter gab nach einem Link-Klick ein Passwort ein und meldete dies sofort. Was sollte der Helpdesk zuerst tun, und welchen Angaben aus der ursprünglichen Nachricht sollte er nicht vertrauen?
Nutzen Sie den genehmigten Kontovorfallprozess über einen separaten vertrauenswürdigen Kanal: Konto sichern, Sitzungen widerrufen und MFA prüfen; danach Endpunkt und weitere Empfänger bewerten. Anzeigename, Antwortadresse und eingebettete Telefonnummer sind kein Identitätsnachweis.
:::

:::warning Häufige Fehler
- **Helpdesk-Mitarbeitende setzen Passwörter oder MFA allein auf Zuruf eines Anrufers zurück.** Prüfen Sie die Identität zuerst über einen bekannten Kanal.
- **Anruferkennung oder Anzeigenamen blind vertrauen.** Beides lässt sich fälschen.
- **Benutzer tadeln, die spät melden.** Das entmutigt künftige Meldungen.
- **EOL-Systeme ignorieren**, weil „bisher noch nichts passiert ist“.
- **Fremden in gesicherten Bereichen die Tür aufhalten.**
:::

:::exam-lens Prüfungsschwerpunkt
- Ordnen Sie Social-Engineering-Angriffe anhand von Szenarien zu: Phishing-Varianten, Vishing, Smishing, Whaling, Identitätsmissbrauch, Tailgating, Shoulder Surfing, Dumpster Diving und Evil Twin.
- Erkennen Sie technische Bedrohungen: DoS/DDoS, On-Path, Brute Force, Credential Stuffing, SQL Injection, XSS, Zero-Day, Supply Chain, Insider und Spoofing.
- Benennen Sie Schwachstellen: ungepatchte, EOL-, nicht konforme, ungeschützte und BYOD-Systeme.
:::

## Zusammenfassung

- Social Engineering zielt auf Menschen; eine Verifizierung über einen vertrauenswürdigen Kanal wehrt die meisten Angriffe ab.
- Die IT benötigt niemals Ihr Passwort oder Ihren MFA-Code.
- Zahlungsänderungen erfordern eine Bestätigung über einen zweiten, unabhängigen Kanal.
- Kennen Sie die technischen Bedrohungen nach Namen und Verhalten.
- Ungepatchte und abgekündigte (EOL) Systeme sind die Schwachstellen, die Angreifer am häufigsten ausnutzen.
