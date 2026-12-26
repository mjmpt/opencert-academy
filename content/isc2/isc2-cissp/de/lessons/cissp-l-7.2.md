---
id: cissp-l-7.2
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-7.2
lang: de
title: Protokollierungs- und Überwachungsaktivitäten durchführen
summary: Wie Log-Management, SIEM, SOAR, IDPS, kontinuierliche Überwachung, Egress-Monitoring, Threat Intelligence und UEBA zusammenwirken, um
  Angriffe zu erkennen, und wie Sie planen, was protokolliert, aufbewahrt und geprüft wird.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/92/r1/ipd
  title: SP 800-92 Rev. 1 (initial public draft), Cybersecurity Log Management Planning Guide (NIST)
  checked: 2026-11-25
  expect:
  - log management
- url: https://csrc.nist.gov/glossary/term/security_information_and_event_management
  title: Security information and event management (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - event management
- url: https://csrc.nist.gov/glossary/term/user_and_entity_behavior_analytics
  title: User and entity behavior analytics (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - behavior
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Szenario
Ein Versicherungsunternehmen erfährt von einem Partner, dass seine Kundendaten in einem kriminellen Forum zum Verkauf stehen. Die Untersuchung zeigt, dass die Angreifer 74 Tage lang im Netz waren. Sie meldeten sich mit einem gestohlenen VPN-Passwort an, legten ein neues Administratorkonto an, komprimierten Daten auf einem Dateiserver und sendeten sie nachts über HTTPS nach außen. Jeder dieser Schritte wurde irgendwo protokolliert. Niemand sah hin: Die VPN-Protokolle blieben auf der Appliance, die Protokolle des Domänencontrollers wurden nach drei Tagen überschrieben, und das SIEM erhielt nur Firewall-Protokolle. Der Vorstand fragt, wie sich das verhindern lässt. Die Antwort ist ein Protokollierungs- und Überwachungsprogramm, kein weiteres Einzelwerkzeug.
:::

## Was Sie wissen müssen

### Log-Management zuerst

Überwachung hängt von Protokollen ab, die vorhanden sind, zentral gesammelt werden, vertrauenswürdig sind und lange genug aufbewahrt werden. Der Leitfaden von NIST zum Log-Management betrachtet dies als Planungsaufgabe:

- **Was protokolliert wird**: Authentifizierungsereignisse, Berechtigungsänderungen, Kontoerstellungen, Zugriffe auf sensible Daten, Konfigurationsänderungen, Alarme von Sicherheitswerkzeugen, Netzwerkverbindungen an Übergängen sowie DNS-Abfragen.
- **Wo gesammelt wird**: Senden Sie Protokolle an eine zentrale Plattform, damit Angreifer auf einem einzelnen System nicht die einzige Kopie löschen können.
- **Zeitsynchronisation**: Alle Quellen nutzen NTP, sodass Ereignisse verschiedener Systeme zeitlich zusammenpassen.
- **Integrität**: Schützen Sie Protokolle vor Manipulation durch eingeschränkten Zugriff, Write-Once-Speicher oder Hashing.
- **Aufbewahrung**: Bewahren Sie Protokolle lange genug für Untersuchungen und gesetzliche Vorgaben auf; 3 Tage reichen niemals aus.
- **Datenschutz**: Protokolle enthalten personenbezogene Daten, daher folgen Zugriff und Aufbewahrung den Datenschutzregeln.

### SIEM

Ein **Security Information and Event Management (SIEM)**-System sammelt Protokolle aus vielen Quellen, normalisiert sie, korreliert Ereignisse über Quellen hinweg und löst Alarme aus. Genau diese Korrelation fand im Szenario nichts, weil nur Firewall-Daten vorlagen. Eine Regel wie „VPN-Anmeldung aus einem neuen Land gefolgt von der Erstellung eines Administratorkontos innerhalb einer Stunde“ benötigt sowohl VPN- als auch Verzeichnisprotokolle am selben Ort.

### SOAR

Werkzeuge für **Security Orchestration, Automation and Response (SOAR)** führen Playbooks aus: Sie reichern Alarme mit Kontext an, erstellen Tickets und können Maßnahmen ergreifen, etwa ein Konto deaktivieren oder einen Host isolieren. SOAR beschleunigt die Reaktion und reduziert wiederkehrende Analystenarbeit, doch automatisierte Aktionen erfordern sorgfältige Tests und Freigaberegeln.

### IDS und IPS

**Intrusion Detection Systems (IDS)** erkennen und alarmieren; **Intrusion Prevention Systems (IPS)** sitzen inline und können blockieren. Sie arbeiten im Netzwerk (NIDS, NIPS) oder auf Hosts (HIDS, HIPS). Erkennungsmethoden sind **signaturbasiert** (bekannte Muster; wenige Fehlalarme, übersieht neue Angriffe) und **anomalie- oder verhaltensbasiert** (Abweichungen von einer Baseline; kann neue Angriffe erkennen, erzeugt mehr Fehlalarme). Werkzeuge für Endpoint Detection and Response (EDR) erweitern die Host-Erkennung um Untersuchungs- und Reaktionsfunktionen.

### Kontinuierliche Überwachung

Kontinuierliche Überwachung bedeutet fortlaufende Transparenz nahezu in Echtzeit über den Sicherheitszustand: Schwachstellen, Konfigurationsabweichungen, Bedrohungen und Wirksamkeit von Kontrollen. Sie macht Überwachung von einem gelegentlichen Projekt zur Routine.

### Egress-Monitoring

**Egress-Monitoring** beobachtet den Datenverkehr, der die Organisation verlässt. Es sucht nach großen oder ungewöhnlichen Uploads, Verbindungen zu neuen oder verdächtigen Zielen, DNS-Tunneling sowie Daten, die sensiblen Mustern entsprechen. Werkzeuge für **Data Loss Prevention (DLP)** prüfen Inhalte, die über E-Mail, Web und Endpunkte abfließen. Im Szenario war ein großer ausgehender Datentransfer von einem Dateiserver in der Nacht das deutlichste Signal.

### Threat Intelligence

**Threat Intelligence** liefert Informationen über Angreifer, ihre Techniken sowie Indikatoren wie schädliche IP-Adressen, Domains und Dateihashes. Sie kann strategisch (Trends für Führungskräfte), operativ (Kampagnen), taktisch (Techniken) oder technisch (Indikatoren) sein. Intelligence macht Erkennungsregeln treffsicherer und hilft bei der Priorisierung von Alarmen. Threat Hunting nutzt Intelligence und Hypothesen, um nach Angreifern zu suchen, die keine Alarme ausgelöst haben.

### UEBA

**User and Entity Behavior Analytics (UEBA)** erstellt Baselines des normalen Verhaltens für Benutzer, Hosts und Dienstkonten und meldet Abweichungen: ein Benutzer, der deutlich mehr Dateien als üblich herunterlädt, ein Dienstkonto, das sich interaktiv anmeldet, oder Anmeldungen zu ungewöhnlichen Zeiten. UEBA hilft, Insider und Angreifer mit gültigen Zugangsdaten zu erkennen.

### Vergleich

| Fähigkeit | Zentrale Frage, die sie beantwortet |
|---|---|
| Log-Management | Haben wir vertrauenswürdige Aufzeichnungen darüber, was geschehen ist? |
| SIEM | Welche Ereignisse über Systeme hinweg gehören zusammen und erfordern Aufmerksamkeit? |
| SOAR | Wie reagieren wir schnell und konsistent? |
| IDS / IPS | Ist bekannter oder ungewöhnlicher Angriffsverkehr vorhanden, und können wir ihn blockieren? |
| Egress-Monitoring und DLP | Verlassen Daten die Organisation, die nicht abfließen dürfen? |
| Threat Intelligence | Wer greift uns wahrscheinlich an und auf welche Weise? |
| UEBA | Verhält sich jemand anders als gewöhnlich? |

## So funktioniert es in der Praxis

### Neuaufbau des Programms beim Versicherer

```text
Dem SIEM hinzugefügte Quellen: VPN, Domänencontroller, Cloud-IdP, Dateiserver (Audit),
  EDR, Proxy, DNS, Firewall, E-Mail-Gateway, PAM
Aufbewahrung: 90 Tage durchsuchbar, 1 Jahr archiviert (durch Rechtsabteilung bestätigt)
Zeit: NTP auf allen Quellen; SIEM alarmiert bei Quellen, die nicht mehr senden
Erkennungsanwendungsfälle (erste 10):
  1. VPN-Anmeldung aus neuem Land + neuem Gerät
  2. Neues Mitglied in privilegierten Gruppen ohne Change-Ticket
  3. Kontoerstellung durch Nicht-IAM-Administrator
  4. Erstellung großer Archivdateien auf Dateiservern
  5. Ausgehende Übertragung > 2 GB von einem Server an ein neues Ziel
  6. Interaktive Anmeldung eines Dienstkontos
  7. Unmögliche Reisezeit (Impossible Travel) bei beliebigem Benutzer
  8. Bekannt schädliche Indikatoren aus Threat-Intelligence-Feeds
  9. EDR-Alarme mit hohem Schweregrad
 10. Protokollquelle länger als 1 Stunde stumm
SOAR-Playbook für Anwendungsfall 2: mit Ticketabfrage anreichern; falls kein Ticket vorhanden,
  Kontoänderung deaktivieren, Bereitschaftsanalysten benachrichtigen
```

### Überprüfen, ob die Erkennung funktioniert

Das Team simuliert jedes Quartal Angriffsschritte und prüft, welche Anwendungsfälle ausgelöst haben, wie schnell dies geschah und ob ein Analyst reagiert hat.

:::predict Das SIEM empfängt Firewall-Ereignisse, doch Verzeichnis-Auditprotokolle treffen jeden Abend nicht mehr ein. Der Alarm für neue privilegierte Konten benötigt beide Quellen. Was sollte die für die Überwachung verantwortliche Person vor einer Anpassung des Alarms tun?
Die verantwortliche Person sollte die Erfassung der Verzeichnisprotokolle wiederherstellen und überprüfen, Zeitsynchronisierung und Aufbewahrung kontrollieren und künftig Alarm auslösen lassen, wenn eine Quelle verstummt. Die Regel kann eine Privilegienänderung nicht mit einem Ereignis an der Netzwerkgrenze abgleichen, wenn eine Quelle fehlt. Die Analysten sollten den vollständigen Ablauf mit einer genehmigten Kontoänderung in einem kontrollierten Zeitfenster testen, den Eingang des Ereignisses mit korrektem Zeitstempel bestätigen und dokumentieren, wer den Alarm erhält. Das Team sollte die Zugriffsrechte auf die zentral gespeicherten Protokolle so schützen, dass eine überwachte Systemadministration die einzigen Belege nicht unbemerkt entfernen kann. Erst wenn die Datenqualität gesichert ist, sollten die Analysten Schwellenwerte anpassen und Fehlalarme prüfen. Eine nützliche Betriebskennzahl ist der Anteil der erforderlichen Quellen, die planmäßig melden, zusammen mit der Reaktionszeit auf Alarme. So wird der Zustand der Überwachung sichtbar, statt davon auszugehen, dass ein installierter Konnektor funktioniert. Vergleichen Sie das letzte Verzeichnisereignis an der Quelle mit dem zuletzt beim SIEM eingegangenen Ereignis. Bewahren Sie beide Zeitstempel zusammen mit dem Vorfall auf, damit die nächste Schicht bestätigen kann, dass die Lücke geschlossen ist.
:::

```oca-lab
{
  "id": "cissp-72-log-triage",
  "type": "branch",
  "title": "Aussagekräftige Überwachungsbelege wiederherstellen",
  "start": "source",
  "nodes": {
    "source": {
      "prompt": "Der Alarm für privilegierte Konten benötigt Verzeichnis- und Firewall-Ereignisse. Verzeichnisprotokolle treffen jedoch seit 18:00 Uhr nicht mehr ein. Was ist die erste Maßnahme?",
      "choices": [
        {
          "label": "Den Alarmschwellenwert senken, um die fehlenden Ereignisse auszugleichen.",
          "verdict": "avoid",
          "outcome": "Die fehlenden Belege bleiben weiterhin nicht verfügbar.",
          "explain": "Änderungen an Schwellenwerten können eine verstummte Quelle nicht ersetzen."
        },
        {
          "label": "Den Verzeichnissammler prüfen und die verifizierte Übermittlung wiederherstellen.",
          "verdict": "best",
          "outcome": "Die Regel kann beide erforderlichen Ereignisquellen verwenden.",
          "explain": "Der Abgleich erfordert vollständige und rechtzeitig eingehende Daten.",
          "next": "alert"
        }
      ]
    },
    "alert": {
      "prompt": "Die Erfassung ist wiederhergestellt. Wie sollte das Team bestätigen, dass der Alarm funktioniert?",
      "choices": [
        {
          "label": "Davon ausgehen, dass der Konnektorstatus die Wirksamkeit des Alarms belegt.",
          "verdict": "avoid",
          "outcome": "Dem Team fehlen Belege dafür, dass Abgleich oder Weiterleitung funktionieren.",
          "explain": "Ein funktionierender Konnektor allein prüft den Anwendungsfall nicht."
        },
        {
          "label": "Eine genehmigte Teständerung durchführen und Ereignis, Zeitstempel, Alarm und Weiterleitung an die Analysten überprüfen.",
          "verdict": "best",
          "outcome": "Der vollständige Erkennungspfad ist nachgewiesen.",
          "explain": "Ein kontrollierter Test prüft Daten und Reaktion gemeinsam."
        }
      ]
    }
  }
}
```

:::warning Häufige Fehler
- **Ein SIEM kaufen, bevor feststeht, was protokolliert werden soll.** Ohne die richtigen Quellen findet die Korrelation nichts.
- **Zu kurze Aufbewahrungsfristen.** Angreifer bleiben oft wochenlang; Protokolle müssen länger vorgehalten werden.
- **Nicht synchronisierte Uhren.** Zeitachsen lassen sich dann nicht mehr rekonstruieren.
- **Alarmfluten ohne Feintuning.** Analysten ignorieren verrauschte Regeln; Regeln müssen abgestimmt und priorisiert werden.
- **Ausgehenden Verkehr ignorieren.** Die Exfiltration ist häufig der sichtbarste Schritt.
- **Keine Überwachung der Überwachung.** Stumme Protokollquellen müssen Alarme auslösen.
:::

:::exam-lens Prüfungsschwerpunkt
- Anforderungen an das Log-Management beschreiben: Quellen, Zentralisierung, Zeitsynchronisation, Integrität und Aufbewahrung.
- SIEM-Korrelation, SOAR-Automatisierung sowie IDS/IPS-Erkennungsmethoden erklären.
- Egress-Monitoring, DLP und UEBA zur Erkennung von Datendiebstahl und Insidern erläutern.
- Arten von Threat Intelligence und deren Einsatz in Erkennung und Hunting beschreiben.
:::

## Zusammenfassung

- Überwachung beginnt mit guten Protokollen: die richtigen Quellen, zentrale Sammlung, synchronisierte Uhren, geschützte Integrität und ausreichende Aufbewahrung.
- SIEM korreliert Ereignisse über Quellen hinweg; SOAR automatisiert Reaktions-Playbooks.
- Signaturbasierte Erkennung findet bekannte Angriffe; anomaliebasierte Erkennung kann neue Angriffe aufdecken.
- Egress-Monitoring und DLP überwachen Daten, die die Organisation verlassen.
- Threat Intelligence und UEBA machen die Erkennung treffsicher und decken den Missbrauch gültiger Konten auf.
- Testen Sie die Erkennung regelmäßig und lösen Sie Alarme aus, wenn Protokollquellen verstummen.
