---
id: cysa-l-3.1b
exam: cysa
lang: es
title: 'Aplicación de marcos: defensa basada en amenazas, equipos púrpuras y cobertura de detección'
summary: 'Cómo usan ATT&CK y otros marcos los analistas a diario: perfil de amenazas, mapeo de detecciones, ejercicios de equipo púrpura, pruebas con metodologías abiertas e informes de cobertura.'
---

## Escenario

Después del incidente de phishing, el CISO de la aseguradora financia un pequeño programa de defensa basada en amenazas. El responsable del SOC debe decidir qué técnicas de ataque importan más a la empresa, comprobar si las herramientas actuales las detectarían y realizar en seis semanas el primer ejercicio de equipo púrpura junto con el equipo rojo interno. La junta quiere un resumen de una página cada trimestre.

## Lo que necesita saber

### Defensa basada en amenazas

La defensa basada en amenazas prioriza el trabajo de seguridad según cómo actúan adversarios reales contra organizaciones similares. Sus pasos son:

1. **Cree un perfil de amenazas:** ¿qué grupos adversarios y redes criminales atacan su sector, región y tecnología? Consulte informes de ISAC, proveedores, gobiernos e incidentes propios.
2. **Extraiga técnicas:** enumere las técnicas ATT&CK que usan esos adversarios, como T1566 Phishing, T1059.001 PowerShell, T1003 OS Credential Dumping y T1486 Data Encrypted for Impact.
3. **Evalúe la cobertura:** para cada técnica, registre controles preventivos, reglas de detección, fuentes de datos disponibles y playbooks de respuesta.
4. **Priorice las brechas:** corrija primero las técnicas probables con poca cobertura.
5. **Valide:** pruebe con emulación, no con suposiciones.

### Fuentes de datos y detecciones

ATT&CK relaciona **fuentes de datos** y **componentes de datos** con cada técnica, por ejemplo, creación de procesos, ejecución de comandos, contenido de tráfico de red y registros de autenticación. Antes de escribir una regla, confirme que el SIEM contiene suficientes datos. Muchas brechas de cobertura son brechas de datos: registro de bloques de script de PowerShell desactivado, ausencia de registros DNS o falta de registros de auditoría de nube.

### Ejercicios de equipo púrpura

Los **equipos rojos** emulan adversarios y los **equipos azules** se defienden. En ejercicios de **equipo púrpura**, colaboran: el equipo rojo ejecuta una técnica y el azul comprueba si se previno, registró, detectó y respondió. Ajustan los controles en el momento. Esto acelera las mejoras, crea entendimiento compartido y aporta pruebas para las afirmaciones de cobertura.

Los **planes de emulación de adversarios** describen una secuencia realista de técnicas de un grupo específico. Los ejercicios breves y centrados en cinco a diez técnicas son más fáciles de ejecutar y aprovechar que una campaña completa.

### Metodologías de pruebas

| Metodología | Enfoque |
| --- | --- |
| OSSTMM | Pruebas estructuradas de seguridad operativa con métricas definidas |
| OWASP Web Security Testing Guide y Top 10 | Pruebas de aplicaciones web y riesgos comunes |
| Normas de pruebas de penetración, alcance y reglas de participación | Evaluación autorizada con límites claros |
| Emulación basada en ATT&CK | Pruebas centradas en comportamiento para detección y respuesta |

Toda prueba requiere **autorización escrita**, alcance, horario y reglas de participación, sobre todo en producción.

### Informes de cobertura

Use categorías sencillas para cada técnica: **sin cobertura**, **solo registrada**, **detectada** o **prevenida**. Evite mapas térmicos que parecen completos, pero se basan en suposiciones sin probar. Registre los cambios con el tiempo y relacione cada mejora con un ticket o cambio.

### Elección de técnicas para emular

No todas las técnicas merecen la misma prioridad. Elija técnicas que aparezcan en varios informes recientes de su sector, que puedan causar daños graves, como robo de credenciales, movimiento lateral o cifrado, y que las herramientas afirman detectar, pero nunca se han probado. Incluya al menos una técnica que espera no detectar. Demostrar una brecha es tan útil como demostrar una detección porque permite justificar inversiones. Registre el comando o herramienta, la hora, el host y lo que observó el equipo azul, para poder repetir la prueba después de los cambios.

### Comunicación con la dirección

La dirección no necesita identificadores de técnicas. Traduzca los resultados a términos de negocio: «Ahora detectamos en cinco minutos el método usado en la mayoría de los ataques de ransomware de nuestro sector. El trimestre pasado no lo detectábamos». Relacione cada brecha con su riesgo para el negocio y el costo o esfuerzo de corregirla.

## Cómo funciona en la práctica

```text
Week 1: Threat profile
  - Sector reports: ransomware affiliates, business email compromise, credential theft
  - Top 15 techniques selected, e.g. T1566, T1059.001, T1003.001, T1021.001 (RDP),
    T1047 (WMI), T1486, T1567 (exfil to cloud storage)
Week 2-3: Coverage review
  - T1003.001 LSASS dumping: EDR alert exists (detected)
  - T1047 WMI remote execution: logged in EDR but no rule (logged only)
  - T1567 exfiltration to cloud storage: no proxy content inspection (not covered)
Week 4-5: Purple team exercise (authorized, test hosts, business hours)
  - Red runs 8 techniques; blue watches SIEM and EDR live
  - Results: 5 detected, 2 logged only, 1 missed; 3 new rules written and tested same day
Week 6: Report
  - One page: techniques tested, before/after status, next quarter's priorities
```

Idea de detección para T1047 que se redactó después del ejercicio:

```text
Rule: Remote WMI process creation
Logic: process_creation where parent = "WmiPrvSE.exe"
       and child in ("powershell.exe","cmd.exe") and logon_type = network
Tuning: exclude known management servers; review weekly false positives
```

### Continuidad del programa

Repita los ejercicios trimestralmente y rote las técnicas. Vuelva a probar las anteriores después de cambios importantes, como una nueva versión de EDR o una migración del SIEM. Incorpore los incidentes reales al perfil de amenazas. Con el tiempo, el programa se convierte en un registro medible de mejoras de detección y no en un proyecto puntual.

### Relación con la respuesta a incidentes

Los marcos también sirven durante incidentes activos. Cuando se activa una alerta por una técnica, la matriz ATT&CK sugiere acciones posibles del adversario, como movimiento lateral por RDP o SMB después de robar credenciales. Así, los responsables buscan esos comportamientos de inmediato, en vez de esperar otra alerta. Los playbooks pueden incluir identificadores de técnicas para encontrar enseguida los pasos adecuados.

Guarde los resultados en un registro compartido junto al mapa de cobertura. Cada fila incluye técnica, fecha de prueba, resultado, prevenido, detectado, solo registrado o no detectado, regla o control y ticket de seguimiento. Con el tiempo, el registro demuestra ante auditores y aseguradoras que la detección se prueba y no se da por sentada.

Comparta un resumen con el equipo rojo para que el próximo ejercicio aproveche los resultados.

## Errores habituales

- **Basar el mapa de cobertura en afirmaciones del proveedor**, no en pruebas.
- **Escribir reglas sin recopilar los datos necesarios.**
- **Hacer pruebas en producción sin autorización** ni reglas de participación.
- **Hacer ejercicios enormes sin seguimiento.** Es mejor trabajar con ejercicios breves, frecuentes y documentados.
- **Ignorar falsos positivos**, que reducen la confianza en las detecciones nuevas.

## Enfoque del examen

- Explique la defensa basada en amenazas y cómo la respalda ATT&CK.
- Describa ejercicios de equipo púrpura y emulación de adversarios.
- Reconozca metodologías de prueba como OSSTMM y guías OWASP, y la necesidad de autorización.
- Informe la cobertura de detección con honestidad y úsela para priorizar el trabajo.

## Resumen

- Empiece por los adversarios que probablemente lo atacarán.
- Relacione sus técnicas con controles preventivos, registros y detecciones.
- Valide con ejercicios de equipo púrpura, no con suposiciones.
- Las fuentes de datos deben existir antes de que funcionen las detecciones.
- Informe la cobertura de forma sencilla y registre los cambios.
