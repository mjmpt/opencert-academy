---
id: cissp-l-2.4
exam: isc2-cissp
lang: es
title: "Gestionar el ciclo de vida de los datos y los roles de datos"
summary: "Roles de datos (propietario, controlador, custodio, encargado, usuario, interesado), recogida, ubicación, mantenimiento, retención, remanencia y destrucción."
---

## Escenario

Una aseguradora guarda los expedientes de siniestros de clientes en un sistema central, copias en un almacén de datos, extracciones en los portátiles de los analistas y adjuntos en el correo electrónico. Un cliente pide, amparado por la ley de privacidad, que se borren sus datos. Nadie sabe decir dónde están todas las copias, quién es propietario de cada una ni cuánto tiempo debe conservarse cada una. Mientras tanto, un equipo de aprendizaje automático quiere entrenar un modelo con los siniestros históricos. Al responsable de seguridad se le pide mapear el ciclo de vida de los datos, nombrar los roles que toman decisiones en cada etapa y establecer controles para que los datos estén protegidos desde su creación hasta su destrucción.

## Lo que necesita saber
### El ciclo de vida de los datos

Los datos pasan por etapas. Distintos autores las nombran de forma algo diferente, pero la secuencia es estable.

| Etapa | Qué ocurre | Controles típicos |
|---|---|---|
| Crear o recoger | Los datos se generan, capturan o reciben | Recoger solo lo necesario, clasificar, etiquetar, registrar la finalidad y la base jurídica |
| Almacenar | Los datos se guardan en un sistema | Cifrado, control de acceso, copias de seguridad, reglas de ubicación |
| Usar | Los datos se leen, procesan o modifican | Mínimo privilegio, monitorización, enmascaramiento, comprobaciones de integridad |
| Compartir | Los datos llegan a otros, dentro o fuera de la organización | Contratos, canales seguros, DLP, gestión de derechos |
| Archivar | Los datos se conservan para consulta futura | Almacenamiento más barato con protección, reloj de retención, límites de acceso |
| Destruir | Los datos se borran y los soportes se sanitizan | Sanitización aprobada, verificación, registros |

Los requisitos de seguridad se aplican en cada etapa y cambian a medida que los datos se mueven. Los datos archivados siguen necesitando confidencialidad. Los datos compartidos salen de su control directo, así que los contratos y las medidas técnicas importan más.

### Roles de datos

| Rol | Responsabilidad |
|---|---|
| Propietario de los datos (controlador en términos de privacidad, con matices) | Persona de negocio con responsabilidad sobre la decisión, que decide la clasificación, quién puede acceder y cuánto tiempo conservar |
| Gestor de datos (data steward) | Se ocupa del día a día de la calidad, las definiciones y la aplicación de la política en nombre del propietario |
| Custodio de los datos | Opera los sistemas y aplica los controles técnicos, como las copias de seguridad y los ajustes de acceso |
| Controlador de datos | Según la ley de privacidad, decide los fines y los medios del tratamiento de datos personales |
| Encargado del tratamiento (procesador) | Trata datos personales por cuenta del controlador, según contrato |
| Interesado | La persona a la que se refieren los datos personales |
| Usuario de datos | Persona o sistema que trabaja con los datos dentro del acceso concedido |

En la ley de privacidad, el controlador asume los principales deberes legales y debe tener un contrato con cada encargado. Un proveedor de nube que almacena los datos de sus clientes suele ser un encargado. La parte responsable sigue siendo el controlador.

### Estados de los datos

La protección varía según el estado.

| Estado | Significado | Controles |
|---|---|---|
| En reposo | Almacenados en disco, cinta o base de datos | Cifrado, control de acceso, almacenamiento seguro |
| En tránsito | Moviéndose por una red | TLS, VPN, transferencia segura de archivos |
| En uso | Cargados en memoria y procesados | Protección de memoria, enclaves seguros, enmascaramiento, controles a nivel de aplicación |

### Minimización y calidad de los datos

Recoja y conserve solo lo necesario. Menos datos significa menos que proteger, menos que entregar en una solicitud legal y menos que perder en una brecha. La calidad de los datos (exactitud, integridad, consistencia) es una cuestión de integridad. Los datos malos llevan a decisiones malas, también en los sistemas automatizados.

### Técnicas de desidentificación

| Técnica | Idea | Notas |
|---|---|---|
| Enmascaramiento | Ocultar partes de un valor (mostrar los últimos cuatro dígitos) | Útil para la visualización y los datos de prueba |
| Tokenización | Sustituir un valor por un token aleatorio, con la correspondencia guardada en una bóveda segura | Común en números de tarjeta, reversible solo a través de la bóveda |
| Seudonimización | Sustituir los identificadores por seudónimos, y guardar la clave por separado | Sigue siendo dato personal en muchas leyes |
| Anonimización | Eliminar la identificabilidad para que la reidentificación no sea razonablemente posible | Difícil de conseguir; comprueba el riesgo de vinculación |
| Agregación | Informar de grupos, no de personas | Los grupos pequeños pueden revelar a personas concretas |
| Cifrado | Hacer los datos ilegibles sin una clave | Protege la confidencialidad, pero los datos siguen siendo personales |

### Mapeo y descubrimiento de datos

No puede gestionar el ciclo de vida de datos que no puede encontrar. Un mapa de datos registra dónde vive cada tipo de dato, quién es su propietario, qué flujos existen y qué sistemas y proveedores los tocan. Las herramientas de descubrimiento escanean repositorios en busca de patrones, y los diagramas de flujo muestran las transferencias. Los mapas respaldan las solicitudes de privacidad, la respuesta a brechas y la retención.

### Reutilización de objetos y datos residuales

Cuando se reutiliza almacenamiento o memoria, el contenido anterior no debe filtrarse al siguiente usuario. Los controles incluyen limpiar la memoria y el almacenamiento antes de reutilizarlos y cifrar los volúmenes para que el contenido antiguo no pueda leerse.

### Gobernanza del ciclo de vida

Las políticas definen la retención por tipo de dato, quién aprueba las excepciones y cómo se demuestra la destrucción. Las retenciones legales suspenden la destrucción cuando es probable un litigio o una investigación. La gestión documental y la seguridad trabajan juntas para cumplir tanto los deberes de retención como los de eliminación.

## Cómo funciona en la práctica

### Mapear los datos de siniestros de un cliente

1. Identifique los datos: nombre del reclamante, dirección, detalles de la lesión, datos bancarios, fotos.
2. Siga el flujo: formulario web al sistema central, extracción nocturna al almacén, exportaciones puntuales a los analistas, adjuntos enviados por correo a los peritos y a los talleres.
3. Asigne propietarios y roles.

| Elemento | Propietario | Gestor de datos | Custodio |
|---|---|---|---|
| Datos maestros de siniestros | Director de siniestros | Responsable de datos de siniestros | Equipo de plataforma |
| Copia del almacén | Director de siniestros | Responsable de datos de análisis | Ingeniería de datos |
| Adjuntos de correo | Gestores individuales | Responsable de datos de siniestros | Equipo de mensajería |

4. Aplique controles de ciclo de vida en cada punto: cifrado en reposo en el central y en el almacén, DLP en el correo, sin extracciones a portátiles salvo a un espacio de trabajo seguro y gestionado, plazos de conservación de siete años tras el cierre del siniestro salvo que la ley diga otra cosa, y trabajos de borrado que cubran las copias.

### Responder a la solicitud de borrado

El equipo de privacidad comprueba si algún deber legal exige conservar los datos. Cuando el borrado es posible, el mapa de datos guía la eliminación en el sistema central, en el almacén y en el espacio de trabajo de los analistas. Las copias de seguridad caducan según su calendario, y una nota registra que los datos no se restaurarán para su uso. El equipo responde dentro del plazo legal con un registro de las acciones.

### Habilitar el aprendizaje automático de forma segura

En lugar de copiar siniestros en bruto, crea un conjunto de entrenamiento desidentificado.

```
Origen:        Almacén de siniestros, siniestros cerrados 2015-2024
Transformación: Eliminar nombres, direcciones, datos bancarios
               Sustituir el ID del siniestro por un token aleatorio
               Generalizar la edad en tramos de 10 años; truncar el código postal
Comprobación:  Prueba de riesgo de reidentificación; tamaño mínimo de grupo 10
Entorno:       Espacio de análisis aislado, sin internet, acceso registrado
Retención:     Conjunto de entrenamiento eliminado 12 meses después de aprobar el modelo
Aprobación:    Propietario de los datos y responsable de privacidad
```

Documentar la decisión demuestra diligencia debida y da una base para la auditoría posterior.

### Puntos de control del ciclo de vida

| Punto de control | Pregunta |
|---|---|
| Recogida | ¿Necesitamos este campo y tenemos una base jurídica? |
| Almacenamiento | ¿Están los datos clasificados, cifrados y con copia de seguridad? |
| Intercambio | ¿Hay un contrato y una vía segura? |
| Retención | ¿Está fijado y monitorizado el reloj de retención? |
| Destrucción | ¿Está aprobado el método y registrado el resultado? |

## Errores comunes

- **Tratar al propietario del sistema como propietario de los datos.** El negocio decide sobre los datos, TI opera el sistema.
- **Olvidar las copias.** Las extracciones, las copias de seguridad y los adjuntos de correo viven fuera del sistema principal.
- **Creer que los datos seudonimizados son anónimos.** Si existe una clave, en la mayoría de las leyes siguen siendo datos personales.
- **Retención excesiva.** Conservar los datos para siempre aumenta el impacto de una brecha y la exposición legal.
- **Saltarse el estado en uso.** Los datos en memoria y en las herramientas de análisis quedan expuestos de otras formas.
- **Sin evidencia de destrucción.** Los auditores pedirán pruebas.

## Enfoque del examen

- Nombre las etapas del ciclo de vida y asigne controles a cada una.
- Distingue propietario, gestor, custodio, controlador, encargado e interesado.
- Reconoce los métodos de protección para los datos en reposo, en tránsito y en uso.
- Elija enmascaramiento, tokenización, seudonimización o anonimización según la necesidad.
- Aplique las reglas de minimización, mapeo y retención a un escenario.

## Resumen

- Los datos pasan de la creación al almacenamiento, el uso, el intercambio, el archivo y la destrucción.
- Los roles definen los derechos de decisión: el propietario y el controlador deciden, el gestor orienta, el custodio opera y el encargado actúa por contrato.
- Proteja los datos en reposo, en tránsito y en uso con controles adecuados.
- La minimización, el mapeo y la retención reducen el riesgo y el coste.
- Las opciones de desidentificación tienen distinta fuerza y efecto legal.
- Demuestra la destrucción y respeta las retenciones legales.
