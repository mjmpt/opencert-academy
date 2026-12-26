---
id: sscp-l-1.8
exam: isc2-sscp
exam_version: exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)
objective_ids:
- sscp-1.8
lang: es
title: Colaboración con las operaciones de seguridad física
summary: Los controles físicos protegen personas, dispositivos y medios donde los controles lógicos no pueden llegar. La colaboración une los
  procesos de credenciales, cámaras y guardias con los registros de identidad e incidentes. Las reglas de visitantes, acceso pegado y áreas seguras
  necesitan disciplina en recepción y ensayo. Los registros físicos se convierten en evidencia de seguridad cuando se conservan y se revisan.
  La seguridad de las personas prima sobre la protección de activos en toda decisión de incidente físico.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
  title: NIST SP 800-53 Rev. 5, Security and Privacy Controls (NIST)
  checked: 2026-12-10
  expect:
  - Security and Privacy Controls for Information Systems and Organizations
- url: https://csrc.nist.gov/glossary/term/access_control
  title: NIST glossary, access control (NIST)
  checked: 2026-12-10
  expect:
  - access control
- url: https://csrc.nist.gov/pubs/sp/800/92/final
  title: NIST SP 800-92, Guide to Computer Security Log Management (NIST)
  checked: 2026-12-10
  expect:
  - Guide to Computer Security Log Management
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
Una persona técnica de un centro de datos encuentra que una credencial de limpieza que debió vencer el mes pasado aún abre una puerta de sala de servidores, y la cámara que cubre esa puerta apunta a una pared desde que se movió una estantería. Nadie ha resultado dañado y ningún servidor ha sido tocado, pero la persona líder de seguridad de TI debe decidir si se trata de un asunto de orden interno o de un fallo de control notificable. La administración de instalaciones controla credenciales y cámaras, TI controla los servidores del interior, y cada parte supuso que la otra comprobaba. Esta lección cubre el trabajo conjunto que cierra tales brechas: responsabilidad compartida, disciplina de ciclo de vida para el acceso físico y evidencia que ambos equipos pueden usar.
:::

## Lo que necesita saber

### Por qué la seguridad física forma parte de la seguridad de sistemas

Los controles lógicos suponen un entorno confiable. Una contraseña sólida no impide que alguien salga caminando con un portátil, una unidad de copia de seguridad o un archivo en papel, y el cifrado de red no ayuda si una persona transeúnte puede apagar un servidor. Los controles físicos protegen el entorno del que dependen los sistemas: edificios, salas, racks, cableado, almacenes de medios y las personas que los operan. Cerraduras, credenciales, guardias, cámaras, iluminación, vallas y eliminación segura forman la capa física de la defensa en profundidad. La colaboración importa porque las responsabilidades se dividen de forma natural. Instalaciones gestiona puertas y cámaras, TI gestiona sistemas y datos, y recursos humanos gestiona quién está empleado o contratado. Una brecha en cualquier unión, como una credencial de contratista vencida que aún funciona, se convierte en un riesgo de sistemas sin dueño. Los enunciados de examen señalan esta división con registros discordantes entre listas de credenciales y listas de cuentas. El movimiento correcto es la conciliación conjunta con responsables nombrados en ambos lados, no una nota que diga al otro equipo que lo intente más.

### Ciclo de vida del acceso físico

El acceso físico necesita la misma disciplina de ciclo de vida que el acceso lógico. La petición y la aprobación definen quién entra en qué áreas y por qué. La provisión crea credenciales y PIN limitados a esas áreas y horarios. La revisión retira el acceso cuando cambian los roles, terminan los contratos o las personas se marchan, incluidos personal de limpieza, construcción y proveedores fáciles de olvidar. La conciliación periódica compara los titulares de credenciales con las listas actuales de personal y contratos, y prueba puertas y cámaras en el mismo calendario. Las visitas siguen una vía más estricta: recepción comprueba la identidad, las personas anfitrionas acompañan a las visitas en áreas sensibles, las credenciales vencen visiblemente y los registros de visitas se conservan. Las visitas nunca deben compartir una credencial de personal ni sostener una puerta para una multitud, práctica llamada tailgating que derrota los controles de puerta sin romper cerradura alguna. El acceso de emergencia necesita un procedimiento de rotura de cristal con alarmas y revisión al día siguiente. En los enunciados de examen, el acceso vencido que aún funciona es casi siempre el defecto buscado. Elija la solución que añade puertas de provisión, ciclos de revisión y conciliación entre las listas física y lógica.

### Cámaras, registros y evidencia

Las cámaras disuaden conductas indebidas y registran eventos, pero solo las grabaciones revisadas y conservadas ayudan tras un incidente. La colocación de cámaras debe cubrir entradas, zonas de carga y salas de equipos, con comprobaciones periódicas de que las líneas de visión sobreviven a movimientos de mobiliario y mantenimiento. Los registros de credenciales, las rondas de guardias y los registros de visitas son también registros de seguridad. Necesitan el mismo cuidado que los registros de sistema: almacenamiento protegido, retención definida, sincronización horaria para que los eventos coincidan con los registros de red, y revisión tras incidentes o anomalías. Un evento de credencial a las 02:00 en una puerta de sala de servidores gana significado al cotejarlo con registros de inicio de sesión, imágenes de cámara y tickets de cambio. Las rutinas de colaboración hacen ese cotejo rutinario en lugar de heroico: revisiones conjuntas de incidentes, listas compartidas de contactos y vías de escalada acordadas cuando suena una alarma de puerta de noche. Donde los registros entran en conflicto, las personas y la evidencia física suelen decidir qué ocurrió, ya que los registros digitales pueden alterarlos la misma persona intrusa que entró en la sala. Las respuestas de examen que combinan registros físicos con registros lógicos superan a las que tratan las cámaras como decoración.

### Rutinas de trabajo entre equipos

La colaboración eficaz tiene un ritmo. Las reuniones semanales o mensuales concilian incorporaciones, movimientos y salidas entre los sistemas de credenciales y cuentas. Las comprobaciones conjuntas verifican que las puertas cierran y enganchan, que las cámaras ven las zonas correctas, que los procedimientos de visitas se cumplen en recepción y que los contenedores seguros de medios se vacían según lo programado. Los roles en incidentes se acuerdan de antemano: los guardias aseguran la escena y protegen a las personas, TI preserva la evidencia digital, y ambos equipos registran horas y traspasos. Los ejercicios ensayan las uniones, como una alarma de incendio que vacía el edificio mientras los servidores siguen en marcha, o una posible persona intrusa vista en cámara. Las reglas de seguridad prevalecen sobre las de activos siempre que entren en conflicto. Nadie vuelve a entrar en una zona peligrosa por un portátil, y las rutas de evacuación permanecen despejadas aunque pasen junto a equipos. Los enunciados de examen suelen poner a prueba la prioridad bajo presión: proteja la vida primero, después contenga el riesgo físico y luego preserve la evidencia y restaure el servicio. Las respuestas que anteponen la recuperación de equipos a las personas no superan esa prueba de prioridad.

## Cómo funciona en la práctica

Ambos equipos ejecutan una conciliación conjunta y corrigen la unión. El extracto siguiente muestra las acciones registradas en el ticket compartido.

```text
Acciones conjuntas de seguridad física y sistemas, puerta D4 de la sala de servidores
Conciliación de credenciales:
  Se encontraron activas 3 credenciales vencidas de contratistas; se retiraron el mismo día
  La lista de credenciales de limpieza pasó a una revisión mensual a cargo de instalaciones
Comprobaciones de puerta y cámara:
  Se reparó el cierrapuertas y esta semana se aprobó la prueba del pestillo
  Se reorientó la cámara hacia el acceso a la puerta y se revisó una grabación de prueba
  El reloj de las credenciales se sincronizó con la fuente horaria del servidor
Rutina compartida acordada:
  Comparación mensual de altas, traslados y bajas; ambas listas firmadas
  Se reiteró en recepción la regla de acompañamiento de visitantes; el registro se conserva durante 12 meses
  Cualquier alarma de puerta fuera del horario laboral avisa conjuntamente al guardia y al responsable de guardia de TI
```

La credencial vencida y la cámara mal orientada fueron un solo fallo, no dos descuidos de orden interno. Cada uno se situaba en una unión entre equipos: el ciclo de vida de credenciales quedaba entre instalaciones y contratos, las líneas de visión de cámaras quedaban entre movimientos de estanterías que nadie comunicó a instalaciones, y las fuentes de tiempo quedaban entre dos administraciones. Las correcciones combinan por ello reparaciones técnicas con una rutina compartida y responsables nombrados en ambos lados. La retención y la sincronización convierten los eventos de credencial en evidencia útil para el próximo incidente. Para el examen, siempre que un enunciado divida la responsabilidad entre instalaciones, TI y contratistas, busque el paso de conciliación y la prioridad de seguridad. La responsabilidad conjunta con un calendario supera a la culpa pasada por encima de la valla.

### Comparación

| Elemento físico | Enlace con sistemas | Rutina conjunta |
| --- | --- | --- |
| Acceso con credencial | Listas de cuentas de las mismas personas | Comparación mensual de incorporaciones, movimientos y salidas |
| Alarmas de puerta | Registros de inicio de sesión y cambio dentro de la sala | Guardia y persona líder de guardia de TI llamados juntos |
| Vistas de cámara | Cronologías de incidentes e investigaciones | Comprobaciones de línea de visión tras todo cambio de sala |
| Manejo de visitas | Las reglas de acompañamiento protegen áreas sensibles | Registro de recepción conservado y comprobado puntualmente |
| Jaulas de eliminación segura | Clasificación de datos en los medios en espera | Vaciado según calendario con traspaso firmado |

Los registros físicos y lógicos describen a las mismas personas y lugares. Conciliarlos según un calendario es lo que convierte dos listas en un solo control.

:::predict Una credencial de visitante se devolvió al mediodía. Aparece un evento de puerta para la misma credencial a las 12:08, pero el registro de recepción usa otro reloj. ¿Qué debe establecer el analista antes de atribuir la entrada?
Conserve ambos registros, compruebe las diferencias de reloj y confirme si se reasignó la credencial. Pida a seguridad física que valide el evento de acceso mediante sus registros aprobados antes de vincularlo con una persona.
:::

:::warning Errores comunes
- Tratar las credenciales vencidas de contratistas como inofensivas porque aún no se ha notado robo alguno.
- Instalar cámaras sin comprobaciones de que las líneas de visión sobreviven a cambios de sala y mantenimiento.
- Permitir que las visitas pasen pegadas por puertas controladas mientras el personal mira con educación.
- Guardar registros de credenciales y visitas sin retención, protección ni sincronización horaria.
- Priorizar la recuperación de equipos sobre la seguridad de la vida durante un incidente físico.
:::

:::exam-lens Enfoque del examen
- Aplique disciplina de petición, provisión, revisión y retirada al acceso físico.
- Concilie los titulares de credenciales con las listas de personal, contratos y cuentas según un calendario.
- Use cámaras y registros de acceso como evidencia de seguridad conservada y alineada en el tiempo.
- Defina roles conjuntos de incidente con la seguridad de la vida primero y la evidencia preservada.
- Cierre las brechas de traspaso entre instalaciones, TI, contratistas y recursos humanos.
:::

## Resumen

- Los controles físicos protegen personas, dispositivos y medios donde los controles lógicos no pueden llegar.
- La colaboración une los procesos de credenciales, cámaras y guardias con los registros de identidad e incidentes.
- Las reglas de visitantes, acceso pegado y áreas seguras necesitan disciplina en recepción y ensayo.
- Los registros físicos se convierten en evidencia de seguridad cuando se conservan y se revisan.
- La seguridad de las personas prima sobre la protección de activos en toda decisión de incidente físico.
