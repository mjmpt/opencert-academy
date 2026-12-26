---
id: sap-l-1.4c
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-1.4
lang: pt-br
title: 'Conectividade em escala: Transit Gateway, PrivateLink e projeto hub e spoke'
summary: O Transit Gateway é um roteador central com tabelas de rotas segmentadas. O peering conecta apenas pares e nunca roteia de forma transitiva.
  O PrivateLink oferece acesso privado provedor-consumidor por endpoints. Endpoints de gateway atendem S3 e DynamoDB por tabelas de rotas. O projeto
  da tabela de rotas decide quem alcança quem em uma rede central.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/vpc/latest/tgw/how-transit-gateways-work.html
  title: How AWS Transit Gateway works (Amazon VPC)
  checked: 2026-12-10
  expect:
  - transit gateway
- url: https://docs.aws.amazon.com/vpc/latest/privatelink/concepts.html
  title: AWS PrivateLink concepts (Amazon VPC)
  checked: 2026-12-10
  expect:
  - privatelink
- url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-endpoints.html
  title: VPC endpoints and PrivateLink concepts (Amazon VPC)
  checked: 2026-12-10
  expect:
  - vpc endpoints
  - privatelink
- url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/Welcome.html
  title: What is Direct Connect (AWS)
  checked: 2026-12-10
  expect:
  - direct connect
- url: https://docs.aws.amazon.com/ram/latest/userguide/what-is.html
  title: AWS Resource Access Manager (AWS)
  checked: 2026-12-10
  expect:
  - resource access manager
  - ram
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Cenário
Um grupo cresce para 40 VPCs em três contas. Engenheiros adicionam conexões de peering de VPC à mão até que ninguém consiga desenhar a rede, alguns pares de VPCs não conseguem se falar porque o peering não é transitivo, e um banco de dados compartilhado de relatórios deve ser alcançável a partir de toda VPC sem expô-lo publicamente. Você precisa de um projeto central que escale, segmente contas e ofereça acesso privado a serviços a partir de muitas redes.
:::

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

### Análise guiada: escolha deliberadamente o roteamento pelo hub e a exposição de serviços

Com 40 VPCs, uma malha completa criada manualmente gera uma carga operacional que cresce a cada novo par, e o peering não encaminha tráfego de forma transitiva. Um Transit Gateway pode centralizar conexões e segmentação por tabelas de rotas, mas o hub só é útil se suas tabelas definirem os limites previstos. Separe os domínios de roteamento de produção, não produção e serviços compartilhados, depois documente quais conexões se associam a cada tabela e quais rotas são propagadas ou adicionadas explicitamente. Remova rotas de peering obsoletas somente depois de testar o caminho substituto, caso contrário a limpeza pode causar uma interrupção. O banco de dados de relatórios tem outra necessidade: os consumidores precisam de uma conexão privada com um único serviço do provedor, não de alcance amplo por IP à VPC do provedor. Publique um serviço de endpoint e aprove endpoints de interface para as contas consumidoras previstas, com políticas de endpoint limitadas a essas contas. Teste a partir de VPCs consumidoras representativas e confirme que uma conta não aprovada não consegue se conectar. Revise os logs de fluxo e as tabelas de rotas das conexões em busca de caminhos não previstos. Assim, a função de trânsito do hub e o acesso específico a serviços do PrivateLink são controles distintos, e a equipe de rede recebe uma lista de integração repetível em vez de mais um peering manual.

:::predict Quarenta VPCs precisam de conectividade segmentada, enquanto cada conta precisa de acesso privado a um único banco de dados de relatórios sem alcançar de forma geral a VPC do provedor; que projeto deve ser revisado?
Use tabelas de rotas do Transit Gateway para segmentar a conectividade transitiva entre VPCs e exponha o serviço de relatórios por meio de um serviço de endpoint, com endpoints de interface aprovados e políticas de endpoint restritas. Verifique rotas representativas e o acesso dos consumidores, e remova caminhos de peering antigos somente depois que a conectividade substituta passar pelas verificações.
:::

```oca-lab
{
  "id": "sap-c03-transit-private-service-review",
  "type": "branch",
  "title": "Amplie a rede de VPCs e mantenha privado o acesso aos relatórios",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Quarenta VPCs têm uma malha de peering não documentada, e novas contas precisam de conectividade segmentada. Qual etapa do projeto deve ocorrer primeiro?",
      "choices": [
        {
          "label": "Adicione todos os pares de peering de VPC que faltam e conte com a malha para encaminhar o tráfego de outras VPCs.",
          "verdict": "avoid",
          "outcome": "A malha fica mais difícil de operar e continua sem oferecer roteamento transitivo por meio de uma conexão de peering.",
          "explain": "O peering de VPC é uma conexão direta entre dois pares, sem trânsito. Mais conexões individuais não criam um hub roteado escalável nem domínios de segurança claros."
        },
        {
          "label": "Defina domínios de tabelas de rotas do Transit Gateway para produção, não produção e serviços compartilhados antes de conectar as VPCs satélites.",
          "verdict": "best",
          "outcome": "O hub começa com limites de roteamento explícitos que podem ser revisados à medida que cada conta se conecta.",
          "explain": "O Transit Gateway oferece suporte ao roteamento em hub e spoke, mas as associações e a propagação nas tabelas de rotas determinam a segmentação. Defina essas regras antes de migrar os caminhos existentes.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Um banco de dados compartilhado de relatórios deve atender VPCs consumidoras aprovadas sem expor amplamente a rede do provedor. Como o serviço deve ser oferecido?",
      "choices": [
        {
          "label": "Propague uma rota de cada consumidor para a VPC do provedor e permita todos os destinos das sub-redes do provedor.",
          "verdict": "avoid",
          "outcome": "A rota concede um alcance de rede mais amplo do que o necessário para o único serviço de relatórios.",
          "explain": "O requisito é acesso ao serviço, não acesso geral à rede. Use um serviço de endpoint e verifique se somente endpoints consumidores aprovados conseguem acessá-lo."
        },
        {
          "label": "Publique um serviço de endpoint e aprove endpoints de interface para as contas previstas, com políticas de endpoint restritas.",
          "verdict": "best",
          "outcome": "Os consumidores recebem acesso privado e específico ao serviço, enquanto a VPC do provedor não fica exposta como uma rede roteada de uso geral.",
          "explain": "O PrivateLink oferece aos consumidores acesso privado ao serviço sem exigir roteamento amplo para a VPC do provedor. A aprovação e o escopo da política limitam quem pode usá-lo."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Partir do princípio de que o peering é transitivo e rotear tráfego de spoke para spoke por uma VPC central com peering.
- Colocar toda anexação em uma única tabela de rotas padrão do transit gateway, o que conecta tudo a tudo.
- Construir endpoints de interface onde um endpoint de gateway para S3 atenderia ao requisito com uma entrada de rota.
- Compartilhar um transit gateway sem segmentação de rotas entre contas de produção e de não produção.
- Esquecer uma sub-rede por zona em uma anexação ao transit gateway, o que quebra a alcançabilidade local da zona.
:::

:::exam-lens Foco do exame
- Use o Transit Gateway onde muitas VPCs precisam de roteamento transitivo com segmentação central.
- Reserve o peering para um pequeno número de pares diretos e declare o limite não transitivo dele.
- Use o PrivateLink para oferecer um serviço privadamente a muitas VPCs consumidoras sem roteamento central.
- Use endpoints de gateway para o tráfego de serviço para S3 e DynamoDB dentro de tabelas de rotas de VPC.
- Projete as tabelas de rotas do transit gateway como a política de rede, e não como um detalhe posterior.
:::

## Resumo

- O Transit Gateway é um roteador central com tabelas de rotas segmentadas.
- O peering conecta apenas pares e nunca roteia de forma transitiva.
- O PrivateLink oferece acesso privado provedor-consumidor por endpoints.
- Endpoints de gateway atendem S3 e DynamoDB por tabelas de rotas.
- O projeto da tabela de rotas decide quem alcança quem em uma rede central.
