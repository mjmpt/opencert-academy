---
id: cysa-l-2.2
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-2.2
lang: es
title: Análisis de resultados de herramientas de evaluación de vulnerabilidades
summary: Lectura de resultados de escáneres de red, aplicaciones web y postura en nube, además de depuradores, para distinguir hallazgos reales
  de falsos positivos.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/115/final
  title: SP 800-115, Technical Guide to Information Security Testing and Assessment (NIST)
  checked: 2026-11-23
  expect:
  - technical guide to information security testing
- url: https://csrc.nist.gov/glossary/term/false_positive
  title: False positive (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - false positive
- url: https://owasp.org/www-project-top-ten/
  title: OWASP Top 10 (OWASP)
  checked: 2026-11-23
  expect:
  - web application security risks
- url: https://www.first.org/cvss/
  title: Common Vulnerability Scoring System (FIRST)
  checked: 2026-11-23
  expect:
  - common vulnerability scoring system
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
El informe del escáner para sus servidores web indica un hallazgo «Crítico», una versión antigua de TLS activada, una nota «Informativa» sobre un banner y otras 214 líneas. El responsable del sistema responde al ticket: «Su herramienta se equivoca. Quitamos ese módulo el mes pasado». Parte del trabajo consiste en leer un informe de forma crítica: qué campos importan, cómo interpretar un vector CVSS, cómo determinar si un hallazgo es real y cómo explicarlo para que el responsable lo corrija.
:::

## Lo que necesita saber

### Anatomía de un hallazgo

La mayoría de los informes de escáner contienen los mismos campos, aunque los nombren de distinta forma:

- **Identificador y nombre del plugin o comprobación.**
- **Identificador CVE**, si existe, con un enlace a su descripción pública.
- **Activo afectado**, puerto y protocolo.
- **Gravedad**, normalmente derivada de CVSS.
- **Pruebas** que activaron la comprobación: respuesta, cadena de versión o valor del registro.
- **Solución** y referencias.
- **Primera y última detección**, y estado, como nuevo, abierto o corregido.

El campo de pruebas suele resolver la mayoría de las discusiones. Una comprobación basada en un banner que lee `Server: Apache/2.4.49` solo demuestra que el banner indica esa versión. Una comprobación autenticada que lee la versión del paquete instalado aporta más información.

### Lectura de CVSS

El Common Vulnerability Scoring System, mantenido por FIRST, asigna una gravedad numérica de 0.0 a 10.0 según características medibles. Las métricas base describen la falla. En la versión 3.1 son:

| Métrica | Valores | Significado |
| --- | --- | --- |
| Vector de ataque (AV) | Red, adyacente, local, físico | Cómo accede el atacante |
| Complejidad del ataque (AC) | Baja, alta | Condiciones fuera del control del atacante |
| Privilegios requeridos (PR) | Ninguno, bajos, altos | Acceso necesario antes del ataque |
| Interacción del usuario (UI) | Ninguna, necesaria | Si la víctima debe realizar una acción |
| Alcance (S) | Sin cambios, cambiado | Si el impacto cruza un límite de seguridad |
| Confidencialidad, integridad y disponibilidad (C, I, A) | Ninguna, baja, alta | Impacto en cada dimensión |

Los niveles de gravedad de v3.x son: ninguno, 0.0; bajo, de 0.1 a 3.9; medio, de 4.0 a 6.9; alto, de 7.0 a 8.9; y crítico, de 9.0 a 10.0.

Una cadena de vector contiene esos valores. Por ejemplo:

```text
CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H   base score 9.8 (Critical)
```

Se interpreta así: acceso por red, baja complejidad, sin privilegios ni interacción del usuario, alcance sin cambios e impacto alto en confidencialidad, integridad y disponibilidad. Es una falla remota, sin autenticación y con impacto completo. Compárela con esta:

```text
CVSS:3.1/AV:L/AC:L/PR:L/UI:N/S:U/C:H/I:H/A:H   base score 7.8 (High)
```

Se requiere acceso local y privilegios bajos. El impacto es igual, pero la urgencia es menor en un servidor al que nadie tiene acceso local.

FIRST también publicó CVSS v4.0, que añade métricas como Attack Requirements, separa el impacto en el sistema vulnerable del impacto en los sistemas posteriores y admite ajustes de amenaza y de entorno. Los escáneres pueden informar puntuaciones v3.1 o v4.0; compruebe cuál está leyendo.

CVSS Base describe gravedad, no riesgo. Las métricas Temporal de v3.1 o Threat de v4.0 incorporan la madurez del exploit. Las métricas de entorno permiten ajustar la puntuación a los controles y el valor de sus activos.

### Resultados verdaderos y falsos

| Indicación del escáner | Realidad | Clasificación |
| --- | --- | --- |
| Vulnerable | Vulnerable | Verdadero positivo |
| Vulnerable | No vulnerable | Falso positivo |
| No vulnerable | Vulnerable | Falso negativo |
| No vulnerable | No vulnerable | Verdadero negativo |

El glosario de NIST define un falso positivo como una alerta que indica incorrectamente que hay actividad maliciosa. En un escaneo, es un hallazgo de un problema inexistente. Los falsos negativos son más peligrosos porque no motivan una investigación. Causas comunes de falsos positivos: parches retroportados, donde el proveedor corrige la falla sin cambiar el número de versión; comprobaciones basadas solo en banners; alojamiento compartido; y servicios retirados que siguen respondiendo. Los falsos negativos pueden deberse a credenciales fallidas, filtrado de red, software no compatible o plugins de escáner desactualizados.

### Validación

Valide un hallazgo antes de escalarlo:

1. Revise las pruebas y la lógica de la comprobación.
2. Repítala con otro método, como un comando manual o una herramienta distinta.
3. Consulte el aviso del proveedor sobre parches retroportados.
4. Compruebe la explotabilidad solo dentro de las reglas acordadas.
5. Registre la conclusión y las pruebas, incluso si es un falso positivo, para que el siguiente escaneo no lo vuelva a generar.

### Correlación de hallazgos

Agrupe los hallazgos por causa raíz. Cuatrocientos hallazgos de «parche ausente» pueden deberse a tres imágenes base desactualizadas. Compare escaneos para detectar tendencias: una vulnerabilidad que reaparece después de corregirla puede señalar que una canalización vuelve a desplegar la imagen antigua.

## Cómo funciona en la práctica

Revise el hallazgo discutido sobre TLS.

**1. Lea las pruebas.**

```text
Plugin: TLS Version 1.0 Protocol Detection
Host: 10.20.7.31   Port: 443/tcp
Evidence:
  TLSv1 is enabled and the server supports at least one cipher.
Severity: High (CVSS v3.1 base 6.5, vector CVSS:3.1/AV:N/AC:H/PR:N/UI:N/S:U/C:H/I:H/A:N)
```

**2. Repita la comprobación de forma independiente.**

```text
$ openssl s_client -connect 10.20.7.31:443 -tls1 </dev/null 2>&1 | grep -E "Protocol|Cipher|alert"
New, TLSv1.0, Cipher is ECDHE-RSA-AES256-SHA
Protocol  : TLSv1
```

El handshake se completó con TLS 1.0, por lo que el hallazgo es un verdadero positivo. El módulo de aplicación que retiró el responsable del sistema no guardaba relación.

**3. Corrija y explique.** La solución consiste en una configuración del servidor, como `ssl_protocols TLSv1.2 TLSv1.3;` en nginx o su equivalente en el balanceador de carga. Vuelva a escanear para confirmar.

**4. Ejemplo de falso positivo.**

```text
Plugin: Apache 2.4.49 Path Traversal (CVE-2021-41773)
Evidence: Server banner: Apache/2.4.49 (Ubuntu)
```

El Apache empaquetado informa una cadena de versión, pero la distribución retroportó las correcciones. Revise el registro de cambios del paquete:

```text
$ apt changelog apache2 | grep -m1 -i CVE-2021-41773
  * SECURITY UPDATE: path traversal ... CVE-2021-41773
```

El proveedor corrigió el paquete y el banner induce a error. Marque el hallazgo como falso positivo, adjunte las pruebas y configure el plugin para hacer comprobaciones autenticadas de paquetes.

**5. Interprete la puntuación en contexto.** Una puntuación 9.8 en un equipo de pruebas interno sin datos es menos urgente que 6.5 en el gateway de pagos. La puntuación inicia la conversación. La priorización la completa, como verá en la siguiente lección.

### Lectura de niveles de gravedad entre herramientas

Cada producto puede nombrar de forma distinta los intervalos CVSS, y algunos añaden una puntuación propia de prioridad. No compare números de herramientas distintas sin comprobar qué significa cada uno.

:::predict Un analizador marca vulnerable una versión antigua de un paquete, pero el registro de cambios de la distribución documenta una corrección de seguridad incorporada. ¿Qué evidencia debe respaldar el cierre del hallazgo?
El número de versión por sí solo no basta para decidir. Confirme el paquete instalado y la compilación exacta de la distribución en el host afectado y compare la entrada del registro del proveedor con la vulnerabilidad pertinente y la revisión del paquete corregida. Compruebe el método de detección del complemento del analizador y si dependió solo de un anuncio de versión. Si es seguro, use una consulta de paquete independiente de solo lectura o evidencia de análisis autenticado. Registre el host, la compilación observada, la referencia del proveedor, la fecha de comprobación y el razonamiento en el hallazgo. Márquelo como falso positivo solo cuando la evidencia establezca que esa compilación instalada contiene la corrección. Si no se puede verificar el paquete o fallaron las credenciales, mantenga el resultado sin resolver y organice una comprobación fiable. Una puntuación alta no sustituye la validación y el cierre debe poder reproducirse durante el siguiente análisis.
:::

:::warning Errores habituales
- **Confundir la etiqueta de gravedad con el riesgo.** La gravedad es un factor. También importan el valor del activo, la exposición y la explotación.
- **Aceptar como prueba un resultado basado en banners.** Compruebe la versión del paquete o realice una prueba segura.
- **Marcar falsos positivos sin pruebas.** El hallazgo volverá y nadie sabrá por qué lo cerró.
- **Ignorar falsos negativos.** Un resultado limpio con autenticación fallida no es limpio.
- **Mezclar versiones CVSS.** Una puntuación v2 y una v3.1 para la misma CVE pueden diferir.
- **Contar hallazgos en vez de corregir causas.** Una plantilla deficiente puede generar cientos de filas.
:::

:::exam-lens Enfoque del examen
- Interprete un vector o una puntuación CVSS e indique qué implica para la urgencia.
- Distinga verdaderos y falsos positivos y negativos, y explique cómo confirmarlos.
- Lea un resultado del escáner y decida si las pruebas bastan.
- Explique por qué varían las puntuaciones entre herramientas y versiones.
- Identifique la causa raíz de varios hallazgos similares.
:::

## Resumen

- Los informes combinan pruebas y afirmaciones. Lea primero el campo de pruebas.
- CVSS Base describe la gravedad técnica. La cadena de vector muestra cómo funciona el ataque.
- Los falsos positivos consumen tiempo y los falsos negativos ocultan riesgos. Valide en ambos sentidos.
- Registre los resultados de validación para que los hallazgos no vuelvan como ruido.
- Agrupe los hallazgos por causa raíz y priorícelos según el contexto.
