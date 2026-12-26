---
id: aplus-l-2-1.11
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-1.11]
lang: de
title: "Linux-Grundlagen für Clients: Shell-Befehle, Berechtigungen, Pakete und Dienste"
summary: "So arbeiten Sie auf einem Linux-Desktop oder -Server über die Befehlszeile: Navigation und Dateien, Berechtigungen und Eigentümerschaft, sudo, Paketmanager, Prozesse, Dienste, Netzwerkbefehle sowie Datenträger- und Dateisystemtools."
origin: ai-draft
sources:
  - url: https://www.man7.org/linux/man-pages/man1/chmod.1.html
    title: "chmod(1) Linux manual page"
    checked: 2026-11-24
    expect: ["chmod"]
  - url: https://www.man7.org/linux/man-pages/man8/sudo.8.html
    title: "sudo(8) Linux manual page"
    checked: 2026-11-24
    expect: ["sudo"]
  - url: https://documentation.ubuntu.com/server/how-to/software/package-management/
    title: "Package management (Ubuntu Server documentation)"
    checked: 2026-11-24
    expect: ["apt"]
  - url: https://www.man7.org/linux/man-pages/man1/grep.1.html
    title: "grep(1) Linux manual page"
    checked: 2026-11-24
    expect: ["grep"]
  - url: https://man7.org/linux/man-pages/man1/journalctl.1.html
    title: "journalctl(1) Linux manual page"
    checked: 2026-12-26
    expect: ["--disk-usage", "--vacuum-size"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Der Entwickler-Laptop einer Webagentur läuft unter Ubuntu. Der Entwickler ist im Urlaub, und der Helpdesk muss drei Dinge für eine Kollegin beheben: Ein freigegebenes Skript lässt sich nicht ausführen („Permission denied“), die Festplatte ist fast voll, und ein lokaler Webserverdienst muss nach einer Konfigurationsänderung neu gestartet werden. Der Helpdesk hat noch nie mit Linux gearbeitet. Eine kleine Auswahl an Befehlen deckt all dies ab.
:::

## Was Sie wissen müssen

### Die Shell

Linux-Werkzeuge werden meist in einem **Terminal** mit einer Shell wie **bash** oder zsh ausgeführt. Befehle folgen dem Muster `command -options arguments`. Hilfe erhalten Sie mit `man command` (Handbuchseite) oder `command --help`.

### Navigation und Dateien

| Befehl | Zweck |
|---|---|
| `pwd` | Aktuelles Verzeichnis ausgeben |
| `ls -l` | Dateien mit Details auflisten; `-a` schließt versteckte Dateien ein |
| `cd /var/log` | Verzeichnis wechseln; `cd ~` wechselt ins Home-Verzeichnis |
| `cp`, `mv`, `rm` | Kopieren, verschieben oder umbenennen, löschen (`rm -r` für Ordner; kein Papierkorb) |
| `mkdir` | Verzeichnis erstellen |
| `cat`, `less` | Datei anzeigen; seitenweise durch eine Datei blättern |
| `nano`, `vi` | Textdateien bearbeiten |
| `find /home -name "*.log"` | Dateien nach Namen suchen |
| `grep "error" app.log` | Text in Dateien suchen |

### Berechtigungen und Eigentümerschaft

Jede Datei hat einen **Eigentümer** (user), eine **Gruppe** (group) sowie Berechtigungen für **Eigentümer**, **Gruppe** und **Andere**: Lesen (r=4), Schreiben (w=2) und Ausführen (x=1). `ls -l` zeigt diese an:

```text
-rwxr-x--- 1 dev webteam 2048 Nov 20 deploy.sh
```

- `chmod` ändert Berechtigungen: `chmod 750 deploy.sh` oder `chmod u+x deploy.sh`.
- `chown` ändert Eigentümer und Gruppe: `sudo chown dev:webteam deploy.sh`.

Skripte benötigen das **Ausführungsrecht** (execute), um direkt gestartet zu werden.

### Administrative Rechte

Linux verwendet das Konto **root** für vollständige Kontrolle. Im Alltag führen Benutzer einzelne Befehle als root mit `sudo` aus, das nach dem eigenen Passwort des Benutzers fragt und den Befehl protokolliert. `su` wechselt vollständig zu einem anderen Benutzer (häufig root); vermeiden Sie dauerhaftes Arbeiten als root. Benutzer, die sudo verwenden dürfen, stehen in der sudoers-Konfiguration (oft über eine Gruppe wie `sudo` oder `wheel`).

### Paketverwaltung

Software wird über einen Paketmanager aus Repositories installiert:

- Debian und Ubuntu: `apt` (`sudo apt update`, `sudo apt install package`, `sudo apt upgrade`, `sudo apt remove package`).
- Red Hat, Fedora und ähnliche Systeme: `dnf` (oder älteres `yum`).
- Universelle Formate wie Snap und Flatpak existieren ebenfalls.

### Prozesse und Dienste

- `ps aux` listet Prozesse auf; `top` oder `htop` zeigt die Auslastung in Echtzeit.
- `kill PID` beendet einen Prozess (`kill -9` erzwingt das Beenden).
- **systemd** verwaltet Dienste: `systemctl status nginx`, `sudo systemctl restart nginx`, `sudo systemctl enable nginx` (Start beim Booten). Protokolle: `journalctl -u nginx`.

### Datenträger und Netzwerk

- `df -h` zeigt freien Speicherplatz pro Dateisystem; `du -sh *` zeigt Ordnergrößen.
- `lsblk` listet Datenträger und Partitionen; `mount` hängt Dateisysteme ein; `fsck` prüft sie (im ausgehängten Zustand).
- `ip addr` zeigt Adressen; `ip route` zeigt Routen; `ping`, `traceroute`, `dig` oder `nslookup`, und `ss -tulpn` zeigt lauschende Ports.
- `curl` ruft eine URL zum Testen von Webdiensten ab.

### Weitere nützliche Befehle

`man`, `history`, `tar` und `gzip` für Archive, `ssh` für den Fernzugriff, `scp` zum Kopieren über SSH, `crontab -e` für geplante Aufgaben, `shutdown -r now` und `uname -a` für Kernel- und Systeminformationen.

### Benutzer, Gruppen und Fernzugriff

Lokale Konten werden unter Ubuntu mit `sudo adduser name` (oder `useradd` bei anderen Distributionen) angelegt und Passwörter mit `passwd` gesetzt. Gruppenzugehörigkeiten ändern Sie mit `sudo usermod -aG groupname user`; der Benutzer muss sich ab- und wieder anmelden, damit die Änderung greift. `id user` zeigt die Gruppen eines Benutzers an. Für die Fernadministration ist **SSH** der Standard: `ssh dev@10.0.5.20` öffnet eine sichere Shell, und schlüsselbasierte Authentifizierung ist sicherer als Passwörter. Deaktivieren Sie die direkte root-Anmeldung über SSH und halten Sie den SSH-Dienst aktuell. Geplante Aufgaben laufen über **cron**; `crontab -l` listet die Aufträge des aktuellen Benutzers auf und ist die erste Anlaufstelle, wenn etwas jede Nacht zur selben Zeit läuft.

### Desktop-Umgebungen

Linux-Desktops nutzen Umgebungen wie GNOME oder KDE Plasma mit jeweils eigener Einstellungs-App, eigenem Dateimanager und eigenem Software-Center. Benutzer können Apps grafisch über das Software-Center installieren, das im Hintergrund dasselbe Paketsystem nutzt.

## So funktioniert es in der Praxis

**„Permission denied“ beim Skript.**

```text
$ ls -l /srv/scripts/build.sh
-rw-r--r-- 1 dev webteam 3120 Nov 20 09:14 /srv/scripts/build.sh
$ sudo chmod 750 /srv/scripts/build.sh
$ ls -l /srv/scripts/build.sh
-rwxr-x--- 1 dev webteam 3120 Nov 20 09:14 /srv/scripts/build.sh
```

Die Kollegin gehört zur Gruppe `webteam`, sodass sie das Skript über die Lese- und Ausführungsrechte der Gruppe starten kann.

**Festplatte fast voll.**

```text
$ df -h /
Filesystem      Size  Used Avail Use% Mounted on
/dev/nvme0n1p2  468G  455G   13G  98% /
$ journalctl --disk-usage
Archived and active journals take up 22.0G in the file system.
```

```oca-lab
{
  "id": "aplus-l-2-1-11-journal",
  "type": "terminal",
  "cwd": "/home/tech",
  "title": "Speicherwarnung vor einer Änderung der Aufbewahrung prüfen",
  "prompt": "Ermitteln Sie die Belegung des Root-Dateisystems und des Journals. Die Simulation zeigt Beispieldaten und löscht keine Dateien.",
  "promptText": "tech@studio:~$",
  "hostTitle": "tech@studio:~",
  "envBadge": "Simulation",
  "welcome": "Ermitteln Sie die Belegung des Root-Dateisystems und des Journals. Die Simulation zeigt Beispieldaten und löscht keine Dateien.",
  "tasks": [
    {
      "id": "root",
      "prompt": "Zeigen Sie die Belegung des Root-Dateisystems in gut lesbaren Einheiten an.",
      "hint": "df -h /",
      "accept": [
        "^df\\s+\\-h\\s+/$"
      ]
    },
    {
      "id": "logs",
      "prompt": "Ermitteln Sie die Gesamtgröße der aktiven und archivierten Journaldateien.",
      "hint": "journalctl --disk-usage",
      "accept": [
        "^journalctl\\s+\\-\\-disk\\-usage$"
      ]
    }
  ],
  "commands": {
    "df -h /": "Filesystem      Size  Used Avail Use% Mounted on\n/dev/nvme0n1p2  468G  455G   13G  98% /",
    "journalctl --disk-usage": "Archived and active journals take up 22.0G in the file system."
  }
}
```

:::predict Ein Kollege zieht von den angezeigten 22 GB einfach 2 GB ab und verspricht sofort 20 GB freien Platz. Was fehlt in seiner Rechnung?
Die Gesamtgröße umfasst aktive und archivierte Dateien. Die Grenze in `journalctl --vacuum-size=2G` gilt für archivierte Dateien. Aktive Dateien belegen weiterhin Platz. Klären Sie vor einer Zusage, wie viel sich gemäß den Aufbewahrungsregeln tatsächlich entfernen lässt.
:::

Auf dem Dateisystem liegen 455 GB Daten. Selbst ohne Journaldateien bliebe der größte Teil belegt. Vergleichen Sie die Werte mit der letzten Messung. Blieb das Journal bei 22 GB, während sich das Laufwerk über Nacht füllte, suchen Sie nach einer anderen Ursache. Prüfen Sie mit den Verantwortlichen etwa ein neues Build-Verzeichnis oder eine große lokale Projektkopie.

Bewahren Sie Unterlagen für die Untersuchung des Vorfalls auf. Genehmigt der Verantwortliche eine kürzere Aufbewahrung, dokumentieren Sie Ausgangswerte und Maßnahme. Wiederholen Sie danach beide Abfragen. Prüfen Sie, ob der Entwickler einen neuen Build speichern kann. Messen Sie den freien Platz nach dem nächsten Lauf erneut. Sinkt er rasch, ermitteln Sie die Wachstumsrate und den schreibenden Prozess. Wer Pakete ohne Prüfung der Abhängigkeiten entfernt, riskiert eine weitere Störung.

**Webserver nach einer Konfigurationsänderung neu starten.**

```text
$ sudo nginx -t
nginx: configuration file /etc/nginx/nginx.conf test is successful
$ sudo systemctl restart nginx
$ systemctl status nginx
     Active: active (running)
```

Das vorherige Testen der Konfiguration verhindert, dass der Dienst durch einen Tippfehler ausfällt.

### Aufbau des Dateisystems

Linux hat einen einzigen Verzeichnisbaum, der bei `/` beginnt. Wichtige Ordner: `/home` (Benutzerdateien), `/etc` (Konfiguration), `/var` (Protokolle, Daten), `/tmp` (temporär), `/usr` (Programme), `/boot` (Kernel und Bootloader), `/dev` (Geräte) sowie `/mnt` oder `/media` (eingehängte Laufwerke). Konfigurationen sind Klartextdateien; sichern Sie eine Datei vor dem Bearbeiten: `sudo cp /etc/nginx/nginx.conf /etc/nginx/nginx.conf.bak`.

Notieren Sie jede Änderung im Ticket zusammen mit den genau verwendeten Befehlen.

:::warning Häufige Fehler
- **`rm -rf` unachtsam verwenden.** Es gibt keinen Papierkorb; prüfen Sie zuerst den Pfad.
- **`chmod 777` zur Behebung von Berechtigungsproblemen.** Das gibt jedem Vollzugriff; setzen Sie nur die benötigten Bits.
- **Dauerhaft als root arbeiten.** Verwenden Sie `sudo` für einzelne Befehle.
- **Konfigurationsdateien bearbeiten, ohne sie zu testen.** Nutzen Sie die Testoption des Dienstes, sofern verfügbar.
- **`apt update` vor der Installation vergessen**, sodass die Paketliste veraltet ist.
:::

:::exam-lens Prüfungsschwerpunkt
- Verwenden Sie gängige Befehle: ls, pwd, cd, cp, mv, rm, mkdir, cat, grep, find, nano, man, ps, top, kill, df, du, ip, ping, curl, dig, ssh.
- Verwalten Sie Berechtigungen und Eigentümerschaft mit chmod und chown; setzen Sie sudo und su angemessen ein.
- Installieren und aktualisieren Sie Software mit apt und dnf.
- Verwalten Sie Dienste mit systemctl und lesen Sie Protokolle mit journalctl.
:::

## Zusammenfassung

- Die Shell und Manpages sind Ihre wichtigsten Werkzeuge.
- Berechtigungen umfassen Lesen, Schreiben und Ausführen für Eigentümer, Gruppe und Andere.
- Nutzen Sie sudo für administrative Aufgaben; vermeiden Sie die Arbeit als root.
- apt und dnf installieren Software aus Repositories.
- systemctl verwaltet Dienste; df und du ermitteln die Datenträgerbelegung.
