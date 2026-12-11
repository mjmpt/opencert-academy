---
id: sscp-l-2.4
exam: isc2-sscp
lang: es
title: "Modelos de control de acceso y administración"
summary: "['El control de acceso decide quién puede realizar qué acciones sobre qué objetos y en qué condiciones.', 'Los modelos discrecional, obligatorio, por roles y basado en atributos asignan la autoridad de forma distinta.', 'Los permisos necesitan privilegio mínimo, permiso por defecto solo dentro de un rol y revisión periódica.', 'Las listas de acceso y las políticas deben probarse desde el lado de la persona usuaria, no solo leerse como configuración.', 'El acceso denegado necesita una vía de petición más rápida que compartir cuentas o archivos.']"
---

## Escenario

Una biblioteca restringe algunos registros por sucursal, otros por rol del personal y otros por sensibilidad legal, mientras las gerencias siguen añadiendo excepciones mediante carpetas compartidas porque el proceso de petición tarda una semana. Las personas usuarias se quejan del servicio lento, las auditorías se quejan de recursos compartidos amplios y el personal se queja de que las reglas cambian con cada supervisión. Esta lección explica los principales modelos de control de acceso, cómo los expresa la administración en permisos y política, y cómo mantener el sistema lo bastante usable para que el personal deje de rodearlo.

## Lo que necesita saber

### Modelos que asignan autoridad

Los modelos de control de acceso difieren en quién decide los derechos. En el control de acceso discrecional, la persona propietaria del recurso concede permisos, como en los ajustes de uso compartido de archivos donde la persona creadora elige lectores y escritores. La flexibilidad es alta y la consistencia baja, ya que las personas propietarias conceden con generosidad para evitar quejas. En el control de acceso obligatorio, una autoridad central etiqueta sujetos y objetos con habilitaciones de seguridad, y las reglas imponen compartimentos sin importar los deseos de la persona propietaria, un patrón común en entornos clasificados. El control de acceso basado en roles agrupa los permisos en roles como bibliotecario, gerente de sucursal o auditor, y las personas obtienen derechos mediante la membresía en roles que sigue a las funciones laborales. El control de acceso basado en atributos evalúa afirmaciones sobre el usuario, el recurso, la acción y el contexto, como sucursal igual a sucursal del registro y hora dentro del horario de apertura, implementando la política de forma dinámica. Los enunciados de examen señalan los modelos con pistas sobre quién fija las etiquetas, si las personas propietarias comparten libremente y si las decisiones mencionan rol o atributos. Elegir el modelo que corresponde a la historia de gobernanza importa más que nombrar tecnología de moda.

### Permisos, grupos y privilegio mínimo

La administración convierte los modelos en ajustes: grupos para roles, grupos anidados para la estructura organizativa, entradas de permiso para acciones de lectura, escritura, ejecución o aprobación, y reglas de denegación usadas con moderación para exclusiones duras. El privilegio mínimo se aplica en cada capa. Un rol necesita las acciones que exigen sus funciones, sobre los objetos que tocan esas funciones, durante la duración de la asignación. Los grupos amplios como todo el personal con escritura en unidades compartidas son comodidad administrativa comprada con hallazgos de auditoría. El anidamiento de grupos necesita cuidado porque los derechos heredados por cadenas profundas sorprenden a todas las personas durante la respuesta a incidentes. La elevación temporal debe vencer automáticamente, y las vías de rotura de cristal deben alarmar. Probar desde el lado de la persona usuaria atrapa errores que leer la configuración no ve, ya que los permisos efectivos combinan membresía en grupos, ajustes del objeto y herencia. Los profesionales deben probar cuentas representativas para cada rol tras los cambios, incluido un caso denegado. Las respuestas de examen que prueban el acceso efectivo por rol superan a las que solo inspeccionan la pantalla de permisos.

### Decisiones basadas en atributos y contexto

Los sistemas basados en atributos brillan cuando los derechos dependen de combinaciones que los roles solos expresan mal: una persona clínica puede leer registros de su propia clínica durante su turno, una persona auditora puede leer registros de cualquier sucursal durante una ventana de auditoría, y nadie puede exportar datos regulados a dispositivos no gestionados. Los motores de políticas evalúan atributos desde proveedores de identidad, grupos de directorio, estado del dispositivo y hora, y después permiten o deniegan con condiciones. Registrar las entradas de la decisión importa porque las disputas tras una denegación necesitan explicaciones. La complejidad de ABAC es real: la calidad de los atributos, las pruebas de políticas y el comportamiento de respaldo deciden si el sistema ayuda o bloquea el trabajo. Un despliegue sensato empieza con fundamentos por roles, añade atributos para las pocas reglas de contexto de alto riesgo y mantiene la denegación por defecto para que los atributos ausentes fallen en cerrado. Los enunciados de examen que mencionan hora, ubicación, salud del dispositivo o sensibilidad de datos junto a un rol apuntan a decisiones basadas en atributos. Elija ABAC donde el contexto cambie de verdad el derecho, y mantenga modelos más sencillos donde las funciones sean estables.

### Excepciones, revisiones y vías de usuario

Todo sistema de acceso acumula excepciones, y las excepciones no gestionadas se convierten en la política real. Las excepciones necesitan una persona responsable, un motivo comercial, una fecha de vencimiento y límites compensatorios como acceso de solo lectura o sesiones supervisadas. Las revisiones deben examinar el acceso efectivo por rol, las membresías dormidas, las personas propietarias que conceden derechos discrecionales con demasiada amplitud y las carpetas compartidas que crecieron por acumulación. Igualmente importante es la vía legítima de petición. Si las concesiones tardan una semana mientras compartir tarda un minuto, el personal compartirá, y los controles gobernarán solo a quienes actúan con honestidad. Publique el acceso inicial rápido, el acceso sensible mediante tickets aprobados por gerencia y el acceso de emergencia mediante vías alarmadas. Comunique las decisiones con motivos para que las personas usuarias denegadas puedan corregir atributos como sucursal errónea o capacitación vencida. En los enunciados de examen, mire más allá del nombre del modelo hacia la operabilidad. El mejor modelo es el que el personal puede seguir a diario con revisiones que encuentran la deriva antes que las auditorías.

## Cómo funciona en la práctica

La biblioteca mapea cada tipo de registro a un modelo y prueba el acceso efectivo con cuentas representativas. El extracto siguiente muestra las comprobaciones de permisos resultantes.

```text
Access test extract, library records system
Role based core:
  librarian -> read and edit catalogue records for home branch
  branch_manager -> librarian rights plus approve purchases under limit
  auditor -> read all branches, no edit rights, audit window dates required
Attribute conditions applied:
  Export of patron lists requires role auditor or manager AND audit window active
  Records marked restricted deny all roles except security officer
  Access from unmanaged device allows catalogue search only
Effective access tests with dummy accounts:
  Librarian from branch A editing branch B record: denied, reason logged
  Auditor inside audit window exporting patron list: allowed, event logged
  Auditor outside audit window exporting patron list: denied, reason logged
Exception register: one read only share for supplier delivery notes, owner named, expires in 30 days
```

El diseño mantiene el acceso por roles para funciones estables y añade condiciones de atributos donde el contexto cambia los derechos, como ventanas de auditoría y gestión de dispositivos. Las pruebas de acceso efectivo demuestran que la combinación se comporta como se pretende, incluidos casos denegados con motivos registrados sobre los que el personal puede actuar. La entrada del registro de excepciones muestra la disciplina que impide que un recurso compartido de proveedor se convierta en folklore permanente. Para el examen, identifique el modelo a partir de pistas de gobernanza y después exija ajustes de privilegio mínimo, pruebas de acceso efectivo, vencimiento de excepciones y una vía de petición que el personal realmente use. Una etiqueta de modelo por sí sola nunca protege nada.

### Comparación

| Modelo | Quién decide los derechos | Pista de mejor ajuste |
| --- | --- | --- |
| Discrecional | La persona propietaria del recurso concede permisos | La persona creadora comparte una carpeta con colegas elegidos |
| Obligatorio | Una autoridad central etiqueta y concede habilitaciones | Compartimentos clasificados fijados por política |
| Basado en roles | La administración asigna roles por funciones laborales | Paquetes de bibliotecario, gerente y auditor |
| Basado en atributos | La política evalúa atributos de usuario, objeto y contexto | Condiciones de sucursal, hora, dispositivo y sensibilidad |
| Híbrido | Los roles forman la base, los atributos añaden condiciones | Roles estables más exportaciones en ventana de auditoría |

Lea el enunciado buscando quién decide y qué condiciones importan. Compartir por la persona propietaria señala control discrecional, paquetes laborales señalan roles y condiciones de contexto señalan atributos.

## Errores comunes

- Conceder a todo el personal escritura en unidades compartidas por comodidad administrativa.
- Leer pantallas de permisos sin probar el acceso efectivo como personas usuarias representativas.
- Permitir que personas propietarias discrecionales concedan con amplitud sin revisar sus recursos compartidos.
- Hacer las peticiones legítimas tan lentas que el personal comparte cuentas y carpetas en su lugar.
- Mantener excepciones permanentemente sin responsable, motivo ni fecha de vencimiento.

## Enfoque del examen

- Distinga los modelos discrecional, obligatorio, por roles y basado en atributos por pistas de decisión.
- Aplique el privilegio mínimo mediante roles, grupos y entradas de permiso limitadas.
- Pruebe el acceso efectivo para casos permitidos y denegados tras cada cambio.
- Añada condiciones de atributos solo donde el contexto cambie de verdad el derecho.
- Controle las excepciones con responsables y vencimiento más una vía legítima de petición usable.

## Resumen

- El control de acceso decide quién puede realizar qué acciones sobre qué objetos y en qué condiciones.
- Los modelos discrecional, obligatorio, por roles y basado en atributos asignan la autoridad de forma distinta.
- Los permisos necesitan privilegio mínimo, permiso por defecto solo dentro de un rol y revisión periódica.
- Las listas de acceso y las políticas deben probarse desde el lado de la persona usuaria, no solo leerse como configuración.
- El acceso denegado necesita una vía de petición más rápida que compartir cuentas o archivos.
