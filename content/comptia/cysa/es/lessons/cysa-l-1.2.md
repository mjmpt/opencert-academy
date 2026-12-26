---
id: cysa-l-1.2
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-1.2
lang: es
title: Análisis de indicadores de posible actividad maliciosa
summary: Indicadores de red, host, aplicación y usuario, y cómo distinguir una pista útil del ruido normal.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/glossary/term/indicator_of_compromise
  title: Indicator of compromise (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - indicator
- url: https://attack.mitre.org/tactics/TA0011/
  title: Command and Control, tactic TA0011 (MITRE ATT&CK)
  checked: 2026-11-23
  expect:
  - command and control
- url: https://attack.mitre.org/techniques/T1071/004/
  title: 'Application Layer Protocol: DNS, technique T1071.004 (MITRE ATT&CK)'
  checked: 2026-11-23
  expect:
  - dns
- url: https://attack.mitre.org/techniques/T1566/
  title: Phishing, technique T1566 (MITRE ATT&CK)
  checked: 2026-11-23
  expect:
  - phishing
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
El lunes, redes abre un ticket por el tráfico saliente de un portátil de finanzas: cientos de bytes cada 60 segundos hacia la misma IP durante el fin de semana, aunque estaba suspendido. El servicio de asistencia no ve nada extraño. Determine si es malware, qué más revisar y qué pruebas lo confirmarían. Un indicador es una pista, no un veredicto. La lección explica cómo convertir señales de red y host en hallazgos.
:::

## Lo que necesita saber

### Qué es un indicador

NIST define un indicador de compromiso como un artefacto de red o sistema operativo que señala con alta confianza una intrusión. Los analistas también usan señales más débiles, llamadas indicadores de ataque o anomalías. Un hash malicioso conocido es fuerte; un pico de CPU, débil. Combine fuentes para aumentar la confianza.

Dos hábitos ayudan a evaluar con rigor:

- **Establezca primero la línea base.** ¿Qué es normal para este host, usuario, hora y grupo de pares? Que un contable suba 2 GB a un servicio de almacenamiento en la nube a las 03:00 es inusual. Que lo haga un servidor de copias de seguridad no lo es.
- **Correlacione varias fuentes.** Un beacon en el firewall, el proceso propietario del socket y la reputación del destino, juntos, sustentan una conclusión. Ninguno basta por sí solo.

### Indicadores de red

- **Beaconing.** El malware contacta con un servidor de comando y control (C2) en intervalos regulares. MITRE ATT&CK describe Command and Control (TA0011) como técnicas para comunicarse con sistemas bajo control adversario. Los beacons reales añaden variación: busque intervalos casi regulares, volúmenes similares y persistencia, no periodicidad perfecta.
- **Anomalías de ancho de banda.** Un pico repentino de tráfico saliente por la noche puede indicar exfiltración. Una caída repentina puede significar que un servicio dejó de funcionar o que el tráfico se redirige.
- **Tráfico inusual entre pares.** Es poco habitual que las estaciones de trabajo se conecten directamente entre sí mediante SMB (445), RDP (3389) o WinRM (5985, 5986). El movimiento lateral sí puede generar ese tráfico.
- **Dispositivos no autorizados.** Una dirección MAC desconocida en un puerto del switch, un nuevo punto de acceso Wi-Fi o un servidor DHCP que no pertenece a la organización.
- **Escaneos y barridos.** Un host que toca muchos puertos de un destino puede estar escaneándolo. Un host que toca un puerto en muchos destinos puede estar haciendo un barrido.
- **Puertos y protocolos inesperados.** SSH desde una impresora, SMB a través de Internet, TLS en un puerto no estándar o consultas DNS que no pasan por los resolvers de la organización.
- **Abuso de DNS.** Subdominios aleatorios largos, muchas consultas TXT y consultas a dominios nuevos pueden indicar túneles DNS o algoritmos de generación de dominios. ATT&CK cataloga DNS como canal C2 (T1071.004).
- **Uso indebido de protocolos.** Solicitudes HTTP con cadenas User-Agent extrañas, solicitudes POST a direcciones IP sin nombre de host o flujos ICMP con cargas mucho mayores que las de un ping.

### Indicadores del host

- **Picos de procesador y memoria** sin motivo de negocio, como los causados por mineros de criptomonedas o ransomware que cifra archivos.
- **Cambios en la capacidad de disco.** Un disco que se llena rápidamente puede indicar preparación de datos antes de exfiltrarlos o copias cifradas creadas por ransomware.
- **Software, servicios y tareas programadas no autorizados**, sobre todo en carpetas donde el usuario puede escribir, como `%APPDATA%`, `%TEMP%` y `/tmp`.
- **Artefactos de persistencia.** Nuevas claves Run, servicios, entradas de cron o claves SSH.
- **Cambios de privilegios.** Un usuario normal añadido al grupo local Administrators o una cuenta de servicio que de pronto inicia sesión de forma interactiva.
- **Procesos maliciosos.** Cadenas inusuales entre procesos padre e hijo, binarios sin firma o nombres que imitan archivos del sistema con algún carácter cambiado (`scvhost.exe`, `svch0st.exe`).
- **Indicios de preparación para la exfiltración.** Archivos comprimidos (`.7z`, `.rar`, `.zip`) creados en carpetas temporales o públicas, a menudo protegidos con contraseña.
- **Evasión de defensas.** Herramientas de seguridad detenidas, registros de eventos borrados (evento 1102 de Windows) o alteración deliberada de las marcas de tiempo de archivos.

## Cómo funciona en la práctica

Investigue el portátil por capas.

**1. Confirme el patrón en la capa de red.** Obtenga los registros del firewall o NetFlow correspondientes a la dirección IP del portátil, 10.20.14.37, durante el fin de semana y mida el intervalo entre conexiones.

```text
index=fw src_ip=10.20.14.37 dest_ip=203.0.113.50 earliest=-3d
| sort 0 _time
| streamstats current=f last(_time) as prev
| eval delta=_time-prev
| stats count avg(delta) as avg_s stdev(delta) as sd_s avg(bytes_out) as avg_out by dest_ip, dest_port
```

Resultado:

```text
dest_ip       dest_port  count  avg_s  sd_s  avg_out
203.0.113.50  443        4312   60.2   3.8   412
```

4.312 conexiones con unos 60 segundos de separación, una desviación estándar inferior a 4 segundos y volúmenes de bytes casi idénticos constituyen un beacon con una pequeña variación temporal. El puerto es 443, permitido por el firewall, pero el destino es una dirección IP sin nombre de host.

**2. Identifique el proceso.** Consulte en EDR qué proceso es propietario de esos sockets. Suponga que la respuesta es `OneDriveUpdater.exe` en `C:\Users\Public\`. OneDrive legítimo se encuentra en `%LOCALAPPDATA%\Microsoft\OneDrive` y tiene firma de Microsoft. Compruebe la firma, busque el hash y compare la ruta para fundamentar la evaluación.

**3. Compruebe la reputación y la antigüedad.** Busque 203.0.113.50 y cualquier nombre de host que se haya resuelto a esa dirección en la plataforma de inteligencia de amenazas. Compruebe cuándo apareció por primera vez en los registros de la organización. Que un destino no se haya visto en ningún otro lugar de la empresa antes del viernes es una pista sólida.

**4. Busque otros hosts relacionados.** Busque en todos los hosts el mismo destino, la misma ruta de proceso y el mismo hash.

```text
index=fw dest_ip=203.0.113.50 earliest=-30d | stats dc(src_ip) as hosts values(src_ip) as sources
```

Si aparecen tres hosts, tiene un incidente, no solo una alerta.

**5. Decida y documente.** Anote la cadena de pruebas: patrón de red, proceso, ruta, firma, reputación y propagación. Registre lo que aún desconoce, por ejemplo, qué datos salieron. Escale el caso según el plan de respuesta a incidentes.

### Cómo distinguir el ruido de una señal

| Observación | Explicación benigna | Qué podría indicar actividad maliciosa |
| --- | --- | --- |
| Conexiones salientes regulares | Comprobaciones de actualizaciones, agente de supervisión | Proceso desconocido, IP sin nombre de host, ruta extraña |
| CPU elevada | Análisis antivirus, tarea de compilación | Binario sin firma, conexión a un pool de minería |
| Nuevo usuario administrador | Incorporación planificada | Sin ticket de cambio, creado de noche |
| Carga de gran tamaño | Copia de seguridad, exportación de vídeo | Destino inusual, archivo preparado antes |
| Muchos inicios de sesión fallidos | Usuario que olvidó la contraseña | Muchas cuentas desde un origen y luego un inicio correcto |
| DNS hacia muchos dominios nuevos | CDN, tecnología publicitaria | Nombres con alta entropía, respuestas TXT, un solo proceso |

:::predict Evidencia: un portátil hizo 4,312 conexiones HTTPS a una IP sin nombre de host, aproximadamente cada 60 segundos y con cantidades de bytes parecidas; EDR atribuye los sockets a un nombre similar al de un actualizador en un directorio público de usuarios. ¿Qué evidencia debe determinar si la actividad es legítima?
Verifique la firma, el hash, la ruta y el propietario del ejecutable, así como su despliegue habitual; luego compare el destino y el proceso en toda la flota. La periodicidad por sí sola no es un veredicto. Conserve el patrón de red y registre qué confirma la evidencia del host y qué deja desconocido.
:::
```oca-lab
{
  "id": "cysa-12-indicator-triage",
  "type": "branch",
  "title": "Evalúe un patrón de conexión periódico",
  "start": "pattern",
  "nodes": {
    "pattern": {
      "prompt": "Un portátil se conecta a una dirección desconocida cada minuto con cantidades de bytes similares. ¿Cuál es el siguiente paso más adecuado?",
      "choices": [
        {
          "label": "Declarar un compromiso basándose solo en el patrón temporal.",
          "verdict": "avoid",
          "outcome": "Se podría clasificar incorrectamente un actualizador o servicio de supervisión legítimo.",
          "explain": "Una sola característica de red no demuestra actividad maliciosa."
        },
        {
          "label": "Use EDR para identificar el proceso y conservar su ruta, firma y hash.",
          "verdict": "best",
          "outcome": "El analista puede comparar el comportamiento con una aplicación conocida y continuar determinando el alcance en la flota.",
          "explain": "La periodicidad es un indicador, pero la identidad y el contexto del proceso ayudan a interpretarlo.",
          "next": "compare"
        }
      ]
    },
    "compare": {
      "prompt": "El proceso tiene una ruta inusual y un hash desconocido. ¿Cómo debe comprobar el alcance el analista?",
      "choices": [
        {
          "label": "Buscar solo en el portátil actual y tratar la ausencia de una segunda alerta como prueba de aislamiento.",
          "verdict": "avoid",
          "outcome": "Quedan hosts potencialmente relacionados sin revisar.",
          "explain": "Un resultado local no permite determinar el alcance de toda la flota."
        },
        {
          "label": "Busque en la telemetría de toda la flota el hash, la ruta y el destino; anote el intervalo de tiempo y la cobertura de sensores.",
          "verdict": "best",
          "outcome": "El equipo puede identificar hosts relacionados e indicar dónde la visibilidad es incompleta.",
          "explain": "Los indicadores coherentes y una ventana de cobertura explícita hacen que el resultado de alcance se pueda revisar."
        }
      ]
    }
  }
}
```

### Ejemplo trabajado: separar un indicador de un veredicto

Suponga que el patrón de conexión aparece en un solo portátil el sábado por la noche. Empiece por confirmar que los registros del cortafuegos usan la zona horaria esperada y que el cálculo de intervalos se basa en eventos ordenados de ese host. Un registro ausente puede hacer que un intervalo parezca más largo, así que indique si la recopilación fue continua. Luego, consulte a EDR por el proceso propietario y compare la ruta completa con el inventario de software aprobado. Compruebe el estado de la firma y el hash frente a la versión desplegada por TI. El nombre conocido de un producto en un directorio desconocido no basta para descartarlo. Si el archivo no está firmado o su hash no aparece en el despliegue aprobado, mantenga abierto el indicador y busque el mismo hash y destino en otros endpoints. Registre la ventana de consulta, las fuentes y el número de resultados. Si el sensor del endpoint estaba desconectado, marque el alcance como desconocido en vez de informar que ningún otro host se vio afectado. Esta secuencia proporciona al líder del incidente evidencia para decidir sin tratar un patrón como prueba.

:::warning Errores habituales
- **Tratar el tráfico regular como malicioso automáticamente.** Las actualizaciones de software y los agentes de supervisión también generan beacons. Identifique el proceso antes de decidir.
- **Considerar un hallazgo un uso elevado de CPU.** Es una pista. Relaciónela con un nombre de proceso, un hash y una conexión de red.
- **Detenerse en el primer host.** Si un portátil emite beacons, busque el mismo destino en todas partes, incluidos los hosts que ahora están apagados.
- **Ignorar el tráfico cifrado.** No puede leer su contenido, pero sí medir los intervalos, el volumen, el destino y los detalles del certificado.
- **Depender de una sola fuente de inteligencia.** Que ningún servicio de reputación marque una IP no significa que sea legítima. Los atacantes alquilan infraestructura nueva para cada campaña.
- **Omitir la línea base.** Si no sabe qué es normal, cada anomalía es una conjetura.
:::

:::exam-lens Enfoque del examen
- Reconozca un indicador en un registro, paquete o descripción de proceso y clasifíquelo: beaconing, escaneo, exfiltración, persistencia, escalada de privilegios o evasión.
- Decida qué fuente de datos adicional puede confirmar o refutar un indicador.
- Separe las explicaciones probablemente benignas de las posiblemente maliciosas mediante líneas base.
- Conozca los puertos y protocolos que suelen abusarse (445, 3389, 5985, 53, 443) y reconozca sus usos inusuales.
- Elija el siguiente paso de investigación en lugar de pasar directamente a la contención cuando las pruebas son débiles.
:::

## Resumen

- Los indicadores tienen distintos niveles de confianza. Combine pruebas de red, host e inteligencia de amenazas.
- El beaconing se manifiesta en intervalos regulares, tamaños estables y un único destino, por lo general con cierta variación temporal.
- Las señales del host incluyen procesos y rutas extraños, persistencia nueva, privilegios nuevos y archivos comprimidos preparados para su salida.
- Compare siempre con una línea base y busque el mismo indicador en toda la flota.
- Registre qué se sabe, qué se desconoce y qué fuente de datos debe revisar a continuación.
