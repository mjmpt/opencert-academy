---
id: sap-l-1.4c
exam: sap-c03
lang: pt-br
title: "Conectividade em escala: Transit Gateway, PrivateLink e projeto hub e spoke"
summary: "['O Transit Gateway é um roteador central com tabelas de rotas segmentadas.', 'O peering conecta apenas pares e nunca roteia de forma transitiva.', 'O PrivateLink oferece acesso privado provedor-consumidor por endpoints.', 'Endpoints de gateway atendem S3 e DynamoDB por tabelas de rotas.', 'O projeto da tabela de rotas decide quem alcança quem em uma rede central.']"
---

## Cenário

Um grupo cresce para 40 VPCs em três contas. Engenheiros adicionam conexões de peering de VPC à mão até que ninguém consiga desenhar a rede, alguns pares de VPCs não conseguem se falar porque o peering não é transitivo, e um banco de dados compartilhado de relatórios deve ser alcançável a partir de toda VPC sem expô-lo publicamente. Você precisa de um projeto central que escale, segmente contas e ofereça acesso privado a serviços a partir de muitas redes.

## O que você precisa saber

### Transit Gateway como roteador central regional

O AWS Transit Gateway é um roteador virtual regional que anexa VPCs, conexões VPN, Direct Connect gateways e anexações Connect, e roteia entre eles usando tabelas de rotas do transit gateway. Cada anexação se associa a uma tabela de rotas, e as rotas podem ser propagadas a partir de tabelas de rotas de VPC ou adicionadas estaticamente. Várias tabelas de rotas criam segmentação semelhante a tabelas virtuais de roteamento, de modo que anexações de produção podem ser isoladas de anexações de desenvolvimento no mesmo hub. Um único hub substitui a malha de conexões de peering, cada spoke precisa de uma anexação, e as mudanças de rota acontecem em um lugar. As anexações funcionam entre contas quando o gateway é compartilhado pelo AWS Resource Access Manager, que é como uma conta central de rede atende contas de carga de trabalho.

O Transit Gateway não está livre de trabalho de projeto. O comportamento de ECMP e MTU, o modo appliance para inspeção simétrica por appliances com estado, e o escopo de propagação de rotas devem ser projetados em vez de aceitos dos padrões. As rotas propagam apenas onde se pretende, e uma tabela de rotas padrão que conecta tudo a tudo recria a rede plana com um rótulo de hub. O peering entre Regions conecta transit gateways em Regions diferentes pela backbone da AWS. O exame contrapõe esse modelo central ao peering: o peering é um link direto entre um par, sem roteamento transitivo, enquanto um transit gateway oferece roteamento transitivo central com governança central de rotas.

### Limites do peering de VPC e quando o peering ainda se encaixa

Uma conexão de peering de VPC une duas VPCs para que as instâncias delas possam se comunicar por endereços privados como se estivessem em uma só rede. Cada lado gerencia as próprias rotas, existe apenas uma conexão de peering por par, e não há transitividade: a VPC A com peering para uma VPC central não pode alcançar uma terceira VPC por esse hub, a menos que a terceira tenha peering separado. Caminhos roteados na borda, como internet gateways e NAT em uma VPC com peering, não são suportados pelo link de peering. O peering ainda se encaixa em um pequeno número de pares estáveis, como duas VPCs de uma mesma equipe com uma necessidade direta de tráfego e sem requisito de governança central.

O modo de falha do cenário é governança em escala. Quarenta VPCs implicam centenas de pares possíveis, tabelas de rotas em cada VPC devem ser mantidas à mão, e surpresas não transitivas aparecem durante incidentes. Esse é o ponto em que um transit gateway justifica o custo dele e a complexidade da tabela de rotas. Uma resposta correta de exame nomeia os fatores decisivos: número de VPCs, necessidade de roteamento transitivo, requisito de segmentação e quem é dono das mudanças de rota. Escolher peering para um ambiente grande por ele ser mais simples por link ignora o crescimento quadrático de links e edições de rota.

### PrivateLink para acesso privado a serviços a partir de muitas redes

O PrivateLink expõe um serviço atrás de um serviço de endpoint de VPC sustentado por interfaces de rede elásticas em sub-redes do provedor, e os consumidores criam endpoints de VPC de interface nas próprias VPCs que têm esse serviço como destino. O tráfego permanece na backbone da AWS entre consumidor e provedor, sem travessia pela internet, IPs públicos ou caminhos NAT. O mesmo mecanismo atende serviços da AWS e serviços de terceiros, incluindo um serviço compartilhado de contabilidade ou um aplicativo interno baseado em balanceador de carga que um provedor SaaS apresenta pelo PrivateLink. Políticas de endpoint e grupos de segurança sobre as interfaces de endpoint controlam quais principais e portas podem se conectar.

O PrivateLink resolve acesso provedor-consumidor, que tem outro formato que o roteamento central. Com o PrivateLink, cada VPC consumidora cria o próprio endpoint, o provedor não roteia as redes dos consumidores, e os nomes DNS resolvem para endereços de endpoint na VPC consumidora. Isso atende acesso SaaS, serviços internos compartilhados oferecidos a muitas VPCs e acesso regulado em que o tráfego nunca deve atravessar a internet. Endpoints de gateway para Amazon S3 e DynamoDB são o mecanismo irmão mais simples: uma entrada de tabela de rotas envia o tráfego de serviço pelo endpoint de gateway dentro da rede da AWS, sem interfaces de rede de endpoint nem o padrão de custo horário de endpoint dos endpoints de interface. Confundir endpoints de gateway com endpoints de interface, ou qualquer um dos dois com roteamento de transit, é uma armadilha padrão do exame.

## Como funciona na prática

Anexe as VPCs spoke a um transit gateway da conta de rede com tabelas de rotas segmentadas, e publique o serviço compartilhado de banco de dados pelo PrivateLink para VPCs consumidoras que não devem rotear para o hub. O bloco de comandos cria a anexação de VPC ao transit gateway.

```bash
aws ec2 create-transit-gateway-vpc-attachment \
  --transit-gateway-id tgw-0123456789abcdef0 \
  --vpc-id vpc-0123456789abcdef0 \
  --subnet-ids subnet-111aaa,subnet-222bbb \
  --options ApplianceModeSupport=disable
```

Passo 1: crie o transit gateway na conta de rede e compartilhe-o com as contas de carga de trabalho pelo Resource Access Manager. Decida primeiro a segmentação de tabelas de rotas: tabelas de produção, não produção e serviços compartilhados, com associações por anexação e propagação apenas onde o projeto pretende alcançabilidade.

Passo 2: anexe cada VPC spoke em pelo menos uma sub-rede por zona que ela atende, defina o modo appliance deliberadamente onde a inspeção exige roteamento simétrico, e adicione as rotas dos spokes ao transit gateway em cada tabela de rotas de VPC, com os prefixos mais específicos primeiro.

Passo 3: substitua a malha manual de peering. Mantenha uma conexão de peering apenas para uma necessidade documentada de par direto, e remova rotas antigas de peering para que caminhos velhos não contornem a segmentação central.

Passo 4: publique o serviço compartilhado de banco de dados como um serviço de endpoint. Crie endpoints de interface nas VPCs consumidoras com políticas de endpoint limitadas às contas consumidoras, e verifique a partir de uma instância consumidora que o serviço resolve privadamente sem nenhuma rota para a internet envolvida.

### Comparação

| Mecanismo | Topologia | Escolha quando |
| --- | --- | --- |
| Peering de VPC | Par direto, sem transitividade | Poucos pares estáveis de VPCs com uma necessidade direta |
| Transit Gateway | Hub e spoke com tabelas de rotas | Muitas VPCs precisam de roteamento transitivo segmentado |
| Endpoint de interface PrivateLink | Serviço do provedor para muitas VPCs consumidoras | Acesso SaaS privado ou a serviço compartilhado sem roteamento |
| Endpoint de gateway para S3 e DynamoDB | Entrada de tabela de rotas para dois serviços da AWS | O tráfego para S3 ou DynamoDB deve ficar fora dos caminhos de internet |
| Anexação Direct Connect ou VPN | Redes no local entram no hub | Locais híbridos precisam de roteamento central como as VPCs |

A tabela é o atalho de decisão desta lição. Releia o cenário confrontando-o com ela e nomeie a linha que corresponde à restrição declarada no chamado, e não a linha que parece mais familiar.

## Armadilhas comuns

- Partir do princípio de que o peering é transitivo e rotear tráfego de spoke para spoke por uma VPC central com peering.
- Colocar toda anexação em uma única tabela de rotas padrão do transit gateway, o que conecta tudo a tudo.
- Construir endpoints de interface onde um endpoint de gateway para S3 atenderia ao requisito com uma entrada de rota.
- Compartilhar um transit gateway sem segmentação de rotas entre contas de produção e de não produção.
- Esquecer uma sub-rede por zona em uma anexação ao transit gateway, o que quebra a alcançabilidade local da zona.

## Foco do exame

- Use o Transit Gateway onde muitas VPCs precisam de roteamento transitivo com segmentação central.
- Reserve o peering para um pequeno número de pares diretos e declare o limite não transitivo dele.
- Use o PrivateLink para oferecer um serviço privadamente a muitas VPCs consumidoras sem roteamento central.
- Use endpoints de gateway para o tráfego de serviço para S3 e DynamoDB dentro de tabelas de rotas de VPC.
- Projete as tabelas de rotas do transit gateway como a política de rede, e não como um detalhe posterior.

## Resumo

- O Transit Gateway é um roteador central com tabelas de rotas segmentadas.
- O peering conecta apenas pares e nunca roteia de forma transitiva.
- O PrivateLink oferece acesso privado provedor-consumidor por endpoints.
- Endpoints de gateway atendem S3 e DynamoDB por tabelas de rotas.
- O projeto da tabela de rotas decide quem alcança quem em uma rede central.
