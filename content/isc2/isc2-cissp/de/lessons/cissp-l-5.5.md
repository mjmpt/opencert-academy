---
id: cissp-l-5.5
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-5.5
lang: de
title: Den Lebenszyklus für Identitäts- und Zugriffsprovisionierung verwalten
summary: Eintritte, Wechsel und Austritte gesteuert durch maßgebliche Quellen, Zugriffsüberprüfungen, Privilege Creep, Kontrolle von Rechteerweiterungen
  mit PAM und JIT, Servicekonten sowie Rollendefinitionen.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/glossary/term/privileged_account
  title: Privileged account (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - privileged
- url: https://csrc.nist.gov/glossary/term/least_privilege
  title: Least privilege (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - least privilege
- url: https://csrc.nist.gov/glossary/term/just_in_time
  title: Just-in-time (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - just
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
Eine externe Prüferin testet die Funktionstrennung bei einem Distributionsunternehmen. Sie findet einen Mitarbeitenden, der vor zwei Jahren aus der Kreditorenbuchhaltung ins Treasury gewechselt ist. Der Mitarbeitende besitzt weiterhin die Kreditorenrolle, mit der Lieferanten angelegt und bearbeitet werden können, und hat nun zusätzlich die Treasury-Rolle zur Zahlungsfreigabe. Eine Person kann einen fiktiven Lieferanten anlegen und an ihn auszahlen. Niemand hat absichtlich falsch gehandelt: Der Wechselprozess hat den neuen Zugriff hinzugefügt und den alten nie entfernt. Die Prüferin findet außerdem 40 Servicekonten ohne Verantwortlichen sowie ein Domain-Admin-Konto, das sich drei Personen teilen. Der CIO verlangt eine Neugestaltung des Lebenszyklus, die alle drei Feststellungen behebt.
:::

## Was Sie wissen müssen

### Der Identitätslebenszyklus

Identity and Access Management begleitet Personen und Systeme über ihre gesamte Zeit in der Organisation. Die gängige Kurzform lautet **Joiner, Mover, Leaver** (Eintritt, Wechsel, Austritt).

| Phase | Auslöser | Zentrale Maßnahmen |
|---|---|---|
| Joiner (Provisionierung) | Neueinstellung oder Datensatz externer Kräfte im HR- oder Vendor-System | Identität anlegen, Basiszugriff nach Rolle zuweisen, Genehmigung durch Führungskraft und Data Owner für alles darüber hinaus |
| Mover (Wechsel) | Stellenwechsel, Teamwechsel, Beförderung | Neuen Zugriff gewähren und alten Zugriff gleichzeitig entfernen; Funktionstrennung erneut prüfen |
| Leaver (Deprovisionierung) | Kündigung, Vertragsende | Konten deaktivieren, Token, Zertifikate, Schlüssel und Ausweise widerrufen; Dateneigentum übertragen; Geräte einziehen |

Der Lebenszyklus sollte **durch eine maßgebliche Quelle gesteuert** werden, meist das HR-System, damit Änderungen erfolgen, weil sich der Datensatz geändert hat, und nicht, weil jemand daran gedacht hat, ein Ticket zu erstellen.

### Austritte im Detail

Reguläre Austritte werden am Ende ihres letzten Arbeitstages deaktiviert. **Konfliktbehaftete** oder risikoreiche Kündigungen werden während des Kündigungsgesprächs oder unmittelbar davor deaktiviert. Zuerst deaktivieren und erst später löschen, damit Audit-Trails und Dateneigentum geklärt werden können. Der Widerruf muss Fernzugriff, Cloud- und SaaS-Konten, von der Person erstellte API-Schlüssel sowie gemeinsam genutzte Zugangsdaten umfassen, die ihr bekannt waren und daher rotiert werden müssen.

### Privilege Creep

**Privilege Creep** (oder schleichende Rechteansammlung) ist der allmähliche Zugewinn an Rechten über den aktuellen Bedarf hinaus, meist durch Wechsel ohne Rechteentzug und durch befristete Zugriffe, die nie ablaufen. Dies verletzt Least Privilege und erzeugt Konflikte bei der Funktionstrennung, wie im Szenario.

### Zugriffsüberprüfungen von Konten

Regelmäßige Überprüfungen, auch Rezertifizierung oder Attestierung genannt, fordern Verantwortliche auf zu bestätigen, dass jedes Konto und jede Berechtigung noch benötigt wird.

- Benutzerkonten: überprüft durch Führungskräfte oder Data Owner, oft quartalsweise oder halbjährlich.
- Privilegierte Konten: häufiger überprüft und zusätzlich durch eine zweite Instanz wie das Sicherheitsteam.
- Service- und Systemkonten: überprüft durch ihre namentlich benannten Verantwortlichen.

Gute Überprüfungen zeigen den Prüfenden in verständlichen Worten, was jede Berechtigung bedeutet, heben Änderungen und Konflikte hervor und entziehen Zugriff automatisch, wenn Prüfende ablehnen oder nicht antworten. Durchwinken (Rubber-Stamping), bei dem Prüfende alles abnicken, ist die häufigste Fehlerquelle.

### Privileged Access Management

Privilegierte Konten können Systeme verändern, alle Daten lesen oder Kontrollen abschalten. Maßnahmen:

- **Admin-Konten trennen** von täglichen Benutzerkonten.
- **Privileged Access Management (PAM)**: Zugangsdaten in einem Tresor speichern, pro Aufgabe auschecken, nach Nutzung rotieren und Sitzungen aufzeichnen.
- **Just-in-time-Rechteerweiterung (JIT)**: Rechte nach Genehmigung zeitlich begrenzt gewähren und danach automatisch entziehen.
- **Sudo und Delegation** unter Linux und Unix mit Regeln pro Befehl und Protokollierung.
- Keine gemeinsam genutzten Admin-Konten; ist ein gemeinsames Konto unvermeidbar, sorgt der Checkout über PAM für individuelle Nachvollziehbarkeit.

### Servicekonten

Servicekonten führen Anwendungen und geplante Aufgaben aus. Sie besitzen oft weitreichende Rechte, ohne dass ein Mensch zusieht. Kontrollen: ein benannter Verantwortlicher, keine interaktive Anmeldung, Least Privilege, Managed Identities oder automatisch rotierte Geheimnisse, Überwachung auf ungewöhnliche Nutzung sowie Einbeziehung in Überprüfungen.

### Rollendefinitionen und Funktionstrennung

Rollen müssen mit ihren Berechtigungen, einem Verantwortlichen und einer Liste **toxischer Kombinationen** definiert sein: Rechtepaare, die niemals bei einer Person zusammenkommen dürfen, wie Lieferanten anlegen und Zahlungen freigeben. Das Identitätssystem prüft diese Kombinationen bei der Zuweisung und während der Überprüfungen.

### Notfall- und Break-Glass-Konten

Jede Organisation benötigt eine kleine Zahl von Notfallkonten für den Tag, an dem der Identity Provider oder das PAM-System ausfällt. Da diese Konten eine Ausnahme von den normalen Lebenszyklusregeln bilden, brauchen sie eigene Kontrollen: sehr wenige Konten, lange zufällige Passwörter, aufgeteilt zwischen Verwahrern oder in einem versiegelten Tresor abgelegt, keine tägliche Nutzung, Alarme bei jeder Anmeldung und mindestens ein jährlicher Test des Verfahrens. Nach jeder Nutzung wird das Passwort geändert und der Vorgang überprüft.

### Nachweise für Prüfer

Prüfer verlangen Belege, keine Beschreibungen. Bewahren Sie den Genehmigungsnachweis für jede Zugriffserteilung, die Prüfungsergebnisse mit Namen der Prüfenden und Datum, die Entzugsnachweise für Austritte und Wechsel sowie die PAM-Sitzungsprotokolle für privilegierte Tätigkeiten auf. Ein Lebenszyklus, der funktioniert, aber keine Nachweise hinterlässt, fällt im Audit dennoch durch.

## So funktioniert es in der Praxis

### Die Neugestaltung

```text
Joiner:  HR-Datensatz -> Identitätsplattform -> Basisrolle nach Jobcode;
         zusätzliche Zugriffsanfragen brauchen Genehmigung von Führungskraft + Data Owner
Mover:   Änderung des Jobcodes -> neue Rolle gewährt, alte Rolle zum Entzug in 14 Tagen
         vorgemerkt (Übergabezeitraum), SoD-Prüfung blockiert Kreditoren + Treasury bei einer Person
Leaver:  HR-Austritt -> Konten innerhalb derselben Stunde deaktiviert; Ausweis, VPN, SaaS über SCIM;
         API-Schlüssel widerrufen; der Person bekannte gemeinsame Geheimnisse rotiert
Reviews: Führungskräfte quartalsweise für Benutzerzugriffe; Sicherheitsteam monatlich für privilegierte Konten;
         unbeantwortete Prüfelemente nach 10 Tagen automatisch entfernt
Admins:  gemeinsames Domain-Admin-Konto entfernt; drei namentliche Admin-Konten mit
         JIT-Rechteerweiterung über PAM, Sitzungen aufgezeichnet
Service: 40 verwaisten Servicekonten Verantwortliche zugewiesen oder Konten deaktiviert; Geheimnisse rotiert
         und in den Tresor verlagert; interaktive Anmeldung verweigert
```

### Messung des Ergebnisses

| Kennzahl | Vorher | Ziel |
|---|---|---|
| Austritte innerhalb einer Stunde deaktiviert | 60% | 99% |
| Wechselnde mit Entzug alter Rechte innerhalb von 14 Tagen | Unbekannt | 95% |
| Servicekonten mit benanntem Verantwortlichen | 0 von 40 | 100% |
| Offene SoD-Konflikte | 12 | 0, oder dokumentierte Ausnahme mit ausgleichender Kontrolle |

:::predict Eine beschäftigte Person wechselt von der Kreditorenbuchhaltung in die Finanzverwaltung. Die neue Rolle gewährt Zahlungsfreigaben, bevor die alte Rolle entfernt wird. Was sollte die für den Zugriff verantwortliche Person verlangen?
Führen Sie vor Wirksamwerden der neuen Freigabe eine Prüfung auf Funktionstrennung durch und entfernen Sie die Berechtigungen der Kreditorenbuchhaltung im selben kontrollierten Wechsel. Bei einer üblichen Übergabe darf die Person nicht beide Fähigkeiten behalten, nur weil die Systeme zu unterschiedlichen Zeiten aktualisiert werden. Benötigt der Geschäftsbetrieb eine kurze Übergangszeit, müssen Führungskraft und Kontrollverantwortliche eine befristete Ausnahme mit benannter prüfender Person und ausgleichender Überwachung genehmigen. Der Identitätsablauf muss die Erledigung in jedem Zielsystem nachverfolgen, nicht nur die Änderung im zentralen Verzeichnis. Bewahren Sie Anfrage, Genehmigungen, Konfliktprüfung, Bereitstellungsergebnisse und Nachweise der Entfernung gemeinsam auf. Eine regelmäßige Berechtigungsprüfung kann veraltete Rechte aufdecken, ersetzt aber nicht die zeitnahe Bearbeitung eines Rollenwechsels. Verzögert sich die neue Rolle wegen eines Konflikts, leiten Sie den Fall an die verantwortliche Person weiter, die über eine Neugestaltung der Aufgaben oder eine eingeschränkte Ausnahme entscheiden kann. Entfernen Sie die Ausnahme automatisch zum Enddatum und prüfen Sie, ob die alte Berechtigung nicht mehr besteht. So bleibt die Verantwortlichkeit nachvollziehbar und die Ansammlung von Rechten bei Stellenwechseln wird verhindert.
:::

:::warning Häufige Fehler
- **Bei einem Wechsel Zugriff hinzufügen, ohne alten Zugriff zu entfernen.** Das ist die Hauptursache für Privilege Creep.
- **Konten beim Austritt sofort löschen.** Zuerst deaktivieren, damit Audit-Trails und Datenübergabe möglich bleiben.
- **Durchwink-Überprüfungen.** Gestalten Sie Überprüfungen verständlich, fokussiert und verbindlich.
- **Gemeinsam genutzte Admin-Konten.** Sie beseitigen Nachvollziehbarkeit; nutzen Sie namentliche Konten und PAM.
- **Verwaiste Servicekonten.** Jedes Servicekonto braucht einen Verantwortlichen.
- **Identitäten außerhalb des HR-Systems ignorieren.** Auch externe Kräfte, Lieferanten und Bots brauchen Lebenszyklusregeln.
:::

:::exam-lens Prüfungsschwerpunkt
- Joiner-, Mover- und Leaver-Prozesse sowie ihre Kontrollen beschreiben.
- Privilege Creep erklären und zeigen, wie Wechselprozesse und Überprüfungen ihn verhindern.
- Zugriffsüberprüfungen für Benutzer-, privilegierte und Servicekonten gestalten.
- PAM, JIT-Rechteerweiterung und Funktionstrennung auf privilegierte Zugriffe anwenden.
- Servicekonten sicher verwalten.
:::

## Zusammenfassung

- Steuern Sie den Lebenszyklus aus maßgeblichen Quellen: HR für Mitarbeitende, Vendor-Systeme für externe Kräfte.
- Wechselnde müssen alte Zugriffe verlieren, wenn sie neue erhalten.
- Austritte werden zeitnah deaktiviert, konfliktbehaftete Austritte vor oder bei der Bekanntgabe.
- Überprüfungen rezertifizieren Zugriffe; privilegierte Konten werden häufiger geprüft.
- PAM, getrennte Admin-Konten und JIT-Rechteerweiterung kontrollieren Privilegien.
- Servicekonten brauchen Verantwortliche, Least Privilege und verwaltete Geheimnisse.
