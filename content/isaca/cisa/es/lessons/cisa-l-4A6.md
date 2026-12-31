---
id: cisa-l-4A6
exam: cisa
lang: es
title: Medir disponibilidad y planificar capacidad del servicio
summary: Un servicio tributario en línea cumple su meta mensual de disponibilidad, pero responde lentamente durante fechas
  límite y no tiene alternativa probada para una dependencia regional.
---
:::brief Caso operativo
Un servicio tributario en línea cumple su meta mensual de disponibilidad, pero responde lentamente durante fechas límite y no tiene una alternativa probada para una dependencia regional.
:::

## La disponibilidad es un resultado comercial

La disponibilidad significa que un servicio puede realizar su función requerida cuando lo necesitan sus usuarios. Que un servidor responda a una verificación no demuestra que los clientes puedan completar una transacción. Antes de evaluar disponibilidad, el auditor debe identificar límite del servicio, horario de operación, funciones críticas e interrupción aceptable.

El servicio cumple su meta mensual pero se ralentiza durante fechas tributarias límite. No se probó una alternativa para su dependencia regional. Auditoría debe determinar si las métricas representan experiencia de usuarios, si la planificación anticipa picos y si la continuidad coincide con expectativas comerciales.

:::brief El portal responde, pero usuarios no pueden enviar
El monitoreo informa que los servidores web responden. Los clientes reciben errores cuando crece la cola de base de datos y aumentan tickets. La métrica excluye la función de envío. La organización necesita una medida integral y un responsable que investigue degradación antes de una interrupción total.
:::

## Defina metas y medición del servicio

Las metas deben reflejar requisitos comerciales y dependencias. Defina interrupción, degradación, mantenimiento y recuperación. Identifique punto de medición, fuente, intervalo, exclusiones y responsable. Si las metas provienen de un acuerdo de nivel de servicio, compruebe si el contrato mide el resultado que necesita el negocio.

Use más de un indicador cuando sea necesario. La disponibilidad puede acompañarse de éxito de transacciones, tiempo de respuesta, tamaño de cola, tasa de errores o tiempo para restaurar una función crítica. Un promedio mensual puede ocultar una interrupción breve pero grave en hora pico. Segmente por servicio, región, función o grupo de clientes si mejora comprensión.

Valide la medida. Rastree valores informados hasta datos de monitoreo, registros de incidentes y evidencia de transacciones. Compruebe si se aprobaron exclusiones de mantenimiento y si se cuentan fallas parciales. Un tablero no debe mostrar verde cuando el servicio es técnicamente alcanzable, pero falla su función principal.

## Pronostique capacidad frente a demanda

La gestión de capacidad asegura que sistemas y servicios manejen demanda actual y prevista. Los pronósticos deben considerar crecimiento de transacciones, picos estacionales, funciones nuevas, expansión de datos, dependencias y límites de recursos. La utilización promedio no basta. Un servicio puede tener poco uso promedio de CPU y aun carecer de conexiones de base de datos durante un pico.

Revise tendencias de volumen, latencia, almacenamiento, red, longitud de colas, concurrencia y saturación de recursos. Determine cuáles se relacionan con el objetivo. Establezca umbrales y escalamiento antes de agotar capacidad. Un umbral sin responsable ni respuesta no protege el servicio.

La planificación debe incluir límites de proveedores y dependencias. Un servicio de nube puede escalar un componente mientras la base de datos posterior queda fija. Un operador puede tener límite contractual. Un servicio externo de identidad puede restringir inicios de sesión. Mapee cuellos de botella y pruebe la ruta bajo carga esperada y máxima.

| Pregunta | Por qué importa | Evidencia |
| --- | --- | --- |
| ¿Qué función debe estar disponible? | Define resultado del servicio | Definición, proceso de usuario |
| ¿Cuándo es mayor la demanda? | Revela carga máxima y estacional | Historial, calendario comercial |
| ¿Cuál es el cuello de botella? | Identifica dependencia limitante | Métricas, datos de cola y errores |
| ¿Qué inicia una acción? | Permite respuesta temprana | Umbrales, alertas, responsable, manual |
| ¿Qué ocurre si falla región o proveedor? | Prueba supuestos de resiliencia | Mapa de dependencias, ejercicio de conmutación |
| ¿La respuesta cumplió la meta? | Compara recuperación con necesidades | Cronología de incidente, registros |

## Distinga redundancia de resiliencia

La redundancia brinda componentes o rutas alternas, pero no garantiza recuperación del servicio. Las alternativas pueden compartir energía, región, identidad, error de configuración o proveedor de red. La conmutación también puede introducir inconsistencias de datos o superar capacidad.

El auditor debe inspeccionar diseño y pruebas. Determine qué conmuta, cómo se activa, qué datos se replican y quién decide regresar. Los resultados deben indicar alcance, duración, errores y correcciones. Un diagrama con dos regiones no demuestra que una pueda soportar toda la carga.

Considere alternativas manuales. Pueden mantener un proceso crítico durante una falla, pero causar riesgo de registro o privacidad. Defina quién puede usarlas, qué transacciones se anotan y cómo se concilian después de recuperar.

## Revise respuesta a incidentes y capacidad

Cuando se degrada el servicio, el monitoreo debe alertar al equipo apropiado y brindar diagnóstico útil. Los procedimientos deben definir gravedad, comunicación, escalamiento, recuperación y revisión. Operaciones debe preservar cronología y analizar causas. Incidentes repetidos pueden señalar falta de capacidad, configuración deficiente o gestión débil de dependencias.

Compruebe si se cierra un incidente al restaurar servicio o al resolver causa subyacente. Un reinicio puede restaurar temporalmente. El responsable debe rastrear acción correctiva y confirmar cambios de capacidad, arquitectura o monitoreo cuando sean necesarios.

Revise cambios planeados que afectan capacidad, como funciones, migraciones y transiciones de proveedor. El proyecto debe estimar demanda y probar rendimiento antes del lanzamiento. Si un cambio aumenta uso, el dueño necesita ajustar capacidad o limitar despliegue.

## Analice la fecha límite tributaria

El auditor compara resultados de transacciones con métricas de salud del portal durante días pico. Revisa tiempos de respuesta, crecimiento de colas, capacidad de base de datos, tickets y dependencias regionales. Encuentra que el informe excluye envíos fallidos y que la región alterna no se probó con demanda de producción.

El informe debe identificar brecha de medición y supuesto de recuperación no probado. No debe afirmar que ocurrirá una interrupción regional. Recomiende una medida vinculada con envíos exitosos, umbrales de capacidad con responsable y prueba realista de conmutación. El seguimiento debe verificar que la medida incluya toda la transacción.

## Evalúe supuestos de proveedor y región

La opción de recuperación debe evaluarse frente al servicio y sus dependencias. Compruebe si hay capacidad alterna disponible por contrato, si credenciales y datos funcionan en la otra ubicación y si el personal de soporte puede ejecutar el proceso. Un plan puede suponer independencia regional aunque identidad, DNS o rutas de red sigan compartidas. Valide los supuestos mediante una prueba y registre condiciones que impidieron completar el ejercicio.

## Qué evalúa este objetivo

Busque medidas alineadas con el negocio, datos de desempeño validados, pronósticos, umbrales monitoreados y dependencias de continuidad probadas. Una métrica de disponibilidad de componente o diseño redundante no demuestra por sí solo que el servicio esté disponible.

:::exam-lens Mida la función del usuario a través de dependencias
Elija la acción que define el servicio comercial, valida medidas integrales y prueba capacidad y conmutación en condiciones pertinentes. La disponibilidad trata del resultado del servicio, no del estado de un componente.
:::
