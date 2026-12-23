---
exam: lfcs
lang: de
id: lfcs-l-032
title: Ressourcenlimits für Sitzungen und Dienste anwenden
summary: Wählen Sie PAM-Limits, Shell-Limits oder systemd-Steuerungen entsprechend dem Prozessumfang aus und überprüfen Sie
  die wirksame Einstellung.
---

:::brief Unterschiedliche Limits für Shells und Build-Worker setzen
Ein Build-Konto startet während eines nächtlichen Auftrags viele Compiler-Prozesse, und ein interaktiver Benutzer öffnet gelegentlich zu viele Dateien. Der Dienstverantwortliche bittet um eine zuverlässige Obergrenze, ohne andere Benutzer zu beeinflussen oder ein Limit für eine Shell-Sitzung mit einer dienstweiten Speichersteuerung zu verwechseln. Der Administrator muss die Richtlinienebene auswählen, sie über den unterstützten Mechanismus des Systems anwenden und einen neu erstellten Prozess testen.
:::

## PAM-Sitzungslimits und systemd-Dienstvorgaben

### Was ein Ressourcenlimit steuert

Linux stellt Prozessressourcenlimits über die Schnittstellen `getrlimit` und `setrlimit` bereit. Für anwendbare Limits hat ein Prozess weiche und harte Werte. Der weiche Wert ist das aktuell durchsetzbare Limit; ein nicht privilegierter Prozess kann ihn im Allgemeinen nur bis zu seinem harten Wert erhöhen. Der harte Wert ist die Obergrenze, über die ein nicht privilegierter Prozess das Limit nicht erhöhen kann. Ein Kindprozess übernimmt Ressourcenlimits bei seiner Erstellung. Daher kann ein vor dem Start eines Programms gesetztes Limit dieses Programm und seine Nachkommen einschränken. Bestehende Prozesse erhalten ein neues Limit nicht rückwirkend, nur weil ein Administrator eine Konfigurationsdatei bearbeitet hat.

`nofile` steuert die Anzahl der Dateideskriptoren, die einem Prozess zur Verfügung stehen. `nproc` ist unter Linux ein Prozesslimit pro realer Benutzer-ID und keine allgemeine CPU-Quote. `core` steuert die Größe von Core-Dumps. `fsize` begrenzt die Größe der Dateien, die ein Prozess erstellen darf. `cpu` gibt eine maximale CPU-Zeit in Minuten an, statt eines Prozentsatzes der Prozessorleistung. Ein Limit löst nicht immer das Betriebsproblem, das zu seiner Einführung geführt hat: Beispielsweise begrenzt `nofile` nicht die Anzahl der Netzwerkverbindungen, wenn jede Verbindung keinen Dateideskriptor verwendet, und `nproc` reserviert keine CPU-Zeit.

### PAM-Sitzungslimits

Das Linux-PAM-Modul `pam_limits` liest standardmäßig `/etc/security/limits.conf` und kann auch Konfigurationsfragmente aus `/etc/security/limits.d/` einlesen. Es wendet Limits während einer PAM-Sitzung nur dann an, wenn der Sitzungskonfigurationsstapel des betreffenden Dienstes das Modul aufruft. Eine Zeile in `limits.conf` ist kein ausreichender Beleg dafür, dass SSH, eine Desktop-Anmeldung oder ein Batchdienst das Modul tatsächlich verwendet. Überprüfen Sie den PAM-Stapel des Zugangspunkts, den Sie ändern.

Eine Regel hat vier Felder: einen Benutzer- oder Gruppenauswähler, einen Limittyp, ein Ressourcenmerkmal und einen Wert. Der Auswähler kann einen Benutzer, eine Gruppe mit `@group` oder einen Platzhalter angeben. Der Typ ist gewöhnlich `soft`, `hard` oder `-` für beide Werte. Das Merkmal benennt die Ressource, etwa `nofile` oder `nproc`. Fragmente werden in lexikalischer Reihenfolge eingelesen. Prüfen Sie daher vorhandene Fragmente und ihre Reihenfolge, bevor Sie eine Regel hinzufügen, die sich mit einem anderen Auswähler überschneiden könnte.

PAM-Limits gelten für Anmeldesitzungen. Sie bilden keine allgemeine cgroup für alle Prozesse eines Benutzers und werden möglicherweise nicht auf einen von PID 1 gestarteten Systemdienst angewendet. Außerdem ändern sie die Limits bestehender Sitzungen nicht. Hat ein Benutzer nach einer Konfigurationsänderung noch eine alte Shell geöffnet, benötigt er eine neue Sitzung, damit die neuen Werte gelten. Verwenden Sie `ulimit -a` oder `prlimit --pid PID`, um Prozesslimits zu prüfen, und untersuchen Sie den PAM-Pfad des Zieldienstes, wenn das beobachtete Ergebnis von der beabsichtigten Regel abweicht.

### Shell-Builtins und systemd-Dienststeuerungen

Das Bash-Builtin `ulimit` zeigt Limits in der aktuellen Shell an oder ändert sie. Es eignet sich für einen einmaligen Befehl oder zum Testen der Vererbung: Legen Sie einen Wert in einer Shell fest, starten Sie einen Kindprozess und prüfen Sie dessen Limits. Ein interaktiv gesetzter Wert bleibt bei künftigen Anmeldungen nicht dauerhaft bestehen. Eine Startdatei kann ausgewählte Limits für diese Shell festlegen, ist aber keine geeignete Richtlinie für alle Dienste oder Benutzer. Die Formen `ulimit -H` und `ulimit -S` wählen harte und weiche Werte aus, während `ulimit -a` die aktuellen Limits ausgibt.

Die Steuerung von Systemd-Dienstressourcen ist ein separater Mechanismus. Unit-Einstellungen wie `TasksMax=`, `CPUQuota=` und `MemoryMax=` konfigurieren cgroup-Steuerungen für einen Dienst und seine Prozesse. Diese Steuerungen können auf eine Dienstgrenze angewendet werden. Das ist oft der richtige Weg, einen Daemon unabhängig von menschlichen Anmeldesitzungen einzuschränken. `MemoryHigh=` wendet Speicherdruck und Drosselung als primäre Steuerung an; `MemoryMax=` ist eine absolute Obergrenze und kann innerhalb der Unit zu einem Out-of-Memory-Kill führen, wenn sich die Nutzung nicht begrenzen lässt. Für eine Unit gelten außerdem von übergeordneten Slices übernommene Limits. Daher kann ein wirksamer Wert strenger als die lokale Einstellung sein.

| Anforderung | Geeigneter Mechanismus | Zu überprüfender Umfang |
|---|---|---|
| Offene Dateien für neue PAM-Anmeldungen einer Gruppe begrenzen | `pam_limits`-Regel wie `@build soft nofile 4096` | PAM-Sitzungsstapel, neue Anmeldung, weiche und harte Werte |
| Ein Limit für einen einzelnen Befehl testen | Shell-`ulimit` vor dem Start des Befehls | Aktuelle Shell und Kindprozess |
| Speichernutzung eines Daemons begrenzen | systemd-`MemoryHigh=` und möglicherweise `MemoryMax=` | Unit- und übergeordnete Slice-cgroup-Einstellungen |
| Von einem Dienst erstellte Tasks begrenzen | systemd-`TasksMax=` | Prozessbaum der Unit mit geerbten Steuerungen |
| CPU-Anteil oder CPU-Quote eines Benutzers begrenzen | systemd-CPU-Steuerungen oder Scheduler-Richtlinie | Dienst-/cgroup-Workload, nicht `ulimit -u` |

## Interaktive und verwaltete Prozesse vergleichen

Das Build-Konto benötigt für neue PAM-Sitzungen ein weiches Limit für offene Dateien. Prüfen Sie zunächst die aktive Richtlinie und die PAM-Integration des Anmeldedienstes. Fügen Sie dann ein eigenes Fragment hinzu, zum Beispiel `/etc/security/limits.d/60-build.conf`:

```text
@build soft nofile 4096
@build hard nofile 8192
```

Dieses Beispiel legt für Mitglieder der Gruppe `build` unterschiedliche weiche und harte Obergrenzen fest. Die gewählten Werte sind lokale Richtlinien und keine universellen Standardwerte. Der harte Wert sollte hoch genug sein, um den vorgesehenen weichen Wert zuzulassen, aber nicht so hoch, dass er die Kapazitätsplanung untergräbt. Bestätigen Sie mit `id buildbot`, dass das Konto der Gruppe angehört, und prüfen Sie vorhandene Dateien auf später geltende passende Regeln. Prüfen Sie, ob die relevante PAM-Konfiguration `session required pam_limits.so` enthält; fügen Sie nicht blind doppelte PAM-Zeilen für mehrere Dienste hinzu.

Eine aktuelle Shell bleibt unverändert. Öffnen Sie eine neue Anmeldesitzung als `buildbot` und überprüfen Sie:

```bash
ulimit -Sn
ulimit -Hn
ulimit -a
```

Der erste Befehl gibt das weiche Limit für offene Dateien aus, der zweite den harten Wert. Stimmen die Werte nicht mit den Erwartungen überein, prüfen Sie den tatsächlichen Anmeldedienst, den PAM-Sitzungsstapel, die Gruppenmitgliedschaft zum Zeitpunkt der Sitzungserstellung, passende Regeln und ob ein späteres Fragment den wirksamen Wert ändert. Ein mit `su`, SSH, einem Desktop-Manager oder einem Scheduler gestarteter Befehl kann unterschiedliche PAM-Pfade durchlaufen. Schließen Sie nicht auf eine fehlgeschlagene Regel, bevor Sie denselben Zugangspfad getestet haben, den die Produktionsumgebung verwendet.

Legen Sie für einen von systemd verwalteten Worker eine Richtlinie auf Diensteebene fest, statt sich auf die Anmeldeumgebung des Betreibers zu verlassen. Ein Drop-in könnte Folgendes enthalten:

```ini
[Service]
TasksMax=256
MemoryHigh=2G
MemoryMax=2500M
```

Führen Sie nach dem Speichern des Drop-ins `systemctl daemon-reload` aus, starten Sie den Dienst nach Genehmigung neu und prüfen Sie dann mit `systemctl show compiler.service --property=TasksMax --property=MemoryHigh --property=MemoryMax` die Unit-Eigenschaften. `systemd-cgtop` kann die Ressourcennutzung nach cgroup anzeigen. Prüfen Sie vor der Wahl der Werte das übergeordnete Slice und den Arbeitsspeicher des Hosts. An der oberen Grenze kann die Rückgewinnung von Speicher den Prozess verlangsamen; beim Maximum kann es in der Unit zu einem OOM-Kill kommen. Überwachen Sie nach der Bereitstellung den Zustand des Dienstes.

Testen Sie eine neue Regel mit einem entbehrlichen Konto oder Dienst, prüfen Sie dessen wirksamen Wert und führen Sie einen harmlosen Workload nahe der Grenze aus. Dokumentieren Sie das erwartete Verhalten und einen Schritt zum Zurücksetzen.

Das Handbuch zu systemd 257 dokumentiert die Paarform für Soft- und Hard-Limit in `LimitNOFILE=`. Ein Dienst kann `LimitNOFILE=4096:8192` verwenden, wenn seine Anforderungen und die Anwendung diese Werte unterstützen. Damit gelten beim nächsten Start Prozesslimits für den Dienst. Sie stellen kein gemeinsames Deskriptorlimit für alle Prozesse dar. Prüfe nach dem verwalteten Neustart die Limits des tatsächlichen Workers und einen repräsentativen Arbeitsablauf.

## Limits am falschen Startpunkt

- **limits.conf bearbeiten und eine alte Shell prüfen.** Bestehende Prozesse behalten die Limits, die sie geerbt haben. Testen Sie mit einer neuen Sitzung oder einem neu gestarteten Dienstprozess.
- **Annehmen, dass PAM-Limits jeden Zugangspunkt betreffen.** Der relevante PAM-Sitzungsstapel muss `pam_limits` aufrufen. Prüfen Sie die Konfiguration, die von der tatsächlichen Anmeldemethode verwendet wird.
- **Nur einen weichen Wert festlegen, ohne den harten Wert zu berücksichtigen.** Ein nicht privilegierter Prozess kann den weichen Wert nicht über die harte Obergrenze hinaus erhöhen. Legen Sie bei Bedarf beide Werte bewusst fest.
- **`nproc` als Steuerung des CPU-Prozentsatzes verwenden.** Unter Linux begrenzt es die Prozessanzahl pro realer Benutzer-ID. Verwenden Sie für die CPU-Zuteilung einen Scheduler oder eine cgroup-CPU-Steuerung.
- **Ein Benutzerprofil verwenden, um einen Systemdienst einzuschränken.** Dienste werden vom Dienstmanager gestartet. Legen Sie dienstweite Steuerungen in der Unit oder einem geeigneten Slice fest.
- **Eine Speicherobergrenze als sanfte Drosselung behandeln.** `MemoryMax` ist eine absolute Schutzmaßnahme und kann einen OOM-Kill auslösen. Verwenden Sie `MemoryHigh` als primäre Steuerung des Speicherdrucks, wo es geeignet ist, und beobachten Sie den Workload.

:::exam-lens Ressourcenlimits und cgroup-Vorgaben
- Lesen Sie Auswähler, weichen oder harten Typ, Ressourcenmerkmal und Wert einer Limitregel.
- Erklären Sie, warum PAM-Konfiguration und eine neue Sitzung erforderlich sind, damit Sitzungslimits wirksam werden.
- Unterscheiden Sie Prozesslimits wie `nofile` und `nproc` von cgroup-Steuerungen für CPU, Speicher oder Tasks eines Dienstes.
- Prüfen Sie die wirksamen Werte für den Prozess oder die Unit, die den Workload tatsächlich ausführt.
:::

## Werte des gestarteten Prozesses prüfen

- Prozesslimits werden bei der Erstellung an einen Kindprozess vererbt und ändern sich für bestehende Prozesse nicht rückwirkend.
- `pam_limits` wendet Ressourcenlimits während konfigurierter PAM-Sitzungen mithilfe von limits.conf und Fragmenten an.
- Bash-`ulimit` eignet sich für die aktuelle Shell und ihre Kindprozesse, während die PAM-Richtlinie für berechtigte neue Sitzungen gilt.
- systemd-cgroup-Steuerungen sind gewöhnlich die richtige Grenze für Richtlinien zu Tasks, CPU und Speicher eines Daemons.
- Prüfen Sie nach jeder Änderung die wirksame Konfiguration, den Startpfad, übergeordnete Steuerungen und das Verhalten des Workloads.
