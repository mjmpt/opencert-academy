---
id: netp-l-1.7
exam: netplus
lang: pt-br
title: "Endereçamento IPv4 e sub-redes"
summary: "Classes de endereços, faixas privadas e especiais, notação CIDR, máscaras de sub-rede e a aritmética de dividir uma rede em sub-redes."
---


## Cenário

Uma empresa em crescimento recebeu o bloco `192.168.10.0/24` para o seu escritório e precisa de quatro redes separadas: 50 funcionários, 25 servidores e impressoras, 12 visitantes e uma rede de gerenciamento com 6 dispositivos. O engenheiro de rede precisa dividir o único `/24` em sub-redes do tamanho certo, sem sobreposição e com espaço para crescer. Errar isso significa dispositivos que não se alcançam ou um bloco que se esgota em seis meses.

## O que você precisa saber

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

## Como funciona na prática

Ordene os requisitos do maior para o menor e dê a cada um o menor bloco que cabe (variable length subnet masking, VLSM).

| Rede | Hosts necessários | Prefixo | Bloco | Sub-rede |
|---|---|---|---|---|
| Funcionários | 50 | /26 (62 utilizáveis) | 64 | 192.168.10.0/26 |
| Servidores | 25 | /27 (30 utilizáveis) | 32 | 192.168.10.64/27 |
| Visitantes | 12 | /28 (14 utilizáveis) | 16 | 192.168.10.96/28 |
| Gerenciamento | 6 | /29 (6 utilizáveis) | 8 | 192.168.10.112/29 |

Verifique que não há sobreposição: funcionários cobrem .0 a .63, servidores .64 a .95, visitantes .96 a .111, gerenciamento .112 a .119. O restante, de `192.168.10.120` a `.255`, fica livre para crescimento. Observe que a rede de gerenciamento precisa de exatamente 6 hosts mais um endereço de gateway, então 6 utilizáveis não bastam quando o gateway é contado. Um engenheiro cuidadoso escolheria /28, com 14 utilizáveis.

Agora confira o resultado em um host. No Windows:

```
C:\> ipconfig
Ethernet adapter Ethernet:
   IPv4 Address. . . . . . . . . . . : 192.168.10.37
   Subnet Mask . . . . . . . . . . . : 255.255.255.192
   Default Gateway . . . . . . . . . : 192.168.10.1
```

`192.168.10.37` com máscara `.192` está no bloco que começa em 0, então a rede é `192.168.10.0` e o gateway `.1` está na mesma sub-rede. Se o gateway fosse `192.168.10.65`, o host não conseguiria alcançá-lo diretamente.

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

## Armadilhas comuns

- **Esquecer de subtrair dois.** Os endereços de rede e de broadcast não podem ser atribuídos a hosts (exceto no /31 ponto a ponto).
- **Sub-redes sobrepostas.** Aloque primeiro as maiores e confirme que cada bloco começa em um múltiplo do seu tamanho.
- **Usar o gateway errado.** O gateway precisa estar dentro da sub-rede do host.
- **Dimensionar só para hoje.** Planeje um crescimento de 25 a 50 por cento.
- **Confundir endereços privados com APIPA.** Um endereço `169.254.x.x` indica que o DHCP falhou, e não que a rede é privada por projeto.
- **Ler mal as máscaras.** `255.255.255.224` é /27, não /28. Memorize a tabela ou conte os bits.

## Foco do exame

- Determinar a rede, o broadcast, o primeiro e o último endereço utilizável a partir de um IP e uma máscara.
- Escolher uma máscara de sub-rede para um número dado de hosts ou sub-redes.
- Reconhecer endereços RFC 1918, APIPA, loopback e multicast.
- Decidir se dois hosts estão na mesma sub-rede.
- Converter entre máscaras em notação decimal pontuada e notação CIDR.

## Resumo

- Um endereço IPv4 tem 32 bits, divididos pela máscara em parte de rede e parte de host.
- Hosts utilizáveis são iguais a 2^(bits de host) menos 2, e o tamanho do bloco é igual a 256 menos o octeto interessante da máscara.
- A RFC 1918 define 10/8, 172.16/12 e 192.168/16 como espaço privado.
- O VLSM dá a cada rede o menor bloco que cabe, das maiores para as menores.
- `169.254.0.0/16` indica falha do DHCP, e 127.0.0.0/8 é o loopback.
