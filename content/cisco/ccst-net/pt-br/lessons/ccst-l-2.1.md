---
id: ccst-l-2.1
exam: ccst-net
lang: pt-br
title: "Endereços IPv4 privados e públicos e NAT"
summary: "Compare endereços IPv4 privados e públicos, classes de endereço e conceitos de NAT, incluindo escopo de tradução e mapeamento de portas."
---

## Cenário

Um escritório doméstico tem doze notebooks da equipe atrás de um único roteador de banda larga. Apenas um endereço IPv4 público pertence ao roteador no lado da internet. Todo notebook mostra um endereço 192.168 para a rede interna, e um fabricante pede o endereço público de um notebook específico para uma verificação de licença. O técnico precisa explicar que os notebooks não possuem cada um um endereço público próprio. Seus endereços privados são traduzidos no roteador, muitos para um, usando números de porta para manter separado o tráfego de retorno. Essa única ideia explica o compartilhamento de internet residencial, o endereçamento de VPN de filiais e por que dois sites podem usar internamente os mesmos intervalos privados.

## O que você precisa saber

### Endereços públicos são roteados globalmente, endereços privados são locais

Endereços IPv4 públicos são alocados a partir do espaço unicast global e são roteáveis pela internet. Provedores de internet obtêm blocos por meio de registros regionais e atribuem endereços ou blocos maiores aos clientes. Um endereço público deve ser único no mundo inteiro. Endereços IPv4 privados da RFC 1918 são reservados para uso local e nunca são roteados pela internet pública como tais. Organizações podem reutilizar os mesmos intervalos privados em muitos sites porque o espaço privado é livre para alocação local sem registro.

Os três blocos IPv4 privados são 10.0.0.0/8 cobrindo 10.0.0.0 até 10.255.255.255, 172.16.0.0/12 cobrindo 172.16.0.0 até 172.31.255.255 e 192.168.0.0/16 cobrindo 192.168.0.0 até 192.168.255.255. Observe que o bloco do meio termina em 172.31, portanto 172.32.0.0 é público. O espaço de loopback 127.0.0.0/8 não é espaço privado nem de internet pública. O espaço link-local 169.254.0.0/16 serve para autoconfiguração em um único enlace. Itens de exame colocam endereços quase coincidentes, como 172.32.1.1, para testar a precisão dos intervalos.

Classes de endereço são um quadro histórico de ensino. Classe A originalmente significava um bit inicial 0 e uma parte de rede padrão /8, Classe B um padrão inicial 10 com /16, Classe C um padrão inicial 110 com /24, Classe D multicast e Classe E reservada. O roteamento moderno usa roteamento interdomínio sem classes (CIDR) com comprimentos de prefixo, portanto palavras de classe sobrevivem principalmente como vocabulário de exame e padrões para questões antigas. Nunca deixe um rótulo de classe sobrescrever uma máscara de sub-rede explícita. Um endereço 192.168 com máscara /25 representa duas sub-redes, qualquer que seja o histórico da sua classe.

### O NAT traduz endereços privados internos para endereços públicos externos

A tradução de endereços de rede (NAT) em um roteador residencial ou de escritório mapeia endereços e portas privados internos para o endereço público do roteador e números de porta temporários. A forma comum é NAT overload, também chamado de PAT, tradução de endereço e porta. Vinte notebooks podem compartilhar um único endereço público porque cada fluxo de saída recebe uma porta de origem pública distinta. O tráfego de retorno corresponde à entrada da tabela de tradução por protocolo, endereço e porta, e então o roteador reescreve o destino de volta para o host privado correto. A tabela de tradução é estado mantido na memória do roteador e é limpa quando os fluxos terminam ou o roteador reinicia.

NAT estático mapeia um endereço privado para um endereço público permanentemente, tipicamente para publicar um servidor interno. NAT dinâmico retira endereços de um pool de endereços públicos, um por host interno de cada vez. NAPT sobrecarrega muitos hosts internos sobre menos endereços públicos usando portas. NAT duplo (Double NAT) ocorre quando dois roteadores aplicam NAT em série, comum quando um roteador do provedor fica à frente de um roteador do cliente. NAT duplo ainda passa tráfego comum de saída, mas encaminhamento de portas de entrada e parte do tráfego de VPN ou jogos precisam de entradas extras em ambas as camadas.

O NAT também reescreve somas de verificação (checksums) e acompanha sessões para TCP e UDP. Alguns protocolos incorporam endereços IP dentro de suas cargas úteis (payloads), como o modo ativo antigo do FTP e certos protocolos de voz. O NAT comum pode quebrar esses endereços embutidos, a menos que um gateway de camada de aplicação auxilie. Essa fragilidade explica por que projetos modernos preferem protocolos que toleram NAT, IPv6 sem NAT ou proxies explícitos. Itens de nível inicial geralmente testam a ideia de endereço compartilhado e a distinção de portas, em vez de reescrita de carga útil de protocolo.

### Implicações para o trabalho de suporte

Quando um fabricante pede o endereço público de um notebook atrás do NAT do escritório, a resposta honesta é o endereço público de saída do escritório naquele momento, compartilhado com todos os outros hosts. Serviços de verificação de endereço público mostram o endereço de tradução do roteador, não o notebook. Para acesso de entrada até um host interno, as escolhas são encaminhamento de porta no roteador, uma VPN para a LAN ou um serviço de túnel. Cada escolha tem consequências de segurança que devem ser documentadas no chamado.

Intervalos privados em duas filiais devem diferir quando sites se interconectam por VPN ou linhas alugadas. Se a matriz usa 192.168.1.0/24 e uma filial copiou o mesmo intervalo, o tráfego roteado não consegue distinguir as duas redes. A equipe de suporte então vê sucesso local em cada site e falha entre sites em toda parte. A correção é renumerar um site para um bloco planejado como 192.168.31.0/24, não ajustes de firewall. Planos de endereçamento evitam classes inteiras de falhas.

Eventos de NAT pertencem aos chamados. Anote endereço interno, porta interna quando relevante, endereço público, protocolo, destino e carimbo de data e hora. Sem a porta e o horário, logs de provedor não conseguem identificar qual host interno gerou uma reclamação. A sincronização de relógio, portanto, sustenta a responsabilização em NAT. Varreduras de entrada não solicitadas que nunca correspondem a uma entrada de tradução são descartadas pelo comportamento com estado do NAT, o que é uma razão pela qual roteadores residenciais parecem protetores, embora o NAT tenha sido projetado para compartilhamento de endereços e não como política de segurança.

## Como funciona na prática

No PC do escritório, registre o endereço privado e o endereço público do roteador mostrado por uma página de verificação externa. No roteador, o conceito da tabela de tradução é comprovado pelos fluxos de saída bem-sucedidos.

```
Windows inside address check
ipconfig

Router translation concept shown as text
inside local 192.168.1.45 ports 51234 to 51290
public address on WAN interface: one provider IPv4
Destination web server port 443
Return traffic matched by protocol, address, and port
```

O notebook possui apenas o endereço privado. Fluxos web de saída têm sucesso porque o roteador cria entradas de tradução indexadas por endereço e porta internos. Respostas retornam ao endereço público compartilhado e são reescritas para o notebook correto. Uma licença de fabricante vinculada a um endereço público enxerga o escritório como um único host. O acesso de entrada até o notebook a partir da internet falha por padrão porque nenhuma entrada existe. Encaminhamento de porta, VPN ou um túnel de saída alteram esse comportamento deliberadamente.

| Intervalo | Bloco privado | Dica de tamanho | Uso típico |
| --- | --- | --- | --- |
| 10.0.0.0/8 | 10.0.0.0 até 10.255.255.255 | Cerca de 16 milhões | Grandes redes corporativas |
| 172.16.0.0/12 | 172.16.0.0 até 172.31.255.255 | Cerca de 1 milhão | Redes médias |
| 192.168.0.0/16 | 192.168.0.0 até 192.168.255.255 | 65536 endereços | Residências e pequenos escritórios |
| 169.254.0.0/16 | Autoconfiguração link-local | Apenas um enlace | Fallback em falha de DHCP |

## Armadilhas comuns

- Chamar 172.32.0.0 de privado. O bloco privado termina em 172.31.255.255.
- Presumir que todo notebook atrás de NAT possui um endereço público próprio.
- Rotear endereços privados pela internet pública. Provedores os descartam.
- Deixar padrões de classe sobrescreverem uma máscara de sub-rede explícita em um cenário.
- Omitir portas e horários ao relatar incidentes de tradução NAT.

## Foco no exame

- Conheça com precisão os três blocos RFC 1918 e a fronteira 172.16/12.
- NAT overload compartilha um endereço público usando portas de origem distintas.
- O estado da tabela de tradução associa respostas aos hosts internos.
- NAT estático publica um host. NAT dinâmico usa um pool. Overload usa portas.
- Rótulos classful são história. O comprimento do prefixo decide em itens modernos.

## Resumo

- Espaço privado é reutilizável localmente e não roteado na internet.
- Espaço público é globalmente único e roteável.
- NAT overload é o padrão comum residencial e de escritório.
- Intervalos privados sobrepostos quebram o roteamento site a site e exigem renumeração.
- Registre endereço, porta, protocolo e horário para rastreabilidade em NAT.
