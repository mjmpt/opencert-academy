---
id: netp-l-1.7
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.7]
lang: pt-br
title: "Endereçamento IPv4 e sub-redes"
summary: "Classes de endereços, faixas privadas e especiais, notação CIDR, máscaras de sub-rede e a aritmética de dividir uma rede em sub-redes."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc1918
    title: "RFC 1918, Address Allocation for Private Internets (IETF)"
    checked: 2026-11-23
    expect: ["private internets"]
  - url: https://www.rfc-editor.org/rfc/rfc4632
    title: "RFC 4632, Classless Inter-domain Routing (CIDR) (IETF)"
    checked: 2026-11-23
    expect: ["prefix"]
  - url: https://www.rfc-editor.org/rfc/rfc3927
    title: "RFC 3927, Dynamic Configuration of IPv4 Link-Local Addresses (IETF)"
    checked: 2026-11-23
    expect: ["169.254"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Novo andar esgota endereços IPv4 em uma rede /24 plana
Uma empresa em crescimento recebeu o bloco `192.168.10.0/24` para o seu escritório e precisa de quatro redes separadas: 50 funcionários, 25 servidores e impressoras, 12 visitantes e uma rede de gerenciamento com 6 dispositivos. O engenheiro de rede precisa dividir o único `/24` em sub-redes do tamanho certo, sem sobreposição e com espaço para crescer. Errar isso significa dispositivos que não se alcançam ou um bloco que se esgota em seis meses.
:::

## Calcular máscaras IPv4, blocos CIDR e hosts utilizáveis

### A anatomia de um endereço IPv4

Um endereço IPv4 tem 32 bits, escrito como quatro octetos em decimal, como `192.168.10.37`. A **máscara de sub-rede** indica quais bits identificam a rede e quais identificam o host. `255.255.255.0` tem 24 uns seguidos de 8 zeros, escrito **/24** na notação CIDR (Classless Inter-Domain Routing, RFC 4632). Tudo na parte de rede precisa ser igual para que dois hosts estejam na mesma sub-rede. Um host que encontra um destino fora da sua sub-rede envia o pacote ao seu gateway padrão.

### Classes e faixas privadas

O endereçamento por classes é histórico, mas os nomes continuam na prova.

| Classe | Primeiro octeto | Máscara padrão | Finalidade |
|---|---|---|---|
| A | 1 a 126 | /8 | Redes muito grandes |
| B | 128 a 191 | /16 | Redes médias |
| C | 192 a 223 | /24 | Redes pequenas |
| D | 224 a 239 | n/a | Multicast |
| E | 240 a 255 | n/a | Reservada |

`127.0.0.0/8` é o loopback (`127.0.0.1` aponta para o próprio host).

Os **endereços privados** (RFC 1918) não são roteados na Internet pública e são reutilizados por todas as organizações:

| Faixa | CIDR | Endereços |
|---|---|---|
| 10.0.0.0 a 10.255.255.255 | 10.0.0.0/8 | 16.777.216 |
| 172.16.0.0 a 172.31.255.255 | 172.16.0.0/12 | 1.048.576 |
| 192.168.0.0 a 192.168.255.255 | 192.168.0.0/16 | 65.536 |

Outras faixas especiais: `169.254.0.0/16` é link-local, atribuído automaticamente quando o DHCP falha (APIPA, RFC 3927). `100.64.0.0/10` é espaço de endereços compartilhado para o NAT em carrier-grade. `224.0.0.0/4` é multicast. `0.0.0.0` significa "este host" ou "qualquer", e `255.255.255.255` é o broadcast limitado.

### O método de sub-redes

Para qualquer tamanho de prefixo `n`:

- **Bits de host** = 32 menos n.
- **Endereços por sub-rede** = 2^(bits de host).
- **Hosts utilizáveis** = 2^(bits de host) menos 2 (o endereço de rede e o de broadcast são reservados).
- **Tamanho do bloco** (incremento) = 256 menos o octeto interessante da máscara.

| Prefixo | Máscara | Tamanho do bloco | Hosts utilizáveis |
|---|---|---|---|
| /24 | 255.255.255.0 | 256 | 254 |
| /25 | 255.255.255.128 | 128 | 126 |
| /26 | 255.255.255.192 | 64 | 62 |
| /27 | 255.255.255.224 | 32 | 30 |
| /28 | 255.255.255.240 | 16 | 14 |
| /29 | 255.255.255.248 | 8 | 6 |
| /30 | 255.255.255.252 | 4 | 2 |
| /31 | 255.255.255.254 | 2 | 2 (ponto a ponto, RFC 3021) |

Para encontrar a rede, o broadcast e a faixa de um host como `192.168.10.77/26`: o tamanho do bloco é 64, então as sub-redes começam em 0, 64, 128 e 192. O 77 cai no bloco que começa em 64. O endereço de rede é `192.168.10.64`, o broadcast é `192.168.10.127` (o próximo bloco menos 1), e a faixa utilizável vai de `.65` a `.126`.

```oca-lab
{
  "id": "netp-l-1-7-subnet-26",
  "type": "subnet",
  "title": "Calcular uma sub-rede IPv4 /26 de filial",
  "prompt": "Informe máscara de sub-rede, endereço de rede, broadcast e total de hosts utilizáveis.",
  "trademark": "Laboratório simulado no navegador alinhado aos tópicos do exame CompTIA Network+ (N10-009). CompTIA e Network+ são marcas registradas da CompTIA, Inc. A OpenCert Academy não é afiliada à CompTIA.",
  "cidr": "192.168.10.64/26",
  "questions": [
    {
      "field": "mask",
      "label": "Máscara de sub-rede (decimal com pontos)",
      "answer": "255.255.255.192",
      "explain": "26 bits usam 2 bits no último octeto: 128 + 64 = 192."
    },
    {
      "field": "network",
      "label": "Endereço de rede",
      "answer": "192.168.10.64",
      "explain": "Bloco de tamanho 64, iniciando a segunda /26 em .64."
    },
    {
      "field": "broadcast",
      "label": "Endereço de broadcast",
      "answer": "192.168.10.127",
      "explain": "A próxima sub-rede começa em .128, logo broadcast é .127."
    },
    {
      "field": "hosts",
      "label": "Hosts utilizáveis",
      "answer": "62",
      "explain": "64 endereços menos rede (.64) e broadcast (.127) resultam em 62."
    }
  ]
}
```

## Verificar IDs de rede, endereços de broadcast e faixas de hosts

Ordene os requisitos do maior para o menor e atribua a cada um o menor bloco que comporte os hosts necessários (máscara de sub-rede de tamanho variável, VLSM).

| Rede | Hosts necessários | Prefixo | Bloco | Sub-rede |
|---|---|---|---|---|
| Funcionários | 50 | /26 (62 utilizáveis) | 64 | 192.168.10.0/26 |
| Servidores | 25 | /27 (30 utilizáveis) | 32 | 192.168.10.64/27 |
| Visitantes | 12 | /28 (14 utilizáveis) | 16 | 192.168.10.96/28 |
| Gerenciamento | 6 | /29 (6 utilizáveis) | 8 | 192.168.10.112/29 |

Confirme que não há sobreposição: a rede de funcionários cobre .0 a .63, servidores .64 a .95, visitantes .96 a .111 e gerenciamento .112 a .119. O intervalo restante, de `192.168.10.120` a `.255`, fica livre para crescimento. Observe que a rede de gerenciamento precisa de exatamente 6 hosts mais um endereço de gateway, portanto 6 hosts utilizáveis não bastam quando o gateway é contado. Um engenheiro cuidadoso escolheria /28, que oferece 14 endereços utilizáveis.

Agora confira o resultado em um host. No Windows:

```
C:\> ipconfig
Ethernet adapter Ethernet:
   IPv4 Address. . . . . . . . . . . : 192.168.10.37
   Subnet Mask . . . . . . . . . . . : 255.255.255.192
   Default Gateway . . . . . . . . . : 192.168.10.1
```

O endereço `192.168.10.37` com a máscara `.192` está no bloco que começa em 0, portanto a rede é `192.168.10.0` e o gateway `.1` está na mesma sub-rede. Se o gateway fosse `192.168.10.65`, o host não conseguiria alcançá-lo diretamente.

No Linux, as mesmas informações aparecem com:

```
$ ip -br addr
eth0   UP   192.168.10.37/26
$ ip route
default via 192.168.10.1 dev eth0
192.168.10.0/26 dev eth0 proto kernel scope link src 192.168.10.37
```

Uma fórmula rápida para o número de sub-redes: tomar emprestados `b` bits da parte de host gera 2^b sub-redes. Dividir um `/24` em `/26` toma emprestados 2 bits, portanto 4 sub-redes de 64 endereços.

### Mesma sub-rede ou não?

| Host A | Host B | Máscara | Mesma sub-rede? |
|---|---|---|---|
| 10.1.1.30 | 10.1.1.40 | /27 | Não (30 está em .0 a .31; 40 está em .32 a .63) |
| 172.16.5.10 | 172.16.6.10 | /23 | Não (172.16.4.0 a 172.16.5.255 é um /23; logo, 6.10 está fora) |
| 192.168.1.200 | 192.168.1.250 | /26 | Sim (ambos em .192 a .255) |

Repare na segunda linha: com /23, os blocos vão de 4.0 a 5.255 e de 6.0 a 7.255, então 5.10 e 6.10 estão em sub-redes diferentes, mesmo parecendo próximos. Sempre calcule o bloco, nunca adivinhe.

Confira o tamanho do bloco e limites da máscara antes de criar escopos DHCP para evitar sobreposições.

:::predict Quantos endereços IPv4 utilizáveis cabem em uma sub-rede /26?
Uma /26 deixa 6 bits de host (64 endereços no total). Retirando rede e broadcast restam 62 hosts utilizáveis.
:::

:::warning Evitar atribuir endereço de rede ou broadcast a interfaces de servidor
- **Esquecer de subtrair dois.** Os endereços de rede e de broadcast não podem ser atribuídos a hosts (exceto no /31 ponto a ponto).
- **Sub-redes sobrepostas.** Aloque primeiro as maiores e confirme que cada bloco começa em um múltiplo do seu tamanho.
- **Usar o gateway errado.** O gateway precisa estar dentro da sub-rede do host.
- **Dimensionar só para hoje.** Planeje um crescimento de 25 a 50 por cento.
- **Confundir endereços privados com APIPA.** Um endereço `169.254.x.x` indica que o DHCP falhou, e não que a rede é privada por projeto.
- **Ler mal as máscaras.** `255.255.255.224` é /27, não /28. Memorize a tabela ou conte os bits.
:::

:::exam-lens Executar cálculos CIDR e de hosts com rapidez e precisão
- Determinar a rede, o broadcast, o primeiro e o último endereço utilizável a partir de um IP e uma máscara.
- Escolher uma máscara de sub-rede para um número dado de hosts ou sub-redes.
- Reconhecer endereços RFC 1918, APIPA, loopback e multicast.
- Decidir se dois hosts estão na mesma sub-rede.
- Converter entre máscaras em notação decimal pontuada e notação CIDR.

Pontos principais:

- Um endereço IPv4 tem 32 bits, divididos pela máscara em parte de rede e parte de host.
- Hosts utilizáveis são iguais a 2^(bits de host) menos 2, e o tamanho do bloco é igual a 256 menos o octeto interessante da máscara.
- A RFC 1918 define 10/8, 172.16/12 e 192.168/16 como espaço privado.
- O VLSM dá a cada rede o menor bloco que cabe, das maiores para as menores.
- `169.254.0.0/16` indica falha do DHCP, e 127.0.0.0/8 é o loopback.
:::
