---
id: sscp-l-5.2
exam: isc2-sscp
exam_version: exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)
objective_ids:
- sscp-5.2
lang: es
title: 'Aplicación de criptografía: simétrica, asimétrica, hashing y firmas'
summary: La criptografía simétrica usa un secreto compartido y conviene a datos masivos a gran velocidad. La criptografía asimétrica usa pares
  de claves para intercambio, firmas e identidad. El hashing da huella a los datos sin secreto, y el hash de contraseñas necesita diseños lentos
  con sal. Las firmas digitales prueban origen e integridad a la vez usando claves privadas. Los sistemas híbridos combinan intercambio asimétrico
  con cifrado simétrico masivo, como hace TLS.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/131/a/r2/final
  title: NIST SP 800-131A Rev. 2, Transitioning Cryptographic Algorithms (NIST)
  checked: 2026-12-10
  expect:
  - Transitioning the Use of Cryptographic Algorithms and Key Lengths
- url: https://csrc.nist.gov/pubs/sp/800/57/pt1/r5/final
  title: NIST SP 800-57 Part 1 Rev. 5, Recommendation for Key Management (NIST)
  checked: 2026-12-10
  expect:
  - Recommendation for Key Management
- url: https://csrc.nist.gov/pubs/sp/800/38/d/final
  title: NIST SP 800-38D, Block Cipher Modes, Galois/Counter Mode (NIST)
  checked: 2026-12-10
  expect:
  - Galois/Counter Mode (GCM)
- url: https://www.rfc-editor.org/rfc/rfc8446.txt
  title: RFC 8446, TLS 1.3 (IETF)
  checked: 2026-12-10
  expect:
  - Transport Layer Security (TLS) Protocol Version 1.3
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
Un equipo de nómina debe proteger archivos salariales enviados a una oficina externa, probar que las instrucciones de pago no fueron editadas en tránsito y guardar las contraseñas de usuario con seguridad tras un susto con la base de datos. Una persona de ingeniería propone cifrar todo con la clave pública de nómina, otra aplica hash a las contraseñas con una función rápida de suma de comprobación y una tercera firma archivos con un secreto compartido. La persona gerente de nómina necesita un método que use cada primitiva para el trabajo que realmente hace. Esta lección separa el cifrado simétrico, las operaciones asimétricas, el hashing y las firmas con ejemplos trabajados de archivos.
:::

## Lo que necesita saber

### Cifrado simétrico para datos masivos

El cifrado simétrico usa la misma clave secreta para cifrar y descifrar. Es rápido y maneja archivos grandes con eficiencia, y por eso los datos masivos, los discos y las sesiones de red usan cifradores simétricos. La carga es compartir la clave: ambos lados necesitan el mismo secreto sin que los adversarios lo aprendan, y cada titular adicional multiplica la exposición. Los modos importan. Los modos autenticados como Galois Counter Mode, estandarizado en la orientación de NIST, prestan confidencialidad e integridad a la vez, mientras los modos caseros no auditados invitan a la manipulación. Los valores de inicialización deben ser únicos por cifrado bajo una clave, ya que su reutilización puede filtrar relaciones entre textos planos. La longitud de clave y la elección de algoritmo siguen estándares vigentes, con cifradores retirados y claves cortas excluidos por política. Los enunciados de examen sobre cifrar archivos, unidades o flujos en volumen apuntan a métodos simétricos, y los enunciados sobre distribuir la clave apuntan lejos del simétrico solo hacia el intercambio híbrido. La velocidad es la ventaja simétrica. Compartir y escalar son sus costos.

### Criptografía asimétrica y pares de claves

La criptografía asimétrica usa un par de claves ligado matemáticamente: una clave privada guardada en secreto por su persona propietaria y una clave pública compartida libremente. Los datos cifrados con la clave pública solo pueden abrirse con la clave privada coincidente, lo cual apoya la entrega confidencial a la persona propietaria de la clave. Las operaciones realizadas con la clave privada, como las firmas, puede verificarlas cualquiera que tenga la clave pública, lo cual apoya la prueba de origen. Los protocolos de intercambio de claves permiten que dos partes deriven un secreto simétrico compartido en redes abiertas sin enviar ese secreto mismo. Las operaciones asimétricas son más lentas y están dimensionadas para cargas pequeñas o roles de handshake, de modo que los datos masivos pasan a cifradores simétricos tras el intercambio. La custodia de la clave privada decide la seguridad: almacenamiento en hardware, control de acceso, disciplina de copia y rotación. La autenticidad de la clave pública necesita certificados o distribución confiable; en caso contrario los atacantes sustituyen sus propias claves. Los enunciados de examen que mencionan pares, distribución pública o probar quién firmó apuntan a métodos asimétricos. Cifrar un archivo salarial completo directamente con una clave pública malentiende la división del trabajo.

### Hashing y almacenamiento de contraseñas

Un hash criptográfico mapea una entrada de cualquier tamaño a una huella de longitud fija que cambia por completo cuando cambia un bit de la entrada. Los hashes apoyan comprobaciones de integridad, identificación de archivos y resúmenes de mensajes dentro de firmas. No prestan secreto: cualquiera con la entrada candidata puede recalcular el hash y comparar. Esa propiedad hace los hashes rápidos correctos para la integridad de archivos y peligrosamente erróneos para guardar contraseñas, donde los atacantes prueban miles de millones de conjeturas contra bases de datos robadas. El almacenamiento de contraseñas usa por ello funciones dedicadas lentas, con sal y adaptativas diseñadas para costar tiempo a los atacantes por conjetura, con sales por contraseña que derrotan la precomputación. Una pimienta desde un secreto separado puede añadir defensa en profundidad donde las operaciones lo apoyan. Reutilizar hashes entre contraseñas, guardar sin sal y seguridad por ocultar el algoritmo fallan todas las revisiones. Los enunciados de examen distinguen las huellas de integridad de las bóvedas de contraseñas por sus verbos. Verifique una descarga con un hash. Guarde una contraseña con una función lenta con sal. Mezclar esos trabajos es el error plantado que el examen repite.

### Firmas y sistemas híbridos

Las firmas digitales combinan hashing con operaciones asimétricas de clave privada. La persona firmante aplica hash al mensaje y transforma el resumen con la clave privada. Quienes verifican recalculan el resumen y confirman la transformación con la clave pública, y obtienen integridad y prueba de origen a la vez. Los secretos compartidos no pueden prestar el mismo no repudio, porque cualquier titular podría haber producido un código de autenticación de mensajes. Los sistemas híbridos unen las fortalezas: el intercambio asimétrico o las firmas establecen confianza y secretos frescos, el cifrado simétrico transporta los datos masivos y los hashes verifican la integridad en todo el proceso. TLS es el ejemplo cotidiano: negocia identidad asimétrica autenticada, deriva claves de sesión y después protege los datos de aplicación de forma simétrica. La firma de correo electrónico, la verificación de actualizaciones de software y los flujos de aprobación de documentos reutilizan el patrón. Las respuestas de examen deben situar cada primitiva en su asiento híbrido. Secreto masivo a cifradores simétricos, identidad e intercambio a pares de claves, huellas a hashes y prueba de origen a firmas. Las propuestas que fuerzan una primitiva a hacer cada trabajo fallan operativamente aunque las matemáticas suenen plausibles.

## Cómo funciona en la práctica

El intercambio de nómina usa cada primitiva en su asiento apropiado. Los comandos siguientes muestran aplicar hash a un archivo para integridad y cifrarlo para la clave pública de la oficina externa, en un patrón de laboratorio que el alumnado puede verificar.

```text
Patrón de laboratorio, manejo de archivos de nómina en Linux
Cree una huella de integridad para el registro de transferencia:
sha256sum salaries.csv
Cifre el archivo para la clave pública de la oficina (la herramienta híbrida gestiona las claves de sesión):
gpg --encrypt --recipient bureau@example.org salaries.csv
Verifique una instrucción de pago firmada recibida:
gpg --verify instruction.asc instruction.txt
Registre la huella y el resultado de la firma en el ticket de transferencia.
Comprobación de almacenamiento de contraseñas en una base de datos de servicio; propiedades esperadas:
  Cada fila tiene una sal única y un valor hash lento de contraseña.
  No hay valores hash rápidos de uso general ni contraseñas en texto sin cifrar.
  Al cambiar la contraseña, solo cambian el hash y la sal de esa fila.
```

Cada comando demuestra un servicio distinto. La suma de comprobación da huella al archivo para integridad sin ocultarlo. Cifrar para la clave pública de la oficina externa protege la confidencialidad mediante una herramienta híbrida que deriva claves de sesión internamente. La verificación de firma prueba origen e integridad a la vez. Las filas de contraseñas añaden sal y lentitud deliberada porque el adivinaje sin conexión es el modelo de amenaza ahí. Para el examen, nombre primero el servicio, después la primitiva y luego el manejo de claves. Los datos masivos se mueven simétricamente, el intercambio de claves y las firmas usan pares, los hashes dan huella y las contraseñas reciben almacenamiento lento dedicado. Toda propuesta que colapse esos roles merece rechazo.

### Comparación

| Primitiva | Claves implicadas | Trabajo que realiza bien |
| --- | --- | --- |
| Cifrado simétrico | Una clave secreta compartida | Confidencialidad masiva y datos autenticados de sesión |
| Cifrado e intercambio asimétricos | Par de claves privada y pública | Entregar secretos a su persona propietaria y acordar claves de sesión |
| Hashing | Sin clave secreta para resúmenes simples | Huellas de integridad para archivos y mensajes |
| Hash de contraseñas | Sal única más función adaptativa lenta | Resistir el adivinaje sin conexión tras el robo de la base de datos |
| Firmas digitales | Firmar con privada, verificar con pública | Prueba de origen e integridad para instrucciones y actualizaciones |

El diseño híbrido es normal, no indecisión. Cada primitiva cubre la debilidad de las demás cuando las claves se generan bien y se guardan separadas de los datos.

:::predict El equipo de lanzamientos publica un paquete y una suma de comprobación común en la misma carpeta. El equipo receptor necesita garantías de que un publicador identificado aprobó el paquete. ¿Es suficiente que coincida la suma de comprobación?
Una suma de comprobación coincidente demuestra concordancia con ese valor de referencia. Verifique la firma del publicador mediante la fuente de confianza aprobada para establecer la asociación requerida con dicho publicador.
:::

:::warning Errores comunes
- Cifrar archivos grandes directamente con operaciones de clave pública en lugar de una herramienta híbrida.
- Guardar contraseñas con hashes rápidos sin sal que los atacantes adivinan rápido sin conexión.
- Usar un código de secreto compartido para probar origen, que cualquier titular podría falsificar.
- Reutilizar valores de inicialización o claves entre cifrados no relacionados.
- Tratar una huella de hash como secreto porque el contenido parece revuelto.
:::

:::exam-lens Enfoque del examen
- Use cifrado simétrico para datos masivos con modos autenticados y valores únicos.
- Use pares de claves para intercambio, entrega y firmas con claves privadas protegidas.
- Dé huella de integridad con hashes y guarde contraseñas con funciones lentas con sal.
- Sitúe las primitivas correctamente dentro de sistemas híbridos como TLS y correo firmado.
- Verifique la autenticidad de la clave pública antes de confiar en resultados de cifrado o firma.
:::

## Resumen

- La criptografía simétrica usa un secreto compartido y conviene a datos masivos a gran velocidad.
- La criptografía asimétrica usa pares de claves para intercambio, firmas e identidad.
- El hashing da huella a los datos sin secreto, y el hash de contraseñas necesita diseños lentos con sal.
- Las firmas digitales prueban origen e integridad a la vez usando claves privadas.
- Los sistemas híbridos combinan intercambio asimétrico con cifrado simétrico masivo, como hace TLS.
