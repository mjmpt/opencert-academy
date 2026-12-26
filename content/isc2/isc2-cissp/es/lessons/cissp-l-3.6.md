---
id: cissp-l-3.6
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-3.6
lang: es
title: Seleccionar y determinar soluciones criptográficas
summary: Algoritmos simétricos, asimétricos, de curva elíptica y resistentes a la computación cuántica, funciones hash, firmas, PKI y el ciclo
  de vida de la gestión de claves.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/57/pt1/r5/final
  title: SP 800-57 Part 1 Rev. 5, Recommendation for Key Management (NIST)
  checked: 2026-11-23
  expect:
  - key management
- url: https://csrc.nist.gov/pubs/fips/197/final
  title: FIPS 197, Advanced Encryption Standard (NIST)
  checked: 2026-11-23
  expect:
  - advanced encryption standard
- url: https://csrc.nist.gov/pubs/fips/203/final
  title: FIPS 203, Module-Lattice-Based Key-Encapsulation Mechanism Standard (NIST)
  checked: 2026-11-23
  expect:
  - module-lattice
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
Una empresa de software revisa cómo protege los datos de sus clientes. Las copias de seguridad se cifran con un esquema casero que aplica XOR a los datos con una contraseña repetida. Una aplicación móvil envía peticiones a la API con una "firma" que es solo un hash sin sal del mensaje. Un desarrollador nuevo pregunta por qué el equipo no puede usar sin más el mismo secreto compartido para todo. La arquitecta de seguridad debe elegir bloques criptográficos adecuados a cada propósito: confidencialidad de los datos almacenados, integridad y autenticidad de los mensajes, prueba de origen e intercambio seguro de claves. La elección debe basarse en algoritmos públicos y revisados, con longitudes de clave adecuadas, y no en invenciones propias.
:::

## Lo que necesita saber
### Objetivos de la criptografía

| Objetivo | Lo proporciona |
|---|---|
| Confidencialidad | Cifrado |
| Integridad | Hashes, códigos de autenticación de mensajes, firmas digitales |
| Autenticación del origen | Códigos de autenticación de mensajes, firmas digitales, certificados |
| No repudio | Firmas digitales con claves privadas protegidas |

La criptografía es una herramienta dentro de un diseño más amplio. Los algoritmos son públicos (principio de Kerckhoffs). El secreto es la clave.

### Cifrado simétrico

Una única clave compartida cifra y descifra. Es rápido y adecuado para grandes volúmenes de datos.

- **Cifradores de bloque** procesan bloques de tamaño fijo. AES (FIPS 197) usa bloques de 128 bits y claves de 128, 192 o 256 bits. El Triple DES es heredado y el NIST lo ha retirado para nuevos usos. El DES se rompe por fuerza bruta.
- **Cifradores de flujo** producen un flujo de claves que se combina con los datos, como ChaCha20.
- **Modos de operación** deciden cómo se encadenan los bloques. ECB cifra bloques idénticos en salidas idénticas y filtra patrones, así que no debe usarse para datos generales. CBC encadena bloques y necesita un vector de inicialización impredecible, pero no ofrece integridad. CTR convierte un cifrador de bloque en uno de flujo. **GCM** es un modo autenticado que da confidencialidad e integridad a la vez, muy usado en TLS y en almacenamiento.
- **La distribución de claves** es la debilidad: ¿cómo comparten dos partes la clave de forma segura?

### Cifrado asimétrico

Un par de claves tiene una clave pública, que se comparte abiertamente, y una clave privada, que se mantiene en secreto.

| Familia de algoritmos | Se basa en | Usos |
|---|---|---|
| RSA | Dificultad de factorizar números grandes | Cifrado de claves, firmas, certificados; claves de 2048 bits o más |
| Diffie-Hellman (DH, ECDH) | Logaritmo discreto | Acuerdo de claves por un canal abierto |
| Criptografía de curva elíptica (ECC) | Logaritmo discreto sobre curvas elípticas | Firmas (ECDSA, EdDSA) y acuerdo de claves con claves más cortas |
| ElGamal, DSA | Logaritmo discreto | Cifrado, firmas (DSA ahora heredado) |

La ECC ofrece una fortaleza similar con claves mucho más pequeñas. La NIST SP 800-57 relaciona las fortalezas: un nivel de seguridad de 128 bits corresponde aproximadamente a una clave RSA de 3072 bits y a una clave de curva elíptica de 256 bits.

Las operaciones asimétricas son lentas, así que los sistemas reales usan un enfoque **híbrido**: la criptografía asimétrica acuerda o envuelve una clave de sesión, y el cifrado simétrico protege los datos.

### Funciones hash

Una función hash convierte cualquier entrada en un resumen de longitud fija. Propiedades: unidireccionalidad (resistencia a la preimagen), resistencia a la segunda preimagen y resistencia a colisiones. SHA-2 (SHA-256, SHA-384, SHA-512) y SHA-3 están vigentes según la FIPS 180-4 y la FIPS 202. MD5 y SHA-1 tienen ataques de colisión prácticos y no deben usarse con fines de seguridad, como las firmas.

Los hashes sirven para comprobar la integridad, para almacenar contraseñas (con funciones especializadas, lentas y con sal, como PBKDF2, bcrypt, scrypt o Argon2, y no con un hash rápido y simple), para las firmas digitales y para blockchain.

### Autenticación de mensajes y firmas

- **MAC**: un hash con clave, como HMAC. Ambas partes comparten la clave, así que un MAC demuestra la integridad y que el remitente tenía la clave, pero no cuál de las dos partes generó el mensaje. No hay no repudio.
- **Firma digital**: se calcula el hash del mensaje y después se firma el resumen con la clave privada. Cualquiera con la clave pública puede verificarla. Aporta integridad, autenticidad y no repudio.
- **Cifrado autenticado (AEAD)** combina el cifrado y la integridad en una sola operación.

### Aleatoriedad y sales

Las claves fuertes y los nonces necesitan un generador de números aleatorios criptográficamente seguro. Una aleatoriedad predecible rompe algoritmos que de otro modo serían buenos. Una **sal** es un valor aleatorio que se añade antes de aplicar el hash a una contraseña, para que las contraseñas iguales produzcan hashes distintos. Un **nonce** es un número que se usa una sola vez. Reutilizar un nonce con algunos modos puede filtrar claves.

### Criptografía poscuántica

Un ordenador cuántico grande podría romper RSA y la criptografía de curva elíptica con el algoritmo de Shor. El NIST publicó en 2024 estándares de algoritmos poscuánticos: FIPS 203 (ML-KEM, para establecer claves), FIPS 204 (ML-DSA, para firmas) y FIPS 205 (SLH-DSA, firmas basadas en hash). Las organizaciones planifican la migración, empezando por un inventario de dónde se usa la criptografía de clave pública. Las claves simétricas de 256 bits y los hashes fuertes siguen siendo adecuados frente a los ataques cuánticos conocidos.

### Seleccionar soluciones

Ajuste el algoritmo a la necesidad, a la sensibilidad y a la vida útil de los datos, a los requisitos legales, al rendimiento, a la interoperabilidad y a la gestión de claves que pueda operar. Prefiera las bibliotecas estándar y los módulos validados (FIPS 140), nunca algoritmos a medida.

## Cómo funciona en la práctica

### Corregir los diseños de la empresa de software

| Diseño débil | Problema | Sustitución |
|---|---|---|
| Copias de seguridad con XOR y una contraseña repetida | Trivial de romper, sin integridad | AES-256 en un modo autenticado, clave generada aleatoriamente y guardada en un servicio de gestión de claves |
| Firma de la API como hash simple del mensaje | Cualquiera puede calcularla | HMAC-SHA-256 con un secreto por cliente, o una firma con un par de claves del cliente |
| Un único secreto compartido para todo | Una filtración rompe todos los usos | Claves separadas por finalidad y por entorno, rotadas según un calendario |
| Contraseñas con hash SHA-1 | Rápidas de descifrar | Argon2id o bcrypt con sales únicas y un coste ajustado |
| Claves guardadas en la configuración de la aplicación | Expuestas junto con el código | Claves en un HSM o en un servicio de claves gestionado, con acceso por identidad |

### Usar cifrado híbrido

```
Remitente                                       Receptor
1. Generar una clave de sesión aleatoria K de 256 bits
2. Cifrar el mensaje con AES-256-GCM usando K  ->  texto cifrado + etiqueta
3. Cifrar K con la clave pública del receptor  ->  clave envuelta
4. Enviar texto cifrado, etiqueta y clave envuelta
                                                5. Desenvolver K con la clave privada
                                                6. Descifrar y verificar la etiqueta con K
```

Si la etiqueta no se verifica, el receptor rechaza el mensaje. Esto demuestra la integridad y la confidencialidad a la vez.

### Elegir entre MAC y firma

Una aplicación móvil y su propio servidor pueden compartir una clave MAC, pero si hay que distinguir a muchos clientes y un cliente no debe poder falsificar los mensajes de otro, usa firmas o claves por cliente. Cuando se necesita una prueba legal, usa firmas con claves protegidas por hardware.

### Una comprobación rápida de fortaleza

```
Requisito:    proteger los datos durante 15 años frente a atacantes con muchos recursos
Simétrico:    AES-256
Asimétrico:   RSA 3072 o ECC P-384 ahora; planificar la migración a ML-KEM / ML-DSA
Hash:         SHA-384 o SHA-512
```

La estimación incluye el efecto del riesgo cuántico futuro, que importa para los datos con una vida larga de confidencialidad ("recolectar ahora, descifrar después").

:::predict Evidencia: la «firma» de la API es un hash sin sal y el diseño de copias de seguridad usa XOR con una contraseña repetida. ¿Qué debe reemplazar primero la persona arquitecta?
Reemplace el hash sin sal por un MAC con clave o una firma digital adecuada al modelo de confianza de la API, y sustituya el XOR con contraseña repetida por cifrado autenticado. Gestione las claves, los valores nonce, la rotación y la recuperación como parte del diseño. Estos mecanismos atienden objetivos distintos: autenticidad de las solicitudes, además de confidencialidad e integridad de las copias de seguridad.
:::

:::warning Errores comunes
- **Inventar algoritmos o modos.** Use estándares revisados.
- **Modo ECB.** Revela la estructura de los datos.
- **Tratar el cifrado como integridad.** Use modos autenticados o añada un MAC.
- **Usar hashes rápidos para contraseñas.** Use un hash de contraseña lento y con sal.
- **Reutilizar nonces o claves para varios fines.** Rompe las demostraciones de seguridad.
- **Aleatoriedad débil.** Las claves predecibles anulan el algoritmo.
- **Claves cortas o algoritmos retirados.** Siga la guía vigente del NIST.
:::

:::exam-lens Enfoque del examen
- Relacione los objetivos (confidencialidad, integridad, autenticidad, no repudio) con las herramientas simétricas, asimétricas, hash, MAC y firma.
- Reconozca las familias AES, RSA, ECC, DH y SHA, su uso típico y los tamaños de clave.
- Explique el cifrado híbrido y por qué se usa.
- Sepa que el MAC no ofrece no repudio y que las firmas sí.
- Identifique opciones obsoletas como DES, MD5 y SHA-1, y la dirección poscuántica.
:::

## Resumen

- Los cifradores simétricos protegen los grandes volúmenes de datos. Los asimétricos intercambian claves y firman.
- El uso híbrido combina velocidad e intercambio seguro de claves.
- Los hashes dan integridad, los MAC añaden una clave compartida y las firmas añaden no repudio.
- Los modos autenticados como GCM dan confidencialidad e integridad a la vez.
- La aleatoriedad, las sales y los nonces deben usarse correctamente.
- Planifique la migración poscuántica y evite los algoritmos retirados.
