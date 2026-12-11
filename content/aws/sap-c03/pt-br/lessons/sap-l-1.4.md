---
id: sap-l-1.4
exam: sap-c03
lang: pt-br
title: "Projetar a arquitetura de rede da VPC: CIDR, sub-redes e roteamento"
summary: "['Uma sub-rede só é pública quando a tabela de rotas dela alcança um internet gateway.', 'A divisão repetível de CIDR por zona evita falhas de crescimento e sobreposição.', 'NAT gateways são zonais, então camadas privadas precisam de um por zona usada.', 'Camadas de dados pertencem a rotas sem nenhum caminho para a internet.', 'Tabelas de rotas, e não nomes, decidem para onde o tráfego realmente vai.']"
---

## Cenário

Uma empresa lança sua primeira VPC de produção com uma sub-rede grande em uma única Availability Zone. Um banco de dados fica na mesma sub-rede dos servidores web, um administrador abre SSH para o mundo para alcançar uma instância, e uma execução de postagem com falha depois mostra que o banco de dados nunca foi alcançável a partir da camada seguinte. Você precisa de um projeto de VPC com espaço de endereços planejado, sub-redes separadas por camada e zona, e roteamento que expresse os caminhos de tráfego pretendidos.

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

A tabela é o atalho de decisão desta lição. Releia o cenário confrontando-o com ela e nomeie a linha que corresponde à restrição declarada no chamado, e não a linha que parece mais familiar.

## Armadilhas comuns

- Nomear uma sub-rede pública porque as instâncias recebem IPs públicos, enquanto a tabela de rotas dela não tem rota para internet gateway.
- Compartilhar um único NAT gateway entre zonas, o que adiciona um ponto de falha e custo de transferência entre zonas.
- Escolher intervalos de sub-rede minúsculos sem espaço de crescimento, forçando renumeração quando as camadas expandem.
- Colocar o banco de dados na sub-rede de aplicativo porque o acesso direto parece conveniente.
- Dividir CIDRs que se sobrepõem aos intervalos no local, o que bloqueia o roteamento híbrido depois.

## Foco do exame

- Planeje o espaço CIDR por zona e por camada antes de criar sub-redes, com espaço de crescimento e sem sobreposições.
- Defina pública e privada pelo roteamento, e repita as camadas em pelo menos duas Availability Zones.
- Dê a cada sub-rede privada um NAT gateway na própria zona para o acesso de saída.
- Mantenha camadas de dados sem rotas para a internet e alcançáveis apenas a partir da camada de aplicativo.
- Verifique projetos rastreando rotas e lendo logs de fluxo, e não confiando em nomes de sub-rede.

## Resumo

- Uma sub-rede só é pública quando a tabela de rotas dela alcança um internet gateway.
- A divisão repetível de CIDR por zona evita falhas de crescimento e sobreposição.
- NAT gateways são zonais, então camadas privadas precisam de um por zona usada.
- Camadas de dados pertencem a rotas sem nenhum caminho para a internet.
- Tabelas de rotas, e não nomes, decidem para onde o tráfego realmente vai.
