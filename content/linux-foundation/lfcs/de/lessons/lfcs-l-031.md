---
exam: lfcs
lang: de
id: lfcs-l-031
title: Vorhersagen und Steuern der Shell-Umgebung eines Benutzers
summary: Verfolgen Sie die Anmeldungs- und interaktiven Startdateien und wenden Sie Umgebungsvariablen dann auf der Ebene
  an, für die sie zuständig sind.
---

:::brief Wartungs-Shell findet OPS_BIN nicht
Ein regionales Supportteam meldet, dass `OPS_BIN` nach einer Konsolenanmeldung verfügbar ist, aber bei Befehlen fehlt, die in einer geplanten Wartungsshell ausgeführt werden. Das Workstation-Image verwendet Bash, während einige Dienstkonten `/bin/sh` verwenden. Der Administrator muss den Shell-Startpfad ermitteln und jede Einstellung dort platzieren, wo sie in den vorgesehenen Sitzungen eingelesen wird.
:::

## Login-Start, vererbte Umgebung und Exporte

### Umgebung und Profile

Eine Umgebung ist die Sammlung von Name-Wert-Paaren, die ein Prozess beim Start erhält. Eine Shell übernimmt ihre anfängliche Umgebung vom übergeordneten Prozess, kann Shell-Variablen hinzufügen und gibt nur exportierte Variablen an Kindprozesse weiter. Beispielsweise erstellt `OPS_BIN=/opt/ops/bin` eine Shell-Variable, während `export OPS_BIN` sie für Befehle, die von dieser Shell gestartet werden, zum Bestandteil der Umgebung macht. Eine Einstellung in einem Profil ändert bereits laufende Prozesse nicht automatisch. Ein Benutzer muss eine neue Shell starten oder die Datei ausdrücklich einlesen, damit die Änderung in dieser Shell wirksam wird.

„Profil“ wird häufig informell für Shell-Startdateien verwendet. Es ist wichtig, zwischen einem Anmeldeprofil und einer Ressourcendatei für interaktive Shells zu unterscheiden. Bash liest in einer interaktiven Anmelde-Shell `/etc/profile` und anschließend die erste lesbare Benutzerdatei, die es unter `~/.bash_profile`, `~/.bash_login` und `~/.profile` findet. Es liest nicht alle drei Benutzerdateien. Eine interaktive Bash-Shell ohne Anmeldung liest `~/.bashrc`. Ein Terminalemulator startet häufig eine interaktive Shell ohne Anmeldung, während eine SSH-Sitzung üblicherweise eine Anmelde-Shell startet. Die tatsächliche Konfiguration kann variieren. Prüfen Sie daher den Aufruf und die Dateien, statt das Verhalten eines Terminals vorauszusetzen.

### Systemweite und benutzerspezifische Konfiguration

Systemadministratoren können allgemein geltende Anmeldeeinstellungen in `/etc/profile` oder, sofern unterstützt, in von der Distribution bereitgestellten Profilfragmenten ablegen. Benutzerspezifische Anmeldeeinstellungen gehören in das ausgewählte Anmeldeprofil des Benutzers. Aliase, interaktive Eingabeaufforderungen, die Einrichtung der Befehlsvervollständigung und Shell-Funktionen gehören normalerweise in `~/.bashrc`, da sie in vielen nicht interaktiven Befehlen keinen sinnvollen Nutzen haben. Ein Anmeldeprofil kann `.bashrc` einlesen, damit die interaktive Konfiguration auch in Anmelde-Shells verfügbar ist. Diese Beziehung ist eine Konvention und keine Garantie: Ein angepasstes `~/.bash_profile` kann darauf verzichten.

Umgebungsvariablen, die eine grafische Desktop-Sitzung, ein Dienstmanager, cron oder ein über eine andere Shell gestartetes Programm benötigt, stammen möglicherweise überhaupt nicht aus Bash-Dateien. Beispielsweise erhält ein systemd-Systemdienst seine Umgebung aus seiner Unit und der Managerkonfiguration, nicht aus `.bashrc` eines menschlichen Bedieners. Cron-Aufträge laufen in der Regel mit einer eingeschränkten Umgebung. Legen Sie eine Einstellung auf der Ebene ab, die den Prozess startet, und verwenden Sie interaktive Startdateien nicht als allgemeine Konfigurationsdatenbank.

### Identität der Anmelde-Shell und sichere Prüfungen

Die für das Konto konfigurierte Anmelde-Shell ist in der Kontendatenbank gespeichert und häufig über `getent passwd username` sichtbar. Eine Shell kann unabhängig von der Standardshell des Kontos im Anmelde- oder Nicht-Anmeldemodus gestartet werden. Bash erkennt einen Anmeldeaufruf am vorangestellten Bindestrich im Aufrufnamen oder an der Option `--login`. Prüfen Sie das Verhalten mit einer neuen Sitzung und untersuchen Sie die Prozessumgebung mit `env` oder `printenv`. Schließen Sie nicht allein daraus, dass ein Wert in der Quelldatei steht, dass die Änderung funktioniert.

`/etc/profile` und Benutzer-Startdateien führen Befehle aus. Ein versehentlicher Syntaxfehler kann Anmeldungen verhindern, und ein unsicherer Eintrag in `PATH` kann dazu führen, dass ein privilegiertes Skript die falsche ausführbare Datei startet. Beschränken Sie systemweite Änderungen auf das Nötige, erhalten Sie bestehende Werte und verwenden Sie für Verwaltungsbefehle absolute Pfade. Auch die Berechtigungen des Benutzer-Homeverzeichnisses und der Startdatei sind wichtig: Ein anderes Konto darf keine Datei ändern können, die später von einem privilegierten Prozess eingelesen wird.

### Unterschiede zwischen Shells

Die Bash-Startregeln gelten nicht für alle Shells. Ein Benutzer, dessen Anmelde-Shell `dash`, `ksh` oder eine andere Implementierung ist, liest möglicherweise andere Dateien. Wird Bash als `sh` aufgerufen, ändert es sein Startverhalten, sodass es dem historischen und POSIX-Shell-Verhalten ähnelt. Nicht interaktive Bash-Skripte verwenden `BASH_ENV`, wenn diese Variable gesetzt ist. Sie lesen `~/.bashrc` nicht automatisch ein. Skripte sollten benötigte Variablen ausdrücklich setzen oder von einem bekannten aufrufenden Prozess erhalten, statt sich auf ein Benutzerprofil zu verlassen.

| Bedarf | Typischer Speicherort in Bash | Geltungsbereich und Einschränkung |
|---|---|---|
| Umgebungsvariable für Anmeldungen | `~/.bash_profile` oder ausgewählte Anmeldedatei | Anmelde-Shells; nur die erste lesbare Benutzer-Anmeldedatei wird gelesen |
| Interaktive Eingabeaufforderung oder Alias | `~/.bashrc` | Interaktive Shells ohne Anmeldung; das Anmeldeprofil kann diese Datei einlesen |
| Systemweite Anmeldevorgaben | `/etc/profile` oder unterstützte Fragmente | Gilt für Anmelde-Shells, abhängig von den Konventionen der Distribution |
| Dienstumgebung | Unit `Environment=` oder eine Umgebungsdatei | Gilt für diesen Dienst, unabhängig von der Shell eines Administrators |
| Skriptanforderung | Zuweisung im Skript oder Umgebung des aufrufenden Prozesses | Ausdrücklich festgelegt und wiederholbar; vermeidet Annahmen über Profile |

## Beide Startumgebungen nachstellen

Das Supportteam bestätigt, dass das interaktive Terminal Bash ausführt. Der Administrator prüft das Konto und testet als betroffener Benutzer beide Shell-Modi:

```bash
getent passwd helpdesk
bash --login -c 'printf "%s\\n" "${OPS_BIN-unset}"'
bash -c 'printf "%s\\n" "${OPS_BIN-unset}"'
```

Der erste Befehl gibt die konfigurierte Shell und das Homeverzeichnis aus. Die beiden Bash-Aufrufe sind nicht interaktiv und bilden daher nicht alle interaktiven Startpfade vollständig nach. Öffnen Sie für einen direkten interaktiven Test ein neues Terminal oder eine SSH-Sitzung und führen Sie dann `printf '%s\n' "$OPS_BIN"` und `env | grep '^OPS_BIN='` aus. Wenn ein Anmeldeprofil den Wert exportiert, er aber im Terminal nicht angezeigt wird, prüfen Sie, ob das Terminal eine Anmelde-Shell startet und ob die ausgewählte Anmeldedatei `.bashrc` einliest.

Der Benutzer benötigt die Einstellung für Bash-Anmeldesitzungen und interaktive Terminals. Ein minimales Anmeldeprofil kann den gemeinsamen Wert festlegen und die interaktive Datei einlesen:

```bash
# ~/.bash_profile
export OPS_BIN="/opt/ops/bin"
export PATH="$OPS_BIN:$PATH"
if [ -r "$HOME/.bashrc" ]; then
    . "$HOME/.bashrc"
fi
```

Dieses Beispiel behält `OPS_BIN` bewusst als benannte Variable bei und nimmt das Verzeichnis zugleich in `PATH` auf. Wenn das Team nur die Variable benötigt und keine Änderungen an der Befehlssuche, entfernen Sie die Zuweisung zu `PATH`. Vermeiden Sie es, denselben Pfad aus beiden Dateien wiederholt anzuhängen. `.bashrc` kann die Eingabeaufforderungs- und Alias-Konfiguration enthalten und sollte bei nicht interaktiver Verwendung keine Ausgabe erzeugen.

Legen Sie die Einstellung für einen Dienst stattdessen in dessen Konfiguration ab. Ein Administrator kann mit `systemctl edit report-worker.service` ein systemd-Drop-in erstellen, einen Abschnitt `[Service]` und `Environment=OPS_BIN=/opt/ops/bin` hinzufügen, anschließend `systemctl daemon-reload` ausführen und den Dienst in einem genehmigten Wartungsfenster neu starten. Prüfen Sie die wirksamen Eigenschaften des Dienstes mit `systemctl show report-worker.service --property=Environment`. Eine Änderung am Shell-Profil allein ändert die Umgebung des Dienstmanagers nicht.

Wenn ein Wert in einer Sitzung vorhanden ist, in einer anderen jedoch fehlt, vergleichen Sie Prozesstyp, Shell, Anmeldestatus, übergeordneten Prozess und Umgebung. Prüfen Sie, ob eine Einstellung exportiert wird, ob eine spätere Datei sie überschreibt und ob die Sitzung nach der Änderung gestartet wurde. Untersuchen Sie bei einer geplanten Aufgabe deren eigene Konfiguration und ihren Befehl, statt jedem Benutzerprofil eine interaktive Einrichtung hinzuzufügen. So lässt sich die Korrektur auf die Komponente eingrenzen, die für die Umgebung zuständig ist.

Das GNU-Bash-Handbuch beschreibt, wie eine nichtinteraktive Shell in ihrer geerbten Umgebung nach `BASH_ENV` sucht und die angegebene Datei lesen kann. Der folgende Test entfernt `OPS_BIN` und `BASH_ENV` nur für einen Befehl und behält die übrige Umgebung bei. Vergleiche diese Ausgangslage mit dem genehmigten Aufruf des geplanten Jobs. Übertrage interaktive Einstellungen nicht allein für ähnliche Umgebungen. Setze die benötigte Variable in der kontrollierten Job-Konfiguration oder einem Wrapper.

```console
$ env -u OPS_BIN -u BASH_ENV bash -c 'printf "%s\n" "${OPS_BIN-unset}"'
unset
```

## Startdateien im falschen Shell-Modus

- **`.bash_profile` bearbeiten und erwarten, dass jedes Terminal die Datei einliest.** Viele Terminalemulatoren starten interaktive Shells ohne Anmeldung, die `.bashrc` einlesen. Prüfen Sie den Shell-Modus und verknüpfen Sie die Dateien bei Bedarf gezielt.
- **Annehmen, dass Bash alle drei Anmeldedateien nacheinander einliest.** Bash verwendet die erste lesbare Datei in der dokumentierten Reihenfolge. Fassen Sie Einstellungen zusammen oder lesen Sie sie gezielt ein, statt doppelte Definitionen zu verteilen.
- **Eine Shell-Variable festlegen, ohne sie zu exportieren.** Die aktuelle Shell sieht sie, aber Kindprogramme möglicherweise nicht. Verwenden Sie `export`, wenn ein Kindprozess den Wert benötigt.
- **`.bashrc` zur Konfiguration eines Daemons verwenden.** Der Dienstmanager startet den Daemon außerhalb der interaktiven Shell des Benutzers. Legen Sie Dienstwerte in einer Unit oder der dafür unterstützten Umgebungsdatei ab.
- **Erwarten, dass eine laufende Shell automatisch neu geladen wird.** Startdateien werden beim Start einer Shell eingelesen. Öffnen Sie eine neue Sitzung oder lesen Sie die passende Datei ein und überprüfen Sie anschließend das Ergebnis.
- **Bash-Regeln als Regeln für jede Shell behandeln.** Prüfen Sie das Konto-Shell-Programm und den Programmaufruf, bevor Sie eine Startdatei auswählen.

:::exam-lens Vorgesehenen Startkontext auswählen
- Unterscheiden Sie eine Anmelde-Shell von einer interaktiven Shell ohne Anmeldung und bestimmen Sie, welche Bash-Dateien sie jeweils einliest.
- Erklären Sie, warum eine Variable exportiert werden muss, wenn ein Kindprozess sie benötigt.
- Wählen Sie zwischen Benutzerprofilen, systemweiter Anmeldekonfiguration, Dienstkonfiguration und ausdrücklichen Skripteinstellungen.
- Überprüfen Sie eine Änderung in einem neu gestarteten Prozess, statt sich allein auf den Dateiinhalt zu verlassen.
:::

## Wert in einem neuen Prozess überprüfen

- Das Bash-Startverhalten hängt davon ab, ob die Shell eine Anmelde-Shell oder interaktiv ist oder als `sh` aufgerufen wird.
- Eine Bash-Anmelde-Shell liest `/etc/profile` und anschließend die erste lesbare Benutzer-Anmeldedatei in der Suchreihenfolge.
- Eine interaktive Bash-Shell ohne Anmeldung liest `~/.bashrc`; ein Anmeldeprofil kann diese Datei gemäß Konvention einlesen.
- Exportieren Sie eine Variable, wenn Kindprozesse sie benötigen, und starten Sie einen neuen Prozess, um eine Profiländerung zu testen.
- Dienste und geplante Aufgaben benötigen Konfiguration auf ihrer eigenen Startebene und dürfen nicht von Annahmen über die Shell eines Benutzers abhängen.
