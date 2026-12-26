---
id: cissp-l-3.6b
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-3.6
lang: es
title: Infraestructura de clave pública, certificados y gestión de claves
summary: Cómo los certificados vinculan identidades con claves, cómo funcionan las autoridades de certificación y las cadenas de confianza, y
  cómo gestionar las claves durante todo su ciclo de vida.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/57/pt1/r5/final
  title: SP 800-57 Part 1 Rev. 5, Key Management (NIST)
  checked: 2026-11-23
  expect:
  - key management
- url: https://datatracker.ietf.org/doc/html/rfc5280
  title: RFC 5280 X.509 Certificate and CRL Profile (IETF)
  checked: 2026-11-23
  expect:
  - certificate
  - revocation
- url: https://csrc.nist.gov/glossary/term/public_key_infrastructure
  title: Public key infrastructure (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - public key infrastructure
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
La página de pago de una tienda en línea muestra advertencias de certificado un lunes por la mañana, porque un certificado comodín caducó durante el fin de semana. Nadie era responsable de la renovación, el certificado se instaló a mano en doce balanceadores de carga y la clave privada está en una carpeta compartida que pueden leer ocho ingenieros. Una semana antes, un socio había preguntado cómo revocaría la empresa un certificado si se filtrara su clave privada, y nadie supo responder. Se le pide a la arquitecta de seguridad que construya una práctica de gestión de certificados y claves que evite las caídas, limite la exposición y sobreviva a los cambios de personal.
:::

## Lo que necesita saber
### Qué hace un certificado

La criptografía de clave pública necesita una forma de saber que una clave pública pertenece a la parte que se cree. Un **certificado digital** vincula una identidad (un nombre, un dominio, un dispositivo o una organización) con una clave pública, y lo firma una **autoridad de certificación (CA)**. El formato habitual es X.509, perfilado para internet en la RFC 5280. Un certificado contiene el sujeto, la clave pública, el emisor, las fechas de validez, el uso de la clave, extensiones como los nombres alternativos del sujeto y la firma de la CA.

### Componentes de la infraestructura de clave pública

| Componente | Función |
|---|---|
| Autoridad de certificación (CA) | Emite y firma certificados |
| CA raíz | Cima del árbol de confianza, autofirmada, mantenida fuera de línea y muy protegida |
| CA intermedia (emisora) | Firma los certificados de entidad final en nombre de la raíz, para que la raíz permanezca fuera de línea |
| Autoridad de registro (RA) | Verifica la identidad antes de que la CA emita |
| Repositorio de certificados | Publica los certificados y los datos de revocación |
| Lista de revocación de certificados (CRL) | Lista firmada de certificados revocados |
| Protocolo de estado de certificados en línea (OCSP) | Consulta en tiempo real del estado de un certificado |
| Entidad final | Servidor, usuario, dispositivo o servicio que posee un certificado |
| Parte que confía | La parte que comprueba un certificado antes de confiar en él |

Un cliente construye una **cadena de confianza** desde el certificado final, pasando por las intermedias, hasta una raíz en la que ya confía. Comprueba las firmas, las fechas de validez, el nombre, el uso de la clave y el estado de revocación.

### CA públicas y privadas

Las CA públicas son de confianza para los navegadores y emiten certificados web tras validar el control del dominio (y, en algunos tipos, la identidad de la organización). Las CA privadas (empresariales) emiten certificados para uso interno: dispositivos, usuarios, VPN, firma de código, servicios internos. Gestionar una CA privada significa protegerla como infraestructura crítica, publicar la información de revocación y mantener las políticas.

### Tipos de certificados y usos

| Tipo | Uso |
|---|---|
| Certificado de servidor TLS | Autentica un sitio web o servicio; puede ser comodín o cubrir varios nombres |
| Certificado de cliente | Autentica a un usuario o dispositivo, por ejemplo, en TLS mutuo o en VPN |
| Certificado de firma de código | Demuestra el origen y la integridad del software |
| Certificado de correo (S/MIME) | Firma y cifra el correo electrónico |
| Certificado de dispositivo | Identifica dispositivos IoT o gestionados |

### Revocación y validez

Los certificados tienen una vida limitada para acotar el daño de una filtración de clave. Cuando una clave privada se compromete o cambia una identidad, la CA revoca el certificado. Los clientes conocen la revocación a través de las CRL o de OCSP. El grapado OCSP permite que el servidor entregue un estado firmado y reciente durante el handshake. Las normas del sector han ido acortando la vida de los certificados TLS públicos, así que la automatización (por ejemplo, el protocolo ACME) es ya lo habitual.

### Modelos de confianza

- **Jerárquico** (árbol de CA): el estándar en internet.
- **Red de confianza (web of trust)**: los usuarios firman las claves de otros, como en PGP.
- **Puentes y certificación cruzada**: enlazan jerarquías separadas.
- **Fijación de certificados (pinning)**: una aplicación solo acepta las claves esperadas. Es potente, pero arriesgado si se gestiona mal.

### Ciclo de vida de la gestión de claves

La NIST SP 800-57 describe las fases del ciclo de vida de las claves y los factores que fijan su duración.

1. **Generación**: usar generadores aleatorios aprobados, en un entorno protegido.
2. **Distribución y establecimiento**: canales seguros, envoltura de claves, acuerdo de claves.
3. **Almacenamiento**: HSM, servicios de gestión de claves, controles de acceso estrictos, separados de los datos que protegen.
4. **Uso**: una clave para una finalidad, con acceso restringido.
5. **Rotación y recifrado**: cambiar las claves según un calendario o tras eventos, y volver a cifrar o envolver cuando haga falta.
6. **Copia de seguridad y depósito (escrow)**: guardar copias protegidas para la recuperación. El depósito de claves coloca copias en manos de una parte de confianza con reglas de liberación definidas.
7. **Revocación y suspensión**.
8. **Archivado**: conservar las claves necesarias para descifrar los datos retenidos.
9. **Destrucción**: eliminar todas las copias cuando ya no se necesiten, y registrarlo.

Los controles incluyen el **conocimiento dividido** (nadie conoce la clave completa), el **doble control** (dos personas deben actuar), la separación de funciones entre los custodios de claves y los administradores de datos, y el registro de auditoría de cada operación con claves. Una **jerarquía de claves** usa una clave maestra para proteger las claves de cifrado de datos, de modo que rotar la maestra no obliga a recifrar todos los datos.

### Periodo criptográfico

Un periodo criptográfico es el tiempo durante el que una clave está autorizada para su uso. Los periodos más cortos limitan la exposición y la cantidad de datos bajo una misma clave. Los factores incluyen la fortaleza del algoritmo, la sensibilidad de los datos, el volumen de uso y la facilidad de rotación.

### Gestión de claves en la nube

Los servicios de gestión de claves en la nube y las claves gestionadas por el cliente permiten al cliente controlar la rotación y revocar el acceso del proveedor. Los modelos de traer su propia clave (BYOK) y de mantener su propia clave (HYOK) aumentan el nivel de control, pero añaden carga operativa.

## Cómo funciona en la práctica

### Prevenir la siguiente caída por caducidad

1. **Inventariar** cada certificado: propietario, nombres, emisor, caducidad, ubicación, almacenamiento de la clave. Use el descubrimiento de red y los registros de la CA.
2. **Automatizar** la emisión y la renovación con ACME o con la API de la CA, y desplegar a través de la API del balanceador de carga.
3. **Avisar** a 30, 14 y 7 días, con un propietario nombrado y un propietario de respaldo.
4. **Acortar las vidas** porque la automatización hace barata la renovación frecuente.
5. **Proteger las claves**: generarlas en el dispositivo o en un HSM, nunca enviarlas por correo ni guardarlas en carpetas compartidas.

Un registro de inventario:

```
Certificado:   *.tienda.ejemplo.com
Emisor:        CA pública, intermedia "Issuing CA 2"
Válido:        2026-09-01 a 2026-12-01
Propietario:   Equipo de plataforma (principal), equipo web (secundario)
Almacenamiento de la clave: Servicio de claves en la nube, no exportable
Desplegado en: lb-eu-1 a lb-eu-12 mediante el trabajo de automatización "cert-sync"
Renovación:    Automática al día 60; aviso si no se renueva antes del día 75
```

### Planificar un compromiso de clave

Escriba un manual de respuesta: revocar el certificado en la CA, emitir un nuevo par de claves y un nuevo certificado, desplegarlo, confirmar que OCSP muestra el estado de revocado, buscar en los registros el uso de la clave antigua, notificar a los socios y registrar el incidente. Practíquelo una vez al año.

### Montar una CA privada de forma segura

```
CA raíz:           fuera de línea, en una caja fuerte; HSM; acceso de dos personas; se usa
                   solo cada pocos años para firmar las intermedias
CA emisoras:       en línea, en un HSM, emiten certificados de corta duración
Política:          política de certificados y declaración de prácticas documentadas
Revocación:        CRL publicada cada 24 h; respondedor OCSP de alta disponibilidad
Auditoría:         todos los eventos de firma registrados y revisados
```

Mantener la raíz fuera de línea significa que, si se compromete una CA emisora, se puede reparar revocándola sin reemplazar la confianza en todas partes.

:::predict Evidencia: venció un certificado comodín en doce balanceadores de carga y ocho ingenieros pueden leer su clave privada. ¿Qué debe priorizar la persona responsable?
Priorice reemplazar el certificado vencido y restringir el acceso a su clave privada. Asigne una persona responsable del servicio, inventaríe los doce balanceadores de carga, implemente y valide la cadena renovada y luego elimine el acceso de lectura amplio de los ingenieros mediante un almacén de claves protegido o una identidad de servicio. Mantenga las comprobaciones en los endpoints y clientes para que la persona responsable pueda verificar que ya no se aceptan las credenciales antiguas.
:::

:::warning Errores comunes
- **Ningún propietario de la renovación.** Las caídas por caducidad son fallos de gestión.
- **Claves privadas en ubicaciones compartidas.** Las claves deben ser ilegibles para quien no las necesita.
- **Ignorar la comprobación de revocación.** Si los clientes no comprueban el estado, la revocación no protege nada.
- **Vidas largas sin rotación.** Una filtración sigue siendo útil durante años.
- **Tener una CA privada sin protección.** Su compromiso permite a un atacante emitir certificados de confianza.
- **Olvidar las claves de archivo.** Los datos conservados durante años pueden necesitar claves antiguas para leerse.
:::

:::exam-lens Enfoque del examen
- Describa una PKI: CA raíz e intermedias, RA, CRL, OCSP, cadena de confianza.
- Sabe qué contiene un certificado y cómo lo valida un cliente.
- Siga el ciclo de vida de las claves y aplique el conocimiento dividido, el doble control y la separación de funciones.
- Elija mantener las CA raíz fuera de línea y emitir a través de las intermedias.
- Planifique la revocación y la rotación, y explique el papel de la automatización.
:::

## Resumen

- Los certificados vinculan identidades con claves públicas mediante la firma de una CA.
- La confianza fluye de la raíz a la intermedia y al certificado final, y se comprueba con los datos de validez y de revocación.
- Las raíces fuera de línea, los HSM y los procedimientos estrictos protegen la CA.
- La gestión de claves cubre la generación, el almacenamiento, el uso, la rotación, el archivado y la destrucción.
- El conocimiento dividido, el doble control y el registro reducen el riesgo de cualquier persona concreta.
- La automatización y el inventario evitan las caídas por caducidad y aceleran la respuesta a incidentes.
