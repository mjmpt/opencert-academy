---
id: aplus-l-2-2.1
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-2.1]
lang: de
title: "Sicherheitsmaßnahmen: physische Kontrollen, Identität und Zugriff sowie logische Sicherheit"
summary: "Welche physischen Sicherheitskontrollen Gebäude und Geräte schützen, wie Identitäts- und Zugriffsverwaltung funktioniert (MFA, SSO, Least Privilege, Verzeichnisgruppen) und welche logischen Kontrollen wie ACLs, Verschlüsselung und DLP ein Techniker unterstützt."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/63/4/final
    title: "NIST SP 800-63-4 Digital Identity Guidelines"
    checked: 2026-11-24
    expect: ["digital identity"]
  - url: https://csrc.nist.gov/glossary/term/least_privilege
    title: "Least privilege (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["least privilege"]
  - url: https://www.cisa.gov/secure-our-world/require-multifactor-authentication
    title: "Require multifactor authentication (CISA)"
    checked: 2026-11-24
    expect: ["multifactor"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Bei einer regionalen Steuerberatungskanzlei kam es zu einem Beinahe-Vorfall: Ein Besucher folgte einem Mitarbeiter unbemerkt in den Serverraum, und eine Woche später war das E-Mail-Konto eines ausgeschiedenen Mitarbeiters noch aktiv und wurde aus dem Ausland angemeldet. Die Partner bitten das IT-Team um einen kurzen Plan, der das Gebäude, die Konten und die Daten abdeckt. Sie müssen die physischen, identitätsbezogenen und logischen Kontrollen kennen, die ein Techniker im Alltag einrichtet und betreut.
:::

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

### Durchgearbeitetes Beispiel: Die Zugangslücke beim Austritt schließen

Das aktive Konto ist der erste sichtbare Hinweis, aber nicht das gesamte Zugriffsbild. Beginnen Sie mit dem Personaldatensatz zum Austritt und bestätigen Sie die letzte Arbeitszeit mit der autorisierten Führungskraft. Folgen Sie dem dokumentierten Austrittsprozess, statt sich auf eine informelle Nachricht oder eine Bitte der ehemaligen Person zu verlassen. Deaktivieren Sie zum vereinbarten Zeitpunkt das Verzeichniskonto, widerrufen Sie aktive Sitzungen und Tokens und setzen oder deaktivieren Sie MFA-Methoden. Prüfen Sie die Mitgliedschaft in Finanz- und Lohnabrechnungsgruppen und entfernen Sie nicht mehr erforderliche Zugriffe. Dokumentieren Sie für jede Änderung Zeitpunkt und bestätigendes System.

Physischer Zugang muss zeitgleich behandelt werden. Bestätigen Sie, dass der Ausweis deaktiviert wurde, und ziehen Sie Laptop sowie weitere zugewiesene Geräte ein. Besucherliste und Ausweisprozess bleiben relevant, auch wenn das Benutzerkonto deaktiviert ist: Eine ehemalige Person darf nicht durch Tailgating in den Serverraum gelangen. Fehlt ein Ausweis, dokumentieren Sie die Ausnahme und informieren Sie die zuständige Stelle für Gebäude oder Sicherheit. Schließen Sie den Austritt nicht ab, nur weil die Rückgabe des Ausweises erwartet wurde.

Prüfen Sie danach Dateneigentum und Kontinuität. Ermitteln Sie Client-Dateien und Teamressourcen der Person und übertragen Sie die Zuständigkeit an die benannte Führungskraft oder genehmigte Gruppe. Prüfen und ändern Sie geteilte Passwörter, die der Person bekannt waren, gemäß Richtlinie. Entziehen Sie Lizenzen, wenn der Eigentümer bestätigt, dass sie nicht mehr benötigt werden. Bewahren Sie vorgeschriebene Unterlagen auf, statt Postfach oder Dateien automatisch als Bereinigung zu löschen. Das Ticket sollte festhalten, wer die Übertragung genehmigt hat und wo die aufbewahrten Informationen jetzt liegen.

Vergleichen Sie zum Abschluss Konto-, Gruppen-, Sitzungs-, MFA-, Ausweis- und Gerätedatensätze mit der HR-Checkliste. Eine Statusprüfung des Kontos kann einen Teil bestätigen, beweist aber nicht, dass alle aktiven Sitzungen und physischen Berechtigungen erledigt wurden. Kann ein System nicht geprüft werden, dokumentieren Sie die Lücke, vergeben Sie Verantwortliche und Zieldatum und lassen Sie den Fall gemäß Firmenprozess offen oder eskalieren Sie ihn. So wird das Ziel der Umsetzung am selben Tag überprüfbar.

Für die Abschlussprüfung braucht jeder offene Punkt einen klaren Verantwortlichen und einen Fertigstellungstermin. Führt das Inventar die ehemalige Person noch als Geräteverantwortliche, aktualisieren Sie den Eintrag erst, wenn der genehmigte Asset-Prozess die Änderung bestätigt. So verhindert der Support, dass ein späteres Ticket aufgrund veralteter Zuständigkeit erneut Zugriff gewährt.

Prüfen Sie nach dem Abschluss auch die Asset-Zuständigkeit und den offenen Ticketstatus. Eine deaktivierte Anmeldung darf nicht durch veraltete Geräteinformationen oder eine spätere Anfrage versehentlich wieder freigeschaltet werden. Verknüpfen Sie deshalb den Nachweis der Personalabteilung mit der aktualisierten Gerätezuordnung.
:::predict Das Domänenkonto ist deaktiviert und `net user jsmith /domain` meldet Account active: No. Was muss die Austrittscheckliste noch bestätigen, bevor die Zugriffsbeendigung abgeschlossen ist?
Bestätigen Sie den Widerruf aktiver Sitzungen und Tokens, das Zurücksetzen oder Deaktivieren von MFA-Methoden, die Prüfung von Gruppen- und Anwendungszugriffen, die Deaktivierung des Ausweises und die Rückgabe zugewiesener Geräte. Der Kontostatus allein belegt nicht, dass physischer Zugang und bestehende Sitzungen beendet sind.
:::

```oca-lab
{
  "id": "aplus-l-2-2-1-leaver-access-review",
  "type": "branch",
  "title": "Zugriffsprüfung beim Austritt abschließen",
  "prompt": "Wählen Sie anhand der HR- und Zugriffsnachweise die nächste vertretbare Maßnahme.",
  "trademark": "Windows und Active Directory sind Marken der Microsoft Corporation. OpenCert Academy ist unabhängig von Microsoft.",
  "start": "account",
  "nodes": {
    "account": {
      "prompt": "Das HR-Ticket bestätigt den letzten Arbeitstag. Das Domänenkonto ist deaktiviert, aber Ausweisstatus und aktive Sitzungen wurden nicht geprüft. Was sollte der Techniker tun?",
      "choices": [
        {"label": "Checkliste fortsetzen: Sitzungs- und Tokenwiderruf prüfen, Ausweis deaktivieren und Geräterückgabe mit der autorisierten Stelle dokumentieren.", "verdict": "best", "outcome": "Logischer und physischer Zugriff werden mit dem Austrittsdatensatz abgeglichen.", "explain": "Ein deaktiviertes Konto beweist nicht, dass bestehende Sitzungen oder Ausweiszugriff beendet sind. Schließen Sie die dokumentierten Austrittsprüfungen ab und erfassen Sie Ausnahmen mit Verantwortlichem und Zieldatum."},
        {"label": "Ticket schließen, weil das Konto inaktiv ist.", "verdict": "avoid", "outcome": "Die Zugriffsprüfung ist unvollständig.", "explain": "Der Kontostatus ist nur ein Teil der Checkliste. Sitzungen, MFA-Methoden, Gruppen, Ausweise und zugewiesene Geräte müssen noch geprüft werden."},
        {"label": "Postfach und Dateien sofort löschen, um jeden Zugriff zu entfernen.", "verdict": "avoid", "outcome": "Daten könnten gelöscht werden, bevor Eigentum und Aufbewahrung geklärt sind.", "explain": "Übertragen Sie Dateneigentum an die genehmigte Führungskraft oder Gruppe und bewahren Sie vorgeschriebene Unterlagen auf. Löschen ersetzt den Austrittsprozess nicht."}
      ]
    }
  }
}
```

:::warning Häufige Fehler
- **SMS-Codes als einzige MFA für Administratoren.** Bevorzugen Sie Authenticator-Apps oder Hardware-Schlüssel.
- **Benutzer direkt in Dateiberechtigungen eintragen.** Nutzen Sie Gruppen für Rollen.
- **Geteilte Konten.** Sie hebeln die Nachvollziehbarkeit aus.
- **Ausweise von ausgeschiedenen Mitarbeitenden aktiv lassen.** Deaktivieren Sie physische und logische Zugriffe gemeinsam.
- **Türen aus Bequemlichkeit offen verkeilen**, was die Zutrittskontrolle aushebelt.
:::

:::exam-lens Prüfungsschwerpunkt
- Benennen Sie physische Kontrollen: Zugangsschleusen, Ausweise, Biometrie, Schlösser, Kameras, Sicherheitspersonal, Alarme, Beleuchtung und Poller.
- Erklären Sie MFA-Faktoren, SSO, Least Privilege, rollenbasierte Zugriffskontrolle, Verzeichnisdienste und den Konto-Lebenszyklus.
- Kennen Sie logische Kontrollen: ACLs, Verschlüsselung, DLP, E-Mail-Sicherheit, MDM und Zertifikate.
:::

## Zusammenfassung

- Physische Kontrollen halten Unbefugte von Geräten fern; Zugangsschleusen verhindern Tailgating.
- MFA kombiniert verschiedene Faktorenarten; phishing-resistente Verfahren sind am besten.
- Least Privilege und rollenbasierte Gruppen begrenzen Schäden.
- Verschlüsseln Sie ruhende und übertragene Daten; DLP überwacht abfließende Daten.
- Deaktivieren Sie physische und logische Zugriffe bei Austritten noch am selben Tag.
