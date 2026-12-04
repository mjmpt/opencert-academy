---
id: cc-l-5.1
exam: isc2-cc
lang: es
title: "\"Seguridad de los datos: clasificación, cifrado, hash, retención y eliminación\""
summary: "Cómo se protegen los datos a lo largo de su ciclo de vida: clasificación y etiquetado, estados de los datos, cifrado simétrico y asimétrico, hash y firmas digitales, prevención de pérdida de datos, retención y eliminación segura de los medios."
---

## Escenario

Un despacho de abogados vende 60 computadoras de oficina antiguas a un reacondicionador. Un mes después, llama un periodista: una de las PC todavía contenía expedientes de clientes, legibles tras una recuperación sencilla de archivos borrados. En el mismo trimestre, un asistente jurídico envía por correo electrónico a una dirección personal una hoja de cálculo con datos bancarios de clientes "para trabajar desde casa", y el despacho no puede saber cuáles de sus miles de documentos son realmente confidenciales. El socio director le pide al responsable de seguridad de TI un plan de seguridad de datos desde su creación hasta su eliminación.

## Lo que necesita saber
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
- Una **firma digital** es un hash del mensaje cifrado con la **clave privada** del remitente. Cualquiera con la clave pública puede verificar que el mensaje no cambió (integridad) y que procede del propietario de la clave (autenticidad y **no repudio**).

### Prevención de pérdida de datos

Las herramientas de **prevención de pérdida de datos (DLP)** detectan y bloquean los datos sensibles que salen de donde no deben: correos con números de tarjeta a direcciones externas, cargas a almacenamiento personal en la nube, copias a memorias USB. La DLP usa patrones, etiquetas de clasificación y contexto. Funciona mejor cuando la clasificación es buena.

### Retención

Una **política de retención** fija cuánto tiempo se conserva cada tipo de dato, según las leyes, las regulaciones, los contratos y las necesidades del negocio. Conservar los datos muy poco tiempo incumple obligaciones legales; conservarlos demasiado aumenta el riesgo y el costo de almacenamiento. La **retención legal** suspende la eliminación de los datos relevantes para un litigio.

### Eliminación segura

Borrar un archivo o formatear una unidad normalmente deja los datos recuperables. La **sanitización de medios** vuelve los datos irrecuperables. NIST SP 800-88 describe tres niveles:

- **Limpieza (clear)**: sobrescribir los datos con comandos estándar de lectura y escritura, protegiendo contra herramientas sencillas de recuperación.
- **Purga (purge)**: técnicas más fuertes, como el borrado criptográfico o el borrado seguro a nivel de firmware, que protegen contra la recuperación en laboratorio.
- **Destrucción (destroy)**: destrucción física, como triturar, desintegrar o incinerar, después de la cual el medio no puede reutilizarse.

Otros métodos incluyen la **desmagnetización** de medios magnéticos (no es eficaz en los SSD). Los registros en papel se trituran o se convierten en pulpa. Conserve un **certificado de sanitización o destrucción** como evidencia.

### Ciclo de vida de claves y certificados

Las claves de cifrado y los certificados digitales caducan, se ven comprometidos y deben reemplazarse. Una **infraestructura de clave pública (PKI)** emite certificados mediante una **autoridad certificadora (CA)** y permite revocarlos. Los certificados vencidos causan caídas del servicio; las claves perdidas pueden dejar los datos irrecuperables.

## Cómo funciona en la práctica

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

## Errores comunes

- **Pensar que borrar o formatear elimina los datos.**
- **Confundir hash y cifrado.** El hash es unidireccional y sirve para la integridad; el cifrado es reversible con una clave.
- **Cifrar contraseñas** en lugar de guardar hash con sal.
- **Usar desmagnetización en los SSD.**
- **Clasificar los datos sin aplicar controles distintos.**

## Enfoque del examen

- Describir los niveles de clasificación y los roles de los dueños y los custodios.
- Distinguir los datos en reposo, en tránsito y en uso.
- Comparar el cifrado simétrico y el asimétrico, y saber dónde se usa cada uno.
- Explicar el hash, el almacenamiento de contraseñas con sal y las firmas digitales.
- Describir la DLP, la retención, y la limpieza, la purga y la destrucción.

## Resumen

- Clasifique los datos para que los controles coincidan con su sensibilidad.
- El cifrado simétrico es rápido y usa una sola clave; el asimétrico usa un par pública/privada.
- Los hash detectan cambios; las firmas añaden autenticidad y no repudio.
- La DLP impide que salgan datos sensibles; las políticas de retención fijan cuánto tiempo conservarlos.
- Sanitice los medios mediante limpieza, purga o destrucción, y conserve la evidencia.
