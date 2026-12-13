---
id: cysa-l-1.3b
exam: cysa
lang: es
title: 'Técnicas de análisis: consultas, expresiones regulares, scripts y archivos'
summary: Habilidades prácticas de línea de comandos y SIEM para ordenar registros, extraer indicadores, decodificar datos y comprobar archivos.
---

## Escenario

El registro de acceso de un servidor web ocupa 3 GB. Alguien dice que una dirección hizo sondeos al servidor durante dos días y solicita, para dentro de una hora, una lista de cada URL que devolvió 200 a esa dirección, ordenada por tamaño. El SIEM solo conserva siete días y la exportación es texto plano. Puede abrir el archivo en un editor e ir desplazándose, o invertir cinco minutos en `grep`, `awk`, `sort` y una expresión regular. Los analistas que escriben consultas y scripts pequeños convierten horas en minutos y pueden repetir el trabajo en el siguiente incidente.

## Lo que necesita saber

### Búsqueda y filtrado de texto

La caja de herramientas básica de Linux es útil porque funciona con cualquier registro exportado:

- `grep` filtra líneas según un patrón. Opciones útiles: `-i` ignora mayúsculas, `-v` invierte la selección, `-E` usa expresiones regulares extendidas, `-c` cuenta y `-o` imprime solo la coincidencia.
- `awk` separa las líneas en campos. `awk '{print $1}'` imprime el primer campo.
- `sort | uniq -c | sort -nr` cuenta y ordena valores, un patrón habitual para identificar los principales orígenes de tráfico.
- `cut`, `sed`, `tr`, `head`, `tail` y `wc -l` completan el conjunto.
- `jq` analiza JSON, formato que usan la mayoría de los registros de nube y EDR.

En Windows, PowerShell ofrece capacidades equivalentes mediante objetos: `Select-String`, `Where-Object`, `Group-Object`, `ConvertFrom-Json` y `Get-WinEvent`.

### Expresiones regulares

Una expresión regular (regex) describe un patrón de texto. Estos elementos cubren gran parte del trabajo de análisis:

| Patrón | Significado |
| --- | --- |
| `.` | Cualquier carácter individual |
| `\d` | Un dígito |
| `+` | Una o más repeticiones del elemento anterior |
| `*` | Cero o más repeticiones |
| `{n,m}` | Entre n y m repeticiones |
| `[a-z0-9]` | Un carácter del conjunto |
| `^` y `$` | Inicio y fin de línea |
| `\|` | Alternancia |
| `( )` | Agrupación y captura |

Un patrón con aspecto de IPv4 es `\b(?:\d{1,3}\.){3}\d{1,3}\b`. También coincide con 999.999.999.999, así que encuentra candidatos, no direcciones válidas. Recuerde que la sintaxis varía ligeramente entre `grep -E`, `grep -P`, PCRE en un SIEM y .NET en PowerShell.

### Lenguajes de consulta de SIEM

Cada plataforma tiene el suyo: Splunk SPL, Microsoft KQL, Elastic KQL y EQL, y Sigma como formato de reglas independiente del proveedor. Las ideas se repiten: filtrar por hora y origen, extraer campos, agregar (`stats`, `summarize`, `count by`), ordenar y aplicar umbrales. Aprenda la estructura y luego adáptela.

### Decodificación y análisis de archivos

- **Hashes.** `sha256sum file` identifica un archivo independientemente de su nombre. Use hashes para buscarlo en la flota y consultar inteligencia de amenazas.
- **Codificaciones.** Base64, hexadecimal, codificación URL y XOR son capas comunes de ofuscación. `base64 -d`, `xxd -r` y decodificadores en línea las revierten. Los comandos codificados de PowerShell usan Base64 con UTF-16LE.
- **Comprobación de tipo.** `file` informa el tipo real, independientemente de la extensión. Si `file` identifica un `.pdf` como ejecutable, es una señal de riesgo.
- **Cadenas.** `strings -n 8 sample.bin` imprime texto legible, como URL, comandos y rutas del registro.
- **Metadatos.** `exiftool` lee el autor, la fecha de creación y el software de documentos e imágenes.

### Scripts para repetir análisis

Incluya los pasos habituales en un script de Python, PowerShell o Bash y guárdelo en control de versiones. Un script pequeño de enriquecimiento que toma una lista de IP y devuelve DNS inverso, ASN e indicador de reputación evita copiar valores entre páginas web. Los scripts también documentan el método, lo que ayuda cuando alguien pregunta cómo obtuvo el resultado. Gestione los secretos correctamente: las claves API van en un vault o una variable de entorno, no en el script.

## Cómo funciona en la práctica

**Tarea:** liste en `access.log` las URL solicitadas por 198.51.100.9 que devolvieron 200, de mayor a menor tamaño. En el formato combinado de Apache, la IP del cliente está en el campo 1, el estado en el campo 9 y los bytes en el campo 10.

```text
$ grep '^198.51.100.9 ' access.log | awk '$9 == 200 {print $10, $7}' | sort -nr | head -5
8423917 /search?q=widgets'%20OR%201=1--
912004 /export?format=csv&id=44
73122 /admin/login.php
41200 /static/app.js
2210 /robots.txt
```

La respuesta más grande corresponde a la URL de inyección. El endpoint de exportación ocupa el segundo lugar. La tarea se resolvió en una sola línea.

**Ordene las direcciones de origen por inicios de sesión fallidos** en un registro de autenticación de Linux:

```text
$ grep 'Failed password' /var/log/auth.log | grep -oE '([0-9]{1,3}\.){3}[0-9]{1,3}' | sort | uniq -c | sort -nr | head
   1842 203.0.113.19
     57 198.51.100.200
      4 192.0.2.8
```

Un origen domina los resultados, un intento de fuerza bruta. Luego compruebe si tuvo éxito más tarde:

```text
$ grep 'Accepted' /var/log/auth.log | grep 203.0.113.19
```

Un resultado vacío es buena señal. Si aparece una línea, cambia la gravedad del incidente.

**Analice registros JSON de nube.** Eventos al estilo de CloudTrail con `jq`:

```text
$ jq -r '.Records[] | select(.eventName=="CreateAccessKey") | [.eventTime,.userIdentity.arn,.sourceIPAddress] | @tsv' trail.json
2026-11-23T03:12:09Z  arn:aws:iam::123456789012:user/backup-svc  203.0.113.88
```

Conviene escalar la creación de una clave de acceso para una cuenta de servicio desde una IP desconocida a las 03:12.

**Consulta de SIEM** que mide el uso de PowerShell codificado por host, con sintaxis similar a KQL:

```text
DeviceProcessEvents
| where FileName =~ "powershell.exe" and ProcessCommandLine has_any ("-enc", "-EncodedCommand")
| summarize runs=count(), first=min(Timestamp), last=max(Timestamp) by DeviceName, InitiatingProcessFileName
| order by runs desc
```

**Pequeño script de Python** que extrae indicadores de un informe de texto y los desactiva para evitar clics accidentales:

```text
import re, sys
text = sys.stdin.read()
ips = sorted(set(re.findall(r'\b(?:\d{1,3}\.){3}\d{1,3}\b', text)))
for ip in ips:
    print(ip.replace('.', '[.]'))
```

Desactivar indicadores, por ejemplo `203[.]0[.]113[.]50` y `hxxp://`, evita clics accidentales al pegarlos en tickets.

## Cómo elegir una técnica

| Necesidad | Técnica | Precaución |
| --- | --- | --- |
| Examinar rápidamente un archivo exportado | grep, awk, sort | Las comillas, la configuración regional y las posiciones de campos varían según el formato |
| Repetir una búsqueda en el SIEM | Consulta guardada o regla de detección | Rendimiento en intervalos amplios |
| Extraer campos de JSON | jq o ConvertFrom-Json | Arreglos anidados |
| Identificar un archivo | hash, `file`, strings | Muestras empaquetadas o cifradas |
| Decodificar ofuscación | base64, hex, regex | Varias capas o juego de caracteres incorrecto |
| Repetir el análisis de muchos elementos | Script | Secretos, límites de tasa y gestión de errores |

## Errores habituales

- **Suponer posiciones de campos.** Confirme el formato del registro antes de usar `$9` o `$10`. Los formatos personalizados cambian las posiciones.
- **Usar expresiones regulares demasiado amplias.** Un patrón que coincide con demasiado texto produce falsos resultados en abundancia. Pruébelo con una muestra pequeña y delimite los extremos cuando pueda.
- **Ejecutar muestras para ver qué ocurre.** Use `strings`, `file` y un sandbox. Nunca haga doble clic en una estación de trabajo.
- **Pegar indicadores activos.** Desactive las URL e IP en tickets y chats.
- **Editar la única copia de las pruebas.** Trabaje sobre una copia y registre el hash del original.
- **Dejar credenciales en scripts.** Cambie cualquier clave que haya llegado a un repositorio compartido.

## Enfoque del examen

- Lea un comando o una consulta breve e indique qué devuelve.
- Elija la técnica adecuada para extraer, contar, decodificar o identificar datos de registros.
- Explique por qué los hashes, las comprobaciones con `file` y el análisis de cadenas son primeros pasos seguros ante archivos desconocidos.
- Reconozca fragmentos de regex para direcciones IP, dominios y hashes.
- Describa el valor de los scripts y las consultas con control de versiones para obtener análisis coherentes y repetibles.

## Resumen

- Unas pocas herramientas de texto responden con rapidez la mayoría de las preguntas sobre registros.
- Las regex encuentran patrones. Pruébelas, delimítelas y espere coincidencias erróneas.
- Los lenguajes de SIEM varían, pero comparten el filtrado, la extracción, la agregación y la ordenación.
- Calcule el hash, identifique e inspeccione los archivos antes de ejecutarlos.
- Use scripts para repetir tareas, guárdelos en control de versiones y proteja los secretos.
