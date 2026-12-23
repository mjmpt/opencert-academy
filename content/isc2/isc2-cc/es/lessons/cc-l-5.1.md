---
id: cc-l-5.1
exam: isc2-cc
exam_version: exam outline effective 2026-09-01
objective_ids:
- cc-5.1
lang: es
title: 'Seguridad de los datos: clasificación, cifrado, hash, retención y eliminación'
summary: 'Cómo se protegen los datos a lo largo de su ciclo de vida: clasificación y etiquetado, estados de los datos, cifrado simétrico y asimétrico, hash y firmas digitales, prevención de pérdida de datos, retención y eliminación segura de los medios.'
sources:
- url: https://csrc.nist.gov/glossary/term/encryption
  title: Encryption (NIST CSRC glossary)
  checked: 2026-12-23
  expect:
  - encryption
- url: https://csrc.nist.gov/glossary/term/hash_function
  title: Hash function (NIST CSRC glossary)
  checked: 2026-12-23
  expect:
  - hash function
- url: https://csrc.nist.gov/glossary/term/digital_signature
  title: Digital signature (NIST CSRC glossary)
  checked: 2026-12-23
  expect:
  - private key
  - public key
- url: https://csrc.nist.gov/glossary/term/sanitization
  title: Sanitization (NIST CSRC glossary)
  checked: 2026-12-23
  expect:
  - sanitization
- url: https://csrc.nist.gov/pubs/sp/800/88/r2/final
  title: SP 800-88 Rev. 2, Guidelines for Media Sanitization (NIST)
  checked: 2026-12-23
  expect:
  - media sanitization
- url: https://csrc.nist.gov/glossary/term/data_loss_prevention
  title: Data loss prevention (NIST CSRC glossary)
  checked: 2026-12-23
  expect:
  - data loss prevention
---

:::brief Un disco de respaldo sin cifrar deja expuestos datos financieros
Un despacho de abogados vende 60 computadoras de oficina antiguas a un reacondicionador. Un mes después, llama un periodista: una de las PC todavía contenía expedientes de clientes, legibles tras una recuperación sencilla de archivos borrados. En el mismo trimestre, un asistente jurídico envía por correo electrónico a una dirección personal una hoja de cálculo con datos bancarios de clientes "para trabajar desde casa", y el despacho no puede saber cuáles de sus miles de documentos son realmente confidenciales. El socio director le pide al responsable de seguridad de TI un plan de seguridad de datos desde su creación hasta su eliminación.
:::

## Proteger datos mediante clasificación, cifrado, hashing y eliminación

### El ciclo de vida de los datos

Los datos pasan por etapas: **crear**, **almacenar**, **usar**, **compartir**, **archivar** y **destruir**. Se necesitan controles en cada etapa. Además, los datos existen en tres **estados**:

- **En reposo**: almacenados en discos, bases de datos, copias de seguridad, memorias USB.
- **En tránsito (en movimiento)**: viajando por las redes.
- **En uso**: procesados en memoria por una aplicación o un usuario.

### Clasificación y etiquetado

La **clasificación de datos** agrupa los datos según su sensibilidad y su valor para aplicar los controles adecuados. Un esquema empresarial típico:

- **Público**: aprobado para cualquier persona (material de mercadotecnia).
- **Interno**: para el personal, con poco daño si se filtra (procedimientos internos).
- **Confidencial**: daño importante si se filtra (expedientes de clientes, contratos).
- **Restringido / altamente confidencial**: daño grave (datos bancarios, datos de salud, secreto profesional).

Los esquemas gubernamentales usan niveles como Confidencial, Secreto y Alto Secreto. Los **dueños de los datos** deciden la clasificación; los **custodios** (a menudo TI) aplican los controles. Las **etiquetas** (en encabezados, metadatos del archivo o marcas del documento) hacen visible la clasificación para las personas y las herramientas.

### Cifrado

El **cifrado** transforma datos legibles (texto plano) en texto cifrado ilegible mediante un algoritmo y una clave, de modo que solo quien tenga la clave correcta pueda leerlos.

- El **cifrado simétrico** usa **una sola clave compartida** para cifrar y descifrar. Es rápido y se usa para datos masivos. Ejemplo: **AES**. El reto es distribuir la clave de forma segura.
- El **cifrado asimétrico** usa un **par de claves**: una **clave pública** que cualquiera puede tener y una **clave privada** que el propietario mantiene en secreto. Los datos cifrados con la clave pública solo se descifran con la privada. Ejemplos: **RSA**, criptografía de curva elíptica. Es más lento y se usa para el intercambio de claves y las firmas digitales.
- Los sistemas reales combinan ambos. **TLS**, por ejemplo, usa métodos asimétricos para acordar una clave de sesión y luego cifrado simétrico para los datos.

Use cifrado en reposo (cifrado de disco completo, cifrado de bases de datos) y en tránsito (TLS, VPN). La **gestión de claves** (generación, almacenamiento, rotación, revocación) es tan importante como el algoritmo.

### Hash y firmas digitales

- Una **función hash** convierte una entrada de cualquier tamaño en una salida de tamaño fijo (un resumen o *digest*). Un cambio mínimo en la entrada produce un resumen completamente distinto, y no se puede revertir un hash para obtener la entrada. Los hash respaldan la **integridad**: se compara el resumen antes y después para detectar cambios. Ejemplos: SHA-256, SHA-3. MD5 y SHA-1 se consideran débiles.
- Las contraseñas deben almacenarse como **hash con sal (salted hash)** usando algoritmos lentos diseñados para ese fin, nunca cifradas ni en texto plano.
- Una **firma digital** se crea con la **clave privada** del remitente sobre los datos, normalmente con un resumen como parte del proceso de firma. Quien verifica usa la clave pública correspondiente para comprobar la firma y detectar cambios. Según el sistema y los controles del certificado, esto puede respaldar la integridad y autenticar al titular de la clave, y también puede contribuir al **no repudio**. La firma no cifra el mensaje ni aporta confidencialidad; si hay que mantener el contenido en secreto, use cifrado.

### Prevención de pérdida de datos

Las herramientas de **prevención de pérdida de datos (DLP)** detectan y bloquean los datos sensibles que salen de donde no deben: correos con números de tarjeta a direcciones externas, cargas a almacenamiento personal en la nube, copias a memorias USB. La DLP usa patrones, etiquetas de clasificación y contexto. Funciona mejor cuando la clasificación es buena.

### Retención

Una **política de retención** fija cuánto tiempo se conserva cada tipo de dato, según las leyes, las regulaciones, los contratos y las necesidades del negocio. Conservar los datos muy poco tiempo incumple obligaciones legales; conservarlos demasiado aumenta el riesgo y el costo de almacenamiento. La **retención legal** suspende la eliminación de los datos relevantes para un litigio.

### Eliminación segura

Borrar un archivo o formatear una unidad normalmente deja los datos recuperables. La **sanitización de medios** vuelve los datos irrecuperables. NIST SP 800-88 Rev. 2 trata la sanitización como un programa que selecciona y verifica un método según la sensibilidad de la información, el medio y el destino previsto. Define tres categorías de resultado:

- **Limpieza (clear)**: aplicar un método lógico de sanitización aprobado que proteja contra la recuperación habitual y permita reutilizar el medio.
- **Purga (purge)**: aplicar un método aprobado que haga inviable la recuperación con técnicas de laboratorio de última generación y permita reutilizar el medio cuando sea práctico. El borrado criptográfico solo es adecuado si se cumplen las condiciones de cifrado del dispositivo y gestión de claves.
- **Destrucción (destroy)**: destruir físicamente el medio cuando no proceda reutilizarlo o lo requieran su sensibilidad y sus características.

Otros métodos incluyen la **desmagnetización** de medios magnéticos antiguos; no es eficaz en SSD ni en otros medios flash no magnéticos. Los registros en papel se trituran o se convierten en pulpa. Conserve un **certificado de sanitización o destrucción** como evidencia.

### Ciclo de vida de claves y certificados

Las claves de cifrado y los certificados digitales caducan, se ven comprometidos y deben reemplazarse. Una **infraestructura de clave pública (PKI)** emite certificados mediante una **autoridad certificadora (CA)** y permite revocarlos. Los certificados vencidos causan caídas del servicio; las claves perdidas pueden dejar los datos irrecuperables.

## Elegir entre hashing y cifrado según el requisito real

El plan del responsable de seguridad:

```text
Clasificación: Público / Interno / Confidencial / Restringido
  Expedientes de clientes = Confidencial; datos bancarios e identificaciones = Restringido
  Etiquetas aplicadas en el sistema de documentos; por defecto, Confidencial
Cifrado
  En reposo: cifrado de disco completo en todas las laptops y PC (AES)
  En tránsito: TLS para el correo entre despachos; portal seguro para clientes
  Claves: claves de recuperación depositadas en el directorio, con acceso restringido
Integridad: PDF firmados para los escritos judiciales (firmas digitales)
DLP: bloquear datos Restringidos hacia correo externo y USB; advertir sobre Confidenciales
Retención: asuntos de clientes durante 10 años tras el cierre; luego eliminar; retención legal
  proceso a cargo del responsable de registros
Eliminación: unidades purgadas (borrado criptográfico) o trituradas por un proveedor certificado;
  certificado por dispositivo registrado en el registro de activos
```

### Por qué fallaron las PC antiguas

El reacondicionador recibió PC que solo habían sido formateadas. Con cifrado de disco completo y borrado criptográfico, los datos habrían sido ilegibles incluso sin triturar, porque destruir la clave vuelve inútil el texto cifrado.

### Qué detecta la DLP

En el primer mes, la DLP bloquea 11 intentos de enviar por correo hojas de cálculo Restringidas fuera del despacho. La mayoría fueron errores involuntarios; el personal recibe en cambio un aviso que explica el portal seguro.

Al retirar una laptop, el propietario del activo confirma primero la clasificación de los datos, si existe una retención legal, el tipo de medio y si el equipo se reutilizará, se devolverá a un proveedor o se destruirá. El responsable de registros selecciona después un método aprobado de limpieza, purga o destrucción, según el procedimiento de sanitización de la organización y las instrucciones del fabricante. Formatear un disco no demuestra que los datos sean irrecuperables. El borrado criptográfico solo es una opción si el cifrado cubría los datos pertinentes antes de que se escribieran, la implementación es aceptable y se pueden sanitizar de forma fiable todas las copias de las claves correspondientes. Si no se pueden confirmar esas condiciones, use otro método aprobado o destruya el medio. Una segunda persona verifica el trabajo frente al procedimiento. Registre el identificador del activo, el método, el resultado, la fecha y el proveedor o certificado. NIST SP 800-88 Rev. 2 incluye la verificación y validación en el programa, por lo que el ticket debe vincular la aprobación y la evidencia de finalización antes de que el activo salga de la custodia.

:::predict Un equipo necesita verificar contraseñas sin poder descifrarlas. ¿Debe usar cifrado o hashing?
Debe usar una función de hashing robusta con sal porque solo se requiere comprobación unidireccional.
:::

:::warning No usar hashing cuando deba recuperarse el dato original
- **Pensar que borrar o formatear elimina los datos.**
- **Confundir hash y cifrado.** El hash es unidireccional y sirve para la integridad; el cifrado es reversible con una clave.
- **Cifrar contraseñas** en lugar de guardar hash con sal.
- **Usar desmagnetización en los SSD.**
- **Clasificar los datos sin aplicar controles distintos.**
:::

:::exam-lens Asociar controles a datos en reposo, en tránsito y en uso
- Describir los niveles de clasificación y los roles de los dueños y los custodios.
- Distinguir los datos en reposo, en tránsito y en uso.
- Comparar el cifrado simétrico y el asimétrico, y saber dónde se usa cada uno.
- Explicar el hash, el almacenamiento de contraseñas con sal y las firmas digitales.
- Describir la DLP, la retención, y la limpieza, la purga y la destrucción.

Puntos clave:

- Clasifique los datos para que los controles coincidan con su sensibilidad.
- El cifrado simétrico es rápido y usa una sola clave; el asimétrico usa un par pública/privada.
- Los hash detectan cambios; las firmas añaden autenticidad y no repudio.
- La DLP impide que salgan datos sensibles; las políticas de retención fijan cuánto tiempo conservarlos.
- Sanitice los medios mediante limpieza, purga o destrucción, y conserve la evidencia.
:::
