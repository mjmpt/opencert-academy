---
id: cissp-l-7.1
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-7.1
lang: es
title: Comprender y cumplir las investigaciones
summary: Cómo recopilar y manejar las evidencias para que sigan siendo utilizables, el proceso forense desde la recogida hasta el informe, el
  orden de volatilidad, la cadena de custodia, las técnicas de investigación, las herramientas forenses y los artefactos digitales habituales.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/86/final
  title: SP 800-86, Guide to Integrating Forensic Techniques into Incident Response (NIST)
  checked: 2026-11-25
  expect:
  - forensic
- url: https://csrc.nist.gov/glossary/term/chain_of_custody
  title: Chain of custody (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - chain of custody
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
Un viernes por la tarde, el director financiero informa de que un contable senior podría haber copiado datos bancarios de clientes a una cuenta personal en la nube antes de presentar su dimisión. RR. HH. quiere despedir al empleado de inmediato, el departamento jurídico dice que el caso podría acabar en los tribunales y un técnico de TI entusiasta ya ha iniciado sesión en el portátil del empleado "para echar un vistazo". El CISO detiene cualquier acceso adicional y llama al responsable de la investigación. La investigación debe establecer qué ocurrió y, al mismo tiempo, mantener cada pieza de evidencia utilizable, tanto si el caso termina como un asunto disciplinario interno, como una reclamación civil o una denuncia penal.
:::

## Lo que necesita saber
### Tipos de investigación y niveles de prueba

El tipo de investigación determina el rigor con el que hay que manejar las evidencias. Las investigaciones administrativas examinan las infracciones de la política interna. Los casos civiles necesitan **preponderancia de la prueba**. Los casos penales necesitan una prueba **más allá de toda duda razonable**. Las investigaciones regulatorias siguen las reglas del regulador. Como un caso interno puede convertirse en un caso legal, la práctica segura consiste en tratar las evidencias desde el principio como si pudieran usarse en un juicio.

### El proceso forense

NIST SP 800-86 describe cuatro fases:

| Fase | Objetivo | Ejemplos |
|---|---|---|
| Recogida | Identificar, etiquetar, registrar y adquirir datos preservando su integridad | Imágenes de disco, captura de memoria, exportaciones de registros, fotografías |
| Examen | Procesar grandes cantidades de datos para encontrar los elementos relevantes | Filtrado, búsquedas por palabras clave, recuperación de archivos, decodificación |
| Análisis | Extraer conclusiones de los datos examinados | Cronologías, correlación de eventos, atribución de acciones |
| Informe | Presentar resultados, métodos y límites | Informe escrito, testimonio pericial |

### Principios de recogida

- **No modificar el original.** Trabaje con copias forenses, no con el soporte original. Use **bloqueadores de escritura** al crear imágenes de discos.
- **Orden de volatilidad**: recoja primero los datos más volátiles, porque desaparecen antes: registros y caché de la CPU, después la memoria, los procesos en ejecución y las conexiones de red, luego los archivos temporales, después el disco y, por último, los registros remotos y las copias de seguridad.
- **Calcule el hash de todo**: calcule un hash criptográfico (como SHA-256) de cada imagen en el momento de la adquisición y verifíquelo después para demostrar que nada cambió.
- **Documente todo**: quién, qué, cuándo, dónde y cómo, con fotografías de la escena y de las pantallas.
- **Adquisición en vivo frente a adquisición en apagado**: apagar el equipo conserva el disco, pero pierde la memoria; capturar primero la memoria conserva los procesos en ejecución, las claves de cifrado y las conexiones de red. La elección depende del caso.

### Cadena de custodia

La **cadena de custodia** es el registro documentado e ininterrumpido de quién manejó cada elemento de evidencia, cuándo, por qué y qué hizo con él, desde la recogida hasta el tribunal. Los huecos o el manejo sin explicar pueden hacer que la evidencia no sea admisible o que resulte menos creíble. Controles prácticos: bolsas de evidencias con precintos que dejen constancia de manipulación, números únicos de elemento, un registro de custodia firmado en cada traspaso y almacenamiento bajo llave con acceso restringido.

### Tipos de evidencia y reglas

- **Evidencia real**: objetos físicos, como un portátil o un pendrive USB.
- **Evidencia documental**: registros, registros de sistema, correos y archivos.
- **Evidencia testifical**: declaraciones de testigos, incluidos los peritos.
- **Evidencia demostrativa**: gráficos y cronologías que ayudan a explicar otras evidencias.

Las evidencias deben ser **pertinentes**, **auténticas** (demostrado que son lo que dicen ser) y **fiables**, y obtenerse de forma lícita. Los registros generados en el curso normal del negocio suelen ser más sólidos que los registros creados después de los hechos.

### Técnicas de investigación

Los investigadores construyen **cronologías** a partir de muchas fuentes, correlacionan eventos entre sistemas, entrevistan a personas y consideran el **motivo, la oportunidad y los medios**. El **principio de intercambio de Locard** dice que todo contacto deja una huella, lo que en términos digitales significa que las acciones dejan artefactos en algún sitio. Los investigadores se mantienen objetivos: buscan evidencias que refuten la teoría tanto como las que la apoyan.

### Herramientas forenses y artefactos

Las herramientas incluyen herramientas de imagen de disco, bloqueadores de escritura, herramientas de adquisición de memoria, suites forenses para el análisis del sistema de archivos, herramientas de captura de red y plataformas de análisis de registros. Las herramientas deben probarse y validarse antes de su uso en campo, y sus versiones deben registrarse.

Artefactos habituales:

| Fuente | Artefactos |
|---|---|
| Equipo final | Marcas de tiempo del sistema de archivos, historial del navegador, listas de archivos recientes, rastros de prefetch y de ejecución, historial de dispositivos USB, archivos borrados, contenido de la memoria |
| Red | Registros de proxy y cortafuegos, consultas DNS, NetFlow, capturas de paquetes |
| Nube y SaaS | Registros de inicio de sesión, registros de auditoría de uso compartido y descargas de archivos, registros de actividad de administración |
| Móvil | Mensajes, datos de aplicaciones, historial de ubicaciones |

### Informe y coordinación legal

Las investigaciones deben implicar pronto al asesor jurídico, sobre todo cuando intervienen leyes de privacidad, derechos de los empleados o las fuerzas de seguridad. Los informes exponen hechos, métodos, herramientas, hallazgos y límites, sin especulaciones. Algunos casos deben notificarse a los reguladores o a las fuerzas de seguridad dentro de plazos establecidos.

## Cómo funciona en la práctica

### Gestionar el caso del contable

```text
1. Detener: no más inicios de sesión en el portátil; el técnico de TI anota exactamente qué hizo
   y cuándo (sus acciones forman ya parte del registro).
2. Jurídico y RR. HH. acuerdan el alcance de la investigación; retención legal del buzón del
   usuario, de sus archivos en la nube y de los registros.
3. Recoger (por orden de volatilidad): el portátil sigue encendido -> capturar la memoria y
   después apagarlo y crear la imagen del disco con bloqueador de escritura; se registran los
   hashes SHA-256.
4. Exportar registros: registros de proxy y DNS, registros de inicio de sesión y de descargas
   de la nube, alertas de DLP, registros de tarjetas de acceso de los últimos 30 días.
5. Cadena de custodia: portátil embolsado y precintado, números de elemento, registro de
   custodia firmado, almacenamiento de evidencias bajo llave.
6. Examinar y analizar sobre copias: la cronología muestra una exportación grande desde el
   sistema financiero, una subida desde el navegador a un dominio personal de la nube y la
   conexión de un USB el mismo día.
7. Informar a jurídico y a RR. HH. con hechos, métodos y límites; jurídico decide los pasos siguientes.
```

### Por qué importa el inicio de sesión del técnico

Su inicio de sesión cambió las marcas de tiempo y pudo haber sobrescrito datos borrados. No destruye el caso, pero debe documentarse con honestidad para que la defensa no pueda alegar una manipulación oculta.

### Resolver un conflicto de evidencia sin hacer conjeturas

La imagen de la laptop del contador tiene un hash de adquisición verificado. La exportación de auditoría de la nube muestra una descarga grande a las 16:42, mientras que el registro del proxy muestra una conexión del navegador a un dominio de almacenamiento personal a las 16:47. La persona empleada dice que movió los archivos para un trabajo aprobado. Una persona testigo recuerda haber visto una unidad extraíble, pero no puede identificar a su dueño. La persona investigadora registra cada fuente y sus limitaciones, y luego crea una cronología con las marcas de tiempo originales y las zonas horarias documentadas. La secuencia de cinco minutos justifica seguir investigando, pero por sí sola no demuestra quién inició la transferencia ni qué contenían los archivos. El equipo revisa la solicitud de trabajo aprobada, los registros pertinentes de acceso a archivos y el historial del dispositivo en copias forenses. Documenta el inicio de sesión anterior del técnico porque esa acción puede afectar las marcas de tiempo del equipo. El área legal y RR. HH. revisan el alcance autorizado antes de las entrevistas o de recopilar más datos. El informe separa los hechos observados directamente de las interpretaciones y señala los registros que faltan. Este enfoque proporciona a quienes toman decisiones un relato rastreable sin presentar una explicación plausible como un hecho comprobado.

:::predict El registro de auditoría de la nube muestra una descarga grande a las 16:42, y el registro del proxy muestra una conexión a un almacenamiento personal cinco minutos después. Una persona testigo solo recuerda haber visto una unidad extraíble. ¿Qué puede concluir ahora la persona investigadora?
Los registros respaldan una secuencia de hechos que merece examinarse, pero no demuestran quién movió qué archivos ni por qué. Preserve y correlacione los registros autorizados, examine copias forenses, documente la declaración de la persona testigo y sus límites, e informe por separado las observaciones y las conclusiones.
:::

:::warning Errores comunes
- **Investigar sobre el dispositivo original.** Cada acción cambia la evidencia; trabaja con copias verificadas.
- **Desenchufar por reflejo.** Se pierde la evidencia de la memoria; decida según el caso.
- **Huecos en la cadena de custodia.** Un manejo no documentado debilita o destruye el valor de la evidencia.
- **Olvidar los registros de la nube y de SaaS.** Los periodos de retención son cortos; consérvelos cuanto antes.
- **Especular en los informes.** Expón hechos, métodos y límites.
- **Dejar fuera al departamento jurídico.** La privacidad, el derecho laboral y el derecho penal determinan qué puede recopilarse y cómo.
:::

:::exam-lens Enfoque del examen
- Describa las fases de recogida, examen, análisis e informe.
- Aplique el orden de volatilidad, los bloqueadores de escritura y los hashes a la recogida de evidencias.
- Explique la cadena de custodia y qué la rompe.
- Distingue los tipos de evidencia y los niveles de prueba de las distintas investigaciones.
- Identifique los artefactos forenses en equipos finales, redes y servicios en la nube.
:::

## Resumen

- Trate cada investigación como si las evidencias pudieran llegar a un tribunal.
- Recoja primero los datos volátiles, use bloqueadores de escritura y verifique con hashes.
- La cadena de custodia registra cada manejo de cada elemento.
- Las evidencias deben ser pertinentes, auténticas, fiables y obtenidas de forma lícita.
- Las cronologías a partir de artefactos de equipos finales, red y nube muestran qué ocurrió.
- Los informes exponen hechos, métodos y límites; el asesor jurídico guía el proceso.
