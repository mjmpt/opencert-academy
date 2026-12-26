---
id: cissp-l-3.7
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-3.7
lang: es
title: Métodos de ataques criptoanalíticos
summary: Fuerza bruta, ataques de texto cifrado y de texto plano, análisis de frecuencias, ataques de implementación y de canal lateral, inyección
  de fallos, temporización, MITM, pass the hash, explotación de Kerberos y ransomware.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/glossary/term/side_channel_attack
  title: Side-channel attack (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - side-channel
- url: https://csrc.nist.gov/glossary/term/replay_attack
  title: Replay attack (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - replay
- url: https://datatracker.ietf.org/doc/html/rfc4120
  title: RFC 4120, The Kerberos Network Authentication Service (V5) (IETF)
  checked: 2026-11-23
  expect:
  - kerberos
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
El equipo de seguridad de una empresa mediana recibe tres informes en una semana. Un pentester recuperó una contraseña en texto plano a partir de diferencias de tiempo en una función de inicio de sesión. Un investigador demuestra que dos documentos distintos pueden producir el mismo hash con un esquema de firma heredado que la empresa todavía acepta para los contratos. Un canal de inteligencia sobre amenazas dice que los delincuentes están recopilando hoy tráfico cifrado con la esperanza de descifrarlo más adelante con ordenadores cuánticos. La arquitecta debe explicar cómo funciona cada ataque, qué parte del sistema criptográfico ataca y qué debería cambiar la empresa.
:::

## Lo que necesita saber
### Atacar el sistema, no solo las matemáticas

La criptoanálisis es el estudio de cómo romper los sistemas criptográficos. En la práctica, los atacantes apuntan a la parte más débil: el manejo de claves, la implementación, el protocolo, la persona. Romper un algoritmo moderno con matemáticas puras es raro. Conocer las clases de ataque ayuda a detectar diseños débiles.

### Modelos de ataque según lo que conoce el atacante

| Modelo | El atacante tiene |
|---|---|
| Solo texto cifrado | Solo mensajes cifrados |
| Texto plano conocido | Algo de texto plano y su texto cifrado |
| Texto plano elegido | Capacidad de obtener textos planos elegidos cifrados |
| Texto cifrado elegido | Capacidad de obtener textos cifrados elegidos descifrados |
| Clave relacionada | Textos cifrados bajo claves con una relación conocida |

Los buenos cifradores resisten todos estos modelos. Los diseños débiles caen ante los modelos más fuertes.

### Ataques a las claves y a los algoritmos

- **Fuerza bruta**: probar todas las claves. Las claves más largas la hacen inviable. Una clave de 128 bits está fuera del alcance de la computación clásica.
- **Ataques de diccionario y de tablas arcoíris**: contra hashes de contraseñas. Las sales desbaratan las tablas precalculadas, y los hashes lentos limitan la velocidad de adivinación.
- **Análisis de frecuencias**: rompe los cifrados de sustitución simples, un ataque clásico contra los sistemas antiguos.
- **Ataque de cumpleaños**: encuentra colisiones en funciones hash con muchos menos intentos que la fuerza bruta, aproximadamente la raíz cuadrada del espacio. Por eso las salidas de hash deben ser largas. Las colisiones de MD5 y SHA-1 son prácticas.
- **Encuentro en el medio (meet-in-the-middle)**: reduce el coste del doble cifrado, por eso el doble DES apenas ganó y se usó el triple DES.
- **Criptoanálisis diferencial y lineal**: estudian cómo pasan las diferencias o las relaciones lineales a través de un cifrado. Los cifradores modernos se diseñan contra ellos.
- **Ataques de factorización y de logaritmo discreto**: amenazan a RSA y a Diffie-Hellman si las claves son cortas. Los ordenadores cuánticos grandes harían fáciles ambos.

### Ataques a las implementaciones

- **Ataques de canal lateral** extraen secretos del comportamiento físico: tiempo, consumo eléctrico, emisiones electromagnéticas, patrones de acceso a la caché, sonido. Las defensas incluyen código de tiempo constante, ocultación (blinding), apantallamiento y ruido.
- **Inyección de fallos** provoca errores, por ejemplo con perturbaciones de voltaje, para revelar claves.
- **Generadores de números aleatorios débiles** producen claves o nonces predecibles.
- **Oráculo de relleno (padding oracle)** y ataques similares usan los mensajes de error para descifrar datos sin la clave. Use cifrado autenticado y errores uniformes.
- **Reutilización de claves y de nonces** en modos de flujo o de contador puede revelar el texto plano.

### Ataques a los protocolos y a su uso

| Ataque | Idea | Defensa |
|---|---|---|
| Hombre en el medio (MITM) | El atacante retransmite y altera el tráfico entre las partes | Autenticación de los extremos, certificados, TLS mutuo |
| Repetición (replay) | El atacante reenvía mensajes válidos capturados | Nonces, marcas de tiempo, números de secuencia, tokens de sesión |
| Degradación (downgrade) | El atacante fuerza un algoritmo o una versión de protocolo más débil | Desactivar las versiones débiles, negociación firmada |
| Colisión de prefijo elegido | Construye dos mensajes con el mismo hash para falsificar | Retirar los hashes débiles |
| Colisión por cumpleaños en tamaños de bloque pequeños | Filtra datos cuando se envía demasiado con una misma clave | Rotar claves, usar cifradores de bloque de 128 bits |
| Exposición de claves | Claves robadas de memoria, almacenamiento o copias de seguridad | HSM, control de acceso, protección de memoria |
| Ingeniería social | Engaña a una persona para que revele claves o contraseñas | Formación, procedimientos |

Kerberos, por ejemplo, usa marcas de tiempo para limitar las repeticiones de tickets, y exige que los relojes estén sincronizados dentro de una ventana pequeña.

### La amenaza cuántica y "recolectar ahora, descifrar después"

Un adversario puede almacenar hoy el tráfico cifrado y descifrarlo cuando exista un ordenador cuántico capaz. Los datos con una vida larga de confidencialidad, como los de salud o los secretos de Estado, necesitan protección ya, mediante el establecimiento de claves híbrido o poscuántico, y asegurándose de que las claves simétricas tengan 256 bits.

### Tablas arcoíris y contraseñas

Una tabla arcoíris intercambia almacenamiento por tiempo para revertir hashes sin sal. Las sales únicas hacen que cada contraseña necesite su propio cálculo. Los algoritmos de estiramiento como PBKDF2, bcrypt, scrypt y Argon2 elevan el coste por cada intento.

### Detectar y responder

Vigile el uso inusual de certificados, los fallos anómalos de autenticación y los intentos de degradación. Mantenga un inventario de los algoritmos criptográficos y de los tamaños de clave (una lista de materiales criptográficos) para poder retirar uno cuando haga falta. Tenga un plan para rotar claves y migrar algoritmos con rapidez.

## Cómo funciona en la práctica

### Responder a los tres informes

| Informe | Ataque | Corrección |
|---|---|---|
| Contraseña recuperada mediante temporización | Canal lateral en el código de comparación | Usar comparación de tiempo constante, limitar la tasa, guardar solo hashes lentos con sal |
| Dos documentos con el mismo hash en el esquema heredado | Ataque de colisión contra un hash débil | Dejar de aceptar el hash heredado, volver a firmar con SHA-256 o uno más fuerte, revisar los contratos firmados con él |
| "Recolectar ahora, descifrar después" | Descifrado cuántico futuro del tráfico grabado | Priorizar los datos de larga vida, activar el intercambio de claves híbrido donde esté disponible, planificar la migración a los estándares poscuánticos del NIST |

### Ejemplo de comparación débil

```
# Vulnerable: se detiene en la primera diferencia, el tiempo de respuesta revela la posición
def check(secret, guess):
    for i in range(len(secret)):
        if secret[i] != guess[i]:
            return False
    return True

# Más seguro: comparar en tiempo constante usando una función de la biblioteca
import hmac
def check(secret, guess):
    return hmac.compare_digest(secret, guess)
```

La comparación de tiempo constante no depende de dónde ocurre la primera diferencia, así que el tiempo no revela nada sobre la posición.

### Estimar el límite del cumpleaños

```
Salida de hash de 128 bits  -> se esperan colisiones tras unas 2^64 entradas
Salida de hash de 256 bits  -> se esperan colisiones tras unas 2^128 entradas
```

Por eso los hashes de 128 bits ya no son aceptables para firmas, mientras que las salidas de 256 bits mantienen un margen cómodo.

### Lista de comprobación para endurecer el protocolo

- Desactivar las versiones obsoletas del protocolo y los conjuntos de cifrado débiles.
- Exigir secreto hacia delante (forward secrecy), para que las claves de largo plazo robadas no expongan sesiones pasadas.
- Validar los certificados y los nombres de forma estricta.
- Rechazar los mensajes repetidos con nonces o contadores.
- Registrar los fallos de negociación y generar alertas ante patrones de degradación.

:::predict Evidencia: una comparación de inicio de sesión filtra diferencias de tiempo, una firma heredada acepta un hash propenso a colisiones y quizá sea necesario proteger el tráfico sensible durante años. ¿Cuál es la primera respuesta defendible?
Primero elimine la comparación de inicio de sesión de tiempo variable mediante una operación de tiempo constante, debidamente evaluada, y vuelva a probar la ruta de autenticación. Por separado, planifique la migración para dejar de usar el hash propenso a colisiones, con un inventario de dependencias y un período de compatibilidad probado. Clasifique el tráfico sensible que deba conservarse durante mucho tiempo y dé seguimiento a la migración poscuántica aprobada; ninguno de esos pasos sustituye la corrección inmediata de la filtración en la implementación.
:::
```oca-lab
{
  "id": "cissp-3-7-crypto-review-v1",
  "type": "branch",
  "title": "Clasificación inicial de hallazgos criptográficos",
  "start": "timing",
  "nodes": {
    "timing": {
      "prompt": "En una revisión se observa que el tiempo de respuesta del inicio de sesión varía cuando el secreto enviado coincide en más caracteres. ¿Qué debe cambiar el equipo?",
      "choices": [
        {
          "label": "Aumentar únicamente el requisito de longitud de la contraseña.",
          "verdict": "avoid",
          "outcome": "La señal basada en el tiempo de respuesta sigue presente en el código.",
          "explain": "Una contraseña más sólida del usuario no corrige una comparación de tiempo variable."
        },
        {
          "label": "Usar una comparación de tiempo constante, debidamente evaluada, y volver a probar la ruta de inicio de sesión.",
          "verdict": "best",
          "outcome": "La comparación del secreto ya no revela mediante el tiempo cuánto ha avanzado la coincidencia.",
          "explain": "El hallazgo se refiere al comportamiento de la implementación, así que corrija la comparación y valide su uso.",
          "next": "legacy"
        }
      ]
    },
    "legacy": {
      "prompt": "Un servicio contractual todavía acepta firmas creadas con un hash heredado propenso a colisiones. ¿Cuál es la acción adecuada para la migración?",
      "choices": [
        {
          "label": "Seguir aceptando el hash heredado sin fecha límite.",
          "verdict": "avoid",
          "outcome": "La debilidad conocida sigue siendo una ruta de confianza aceptada.",
          "explain": "La compatibilidad requiere un plazo controlado y una persona responsable del riesgo."
        },
        {
          "label": "Inventariar las dependencias y pasar la verificación a un hash más sólido aprobado, con una transición probada.",
          "verdict": "best",
          "outcome": "El servicio retira la opción débil y mantiene una transición gestionada.",
          "explain": "Un plan de compatibilidad por etapas limita las interrupciones y elimina la ruta que acepta la opción débil."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Centrarse en la fortaleza del algoritmo y pasar por alto el manejo de claves.** Las claves son el objetivo habitual.
- **Creer que los algoritmos propietarios son más seguros.** El secreto del diseño no es protección.
- **Mensajes de error detallados.** Dan a los atacantes oráculos.
- **Aceptar algoritmos heredados por compatibilidad.** Los ataques de degradación los explotan.
- **No tener inventario de algoritmos.** No puede retirar lo que no encuentra.
- **Ignorar el acceso físico.** Los canales laterales necesitan proximidad o hardware compartido.
:::

:::exam-lens Enfoque del examen
- Nombre el ataque a partir de su descripción: cumpleaños, encuentro en el medio, repetición, hombre en el medio, canal lateral, degradación.
- Elija la defensa que encaja, como nonces contra la repetición, hashes largos contra las colisiones, autenticación mutua contra el hombre en el medio.
- Conoce los modelos de ataque: solo texto cifrado, texto plano conocido, texto plano elegido, texto cifrado elegido.
- Comprende el salado y el estiramiento de claves frente a los ataques de diccionario y de tablas arcoíris.
- Reconoce el riesgo cuántico y la preocupación de "recolectar ahora, descifrar después".
:::

## Resumen

- Los atacantes van a las claves, las implementaciones, los protocolos y las personas antes que a las matemáticas.
- La fuerza bruta depende de la longitud de la clave. Los ataques de cumpleaños dependen de la longitud del hash.
- Los canales laterales filtran secretos a través del tiempo, la energía y señales similares.
- Los ataques de repetición, de hombre en el medio y de degradación necesitan defensas a nivel de protocolo.
- El salado y el hash lento frustran los ataques precalculados y las adivinanzas rápidas.
- Mantenga un inventario de algoritmos y un plan para migrar cuando uno se debilite.
