---
id: cissp-l-7.5
exam: isc2-cissp
lang: de
title: "Ressourcenschutz anwenden"
summary: "Schutz von Datenträgern und anderen Ressourcen über ihren gesamten Lebenszyklus: Inventarisierung, Kennzeichnung, Handhabung, Transport, Lagerung sowie Bereinigung durch Clear, Purge oder Destroy einschließlich Cryptographic Erase."
---

## Szenario

Ein Krankenhaus ersetzt 1.200 Desktop-PCs und 80 Storage-Arrays. Der Recycling-Anbieter bietet eine kostenlose Abholung an. Ein Journalist kauft später drei gebrauchte Festplatten online und findet auf einer davon Patientendaten, die zu einem PC zurückverfolgt werden, der durch Löschen der Dateien und Neuinstallation des Betriebssystems „gelöscht“ worden war. Das Krankenhaus stellt außerdem fest, dass Sicherungsbänder von einem gewöhnlichen Kurier in einer unverschlossenen Box an ein externes Lager transportiert werden. Der Datenschutzbeauftragte ordnet eine Überprüfung an, wie Datenträger von der Beschaffung bis zur Entsorgung gehandhabt werden. Genau darum geht es beim Ressourcenschutz: zu wissen, wo sich datentragende Medien befinden, sie im Einsatz und beim Transport zu schützen und die Daten unwiederbringlich zu entfernen, wenn die Medien die Organisation verlassen.

## Was Sie wissen müssen

### Was als Medium zählt

Ein Medium (Datenträger) ist alles, was Daten speichert: Festplatten (HDDs), Solid-State-Drives (SSDs), USB-Sticks, Speicherkarten, Sicherungsbänder, optische Datenträger, Smartphones und Tablets, Drucker und Kopierer mit internem Speicher, Netzwerkgeräte mit Konfigurationsspeicher sowie Papier. Auch Cloud-Speicher zählt als Medium, selbst wenn Sie ihn nicht anfassen können.

### Medienverwaltung

- **Inventarisierung**: wissen, welche Medien existieren, wo sie sind und wer verantwortlich ist, insbesondere bei Wechsel- und Sicherungsmedien.
- **Kennzeichnung**: Medien mit ihrer Klassifizierung versehen, sodass Bearbeitende die Regeln kennen, ohne sensible Inhalte auf dem Etikett preiszugeben.
- **Handhabung**: Regeln dafür, wer Medien nutzen, kopieren oder mitnehmen darf, abgestimmt auf die Klassifizierung.
- **Lagerung**: verschlossene, klimatisch geeignete Lagerung; Sicherungsbänder benötigen Temperatur- und Feuchtigkeitskontrolle; externe Kopien benötigen gleichwertigen Schutz.
- **Transport**: nachverfolgbare, versiegelte Behälter, zugelassene Kuriere sowie Verschlüsselung der Daten, damit ein verlorenes Paket keine Datenschutzverletzung verursacht.
- **Kontrolle von Wechselmedien**: USB-Speicher an Endpunkten blockieren oder einschränken und bei Bedarf nur verschlüsselte, freigegebene Geräte zulassen.

### Techniken zum Schutz von Medien

Verschlüsselung ist der wirksamste Schutz für Medien im Einsatz, in der Lagerung und beim Transport: vollständige Festplattenverschlüsselung auf Laptops und Servern, verschlüsselte Backups und verschlüsselte Wechseldatenträger. Physische Kontrollen wie verschlossene Schränke, manipulationssichere Siegel und Zugriffsprotokolle ergänzen den Schutz, und Integritätsprüfungen wie Hashes bestätigen, dass Backups unverändert sind.

### Bereinigung: Clear, Purge, Destroy

NIST SP 800-88 Rev. 1 definiert drei Kategorien der Medienbereinigung (Media Sanitization):

| Methode | Was sie tut | Schützt vor | Typischer Einsatz |
|---|---|---|---|
| **Clear** | Logische Verfahren wie das Überschreiben des vom Benutzer adressierbaren Speichers mit Standardbefehlen | Einfacher, nicht-invasiver Wiederherstellung mit Standardwerkzeugen | Medien, die innerhalb der Organisation auf derselben Klassifizierungsstufe wiederverwendet werden |
| **Purge** | Physische oder logische Verfahren, die eine Wiederherstellung selbst mit Labortechniken praktisch unmöglich machen, etwa geräteeigene Sanitize-Befehle, Degaussing magnetischer Medien oder Cryptographic Erase | Modernster Wiederherstellung im Labor | Medien, die die Kontrolle der Organisation verlassen oder auf niedrigerer Stufe wiederverwendet werden |
| **Destroy** | Physische Zerstörung: Schreddern, Zerkleinern, Pulverisieren, Verbrennen | Jeder Wiederherstellung; Medium ist nicht mehr verwendbar | Hochsensible Daten, defekte Laufwerke, Medien, die nicht per Purge bereinigt werden können |

Die Wahl hängt von der Sensibilität der Daten, einer möglichen Wiederverwendung des Mediums und dem Verbleib ab. Das Löschen von Dateien oder Formatieren eines Laufwerks ist **keine** Bereinigung; Daten bleiben wiederherstellbar.

### Medienspezifische Hinweise

- **Degaussing** löscht magnetische Medien wie Festplatten und Bänder mithilfe eines starken Magnetfelds. Festplatten werden dabei in der Regel unbrauchbar. Auf SSDs oder Flash-Speichern wirkt es **nicht**.
- **SSDs und Flash-Speicher** verwenden Wear-Leveling und Reservebereiche, die ein Überschreiben nicht zuverlässig erreicht. Nutzen Sie die Sanitize-Befehle des Herstellers oder Cryptographic Erase, oder zerstören Sie das Gerät.
- **Cryptographic Erase** löscht oder ersetzt den Verschlüsselungsschlüssel eines selbstverschlüsselnden Laufwerks oder verschlüsselten Volumes, sodass die Daten als unlesbarer Geheimtext zurückbleiben. Es ist schnell und wirksam, jedoch nur, wenn alle Daten von Anfang an mit diesem Schlüssel verschlüsselt wurden und der Schlüssel tatsächlich entfernt wird.
- **Cloud**: Sie können Datenträger des Anbieters nicht physisch bereinigen. Verlassen Sie sich auf Verschlüsselung mit Schlüsseln unter Ihrer Kontrolle und vernichten Sie die Schlüssel, ergänzt durch die dokumentierten Bereinigungsverfahren des Anbieters.

### Verifizierung und Nachweise

Eine Bereinigung sollte **verifiziert** werden, etwa durch Stichproben der bereinigten Medien, und **dokumentiert** mit einem Zertifikat oder Protokoll, das Medium, Methode, Datum, ausführende Person und Prüfergebnis aufführt. Wenn ein Dienstleister Medien bereinigt oder zerstört, sollte der Vertrag diesen Nachweis verlangen; bei hochriskanten Daten kann ein Zeuge bei der Zerstörung gerechtfertigt sein.

### Datenremanenz (Data Remanence)

**Datenremanenz** bezeichnet die Restdaten, die nach Löschversuchen auf einem Medium verbleiben. Alle oben genannten Maßnahmen dienen dazu, sie zu beseitigen.

### Ressourcen über Medien hinaus

Ressourcenschutz umfasst auch andere Vermögenswerte, die Daten halten oder verarbeiten: eingesetzte Hardware, Lizenzen sowie die Systeme, auf denen Backups liegen. Backup-Repositories verdienen besondere Aufmerksamkeit, da Angreifer sie bei Ransomware-Attacken als Erstes ins Visier nehmen. Bewahren Sie mindestens eine Kopie offline oder unveränderlich (immutable) auf, beschränken Sie, wer Backups löschen darf, und schützen Sie Backup-Administratorkonten mit phishingsicherer MFA.

## So funktioniert es in der Praxis

### Die neue Medienrichtlinie des Krankenhauses

```text
Desktops bei interner Wiederverwendung: Clear (Überschreiben) + Stichprobe von 5% prüfen
Desktops beim Verlassen des Krankenhauses: Laufwerke per Purge bereinigt (Sanitize-Befehl
  oder Crypto Erase bei selbstverschlüsselnden Laufwerken); defekte Laufwerke geschreddert
Storage-Arrays: Crypto Erase verschlüsselter Volumes, danach Laufwerke durch zertifizierten
  Anbieter geschreddert; Vernichtungszertifikat je Seriennummer; Zeuge bei Arrays mit Patientendaten
Sicherungsbänder: verschlüsselt; Transport in verschlossenen, nachverfolgten Koffern durch
  versicherten Kurier; Inventar monatlich abgeglichen; am Lebensende degaussed und zerstört
USB-Speicher: standardmäßig blockiert; freigegebene verschlüsselte Geräte nur für namentlich benannte Mitarbeitende
Kopierer und Drucker: interne Laufwerke vor Leasing-Rückgabe per Purge bereinigt (vertraglich geregelt)
```

### Auswahl einer Methode, schnelle Entscheidungslogik

```text
Verlässt das Medium unsere Kontrolle?       nein -> Clear kann ausreichen (gleiche Klassifizierung)
                                            ja   -> Purge oder Destroy
Ist es magnetisch?                          ja   -> Degauss ist eine Purge-Option
Ist es eine SSD oder Flash?                 ja   -> Sanitize-Befehl, Crypto Erase oder Destroy
Sind die Daten hochsensibel oder das Gerät defekt?  ja -> Destroy
```

## Häufige Fehler

- **Löschen oder Formatieren als Bereinigung betrachten.** Daten bleiben wiederherstellbar.
- **SSDs degaussen.** Es hat keine Wirkung auf Flash-Speicher.
- **SSDs überschreiben und als sauber bezeichnen.** Reservebereiche behalten Daten; nutzen Sie Purge-Methoden.
- **Crypto Erase bei Daten, die nicht vollständig verschlüsselt waren.** Unverschlüsselte Reste bleiben erhalten.
- **Kein Zertifikat vom Entsorgungsdienstleister.** Sie können nicht belegen, was mit den Medien geschehen ist.
- **Kopierer, Telefone und Netzwerkgeräte vergessen.** Auch diese speichern Daten.

## Prüfungsschwerpunkt

- Medienverwaltung beschreiben: Inventarisierung, Kennzeichnung, Handhabung, Lagerung und Transport.
- Clear, Purge und Destroy unterscheiden und für ein Szenario auswählen.
- Wissen, welche Methoden auf magnetischen Medien und welche auf SSDs und Flash wirken.
- Cryptographic Erase, Datenremanenz und die Notwendigkeit von Verifizierungsnachweisen erklären.

## Zusammenfassung

- Zu Medien zählen Festplatten, Flash-Speicher, Bänder, Papier und Geräte mit internem Speicher.
- Inventarisieren, kennzeichnen, handhaben, lagern und transportieren Sie Medien entsprechend ihrer Klassifizierung.
- Verschlüsselung schützt Medien während ihres gesamten Lebenszyklus.
- NIST SP 800-88 definiert Clear, Purge und Destroy; Löschen oder Formatieren genügt nicht.
- Degaussing wirkt nur auf magnetischen Medien; SSDs benötigen Sanitize-Befehle, Crypto Erase oder Zerstörung.
- Verifizieren und dokumentieren Sie jede Bereinigung.
