---
id: cysa-l-1.1b
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-1.1
lang: es
title: 'Conceptos del sistema operativo para analistas: Windows, Linux, procesos y persistencia'
summary: 'Componentes del sistema operativo que el analista consulta durante la clasificación: procesos, servicios, registro, registros de eventos,
  tareas programadas, permisos y ubicaciones habituales del malware.'
origin: ai-draft
sources:
- url: https://attack.mitre.org/techniques/T1059/001/
  title: 'Command and Scripting Interpreter: PowerShell, T1059.001 (MITRE ATT&CK)'
  checked: 2026-11-23
  expect:
  - powershell
- url: https://attack.mitre.org/tactics/TA0003/
  title: Persistence, tactic TA0003 (MITRE ATT&CK)
  checked: 2026-11-23
  expect:
  - persistence
- url: https://csrc.nist.gov/pubs/sp/800/92/r1/ipd
  title: SP 800-92 Rev. 1 (initial public draft), Cybersecurity Log Management Planning Guide (NIST)
  checked: 2026-11-23
  expect:
  - log management
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Escenario
Una alerta de EDR indica que `winword.exe` inició `powershell.exe` con un comando codificado en una estación de trabajo de ventas. El usuario ya se desconectó. Usted tiene acceso remoto de solo lectura. Para distinguir un dropper basado en macros de un script administrativo, examine el sistema desde la perspectiva del atacante. ¿Qué proceso inició a cuál? ¿Qué dejó para persistir tras un reinicio? ¿Qué registros lo documentan? Quien se limita al texto de la alerta se estanca aquí. Conocer el sistema operativo permite avanzar.
:::

## Lo que necesita saber

### Procesos y relaciones entre procesos

Cada programa en ejecución es un proceso, con un identificador de proceso (PID), un identificador de su proceso padre (PPID), un contexto de usuario y una ruta en disco. El software legítimo suele seguir cadenas previsibles: `explorer.exe` inicia aplicaciones de usuario y `services.exe`, servicios. Que `winword.exe` inicie `cmd.exe` o `powershell.exe` es infrecuente en el trabajo normal y habitual en documentos maliciosos.

Para cada proceso, compruebe:

- ¿Quién es el proceso padre y es normal que inicie este proceso hijo?
- ¿Está la imagen en la ruta prevista? `C:\Windows\System32\svchost.exe` es una ruta esperada. `C:\Users\Public\svchost.exe` puede ser una suplantación.
- ¿Está firmado el binario y quién lo firmó?
- ¿Qué línea de comandos se usó? Las cadenas Base64 largas después de `-enc` o `-EncodedCommand` pueden ocultar el comando real.
- ¿Qué conexiones de red y procesos hijos creó?

En Linux, parte de esta información está en `/proc/<pid>/`: `exe` (enlace al binario), `cmdline`, `cwd`, `environ` y `fd/` para archivos y sockets abiertos. Si `exe` muestra `(deleted)`, el proceso se inició desde un archivo eliminado después de ejecutarlo, una técnica habitual sin archivo persistente.

### Componentes de Windows que conviene conocer

- **Registro.** Base de datos jerárquica de configuración. Las claves Run, como `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` y `HKLM\...\Run`, inician programas al iniciar sesión. Los servicios se definen en `HKLM\SYSTEM\CurrentControlSet\Services`.
- **Servicios.** Procesos en segundo plano gestionados por Service Control Manager. La instalación de un servicio nuevo desde una ruta en la que puede escribir un usuario es sospechosa. El evento 7045 del registro System puede mostrarla.
- **Tareas programadas.** Mecanismo de persistencia y ejecución mediante `schtasks` o Task Scheduler. Si está habilitada la auditoría, el evento 4698 registra la creación de una tarea.
- **Suscripciones de eventos WMI.** Técnica de persistencia sin archivo que ejecuta código cuando ocurre un evento.
- **Windows Event Log.** `Security` registra inicios de sesión (4624, 4625), creación de procesos (4688), creación de cuentas (4720) y altas en grupos locales (4732). `System` puede registrar instalaciones de servicios. `Microsoft-Windows-PowerShell/Operational` contiene registros de bloques de script (evento 4104) cuando se habilitan. Si Sysmon está instalado, consulte también `Microsoft-Windows-Sysmon/Operational`.
- **Tokens de acceso y privilegios.** Cada proceso usa el token de su usuario. Comandos como `whoami /priv` muestran privilegios como `SeDebugPrivilege`, que un atacante puede usar para leer la memoria de otros procesos.

### Componentes de Linux que conviene conocer

- **Cuentas y autenticación.** `/etc/passwd`, `/etc/shadow` (hashes, acceso restringido a root), `/etc/sudoers` y `/etc/sudoers.d/`. Los eventos de autenticación suelen aparecer en `/var/log/auth.log` (familia Debian), `/var/log/secure` (familia Red Hat) o el journal, por ejemplo con `journalctl -u ssh`.
- **Ubicaciones de persistencia.** `cron` (`/etc/crontab`, `/etc/cron.*`, `crontab -l`), unidades de systemd (`/etc/systemd/system/`), `~/.ssh/authorized_keys`, perfiles de shell (`~/.bashrc`, `/etc/profile.d/`) y entradas de `LD_PRELOAD`.
- **Permisos.** Los bits `rwx` se aplican al propietario, al grupo y a otros usuarios. Los binarios SUID se ejecutan con los privilegios de su propietario. Un archivo SUID inesperado merece investigación por posible escalada de privilegios: `find / -perm -4000 -type f 2>/dev/null`.
- **Registros.** Consulte `/var/log/syslog` o `messages`, `/var/log/audit/audit.log` cuando se ejecute auditd y los registros web en `/var/log/nginx` o `/var/log/apache2`.

### Mecanismos de persistencia habituales

| Mecanismo | Windows | Linux |
| --- | --- | --- |
| Inicio de sesión | Claves Run y RunOnce, carpeta Startup | `~/.bashrc`, archivos de inicio del escritorio |
| Inicio del sistema | Servicios y controladores | Unidades systemd y scripts de inicio |
| Ejecución programada | Tareas programadas | cron y temporizadores de systemd |
| Acceso remoto | Nuevo administrador local, RDP habilitado | Nueva clave SSH en `authorized_keys` |
| Sigilo | Suscripciones WMI, secuestro del orden de búsqueda de DLL | `LD_PRELOAD`, binarios modificados |

MITRE ATT&CK agrupa estas técnicas bajo la táctica Persistence (TA0003). Sirve como índice para encontrar el nombre de una técnica en un informe.

## Cómo funciona en la práctica

Vuelva a la alerta. Primero, examine la cadena de procesos.

**1. Capture la cadena.** EDR muestra que `winword.exe` (PID 4120) inició `powershell.exe` (PID 7788) con este comando:

```text
powershell.exe -NoP -W Hidden -Enc SQBFAFgAIAAoAE4AZQB3AC0ATwBiAGoAZQBjAHQAIABOAGUAdAAuAFcAZQBiAEMAbABpAGUAbgB0ACkA...
```

**2. Decodifique el comando.** PowerShell codifica estos comandos en Base64 con UTF-16LE. En el host de análisis, nunca en el equipo infectado, haga lo siguiente:

```text
$ echo 'SQBFAFgAIAAoAE4AZQB3AC0ATwBiAGoAZQBjAHQA' | base64 -d | iconv -f UTF-16LE -t UTF-8
IEX (New-Object
```

Una decodificación completa muestra `IEX (New-Object Net.WebClient).DownloadString('http://...')`: descargar y ejecutar. Es un patrón de descargador y un indicador malicioso sólido. La técnica ATT&CK correspondiente es T1059.001, PowerShell.

**3. Compruebe los registros de bloques de script.** Si están habilitados, el evento 4104 del registro Operational de PowerShell contiene el script ya desofuscado, incluso si la línea de comandos estaba codificada.

```text
Get-WinEvent -FilterHashtable @{LogName='Microsoft-Windows-PowerShell/Operational'; Id=4104} -MaxEvents 20 |
  Select-Object TimeCreated, @{n='Script';e={$_.Message.Substring(0,[Math]::Min(300,$_.Message.Length))}}
```

**4. Busque persistencia.** Consulte las ubicaciones habituales para encontrar entradas creadas cerca del momento de la alerta.

```text
reg query HKCU\Software\Microsoft\Windows\CurrentVersion\Run
schtasks /query /fo LIST /v | findstr /i "TaskName Task To Run Author"
Get-WinEvent -FilterHashtable @{LogName='System'; Id=7045} -MaxEvents 10
```

**5. Determine el alcance.** En los últimos 30 días, busque en el SIEM la misma URL de descarga, el mismo hash de archivo o la relación entre `winword.exe` y un intérprete de comandos en otros hosts.

**Variante para Linux.** Una alerta muestra `curl | sh` iniciado por la cuenta de un servidor web. Consulte:

```text
$ ps -eo pid,ppid,user,etime,cmd --sort=start_time | tail -n 15
$ ls -l /proc/2291/exe /proc/2291/cwd
lrwxrwxrwx 1 www-data www-data 0 Nov 23 02:14 /proc/2291/exe -> /tmp/.x/kworker (deleted)
$ crontab -u www-data -l
*/5 * * * * /tmp/.x/kworker >/dev/null 2>&1
```

Un binario con nombre parecido al de un hilo del kernel, ejecutado desde `/tmp`, eliminado tras iniciar y reactivado por cron: persistencia y evasión de defensas en pocas líneas.

## Comparación de plataformas para la clasificación

| Pregunta | Windows | Linux |
| --- | --- | --- |
| ¿Quién inició sesión? | Security 4624, 4625 | `auth.log`, `secure`, `last`, `lastb` |
| ¿Qué se inició? | Security 4688, Sysmon 1 | auditd `execve`, `ps`, `/proc` |
| ¿Qué se inicia al arrancar? | Servicios, claves Run y tareas | systemd, cron y scripts de inicio |
| ¿Quién tiene privilegios administrativos? | Grupo Administrators local | Grupo `sudo`, `sudoers`, UID 0 |
| ¿Qué está escuchando? | `netstat -ano`, `Get-NetTCPConnection` | `ss -tulpn` |

:::predict Evidencia: un documento de oficina inicia PowerShell, el comando decodificado recupera contenido remoto y en Linux se ejecuta desde un directorio temporal un proceso con nombre engañoso. ¿Qué debe establecer el analista antes de limpiar?
Conserve el árbol de procesos, la línea de comandos, las rutas, los hashes, los registros pertinentes y las conexiones actuales; después, busque los mismos indicadores en otros hosts. Estos hechos respaldan una ejecución y persistencia sospechosas. Documente la telemetría ausente y no trate el nombre de la herramienta por sí solo como prueba.
:::
```oca-lab
{
  "id": "cysa-11b-process-triage",
  "type": "branch",
  "title": "Clasifique un proceso inesperado",
  "start": "parent",
  "nodes": {
    "parent": {
      "prompt": "EDR registra que winword.exe inicia PowerShell en un portátil de usuario. ¿Cuál es el mejor primer paso de triaje?",
      "choices": [
        {
          "label": "Conservar el registro del proceso y recopilar su línea de comandos, proceso padre, ruta, firma y hora.",
          "verdict": "best",
          "outcome": "El analista tiene evidencia para evaluar la ejecución y puede continuar con una revisión limitada del host.",
          "explain": "Que un documento inicie un shell es sospechoso, pero se necesita contexto y conservar detalles para evaluarlo.",
          "next": "scope"
        },
        {
          "label": "Eliminar el documento y reiniciar el portátil de inmediato.",
          "verdict": "avoid",
          "outcome": "Se podría perder contexto volátil antes de entender el evento.",
          "explain": "Conserve la evidencia pertinente y siga el proceso de incidentes antes de limpiar."
        }
      ]
    },
    "scope": {
      "prompt": "Se conservaron la línea de comandos y el hash del archivo. ¿Qué debe comprobar después para saber si el evento está limitado a este portátil?",
      "choices": [
        {
          "label": "Suponer que una alerta significa un host afectado y cerrar el caso.",
          "verdict": "avoid",
          "outcome": "Podría quedar actividad relacionada sin detectar.",
          "explain": "Determinar el alcance requiere comprobar los registros disponibles de otros hosts."
        },
        {
          "label": "Busque en registros autorizados del SIEM y EDR el mismo hash, patrón de proceso padre e hijo y destino en toda la flota.",
          "verdict": "best",
          "outcome": "El equipo puede identificar hosts relacionados y registrar los límites de cobertura.",
          "explain": "Las búsquedas en toda la flota prueban el alcance mediante indicadores del evento preservado."
        }
      ]
    }
  }
}
```

:::warning Errores habituales
- **Juzgar solo por el nombre.** El malware copia nombres legítimos. Compruebe la ruta, la firma, el proceso padre y el hash.
- **Ejecutar herramientas en el host sospechoso que alteran evidencia.** Prefiera la recopilación de solo lectura. Capture datos volátiles, como procesos y conexiones, antes de reiniciar o limpiar el host.
- **Detenerse en la primera entrada de persistencia.** Los atacantes pueden instalar varias. Si se elimina solo una, el host puede volver a quedar comprometido tras reiniciar.
- **Olvidar que el registro puede estar desactivado.** Si no están habilitados el registro de líneas de comandos 4688 o los bloques de script, indíquelo y recomiende habilitarlos.
- **Tomar las herramientas administrativas como prueba de ataque.** Los administradores también usan PowerShell, `psexec` y `wmic`. El contexto y la secuencia determinan el significado.
:::

:::exam-lens Enfoque del examen
- Identifique relaciones anormales entre procesos padre e hijo y rutas de imagen inesperadas.
- Indique dónde se almacena la persistencia en Windows y Linux, y qué registros muestran su creación.
- Elija el registro o comando adecuado para responder una pregunta de clasificación en cada sistema operativo.
- Explique por qué los registros de línea de comandos y scripts son importantes para las investigaciones.
- Reconozca permisos de archivos, SUID y archivos de cuentas como indicios de posible escalada de privilegios.
:::

## Resumen

- Empiece la clasificación con el árbol de procesos: padre, hijo, ruta, firma y línea de comandos.
- En Windows, revise claves Run, servicios, tareas programadas y WMI. En Linux, revise cron, systemd, claves SSH y perfiles de shell.
- PowerShell codificado y los descargadores son patrones de ejecución frecuentes (T1059.001).
- Consulte los registros que existan e indique cuáles no se habilitaron.
- Busque varios mecanismos de persistencia y el mismo indicador en toda la flota.
