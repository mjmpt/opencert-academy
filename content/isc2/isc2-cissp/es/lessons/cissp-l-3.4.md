---
id: cissp-l-3.4
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-3.4
lang: es
title: Capacidades de seguridad de los sistemas de información
summary: Protección de memoria, TPM, HSM, cifrado, arranque seguro y la base de computación de confianza.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/glossary/term/trusted_platform_module
  title: Trusted Platform Module (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - trusted platform module
- url: https://csrc.nist.gov/pubs/sp/800/193/final
  title: SP 800-193, Platform Firmware Resiliency Guidelines (NIST)
  checked: 2026-11-23
  expect:
  - firmware
- url: https://csrc.nist.gov/glossary/term/trusted_computing_base
  title: Trusted computing base (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - trusted computing base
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
Una empresa de ingeniería entrega portátiles nuevos al personal que maneja archivos de diseño para un cliente de defensa. El cliente exige que los equipos puedan demostrar que arrancaron con software de confianza, que los discos están cifrados con claves que no pueden copiarse fuera de la máquina y que un programa malicioso no puede leer la memoria de otros programas. La arquitecta de seguridad debe explicar al equipo de puntos finales qué características del hardware y del sistema operativo ofrecen estas propiedades y cómo trabajan juntas. Al mismo tiempo, el equipo de servidores pregunta si las máquinas virtuales en hosts compartidos están lo bastante separadas para las cargas de trabajo de clientes distintos.
:::

## Lo que necesita saber
### La base de hardware y firmware

La seguridad de los sistemas empieza por debajo del sistema operativo. Las características de los procesadores, del firmware y de los chips dedicados dan una raíz de confianza que el software por sí solo no puede proporcionar.

### Protección de procesador y memoria

- **Anillos y modos de privilegio**: el procesador separa el código privilegiado del núcleo del código de usuario. El anillo 0 (núcleo) puede hacer cosas que el anillo 3 (usuario) no puede. Las llamadas al sistema cruzan la frontera bajo control.
- **Memoria virtual y aislamiento de procesos**: cada proceso tiene su propio espacio de direcciones, y la unidad de gestión de memoria (MMU) lo impone. Un proceso no puede leer la memoria de otro sin permiso.
- **Características de protección de memoria**: la no ejecución (NX o DEP) marca las páginas de datos como no ejecutables, la aleatorización de la disposición del espacio de direcciones (ASLR) hace más difíciles de predecir las direcciones, los canarios de pila detectan desbordamientos y la integridad del flujo de control dificulta el secuestro.
- **Virtualización asistida por hardware**: las extensiones del procesador permiten que un hipervisor ejecute los invitados con aislamiento.
- **Entornos de ejecución de confianza (TEE)** y enclaves seguros: una región aislada donde el código y los datos están protegidos incluso frente al sistema operativo. Se usan para el manejo de claves y la computación confidencial en la nube.

### Módulo de plataforma de confianza (TPM)

Un TPM es un chip de seguridad dedicado o un módulo de firmware que proporciona:

- Generación y almacenamiento seguros de claves criptográficas que nunca salen del chip en claro.
- **Registros de configuración de plataforma (PCR)** que guardan medidas (hashes) de los componentes del arranque, lo que respalda el arranque medido y la atestación remota.
- **Sellado**: las claves se liberan solo si la plataforma está en un estado esperado, lo que permite vincular las claves de cifrado de disco a un arranque de confianza.
- Generación de números aleatorios e identidad del dispositivo.

Los productos de cifrado de disco usan un TPM para guardar la clave del volumen, de modo que el disco no puede leerse si se extrae y se coloca en otra máquina, y un cargador de arranque modificado cambia las medidas y bloquea la liberación de la clave.

### Arranque seguro y raíz de confianza

| Mecanismo | Idea |
|---|---|
| Raíz de confianza en hardware | Un punto de partida inmutable, como la ROM de arranque, que verifica la siguiente etapa |
| Arranque seguro | Cada etapa verifica la firma de la siguiente antes de ejecutarla |
| Arranque medido | Cada etapa registra un hash en el TPM, lo que permite comprobarlo después |
| Atestación remota | Un sistema demuestra su estado medido ante un verificador |
| Protección del firmware | La NIST SP 800-193 describe la resiliencia del firmware de plataforma: proteger, detectar y recuperar el firmware |

### Módulos de seguridad de hardware (HSM)

Un HSM es un dispositivo resistente a manipulaciones que genera, almacena y usa claves criptográficas, y realiza las operaciones dentro del dispositivo. Se usa para autoridades de certificación, sistemas de pago y servicios de gestión de claves. Comparado con un TPM, un HSM es compartido, de mayor rendimiento y gestionado de forma centralizada.

### Virtualización y contenedores

| Tecnología | Aislamiento | Notas |
|---|---|---|
| Máquina virtual (VM) | El hipervisor separa los invitados, cada uno con su propio núcleo | Aislamiento fuerte; los fallos de escape son raros, pero graves |
| Contenedor | Los procesos comparten el núcleo del host, separados por espacios de nombres y grupos de control | Más ligeros, aislamiento más débil, así que importan el endurecimiento del host y el mínimo privilegio |
| Microkernel y unikernel | Núcleos mínimos | TCB más pequeña |

Los hipervisores de tipo 1 se ejecutan directamente sobre el hardware. Los de tipo 2 se ejecutan sobre un sistema operativo host. Endurecer el hipervisor y el plano de gestión es crítico.

### Capacidades criptográficas

La aceleración por hardware del cifrado permite cifrar discos completos y redes a bajo coste. Las unidades de autocifrado cifran en la controladora de la unidad. Compruebe la calidad de la implementación, porque algunas unidades de autocifrado han tenido debilidades.

### Características de tolerancia a fallos e integridad

La memoria con corrección de errores (ECC) detecta y corrige errores de bits. Los temporizadores de vigilancia reinician los sistemas bloqueados. Los mecanismos de actualización segura verifican el firmware firmado. Los sensores de manipulación física responden a la apertura física.

### Límites y ataques

Las características del hardware reducen el riesgo, pero no lo eliminan. Los ataques de canal lateral miden el tiempo, el consumo o el comportamiento de la caché para inferir secretos. Los fallos de ejecución especulativa filtraron datos a través de las fronteras de privilegio en algunos procesadores. Las mitigaciones incluyen actualizaciones de microcódigo, cambios en el sistema operativo y, para cargas sensibles, hosts dedicados.

## Cómo funciona en la práctica

### Cumplir los requisitos del cliente

| Requisito | Característica | Configuración |
|---|---|---|
| Demostrar un arranque de confianza | Arranque seguro y arranque medido con TPM | Activar el arranque seguro en el firmware, bloquear los ajustes del firmware con contraseña, enviar la atestación al sistema de gestión de puntos finales |
| Claves que no se pueden copiar | Cifrado de disco sellado con TPM | Cifrado de disco completo con TPM y PIN, clave de recuperación depositada en una bóveda protegida |
| Aislamiento de memoria | Características del sistema operativo | Activar DEP, ASLR y las funciones de seguridad basadas en virtualización donde estén disponibles |
| Detectar firmware modificado | Comprobación de integridad del firmware | Las herramientas del fabricante verifican las firmas y avisan ante discrepancias |
| Seguridad de las actualizaciones | Actualizaciones de firmware firmadas | Solo se aceptan paquetes firmados por el fabricante |

### Una cadena de arranque medido conceptual

```
ROM de arranque (inmutable)  -> verifica la firma del firmware
Firmware                     -> mide el cargador de arranque en PCR 0-4
Cargador de arranque         -> mide el núcleo en PCR 4-8
Sistema operativo            -> mide los controladores y la política en PCR 7-11
La clave del disco se desella solo si los valores PCR coinciden con el estado esperado
El servicio de atestación compara los PCR informados con los valores aprobados
```

Si un atacante cambia el cargador de arranque, los valores PCR cambian, el TPM se niega a liberar la clave del disco y el gestor de puntos finales marca el dispositivo.

### Responder a la pregunta sobre virtualización

Para las cargas de trabajo de clientes distintos, el equipo decide: aislamiento a nivel de VM en clústeres de hipervisores separados, con hosts dedicados para los inquilinos más sensibles, además de segmentación de red y cuentas de gestión separadas. Los contenedores se permiten dentro de un mismo inquilino, pero no como frontera de aislamiento entre clientes.

### Endurecer un host de hipervisor

Mantenga la red de gestión separada, use MFA y acceso basado en roles para los administradores, aplique los parches con prontitud, elimine los servicios no utilizados, active el registro en un sistema central y restrinja las rutas de escape de la VM, como los dispositivos compartidos innecesarios.

:::predict Evidencia: la clave de disco de una laptop está vinculada a mediciones de arranque esperadas, pero una actualización de firmware cambia esas mediciones y el usuario no puede iniciar el dispositivo. ¿Qué debe verificar el equipo de operaciones de endpoints?
Verifique que la actualización de firmware esté aprobada y compare el estado de arranque medido del dispositivo con la línea base esperada. Use el proceso autorizado de recuperación de claves para restablecer el acceso y luego confirme la cadena de arranque y el estado del cifrado. Mantenga habilitado el arranque seguro; si no se puede establecer la confianza, aísle la laptop del trabajo sensible y escale el caso al soporte de endpoints.
:::

### Ejemplo resuelto: aplicar la decisión

Revise el registro de aprobación de la actualización y el procedimiento de recuperación del dispositivo antes de cambiar la configuración de arranque. El TPM protege la liberación de claves según el estado configurado de la plataforma; no determina si una actualización está autorizada. Confirme la identidad del dispositivo, la versión actual del firmware, el estado de arranque medido esperado y si la actualización está firmada y aprobada. Use el proceso de recuperación custodiado por la organización para restablecer el acceso y luego verifique la cadena de arranque y el estado del cifrado del dispositivo. No deshabilite el arranque seguro como atajo habitual. Si la recuperación funciona, compare las mediciones con la línea base aprobada y recopile evidencia de atestación. Si falla, aísle la laptop del trabajo sensible hasta que el soporte pueda establecer un estado de confianza. El registro del incidente debe relacionar la actualización, el dispositivo afectado, la acción de recuperación y la verificación final. Una prueba de servicio independiente debe confirmar que el personal de soporte autorizado puede obtener la clave de recuperación y que el acceso queda registrado. Este escenario distingue tres responsabilidades: integridad del firmware, protección de claves y continuidad del negocio. Cada una requiere evidencia propia. Un TPM puede ayudar a imponer el estado esperado, mientras que la administración de endpoints y los procedimientos de recuperación documentados aportan el control operativo correspondiente.

:::warning Errores comunes
- **Suponer que un TPM por sí solo cifra los datos.** Protege las claves. El software de cifrado lo usa.
- **Tratar los contenedores como equivalentes a las VM.** Comparten núcleo.
- **Ignorar el firmware.** El firmware comprometido sobrevive a las reinstalaciones del sistema operativo.
- **Confiar en las características del hardware sin parchear.** El microcódigo y el firmware necesitan actualizaciones.
- **Olvidar las claves de recuperación.** Perder las claves de recuperación puede eliminar el acceso a los datos.
- **Creer que el hardware acaba con los canales laterales.** Requieren mitigación por capas.
:::

:::exam-lens Enfoque del examen
- Describa lo que aportan un TPM, un HSM, el arranque seguro, el arranque medido y la atestación.
- Explique técnicas de protección de memoria como DEP, ASLR y el aislamiento de procesos.
- Compare el aislamiento de las VM con el de los contenedores.
- Comprende el papel de un entorno de ejecución de confianza.
- Elija la característica de hardware que se ajusta a un requisito, como la protección de claves o la integridad del arranque.
:::

## Resumen

- Las raíces de confianza en hardware dan una base que el software no puede proporcionar.
- Los TPM protegen las claves y registran las medidas del arranque para el sellado y la atestación.
- Los HSM realizan las operaciones criptográficas en dispositivos resistentes a manipulaciones para servicios compartidos.
- La protección de memoria y la separación de privilegios limitan el daño de un código defectuoso.
- Las VM aíslan con más fuerza que los contenedores, que comparten núcleo.
- Las características de hardware necesitan parches, buena configuración y defensas por capas.
