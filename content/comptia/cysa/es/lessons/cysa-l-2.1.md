---
id: cysa-l-2.1
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-2.1
lang: es
title: Elección del método adecuado de escaneo de vulnerabilidades
summary: Detección de activos, escaneos internos y externos, con credenciales y basados en agentes, métodos pasivos y activos, y cuidado especial
  con sistemas frágiles.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/115/final
  title: SP 800-115, Technical Guide to Information Security Testing and Assessment (NIST)
  checked: 2026-11-23
  expect:
  - technical guide to information security testing
- url: https://www.cisecurity.org/cis-benchmarks
  title: CIS Benchmarks (Center for Internet Security)
  checked: 2026-11-23
  expect:
  - benchmarks
- url: https://csrc.nist.gov/glossary/term/attack_surface
  title: Attack surface (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - attack surface
- url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
  title: SP 800-40 Rev. 4, Enterprise Patch Management Planning (NIST)
  checked: 2026-11-23
  expect:
  - patch management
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
El escaneo trimestral de un hospital informa 40 hallazgos en la red médica y 6.000 en la corporativa. Tres semanas después, el proveedor de una bomba de infusión revela que un escaneo sin autenticación bloqueó dos bombas. Los auditores también exigen pruebas de escaneos autenticados en todos los servidores. Necesita un método exhaustivo para servidores, cuidadoso con equipos frágiles y claro sobre lo que detecta cada técnica.
:::

## Lo que necesita saber

### Qué hace un escaneo de vulnerabilidades

Un escáner de vulnerabilidades detecta activos, identifica servicios y versiones de software y compara los resultados con una base de debilidades y errores de configuración conocidos. NIST SP 800-115, guía técnica para pruebas y evaluaciones de seguridad de la información, considera el escaneo una de varias técnicas de revisión, junto con la revisión de documentos y registros, las pruebas de penetración y otras. El escaneo encuentra problemas conocidos a escala. No demuestra que un problema sea explotable ni encuentra fallas desconocidas.

### Cómo elegir un método: decisiones principales

**Con credenciales o autenticado frente a sin credenciales.**

- Un escaneo sin credenciales ve el sistema como un desconocido en la red: puertos abiertos, banners y servicios expuestos. Muestra la perspectiva del atacante y detecta menos problemas, con más conjeturas.
- Un escaneo con credenciales inicia sesión mediante SSH, WinRM, SMB o un token de API, e inspecciona paquetes instalados, niveles de parches, claves del registro y archivos de configuración. Detecta mucho más y reduce falsos positivos porque lee datos, en vez de deducirlos de banners. Requiere una cuenta de escaneo con los mínimos privilegios que permitan completar la tarea. Proteja esta cuenta como cualquier credencial privilegiada.

**Basado en agentes frente a sin agentes.**

- Los agentes se ejecutan en el host e informan a una consola. Escanean portátiles que se desplazan fuera de la red, no necesitan credenciales entrantes y proporcionan resultados continuos. El costo consiste en desplegar y mantener el software.
- El escaneo sin agentes usa la red y credenciales desde un escáner. Es adecuado para servidores y dispositivos de red que no admiten agentes, pero depende de la conectividad y la programación del escaneo.

**Activo frente a pasivo.**

- Los escaneos activos envían sondeos. Son precisos, pero pueden afectar sistemas frágiles.
- El escaneo pasivo escucha el tráfico, por ejemplo, en un puerto espejo o datos de flujo, y crea un inventario y una lista de debilidades sin tocar los dispositivos. Es más seguro para equipos industriales y médicos, aunque solo detecta los sistemas que se comunican.

**Interno frente a externo.** Un escaneo externo desde Internet muestra qué puede alcanzar un atacante. Uno interno muestra a qué puede acceder un usuario o malware dentro de la red. Necesita ambos.

**Capas de red, host y aplicación.** Un escaneo de red identifica servicios expuestos. Uno de host comprueba parches y configuración. El escaneo web y de API, o prueba dinámica, encuentra defectos de aplicación, como inyección y controles de acceso deficientes. El análisis estático y de composición de software revisa código y bibliotecas antes de la publicación. Los escáneres de contenedores e infraestructura como código detectan problemas en imágenes y plantillas.

### Evaluación de referencias y cumplimiento

Los escaneos de cumplimiento de configuración comparan un sistema con una línea base, como CIS Benchmark, en lugar de una lista CVE. CIS Benchmark contiene guías de configuración consensuadas para sistemas operativos, servicios en la nube y aplicaciones. Un host puede tener todos los parches y aun así incumplir la referencia porque tiene SMBv1 activado.

### Primero, detectar los activos

No puede escanear lo que desconoce. La detección de activos crea el inventario mediante barridos de red, registros DHCP y DNS, API de nube y datos de gestión de endpoints. NIST define la superficie de ataque como el conjunto de puntos por los que un usuario no autorizado puede intentar entrar o extraer datos. El inventario la representa. Las sorpresas habituales son TI no autorizada, servidores de pruebas olvidados y recursos en la nube fuera del alcance del escaneo.

## Cómo funciona en la práctica

Para el hospital, prepare un plan con un método distinto para cada zona.

| Zona | Método | Motivo |
| --- | --- | --- |
| Servidores corporativos | Con credenciales, sin agentes, semanal | Precisión y visibilidad de parches |
| Portátiles | Basado en agentes, continuo | Se conectan desde fuera de la red |
| DMZ y sistemas expuestos a Internet | Escaneo externo mensual sin credenciales más escaneo interno autenticado | Perspectiva del atacante y datos internos |
| Dispositivos médicos | Supervisión pasiva y escaneo activo acordado con el proveedor en una ventana de mantenimiento | Son frágiles y críticos para la seguridad |
| Cuentas de nube | Análisis de postura mediante API, diario | La configuración cambia rápidamente |
| Aplicaciones web | Escaneo dinámico autenticado en ensayo y análisis de código en la canalización | Detectar fallas antes de la publicación |

**Paso 1: detecte.** Un barrido de ping y datos ARP encuentran hosts. Compare el resultado con la base de datos de gestión de configuración (CMDB).

```text
$ nmap -sn 10.20.0.0/22 -oG - | grep Up | wc -l
913
CMDB lists 847 assets in this range. 66 unknown hosts to investigate.
```

**Paso 2: configure el perfil de escaneo.** Para los servidores, active comprobaciones con credenciales y use una cuenta dedicada.

```text
Política de análisis: Servers-Credentialed
  Credenciales: svc-vulnscan (clave SSH, sudo para comandos de solo lectura; administrador local de Windows mediante bóveda LAPS)
  Rango de puertos: predeterminado + 1-65535 solo en DMZ
  Máximo de hosts simultáneos: 20
  Máximo de comprobaciones por host: 4
  Solo comprobaciones seguras: ON
  Ventana horaria: sábados 01:00-05:00
```

**Paso 3: confirme que las credenciales funcionaron.** Si un escaneo autenticado no puede iniciar sesión, pasa silenciosamente a ser un escaneo sin credenciales. Revise en cada host el resultado del plugin «autenticación correcta».

```text
Resumen del resultado de autenticación
  Autenticación correcta: 801 hosts
  Autenticación fallida:     38 hosts -> corregir: clave vencida, bloqueo del cortafuegos y restricciones remotas de UAC
  No se intentó:              8 hosts -> fuera del alcance
```

Sin esta comprobación, un informe limpio de 38 hosts no significa nada.

**Paso 4: use otro método con dispositivos frágiles.** Acuerde un perfil seguro con el proveedor. Use detección pasiva en la VLAN médica y limite el escaneo activo a detectar hosts y servicios. Hágalo en una ventana de mantenimiento, con personal clínico disponible y un plan de reversión para cada clase de dispositivo.

**Paso 5: registre las excepciones.** Añada al registro los dispositivos que no se puedan escanear, el motivo, el control compensatorio, por ejemplo, segmentación y ausencia de ruta a Internet, y una fecha de revisión.

## Comparación de métodos

| Método | Qué ve | Ventaja | Limitación |
| --- | --- | --- | --- |
| Sin credenciales | Puertos abiertos y banners | Perspectiva del atacante, no requiere acceso | Omite problemas locales y hace conjeturas |
| Con credenciales | Parches y configuración | Preciso y detallado | Hay que proteger las credenciales |
| Basado en agentes | Host desde dentro | Funciona con hosts móviles o desconectados | Requiere desplegar y mantener agentes |
| Pasivo | Tráfico | Seguro para OT y dispositivos médicos | No detecta sistemas silenciosos |
| Activo | Sondeos del destino | Preciso y completo | Puede interrumpir sistemas frágiles |
| Escaneo dinámico de aplicaciones | Aplicación en ejecución | Muestra el comportamiento real | Necesita una instancia de prueba y no cubre todo |
| Análisis estático y de composición | Código y bibliotecas | Se integra al principio del ciclo | Puede informar hallazgos que no se pueden alcanzar |

:::predict Un análisis autenticado informa de autenticación correcta en 801 servidores, falla en 38 y no enumera 66 hosts encontrados durante el descubrimiento. ¿Puede el equipo informar cobertura completa de vulnerabilidades?
No. Los resultados muestran dos brechas de cobertura. Investigue los 38 fallos de autenticación porque esos hosts podrían haber recibido solo una vista limitada de la red. Concilie los 66 hosts descubiertos con el inventario de activos, los registros de responsables y las exclusiones aprobadas. Añádalos al alcance o documente por qué quedan fuera. Informe el método de análisis y el estado de autenticación por grupo de activos, no solo el total de hallazgos. Para dispositivos médicos, use el método pasivo aprobado o el acordado con el proveedor e indique sus límites de visibilidad. Programe un nuevo análisis después de corregir el acceso o el alcance y compare sus resultados con el inventario original para respaldar con evidencia cualquier afirmación de finalización.
:::

:::warning Errores habituales
- **Tratar una autenticación fallida como host sin problemas.** Compruebe siempre que las credenciales funcionaron.
- **Escanear sistemas frágiles de producción como si fueran servidores.** Un escaneo puede bloquear un dispositivo. Siga las recomendaciones del proveedor y use ventanas y perfiles seguros.
- **Dejar derechos de administrador de dominio en la cuenta de escaneo.** Use privilegios mínimos y guarde la credencial en un vault.
- **Escanear solo lo conocido.** Primero detecte los activos y trate los hosts desconocidos como hallazgos.
- **Depender de un solo método.** Un escaneo externo no ve parches ausentes y uno autenticado no muestra lo que expone el firewall.
- **Escanear con poca frecuencia.** Un escaneo trimestral deja hasta 90 días sin revisión, más tiempo del que tardan en aparecer muchos exploits.
:::

:::exam-lens Enfoque del examen
- Elija entre escaneo autenticado o no, basado en agentes o sin agentes, activo o pasivo según el activo y el riesgo.
- Explique por qué la detección y el inventario preceden al escaneo.
- Distinga el escaneo de vulnerabilidades de la evaluación de configuración y las pruebas de penetración.
- Reconozca cuándo se requiere cuidado especial con sistemas OT, médicos y otros equipos frágiles.
- Identifique problemas de alcance, autenticación y frecuencia en un escenario.
:::

## Resumen

- Los escáneres comparan software y configuraciones detectados con debilidades conocidas, pero no demuestran explotabilidad.
- Los escaneos autenticados son precisos y requieren cuentas protegidas de privilegios mínimos. Los escaneos no autenticados muestran la perspectiva externa.
- Los agentes ayudan con dispositivos móviles y el escaneo pasivo protege equipos frágiles.
- Primero se detectan y catalogan activos. Todo activo que no se pueda escanear requiere un control compensatorio documentado.
- Combine escaneos externos, internos, de host, de aplicación y de configuración.
