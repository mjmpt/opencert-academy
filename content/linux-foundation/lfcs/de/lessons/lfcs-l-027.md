---
exam: lfcs
lang: de
id: lfcs-l-027
title: Anwendungsbeschränkungen von Prozesslimits bis zur Dienstkonfiguration zurückverfolgen
summary: Diagnostizieren, warum ein Dienst keine Dateien öffnen oder Worker starten kann, indem Prozessressourcenlimits, Anmelderichtlinien
  und die Konfiguration des Dienstmanagers getrennt betrachtet werden.
---

:::brief Worker-Prozesse erreichen das Dateideskriptorlimit
Ein regionaler Gehaltsabrechnungsdienst beginnt, Anfragen abzulehnen, nachdem eine Bereitstellung die Anzahl seiner Worker erhöht hat. In den Protokollen steht „zu viele offene Dateien“, während dem Dienst weiterhin Arbeitsspeicher und CPU zur Verfügung stehen. Die Administratorin oder der Administrator im Bereitschaftsdienst muss feststellen, welches Limit der Prozess übernommen hat, woher dieser Wert stammt und wie sich das Limit dauerhaft korrigieren lässt, ohne die Limits für andere Benutzer zu erhöhen.
:::

## Prozesslimits und Dienstvorgaben

### Limits sind Eigenschaften eines laufenden Prozesses

Linux-Ressourcenlimits werden vom Kernel für jeden Prozess verwaltet. Sie gelten für Ressourcen wie offene Dateideskriptoren, Prozessanzahl, CPU-Zeit, Adressraum und Stackgröße. Ein Befehl, der die Limits einer Shell ausgibt, zeigt die Limits dieser Shell und ihrer künftigen Kindprozesse an. Er beschreibt nicht automatisch einen Daemon, der zuvor von systemd, einer Containerlaufzeitumgebung oder einem anderen Supervisor gestartet wurde. Diagnostizieren Sie den tatsächlichen Dienstprozess, bevor Sie Richtlinien ändern.

Für jede Ressource gibt es im Allgemeinen ein Softlimit und ein Hardlimit. Der Softwert ist der aktuelle Schwellenwert, auf den Anwendungen treffen. Der Hardwert ist eine Obergrenze, über die ein nicht privilegierter Prozess sein Limit nicht erhöhen kann. Ein Prozess kann sein Softlimit senken und bis zur Hardlimit-Obergrenze erhöhen. Eine privilegierte Administratorin oder ein privilegierter Administrator kann beim Start eines Prozesses beide Werte festlegen, vorbehaltlich der Regeln des Kernels und des Dienstmanagers. Ein angezeigter Wert von `unlimited` bedeutet, dass dieses bestimmte Ressourcenlimit keine endliche Grenze festlegt. Das bedeutet nicht, dass der Host über unendlichen Arbeitsspeicher, unendlich viele Dateideskriptoren oder Prozessplätze verfügt.

Ressourcenlimits unterscheiden sich von der Gesamtkapazität des Systems. Eine Erhöhung von `nofile` kann einem Prozess erlauben, mehr Dateideskriptoren zu halten, doch die systemweite Dateitabelle und der Arbeitsspeicher des Hosts bleiben begrenzt. Eine Erhöhung von `nproc` schafft keine zusätzliche CPU-Kapazität. Ein Limit ist eine Einschränkung neben Anwendungskonfiguration, Kernelrichtlinien, cgroup-Steuerungen und physischen Ressourcen. Stellen Sie sicher, dass der beobachtete Fehler zum Limit passt, bevor Sie es ändern.

### Richtlinienquelle ermitteln

Interaktive Anmeldesitzungen erhalten Limits üblicherweise über das PAM-Modul `pam_limits`. Seine Konfiguration verwendet vier Felder: Domäne, Typ, Element und Wert. Eine Domäne kann einen Benutzer oder eine Gruppe angeben. Der Typ legt einen Softwert, einen Hardwert oder beide fest. Das Element benennt die Ressource, zum Beispiel `nofile` oder `nproc`. Der Wert gibt den konfigurierten Schwellenwert an. Das Modul liest `/etc/security/limits.conf` und Konfigurationsdateien in `/etc/security/limits.d`, wenn der PAM-Stack es aufruft.

Diese Einstellungen gelten pro Anmeldesitzung. Eine Änderung eines PAM-Limits wirkt sich nicht rückwirkend auf bereits laufende Prozesse aus. Ein direkt von systemd gestarteter Dienst durchläuft möglicherweise nicht denselben Anmeldepfad wie eine SSH-Sitzung. Eigenschaften einer systemd-Unit können Ressourcensteuerungen für Dienste festlegen, und cgroups können zusätzliche Limits auferlegen. Prüfen Sie daher die tatsächlichen Limits des Prozesses und seinen Startmechanismus. Gehen Sie nicht davon aus, dass eine Änderung an `limits.conf` für jeden Daemon gilt.

`ulimit` ist in vielen Shells ein integrierter Shell-Befehl. Er zeigt Limits für den Shell-Prozess an oder ändert sie. Kindprozesse übernehmen die geltenden Limits. Der Befehl eignet sich für einen kontrollierten Test, ändert aber nicht den Prozess eines anderen Dienstes. `prlimit` kann einen Prozess anhand seiner PID untersuchen und einen Befehl mit ausgewählten Limits starten. Verwenden Sie es, um den laufenden Dienst mit einem Testprozess zu vergleichen. Beachten Sie dabei, dass die Änderung eines laufenden Produktionsprozesses eine betriebliche Änderung darstellt.

### Symptome einer Ressourcenprüfung zuordnen

„Zu viele offene Dateien“ kann darauf hinweisen, dass ein Prozess sein Softlimit für `nofile` erreicht hat. Ursache können auch ein Dateideskriptorleck, ein unerwartetes Verkehrsmuster oder ein veralteter Socket sein. Prüfen Sie gemeinsam das Prozesslimit und die Anzahl der Dateideskriptoren. Ein niedriges aktuelles Limit bei einer Auslastung nahe diesem Wert stützt die Diagnose eines Limitproblems. Ein hohes Limit bei einer weit darunterliegenden Auslastung deutet auf eine andere Ursache oder einen anderen als den gemessenen Prozess hin.

Ein Fehler beim Erstellen von Workern kann mit `nproc`, einer Speicherzuweisung, einem cgroup-Prozesslimit oder Anwendungseinstellungen für Worker zusammenhängen. CPU-Drosselung wird nicht mit `nproc` gemessen. Ein Prozess kann außerdem möglicherweise keine Worker erstellen, weil die Anwendung keinen Arbeitsspeicher mehr hat, selbst wenn die Prozesslimits großzügig erscheinen. Vergleichen Sie Zeitstempel, Dienstprotokolle, Prozessstatus und Kernelmeldungen, anstatt eine Limiterhöhung als erste Maßnahme zu behandeln.

## Laufende PID und Startkonfiguration vergleichen

Eine Dienstadministratorin oder ein Dienstadministrator erhält ein Ticket mit der PID 2480 und der Meldung „zu viele offene Dateien“. Prüfen Sie zuerst die aktuellen Limits des Prozesses. `prlimit` akzeptiert eine PID und kann alle Ressourcen oder eine ausgewählte Ressource anzeigen.

```sh
sudo prlimit --pid 2480
sudo prlimit --pid 2480 --nofile
```

Vergleichen Sie die Soft- und Hardwerte von `nofile` mit der aktuellen Anzahl geöffneter Dateideskriptoren. Unter Linux können Prozessdeskriptoren in `/proc/<pid>/fd` gezählt werden. Dies ist eine Beobachtung und keine Richtlinieneinstellung. Halten Sie PID, Dienst-Unit, Limitwerte und Zeitstempel fest. Bestätigen Sie, dass PID 2480 zum fehlerhaften Dienst gehört und nicht durch einen Neustart ersetzt wurde.

Prüfen Sie als Nächstes den Startkontext. Wenn systemd den Dienst verwaltet, ermitteln Sie die Unit und prüfen Sie ihre wirksamen Eigenschaften und Drop-in-Dateien mit den vom Host unterstützten systemd-Werkzeugen. Startet ein geplanter Auftrag oder Container den Dienst, untersuchen Sie dessen Starter und Ressourcensteuerungen. Prüfen Sie bei einer interaktiven Benutzersitzung die PAM-Konfiguration, einschließlich der Hauptdatei für Limits und der zutreffenden ergänzenden Dateien. Stellen Sie fest, ob der Anmeldestack tatsächlich `pam_limits` enthält.

Eine eng begrenzte PAM-Regel könnte so aussehen:

```text
payroll soft nofile 4096
payroll hard nofile 8192
```

Benutzername und Werte sind Beispiele und keine allgemeingültigen Empfehlungen. Der Softschwellenwert ist der übliche Betriebswert. Der Hardwert ist das Maximum, das der Benutzerprozess ohne zusätzliche Berechtigungen anfordern kann. Stimmen Sie den Ressourcenbedarf mit der Anwendungsverantwortlichen oder dem Anwendungsverantwortlichen und den Kapazitätsdaten des Hosts ab. Eine großzügige Dateideskriptorgrenze kann ein Leck verbergen und die gemeinsam genutzten Kernelressourcen stärker belasten.

Richten Sie nach einer Änderung des Anmeldelimits eine neue Anmeldesitzung ein und prüfen Sie deren Werte. Bestehende Sitzungen behalten ihre übernommenen Limits. Bei einem von systemd verwalteten Dienst verwenden Sie die dokumentierte Ressourcengrenzeneinstellung der systemd-Unit, statt zu erwarten, dass eine PAM-Anmelderegel weitergegeben wird. Wenden Sie die Unit-Änderung gemäß dem Änderungsverfahren des Teams an, laden Sie bei Bedarf die Managerkonfiguration neu, starten Sie den Dienst während des genehmigten Zeitfensters neu und prüfen Sie anschließend die neue Haupt-PID. Vergleichen Sie deren aktuelle Werte mit der beabsichtigten Richtlinie.

Für eine vorübergehende, isolierte Reproduktion starten Sie einen Testbefehl mit einem kontrollierten Limit:

```sh
prlimit --nofile=1024:2048 -- ./worker --check-config
```

Dadurch werden der Testbefehl und seine Nachkommen eingeschränkt. Es handelt sich nicht um eine dauerhafte Dienstkonfiguration. Die Befehlssyntax trennt das ausgewählte Ressourcenlimit von dem auszuführenden Befehl. Prüfen Sie, ob der Testprozess die erwarteten Werte meldet, bevor Sie damit einen Fehler reproduzieren. Starten Sie niemals eine Diagnose in der Produktionsumgebung, wenn der Befehl Schreibvorgänge ausführen oder aktive Abhängigkeiten kontaktieren könnte.

Führen Sie einen Nachweis mit dem beobachteten Prozesslimit, der richtliniengebenden Ebene, der genauen Änderung und der Prüfung nach der Änderung. Ist das Limit bereits hoch, untersuchen Sie erneut das Anwendungsverhalten sowie den Besitz der Dateideskriptoren, das Wachstum der Worker, den Arbeitsspeicher und den cgroup-Status. Ein hilfreicher Vorfallsvermerk erklärt, warum die Änderung die gemessene Einschränkung behebt und wie das Team ein erneutes Auftreten erkennt.

| Steuerung | Geltungsbereich | Typische Verwendung | Wichtige Grenze |
|---|---|---|---|
| `ulimit` | Aktuelle Shell und ihre Kindprozesse | Eine Test-Shell prüfen oder einschränken | Ändert keinen unabhängigen Daemon |
| `prlimit` | Ausgewählter Prozess oder gestarteter Befehl | Aktuelle Limits prüfen oder einen Fehler mit einem Limit reproduzieren | Eine Anpassung im laufenden Betrieb ändert den Prozess, nicht die dauerhafte Richtlinie |
| PAM-Limits | Neue Sitzungen, die den konfigurierten PAM-Stack verwenden | Standardwerte für Anmeldesitzungen von Benutzern oder Gruppen festlegen | Bestehende Sitzungen behalten die übernommenen Werte |
| Limit des Dienstmanagers | Verwaltete Dienst-Unit | Dienstspezifische Startbeschränkungen festlegen | Beschreibt nicht jeden Prozess auf dem Host |

Die util-linux-Referenz zu `prlimit` erlaubt eine Ausgabespaltenliste. Erfasse Ressource, Soft-Limit, Hard-Limit und Einheit für den konkreten Prozess zusammen mit dem Zeitpunkt. Prüfe nach einem kontrollierten Neustart die neue PID mit demselben Befehl. Die ursprüngliche PID kann enden oder neu vergeben werden. Vergleiche die Werte mit den konfigurierten Manager-Limits und der beobachteten Zahl offener Deskriptoren der Anwendung.

```console
$ sudo prlimit --pid 2480 --nofile --output RESOURCE,SOFT,HARD,UNITS
```

## Falsche Limitebene und unwirksame Änderungen

- **Die Administrator-Shell statt des Daemons prüfen.** Fragen Sie die Limits der Dienst-PID ab. Shell-Standards können von einer systemd-Unit abweichen.
- **PAM-Richtlinien für einen systemd-Dienst ändern.** Prüfen Sie zuerst den Startpfad. Konfigurieren Sie den Dienstmanager, wenn er den Daemon verwaltet.
- **Eine Hardlimit-Obergrenze ohne nachgewiesenen Bedarf erhöhen.** Vergleichen Sie die tatsächliche Nutzung, Fehlerprotokolle und Hostkapazität. Legen Sie einen dienstspezifischen, durch Nachweise gestützten Wert fest.
- **Erwarten, dass ein laufender Prozess einen neuen Dateiwert übernimmt.** Starten Sie eine neue Sitzung oder den verwalteten Dienst über den genehmigten Änderungspfad neu.
- **`unlimited` als unbegrenzte Hostkapazität behandeln.** Andere Kernel-, cgroup-, Anwendungs- und Hardwarebeschränkungen bleiben bestehen.
- **`nproc` zur Behebung einer CPU-Sättigung verwenden.** Es begrenzt die Prozessanzahl und nicht die CPU-Planungskapazität. Prüfen Sie die tatsächliche Ressourcendimension des Symptoms.

:::exam-lens Soft-Limits, Hard-Limits und Vererbung
- Soft-Ressourcenlimits von Hardlimit-Obergrenzen unterscheiden.
- Ermitteln, ob Limits für eine Anmeldesitzung, ein Shell-Kindprogramm oder einen verwalteten Dienst gelten.
- Prozessbezogene Nachweise verwenden, um zu prüfen, ob ein Ressourcenlimit einen Anwendungsfehler erklärt.
- Eine gezielte und dauerhafte Konfigurationsebene für den Prozessstarter auswählen.
:::

## Limit des neu gestarteten Prozesses erfassen

- Ressourcenlimits gelten für Prozesse und werden beim Start vererbt.
- Softwerte bestimmen die normale Nutzung, während Hardwerte begrenzen, was ein nicht privilegierter Prozess anfordern kann.
- PAM-Limits gelten für Sitzungen, die `pam_limits` verwenden. Bestehende Sitzungen ändern sich nicht automatisch.
- Prüfen Sie den tatsächlichen Dienstprozess und seinen Supervisor, bevor Sie Richtlinien bearbeiten.
- Prüfen Sie den neuen Prozess nach einem kontrollierten Neustart und bewahren Sie die Nachweise auf.
