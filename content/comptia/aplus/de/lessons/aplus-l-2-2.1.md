---
id: aplus-l-2-2.1
exam: aplus
lang: de
title: "Sicherheitsmaßnahmen: physische Kontrollen, Identität und Zugriff sowie logische Sicherheit"
summary: "Welche physischen Sicherheitskontrollen Gebäude und Geräte schützen, wie Identitäts- und Zugriffsverwaltung funktioniert (MFA, SSO, Least Privilege, Verzeichnisgruppen) und welche logischen Kontrollen wie ACLs, Verschlüsselung und DLP ein Techniker unterstützt."
---

## Szenario

Bei einer regionalen Steuerberatungskanzlei kam es zu einem Beinahe-Vorfall: Ein Besucher folgte einem Mitarbeiter unbemerkt in den Serverraum, und eine Woche später war das E-Mail-Konto eines ausgeschiedenen Mitarbeiters noch aktiv und wurde aus dem Ausland angemeldet. Die Partner bitten das IT-Team um einen kurzen Plan, der das Gebäude, die Konten und die Daten abdeckt. Sie müssen die physischen, identitätsbezogenen und logischen Kontrollen kennen, die ein Techniker im Alltag einrichtet und betreut.

## Was Sie wissen müssen

### Physische Sicherheit

Physische Kontrollen hindern Personen daran, Zugang zu Geräten und Daten zu erhalten.

| Kontrolle | Zweck |
|---|---|
| Zugangsschleuse (Mantrap) | Lässt jeweils nur eine Person passieren; verhindert Tailgating |
| Ausweisleser, Transponder, Smartcards | Elektronischer Zutritt mit Prüfprotokoll |
| Biometrische Schlösser | Fingerabdruck, Handfläche oder Gesicht für sensible Räume |
| Türschlösser, Kabelschlösser | Räume und Laptops am Arbeitsplatz sichern |
| Videoüberwachung | Schreckt ab und zeichnet Ereignisse auf |
| Sicherheitspersonal, Empfang, Besucherlisten | Identität prüfen; Besucher begleiten |
| Alarmanlagen, Bewegungsmelder | Einbrüche außerhalb der Geschäftszeiten erkennen |
| Poller, Zäune, Beleuchtung | Das Außengelände schützen |
| Geräteschlösser und Blickschutzfolien | Diebstahl und Shoulder Surfing verhindern |

**Tailgating** (jemandem unbemerkt durch eine Tür folgen) und **Piggybacking** (mit Erlaubnis folgen) sind häufige physische Angriffe; Schulungen und Zugangsschleusen wirken ihnen entgegen.

### Identitäts- und Zugriffsverwaltung (IAM)

- **Authentifizierung** beweist, wer Sie sind; **Autorisierung** entscheidet, was Sie tun dürfen; **Accounting** protokolliert, was Sie getan haben.
- **Multi-Faktor-Authentifizierung (MFA)** kombiniert Faktoren: Wissen (Passwort, PIN), Besitz (Authenticator-App, Hardware-Schlüssel, Smartcard), Inhärenz (Biometrie) und mitunter Standort (Location). Phishing-resistente Verfahren wie FIDO2-Sicherheitsschlüssel und Passkeys bieten den stärksten Schutz.
- **Single Sign-on (SSO)** ermöglicht es Benutzern, sich einmal anzumelden und auf viele Anwendungen zuzugreifen, häufig über SAML oder OpenID Connect mit einem Identity Provider.
- **Least Privilege**: Benutzer und Dienste erhalten nur die Rechte, die sie wirklich benötigen.
- **Rollenbasierte Zugriffskontrolle**: Berechtigungen werden Gruppen zugewiesen, die Rollen abbilden, und Benutzer werden Mitglied dieser Gruppen.
- **Verzeichnisdienste**: Active Directory oder Cloud-Verzeichnisse verwalten Konten, Gruppen und Richtlinien.
- **Just-in-Time-Zugriff** und getrennte Administratorkonten verringern den Zeitraum, in dem Administratorrechte aktiv sind.
- **Konto-Lebenszyklus**: anlegen (Eintritt), ändern (Wechsel), deaktivieren (Austritt), begleitet von regelmäßigen Überprüfungen.

### Logische Sicherheit

- **Zugriffssteuerungslisten (ACLs)** für Dateien, Freigaben und Netzwerkgeräte.
- **Verschlüsselung** ruhender Daten (BitLocker, FileVault) und übertragener Daten (TLS, VPN).
- **Data Loss Prevention (DLP)** erkennt und blockiert den Abfluss sensibler Daten per E-Mail, Cloud-Upload oder USB.
- **E-Mail-Sicherheit**: Filterung, Prüfung von Anhängen, SPF, DKIM, DMARC.
- **Mobile Device Management (MDM)** für Smartphones und Laptops.
- **Firewalls** auf Hosts und im Netzwerk.
- **Zertifikate**, die Benutzer, Geräte und Server eindeutig ausweisen.

### Defense in Depth

Eine einzelne Kontrolle reicht nicht aus. **Defense in Depth** schichtet physische, technische und administrative Kontrollen so, dass beim Versagen einer Ebene eine andere das Schutzgut weiterhin absichert. Für einen Laptop mit Mandantendaten können diese Ebenen aus einem verschlossenen Büro samt Kabelschloss (physisch), BitLocker, MFA und Endpunktschutz (technisch) sowie der durch Schulungen gestützten Richtlinie bestehen, Laptops niemals im Auto zu lassen (administrativ). Fragen Sie bei der Auswertung eines Sicherheitsvorfalls, welche Ebene versagt hat und welche Ebene Schlimmeres verhindert hat. Diese Antwort zeigt, wo als Nächstes investiert werden sollte.

### Kontrollarten nach Zweck

Sicherheitskontrollen werden auch danach eingeteilt, was sie bewirken. **Präventive** Kontrollen verhindern ein Ereignis (Schlösser, MFA, Firewalls). **Detektive** Kontrollen bemerken es (Kameras, Alarme, Protokollüberwachung). **Korrektive** Kontrollen beheben den Schaden (Backups, Neuaufsetzen). **Abschreckende** Kontrollen entmutigen Versuche (Warnschilder, sichtbare Kameras). **Kompensierende** Kontrollen ersetzen eine Kontrolle, die nicht eingesetzt werden kann, etwa zusätzliche Überwachung für ein Altsystem, auf dem kein moderner Endpunktschutz läuft. Gute Sicherheitskonzepte kombinieren meist alle Arten.

### Unterstützung der Benutzer bei Sicherheitskontrollen

Sicherheitskontrollen erzeugen Tickets: gesperrte Konten, verlorene MFA-Telefone, defekte Ausweise oder DLP-Warnungen bei legitimen E-Mails. Bearbeiten Sie solche Anfragen mit Identitätsprüfungen, die sich nicht durch Social Engineering austricksen lassen, etwa durch einen Rückruf über eine im Verzeichnis hinterlegte Rufnummer, und halten Sie den dokumentierten Ablauf auch bei eiligen Führungskräften ein. Dokumentieren Sie jede Ausnahme, damit das Sicherheitsteam sieht, wo Kontrollen Reibung verursachen.

## So funktioniert es in der Praxis

Der Plan der Kanzlei:

```text
Physisch
- Serverraum: Ausweisleser + PIN, Türalarm, Kamera; Pflicht zur Besucherbegleitung
- Empfang: Besucherliste und Besucherausweise; Mitarbeitende geschult, Tailgater anzusprechen
- Laptops: Kabelschlösser an Wechselarbeitsplätzen; Blickschutzfolien für Partner

Identität
- MFA für alle Konten, beginnend mit E-Mail und Fernzugriff
- Austrittsprozess: HR-Ticket löst Kontodeaktivierung am letzten Arbeitstag noch in derselben Stunde aus
- Administratorkonten getrennt von Alltagskonten; keine geteilten Admin-Passwörter
- Vierteljährliche Zugriffsüberprüfung der Finanz- und Lohnabrechnungsgruppen

Logisch
- BitLocker auf allen Laptops; Wiederherstellungsschlüssel zentral hinterlegt
- DLP-Regel: Warnung beim Versand von Mandanten-Steuer-IDs nach extern
- Dateifreigabe-ACLs über Gruppen (Audit-Team, Tax-Team), nicht für Einzelpersonen
```

Gruppenmitgliedschaften eines Benutzers auf einem Domänen-PC prüfen:

```text
C:\> whoami /groups
C:\> net user jsmith /domain
   Account active          No
   Last logon              ...
```

### Warum Austrittsprozesse entscheidend sind

Das noch aktive Konto des ehemaligen Mitarbeiters zeigt eine typische Lücke: Der Entzug von Zugriffsrechten hängt davon ab, dass jemand daran denkt. Verknüpfen Sie die Kontodeaktivierung mit dem Personaldatensatz, widerrufen Sie aktive Sitzungen und Tokens, setzen oder schalten Sie MFA-Methoden ab, entziehen Sie Lizenzen, ziehen Sie Geräte und Ausweise ein und übertragen Sie die Dateneigentümerschaft. Prüfen Sie alle geteilten Passwörter, die der Person bekannt waren, und ändern Sie diese. Der taggleiche Vollzug ist entscheidend, da Verzögerungen ein Zeitfenster für Missbrauch öffnen.

Stellen Sie den Plan den Partnern mit einem Verantwortlichen und einem Zieldatum für jeden Punkt vor und prüfen Sie den Fortschritt bei der nächsten monatlichen Besprechung. Sicherheitspläne ohne klare Zuständigkeit geraten nach den ersten einfachen Maßnahmen meist ins Stocken.

## Häufige Fehler

- **SMS-Codes als einzige MFA für Administratoren.** Bevorzugen Sie Authenticator-Apps oder Hardware-Schlüssel.
- **Benutzer direkt in Dateiberechtigungen eintragen.** Nutzen Sie Gruppen für Rollen.
- **Geteilte Konten.** Sie hebeln die Nachvollziehbarkeit aus.
- **Ausweise von ausgeschiedenen Mitarbeitenden aktiv lassen.** Deaktivieren Sie physische und logische Zugriffe gemeinsam.
- **Türen aus Bequemlichkeit offen verkeilen**, was die Zutrittskontrolle aushebelt.

## Prüfungsschwerpunkt

- Benennen Sie physische Kontrollen: Zugangsschleusen, Ausweise, Biometrie, Schlösser, Kameras, Sicherheitspersonal, Alarme, Beleuchtung und Poller.
- Erklären Sie MFA-Faktoren, SSO, Least Privilege, rollenbasierte Zugriffskontrolle, Verzeichnisdienste und den Konto-Lebenszyklus.
- Kennen Sie logische Kontrollen: ACLs, Verschlüsselung, DLP, E-Mail-Sicherheit, MDM und Zertifikate.

## Zusammenfassung

- Physische Kontrollen halten Unbefugte von Geräten fern; Zugangsschleusen verhindern Tailgating.
- MFA kombiniert verschiedene Faktorenarten; phishing-resistente Verfahren sind am besten.
- Least Privilege und rollenbasierte Gruppen begrenzen Schäden.
- Verschlüsseln Sie ruhende und übertragene Daten; DLP überwacht abfließende Daten.
- Deaktivieren Sie physische und logische Zugriffe bei Austritten noch am selben Tag.
