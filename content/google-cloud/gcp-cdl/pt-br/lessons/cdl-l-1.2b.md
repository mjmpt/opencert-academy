---
id: cdl-l-1.2b
exam: gcp-cdl
lang: pt-br
title: "A rede global do Google: endereços IP, DNS, latência, largura de banda, regiões, zonas e pontos de borda"
summary: "As palavras de rede que o exame usa e como regiões, zonas e pontos de borda do Google Cloud trabalham juntos para dar velocidade e disponibilidade."
---

## Cenário

Um varejista online com sede no Brasil começa a vender em Portugal e na Espanha. Clientes europeus reclamam que as páginas de produto levam quatro segundos para carregar. A fila do suporte enche de chamados durante uma promoção de feriado, e o gerente de operações abre um incidente: "Site lento para clientes da UE. E o que acontece se o datacenter que hospeda a loja cair durante a promoção?"

Para responder, o gerente precisa das palavras básicas de rede e de uma visão clara de como a rede do Google Cloud é construída: regiões, zonas e pontos de borda.

## O que você precisa saber

### Endereços IP

Um **endereço IP** é um rótulo numérico que identifica um dispositivo ou serviço em uma rede, para que o tráfego saiba para onde ir. Endereços IPv4 se parecem com `203.0.113.10`. Endereços IPv6 são mais longos e oferecem muito mais endereços.

No Google Cloud há dois tipos que importam para o exame:

- **Endereços IP internos (privados)** são usados dentro de uma rede VPC. Os recursos conversam entre si por eles sem passar pela internet.
- **Endereços IP externos (públicos)** são acessíveis pela internet. Um balanceador de carga web recebe um para que os clientes cheguem à loja.

Os endereços podem ser **efêmeros** (atribuídos durante a vida de um recurso) ou **estáticos** (reservados e mantidos até você liberá-los).

### DNS

O **Domain Name System (DNS)** traduz nomes amigáveis como `shop.example.com` em endereços IP. Sem DNS, os clientes teriam de digitar números. O **Cloud DNS** é o serviço de DNS autoritativo e gerenciado do Google Cloud. Você cria **zonas gerenciadas** que guardam os registros dos seus domínios, e o Google responde às consultas DNS a partir de sua rede global.

### Latência e largura de banda

- **Latência** é o tempo que uma requisição leva para ir da origem ao destino e voltar, normalmente medido em milissegundos. A distância é um fator grande. Uma requisição de Lisboa para um servidor em São Paulo atravessa um oceano e volta.
- **Largura de banda** é quanto dado um link consegue transportar por segundo, como 1 Gbps. Um cano largo não ajuda se cada requisição precisa viajar muito longe. Por isso a reclamação europeia é sobretudo um problema de latência.

Uma comparação simples: largura de banda é o número de faixas de uma estrada; latência é quanto tempo dura a viagem.

### Regiões e zonas

O Google Cloud agrupa seus datacenters em **regiões** e **zonas**.

- Uma **região** é um local geográfico específico, como `europe-southwest1` (Madri) ou `southamerica-east1` (São Paulo).
- Uma **zona** é uma área de implantação dentro de uma região, como `europe-southwest1-a`. As zonas de uma região são isoladas entre si, para que a falha de uma não afete as outras, e são ligadas por conexões rápidas.

Os recursos têm um escopo. Uma VM e seu disco são **zonais**. Alguns recursos são **regionais**, distribuídos entre zonas, como um grupo regional de instâncias gerenciadas. Alguns são **multirregionais** ou **globais**, como buckets do Cloud Storage em um local multirregional ou um balanceador de carga externo global.

A documentação do Google dá a regra de projeto: para sobreviver à perda de uma zona, use recursos regionais ou distribua entre zonas; para sobreviver à perda de uma região inteira, replique dados para outra região ou use serviços multirregionais, e seja capaz de subir a aplicação em outro lugar.

### Pontos de borda e a rede global

O Google opera uma rede global privada de fibra que conecta suas regiões. **Pontos de borda** (pontos de presença) são locais onde a rede do Google encontra os provedores de internet, perto dos usuários. O tráfego entra na rede do Google perto do usuário e percorre a maior parte do caminho pelo backbone do Google, em vez da internet pública.

O **Cloud CDN** usa esses pontos de borda para colocar conteúdo em cache, como imagens de produtos e folhas de estilo, perto dos usuários. Um cliente em Lisboa recebe as imagens de um cache de borda próximo, e não de São Paulo.

| Componente | O que é | O que oferece |
|---|---|---|
| Região | Área geográfica com várias zonas | Escolha do local dos dados, proximidade dos usuários |
| Zona | Área de implantação isolada em uma região | Isolamento de falhas dentro da região |
| Ponto de borda | Ponto de entrada da rede perto dos usuários | Menor latência, cache com Cloud CDN |
| Rede global | Backbone privado do Google | Caminhos rápidos e consistentes entre regiões |

## Como funciona na prática

A equipe de operações redesenha a loja em quatro passos.

```text
1. DNS
   shop.example.com  A  ->  global external load balancer IP (static)
2. Load balancing
   Global external Application Load Balancer
     backend: managed instance group, southamerica-east1 (zones a, b, c)
     backend: managed instance group, europe-southwest1  (zones a, b, c)
   Users are sent to the closest healthy backend
3. Caching
   Cloud CDN on: product images, CSS, JS cached at edge locations
4. Data
   Product catalog replicated to both regions; orders in a multi-region database
```

### Verificando o resultado

Um cliente em Madri agora resolve o nome da loja para um único endereço IP global. O tráfego entra na rede do Google ali perto, e o balanceador de carga o envia para o backend de Madri. As imagens vêm do cache de borda. O tempo de carregamento cai porque a longa ida e volta pelo oceano desapareceu.

### Verificando a resiliência

Se uma zona em Madri falhar, o grupo regional de instâncias continua rodando nas outras duas zonas. Se a região de Madri inteira tiver um problema, o balanceador global envia os usuários europeus para São Paulo. Eles veem páginas mais lentas, mas a promoção continua.

### Por que isso importa para o negócio

O varejista não comprou datacenters na Europa. Escolheu uma região em minutos. Esse é o valor de negócio que o exame quer que você ligue à rede: alcance global e alta disponibilidade sem construir instalações físicas.

## Armadilhas comuns

- **Tratar largura de banda como a cura para lentidão.** Se os usuários estão longe, a latência domina. Leve o processamento para perto ou use cache na borda.
- **Rodar produção em uma só zona.** Uma falha zonal então para o serviço. Distribua entre zonas para ter disponibilidade.
- **Confundir zona com região.** Uma região contém zonas; uma zona não é uma geografia separada.
- **Esquecer regras de localização de dados.** Escolher uma região também decide onde os dados ficam, o que importa para residência e conformidade.
- **Achar que os pontos de borda rodam o app inteiro.** Eles fazem cache e roteiam tráfego; a aplicação continua rodando nas regiões.

## Foco do exame

- Definir endereço IP, DNS, latência e largura de banda em termos de negócio.
- Explicar regiões, zonas e pontos de borda e como trabalham juntos.
- Escolher várias zonas contra falha zonal e várias regiões contra desastres regionais.
- Ligar a rede global do Google e o cache na borda a menor latência e alcance global.

## Resumo

- Um endereço IP identifica um recurso; o DNS associa nomes a endereços IP.
- Latência é atraso; largura de banda é capacidade. A distância determina a latência.
- Uma região é uma área geográfica; zonas são áreas isoladas dentro dela.
- Distribua entre zonas para alta disponibilidade; replique entre regiões para recuperação de desastres.
- Os pontos de borda levam a rede e os caches do Google para perto dos usuários.
