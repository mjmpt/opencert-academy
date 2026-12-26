---
id: sap-l-1.4
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-1.4
lang: pt-br
title: 'Projetar a arquitetura de rede da VPC: CIDR, sub-redes e roteamento'
summary: Uma sub-rede só é pública quando a tabela de rotas dela alcança um internet gateway. A divisão repetível de CIDR por zona evita falhas
  de crescimento e sobreposição. NAT gateways são zonais, então camadas privadas precisam de um por zona usada. Camadas de dados pertencem a rotas
  sem nenhum caminho para a internet. Tabelas de rotas, e não nomes, decidem para onde o tráfego realmente vai.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/vpc/latest/userguide/what-is-amazon-vpc.html
  title: What is Amazon VPC (AWS)
  checked: 2026-12-10
  expect:
  - virtual private cloud
  - amazon vpc
- url: https://docs.aws.amazon.com/vpc/latest/userguide/configure-subnets.html
  title: Configure subnets (Amazon VPC)
  checked: 2026-12-10
  expect:
  - subnet
- url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-nat-gateway.html
  title: NAT gateways (Amazon VPC)
  checked: 2026-12-10
  expect:
  - nat gateway
- url: https://docs.aws.amazon.com/aws-certification/latest/solutions-architect-professional-03/solutions-architect-professional-03.html
  title: AWS Certified Solutions Architect Professional (SAP-C03) exam guide (AWS)
  checked: 2026-12-10
  expect:
  - aws certified solutions architect
  - sap-c03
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
Uma empresa lança sua primeira VPC de produção com uma sub-rede grande em uma única Availability Zone. Um banco de dados fica na mesma sub-rede dos servidores web, um administrador abre SSH para o mundo para alcançar uma instância, e uma execução de postagem com falha depois mostra que o banco de dados nunca foi alcançável a partir da camada seguinte. Você precisa de um projeto de VPC com espaço de endereços planejado, sub-redes separadas por camada e zona, e roteamento que expresse os caminhos de tráfego pretendidos.
:::

## O que você precisa saber

### Planejamento de endereços antes de construir qualquer coisa

Um bloco CIDR da VPC define o intervalo IPv4 privado da rede virtual. Projetos profissionais alocam um CIDR que deixa espaço para crescer, como um /16 para uma VPC de produção, e depois dividem intervalos por Availability Zone e por camada, para que sub-redes futuras nunca forcem renumeração. A divisão por zona mantém o padrão repetível: cada zona recebe os mesmos intervalos de camada, o que torna templates e tabelas de rotas uniformes. Se conectividade híbrida ou peering for planejada, os intervalos escolhidos não devem se sobrepor aos intervalos no local ou a outras VPCs, porque CIDRs sobrepostos não podem ser roteados entre si. O IPv6 pode ser alocado ao lado do IPv4, e as escolhas de pilha dupla afetam grupos de segurança, listeners de balanceador de carga e DNS, então elas pertencem ao plano de endereçamento em vez de serem uma alternância posterior.

O tamanho da sub-rede equilibra endereços utilizáveis contra desperdício e crescimento futuro. Uma sub-rede deve residir em uma única Availability Zone, e a AWS reserva vários endereços em cada sub-rede para funções de rede, então sub-redes muito pequenas comportam menos hosts utilizáveis do que a conta CIDR sugere. Pública e privada são propriedades do roteamento, e não do rótulo da sub-rede: uma sub-rede pública roteia para um internet gateway, uma sub-rede privada não. O exame testa repetidamente esse ponto com uma sub-rede que tem um IP público atribuído a instâncias, mas nenhuma rota para um internet gateway. A nomeação deve seguir a verdade do roteamento, porque os operadores confiam nos nomes durante incidentes.

### Sub-redes em camadas através de Availability Zones

Um padrão padrão de três camadas posiciona uma camada pública para balanceadores de carga e NAT gateways, uma camada privada de aplicativo para servidores e uma camada privada de dados para bancos de dados, repetido em pelo menos duas Availability Zones. O balanceador de carga fica em sub-redes públicas para que clientes da internet possam alcançá-lo. Instâncias de aplicativo ficam em sub-redes privadas sem rota direta para a internet, e alcançam a internet de saída pelos NAT gateways colocados em sub-redes públicas. Bancos de dados ficam na camada de dados sem nenhuma rota para a internet, alcançáveis apenas a partir do grupo de segurança da camada de aplicativo. O posicionamento Multi AZ de cada camada dá ao projeto sua tolerância à falha de zona.

As tabelas de rotas são a imposição desse padrão. Cada sub-rede se associa a uma tabela de rotas, a rota local cobre o tráfego dentro da VPC, e rotas adicionais enviam o tráfego destinado à internet para o internet gateway ou para um NAT gateway na mesma zona. Bancos de dados e servidores de aplicativo na mesma zona devem usar o NAT gateway da própria zona, caso contrário uma falha de zona força tráfego entre zonas por um NAT sobrevivente e adiciona latência e acoplamento de falha. Serviços gerenciados decidem parte do posicionamento por você: um grupo de sub-redes de DB do RDS seleciona sub-redes entre zonas, e um balanceador de carga exige pelo menos uma sub-rede por zona que ele atende. A tarefa de projeto é dar a esses construtos gerenciados as sub-redes corretas para escolher.

### Gateways e os caminhos que eles criam

Um internet gateway se anexa à VPC e atende sub-redes públicas, permitindo que instâncias com endereços públicos se comuniquem com a internet nas duas direções. Um NAT gateway atende sub-redes privadas com acesso à internet somente de saída para correção e download de pacotes, traduzindo endereços para que as respostas retornem sem expor a instância de entrada. NAT gateways são recursos zonais com um IP elástico, então alta disponibilidade significa um por zona em uso. Internet gateways somente de saída atendem sub-redes privadas somente IPv6 com conexões de saída. Virtual private gateways e transit gateways anexam caminhos híbridos e entre VPCs, tratados em lições posteriores, enquanto endpoints de VPC oferecem caminhos privados para serviços da AWS sem travessia de gateway.

Falha e custo seguem o projeto de gateway. Um único NAT gateway compartilhado por todas as zonas economiza custo horário e cria um único ponto de falha, além de cobranças de transferência de dados entre zonas. Um único internet gateway é um construto no nível da VPC e não é um ponto de falha de zona da mesma forma. Erros de tabela de rotas são silenciosos: uma rota ausente produz tempos limite sem mensagem de erro, então projetos devem ser verificados com inspeção de tabela de rotas e logs de fluxo em vez de presumidos a partir de nomes. O exame espera que candidatos rastreiem um pacote de uma sub-rede privada pela tabela de rotas até o destino dela e percebam uma rota que aponta para um gateway na zona errada ou para um destino que foi excluído.

## Como funciona na prática

Construa o padrão da VPC zona por zona. O bloco de comandos cria a VPC, uma sub-rede pública e uma privada, a anexação do internet gateway e a associação da tabela de rotas pública.

```bash
aws ec2 create-vpc --cidr-block 10.40.0.0/16 --region us-east-1
aws ec2 create-subnet --vpc-id vpc-0123456789abcdef0 --cidr-block 10.40.1.0/24 --availability-zone us-east-1a --region us-east-1
aws ec2 create-subnet --vpc-id vpc-0123456789abcdef0 --cidr-block 10.40.11.0/24 --availability-zone us-east-1a --region us-east-1
aws ec2 create-internet-gateway --region us-east-1
aws ec2 attach-internet-gateway --vpc-id vpc-0123456789abcdef0 --internet-gateway-id igw-0123456789abcdef0 --region us-east-1
```

Passo 1: reserve um /16 para produção e divida um bloco no estilo /20 por zona, com intervalos de camada dentro dele, deixando intervalos reservados para camadas futuras. Registre o plano onde toda mudança de rede o referencia, porque requisições ad hoc de sub-rede são como as sobreposições nascem.

Passo 2: crie sub-redes públicas, de aplicativo e de dados em duas zonas seguindo o plano dividido. Crie uma tabela de rotas por camada por zona. As tabelas públicas roteiam 0.0.0.0/0 para o internet gateway. As tabelas privadas roteiam 0.0.0.0/0 para o NAT gateway da própria zona. A camada de dados não tem rota padrão.

Passo 3: coloque NAT gateways na sub-rede pública de cada zona, coloque o balanceador de carga através das sub-redes públicas, instâncias de aplicativo através das sub-redes de aplicativo e o grupo de sub-redes do banco de dados através das sub-redes de dados. Remova qualquer caminho direto para a internet das camadas de aplicativo e de dados.

Passo 4: verifique rastreando. A partir de uma instância de aplicativo, confirme que a internet de saída funciona pelo NAT da zona dela, que a iniciação de entrada falha, e que o banco de dados é alcançável na porta dele apenas a partir do grupo de segurança do aplicativo. Ative os VPC Flow Logs durante a verificação para que a evidência seja um registro, e não uma memória.

### Comparação

| Tipo de sub-rede | Rota padrão | Ocupantes típicos |
| --- | --- | --- |
| Pública | 0.0.0.0/0 para o internet gateway | Balanceadores de carga, NAT gateways, bastion hosts |
| Privada de aplicativo | 0.0.0.0/0 para o NAT gateway na mesma zona | Servidores de aplicativo e trabalhadores |
| Privada de dados | Nenhuma rota padrão | Bancos de dados, caches e armazenamentos de dados |
| Pública só pelo nome | Nenhuma rota para internet gateway | Um erro de projeto: instâncias não têm caminho para a internet |
| Isolada | Nenhuma rota para internet nem NAT | Camadas de dados sensíveis com acesso apenas por endpoint |

### Análise guiada: rastreie a rota e a permissão como controles separados

O incidente combina uma falha de topologia com uma falha de controle de acesso. Um banco de dados na mesma sub-rede que os servidores web não tem uma fronteira clara entre camadas, e uma regra pública de SSH expõe um caminho administrativo, mesmo que a instância devesse ser privada. Refaça primeiro o plano de endereçamento, reserve intervalos sem sobreposição para cada camada e zona de disponibilidade e registre a alocação para que outras equipes não criem uma sobreposição por engano. Atribua tabelas de rotas distintas às sub-redes públicas do balanceador de carga, às sub-redes privadas da aplicação e às sub-redes isoladas de dados. Uma camada privada de aplicação pode usar um gateway NAT na mesma zona para atualizações de saída necessárias sem aceitar novas conexões de entrada da internet; uma sub-rede de dados não precisa de uma rota padrão. Separadamente, use referências a grupos de segurança para que a porta do banco de dados aceite tráfego somente do grupo da aplicação. Rastreie os caminhos esperados de cada camada e verifique os fluxos permitidos e negados. Uma rota pode tornar um destino acessível, mas não substitui uma regra de grupo de segurança; da mesma forma, um grupo de segurança restritivo não cria uma rota ausente. Registre os dois controles e as evidências deles no registro da alteração.

:::predict A primeira VPC tem uma sub-rede em uma zona de disponibilidade, o banco de dados compartilha essa sub-rede com os servidores web e o SSH está aberto para 0.0.0.0/0; o que o novo projeto deve estabelecer?
Planeje intervalos sem sobreposição para as camadas em pelo menos duas zonas de disponibilidade, coloque o balanceador de carga em sub-redes públicas, as aplicações em sub-redes privadas e os dados em sub-redes isoladas. Restrinja a entrada no banco de dados ao grupo de segurança da aplicação e remova o SSH público; verifique separadamente as rotas e o comportamento dos grupos de segurança.
:::

```oca-lab
{
  "id": "sap-c03-tiered-vpc-route-review",
  "type": "branch",
  "title": "Reestruture as camadas da VPC de produção e verifique seus caminhos",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Uma VPC de produção tem uma sub-rede, o banco de dados fica ao lado dos servidores web e o SSH está aberto para todos. Qual é o primeiro plano de alteração?",
      "choices": [
        {
          "label": "Mova o banco de dados para uma nova sub-rede na mesma zona e deixe implícito o plano de endereçamento existente.",
          "verdict": "avoid",
          "outcome": "O banco de dados ganha algum isolamento, mas o arranjo de uma única zona e os intervalos não documentados continuam sem solução.",
          "explain": "Uma migração parcial de sub-rede não atende à resiliência entre várias zonas solicitada nem evita sobreposições futuras. Registre a alocação de endereços e o plano das camadas antes da implantação."
        },
        {
          "label": "Alocar intervalos sem sobreposição para as camadas pública, de aplicação e de dados em várias zonas de disponibilidade e, em seguida, associar tabelas de rotas a cada camada.",
          "verdict": "best",
          "outcome": "A alteração começa com um layout resiliente e explícito e dá a cada camada uma política de rotas que pode ser revisada.",
          "explain": "O planejamento de endereços e a separação das camadas estabelecem a topologia antes da migração de rotas e cargas de trabalho. Zonas separadas tratam a falha de uma única zona no projeto atual.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Depois que o layout em camadas estiver pronto, a aplicação precisa acessar o banco de dados, enquanto novas conexões iniciadas pela internet devem falhar. Que evidências devem encerrar a alteração?",
      "choices": [
        {
          "label": "Confirme que o banco de dados não tem um endereço IP público e declare que está isolado sem verificar rotas ou grupos de segurança.",
          "verdict": "avoid",
          "outcome": "A ausência de um endereço público, por si só, não comprova que fontes não previstas na VPC não conseguem acessar o banco de dados.",
          "explain": "O chamado exige a verificação de um caminho exclusivo da aplicação. Inspecione as tabelas de rotas e as regras de entrada do grupo de segurança do banco de dados, depois teste os fluxos permitidos e negados."
        },
        {
          "label": "Rastreie as tabelas de rotas e teste a entrada no banco de dados a partir do grupo de segurança da aplicação, depois confirme que novas conexões públicas e o acesso direto ao banco são negados.",
          "verdict": "best",
          "outcome": "A revisão demonstra o caminho previsto e os limites que precisam permanecer fechados.",
          "explain": "As tabelas de rotas determinam os caminhos, enquanto os grupos de segurança controlam o tráfego permitido. Teste cada um separadamente para não confundir uma rota acessível com autorização."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Nomear uma sub-rede pública porque as instâncias recebem IPs públicos, enquanto a tabela de rotas dela não tem rota para internet gateway.
- Compartilhar um único NAT gateway entre zonas, o que adiciona um ponto de falha e custo de transferência entre zonas.
- Escolher intervalos de sub-rede minúsculos sem espaço de crescimento, forçando renumeração quando as camadas expandem.
- Colocar o banco de dados na sub-rede de aplicativo porque o acesso direto parece conveniente.
- Dividir CIDRs que se sobrepõem aos intervalos no local, o que bloqueia o roteamento híbrido depois.
:::

:::exam-lens Foco do exame
- Planeje o espaço CIDR por zona e por camada antes de criar sub-redes, com espaço de crescimento e sem sobreposições.
- Defina pública e privada pelo roteamento, e repita as camadas em pelo menos duas Availability Zones.
- Dê a cada sub-rede privada um NAT gateway na própria zona para o acesso de saída.
- Mantenha camadas de dados sem rotas para a internet e alcançáveis apenas a partir da camada de aplicativo.
- Verifique projetos rastreando rotas e lendo logs de fluxo, e não confiando em nomes de sub-rede.
:::

## Resumo

- Uma sub-rede só é pública quando a tabela de rotas dela alcança um internet gateway.
- A divisão repetível de CIDR por zona evita falhas de crescimento e sobreposição.
- NAT gateways são zonais, então camadas privadas precisam de um por zona usada.
- Camadas de dados pertencem a rotas sem nenhum caminho para a internet.
- Tabelas de rotas, e não nomes, decidem para onde o tráfego realmente vai.
