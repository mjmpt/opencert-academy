---
id: awsscs-l-022
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-infra-3.3
lang: pt-br
title: Segmente o tráfego da VPC por limite de confiança
summary: Escolha limites de sub-rede, grupo de segurança, ACL de rede e firewall que correspondam aos fluxos da aplicação e, em seguida, verifique
  os caminhos resultantes.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain3.html
  title: SCS-C03 Infrastructure Security task 3.3
  checked: '2026-12-13'
  expect:
  - Design and troubleshoot network security controls
  - Design network segmentation based on security requirements
- url: https://docs.aws.amazon.com/vpc/latest/userguide/what-is-amazon-vpc.html
  title: What is Amazon VPC?
  checked: '2026-12-13'
  expect:
  - A subnet is a range of IP addresses in your VPC
  - Use route tables to determine where network traffic
- url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-security-groups.html
  title: Security groups
  checked: '2026-12-13'
  expect:
  - A security group controls the traffic that is allowed to reach and leave the resources
  - Security groups are stateful
- url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-network-acls.html
  title: Network ACLs
  checked: '2026-12-13'
  expect:
  - allows or denies specific inbound or outbound traffic at the subnet level
  - NACLs are stateless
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
Uma empresa regional de análise de dados de saúde está migrando um serviço de relatórios para a AWS. Sua API pública, os processos de trabalho da aplicação e o banco de dados compartilham atualmente uma sub-rede, e uma auditoria encontrou regras administrativas temporárias que nunca foram removidas. A solicitação de mudança pede limites que restrinjam a movimentação lateral e preservem o fluxo documentado de API para processo de trabalho e banco de dados.
:::

## O que você precisa saber

### Segmente com base na confiança e nos fluxos necessários

O Amazon VPC fornece uma rede logicamente isolada cujos intervalos de endereços, sub-redes, gateways e rotas você define. Uma sub-rede é um intervalo de endereços em uma Zona de Disponibilidade. Os limites das sub-redes ajudam a organizar a localização e o roteamento, mas uma sub-rede, por si só, não concede nem nega acesso. As tabelas de rotas determinam para onde os pacotes são direcionados. Os grupos de segurança e as ACLs de rede decidem se o tráfego é permitido em diferentes escopos. Use esses controles em conjunto, em vez de tratar uma sub-rede privada como uma política de acesso.

Comece com um inventário de fluxos. Para cada camada, registre quem a acessa, seus destinos, protocolo, porta, direção e justificativa comercial. Neste exemplo, os clientes acessam a API por HTTPS. A API chama os processos de trabalho em uma porta da aplicação documentada. Os processos de trabalho acessam o banco de dados pela porta de escuta. Os operadores usam um caminho administrativo aprovado. O banco de dados não deve aceitar tráfego de clientes só porque a API é pública. Identificar os fluxos reais revela conexões desnecessárias antes da criação das regras.

Coloque as camadas em sub-redes de acordo com as necessidades de exposição e roteamento. Balanceadores de carga voltados ao público podem precisar de rotas para um gateway da internet. Em geral, as sub-redes de aplicação e dados não precisam de rotas de entrada direta da internet. Uma sub-rede privada ainda pode ter caminhos de saída por meio de um dispositivo NAT, endpoint ou outra conexão de rede, portanto, inspecione sua tabela de rotas. “Privada” descreve características de roteamento e endereçamento, não garante que todos os caminhos sejam seguros.

### Aplique controles no escopo adequado

Os grupos de segurança são associados a recursos compatíveis ou interfaces de rede. Eles contêm regras de permissão e são stateful. Quando uma conexão permitida é estabelecida, o tráfego de resposta é permitido automaticamente. Isso é adequado para relações entre cargas de trabalho, como permitir que a camada da API se conecte a uma porta de processo de trabalho ou que a camada de processos de trabalho se conecte a uma porta do banco de dados. Use referências ao grupo de segurança de quem inicia a conexão quando a relação pretendida for entre camadas, em vez de inserir endereços de instâncias que podem mudar.

As ACLs de rede se aplicam aos limites das sub-redes. Suas listas de regras de entrada e saída podem permitir ou negar tráfego. As regras são avaliadas em ordem crescente de número, e a primeira correspondência determina o resultado. Elas são stateless, portanto, ambas as direções de um fluxo precisam de regras adequadas. As ACLs podem oferecer uma proteção adicional no nível da sub-rede, como negar explicitamente um CIDR proibido, mas exigem cuidado com o tráfego de retorno e as portas efêmeras. Uma ACL restritiva que se esquece do tráfego de resposta pode interromper fluxos de aplicação que, de outra forma, estariam corretos.

O AWS Network Firewall oferece proteções de rede gerenciadas para caminhos de tráfego da VPC quando é necessária inspeção centralizada ou uma política no nível da rede. Sua implantação e seu roteamento precisam ser projetados para que o tráfego passe pelo firewall. A simples implantação de um endpoint de inspeção não força os pacotes a passar por ele. Grupos de segurança, ACLs de sub-rede, rotas e políticas de firewall resolvem problemas relacionados, mas distintos. Escolha a combinação mais simples que aplique o limite documentado e possa ser operada de forma confiável.

### Separe os controles norte-sul e leste-oeste

O tráfego norte-sul atravessa um limite de rede, por exemplo, entre a internet e uma VPC ou entre um data center e a AWS. O tráfego leste-oeste circula entre cargas de trabalho internas, sub-redes ou VPCs. Um ponto de entrada público e camadas de aplicação privadas precisam de políticas diferentes. Da mesma forma, uma VPC compartilhada não significa que todas as cargas de trabalho devam se comunicar livremente entre si.

Crie zonas de confiança explícitas. A camada de borda aceita o tráfego necessário dos clientes. A camada de aplicação aceita chamadas de identidades de borda ou de serviço aprovadas. A camada de dados aceita conexões somente de identidades de aplicação designadas. O acesso de gerenciamento segue seu próprio caminho aprovado, em vez de uma regra ampla de SSH ou RDP vinda da internet. Essa estrutura limita o raio de impacto quando um componente é comprometido e facilita a revisão, pois cada regra comunica uma relação pretendida.

### Trate o roteamento e a filtragem como um caminho

Para solucionar problemas, rastreie os caminhos de ida e de volta. Primeiro, confirme que os intervalos de endereços não se sobrepõem entre redes conectadas. Depois, inspecione as tabelas de rotas, os gateways, as conexões de emparelhamento ou de trânsito e as rotas dos dispositivos de rede. Em seguida, avalie as regras das ACLs de rede em ambas as direções. Por fim, inspecione as regras dos grupos de segurança nas interfaces de origem e destino. Um pacote precisa de uma rota válida e deve passar por cada controle aplicável. Uma regra correta em uma camada não compensa uma rota ausente ou uma negação em outra camada.

| Controle | Escopo e comportamento | Uso adequado | Pergunta para revisão |
|---|---|---|---|
| Tabela de rotas | Direciona o tráfego de uma sub-rede ou gateway | Escolher o caminho de rede | Este destino tem uma rota que passa pelo limite pretendido? |
| Grupo de segurança | No nível do recurso ou da interface, com regras de permissão stateful | Relações entre cargas de trabalho | Qual carga de trabalho de origem pode iniciar esta conexão? |
| ACL de rede | No nível da sub-rede, com regras ordenadas de permissão ou negação stateless | Proteção adicional da sub-rede | As regras de ida e de volta estão presentes, e uma regra anterior corresponde ao tráfego? |
| Network Firewall | Inspeção roteada e política de rede | Inspeção centralizada de caminhos selecionados | As rotas direcionam os fluxos pretendidos pelo firewall? |

## Como funciona na prática

Suponha que o serviço tenha um Application Load Balancer voltado à internet em sub-redes de borda, instâncias da API em sub-redes de aplicação e um banco de dados em sub-redes de dados. O proprietário documenta HTTPS dos clientes para o balanceador de carga, TCP 8443 do balanceador de carga para a API e TCP 5432 da API para o banco de dados. Esses valores de porta pertencem a este exemplo, não são padrões da AWS. A equipe de segurança rejeita uma regra proposta para o banco de dados que permitiria todo o CIDR da VPC, pois ela também autorizaria sistemas sem relação com o serviço.

O operador cria grupos de segurança separados para as funções de borda, API e banco de dados. A regra do banco de dados identifica o grupo de segurança da API como origem. A regra da API permite a porta de escuta a partir do grupo de segurança de borda. A borda permite a porta de escuta pública necessária ao serviço. As regras de saída são revisadas com base nas dependências reais, em vez de serem consideradas irrestritas sem análise. As tabelas de rotas das sub-redes de aplicação e de dados são verificadas para confirmar que não há um caminho direto não intencional para a internet.

Para uma ACL de rede usada como limite adicional, a equipe registra as direções de solicitação e resposta. Ela atribui números às regras deixando espaço para inserir regras posteriormente. Uma regra ampla de permissão com número anterior a uma negação específica tornaria ineficaz a negação posterior para o tráfego correspondente. A revisão testa a lista ordenada, os intervalos de origem e destino, o protocolo e o caminho de resposta. Se essas regras se tornarem complexas demais, a equipe deverá usar grupos no nível da carga de trabalho para a relação e reconsiderar se a ACL oferece proteção significativa.

A implantação é feita em etapas. Primeiro, a equipe registra as rotas e regras atuais. Ela implanta os novos grupos por camada e valida as verificações de integridade esperadas e os fluxos da aplicação em um ambiente de teste. Em seguida, verifica casos negativos, incluindo uma tentativa direta de uma sub-rede geral de clientes para o banco de dados. Durante a mudança em produção, os operadores monitoram a integridade da aplicação e as evidências de fluxo.

Se a API não conseguir se conectar após a mudança, o operador rastreia uma tupla de cinco elementos: endereço de origem, porta de origem, endereço de destino, porta de destino e protocolo. A tabela de rotas confirma o próximo salto. A ACL é verificada nas duas direções e na ordem das regras. As referências aos grupos de segurança e as associações reais às interfaces de rede são verificadas. Os VPC Flow Logs podem ajudar a determinar se o tráfego foi aceito ou rejeitado nos pontos de observação compatíveis, mas não substituem a verificação da intenção das rotas nem da integridade da aplicação.

:::predict Verificação de evidências: A camada da aplicação precisa acessar o banco de dados por uma porta, mas a sub-rede também hospeda cargas de trabalho sem relação com ela. Qual limite a equipe deve restringir primeiro?
Coloque o banco de dados e as cargas de trabalho da aplicação em limites que reflitam o nível de confiança e os fluxos necessários. Permita que o grupo de segurança da aplicação alcance o grupo de segurança do banco de dados pela porta necessária. Em seguida, revise as rotas da sub-rede e as regras da ACL de rede para identificar caminhos indesejados. Mantenha a regra restrita e valide o tráfego esperado e o negado.
:::

```oca-lab
{
  "id": "awsscs-022-subnet-boundary",
  "type": "branch",
  "title": "Revisar um limite de sub-rede",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Uma sub-rede de serviço tem uma rota para uma sub-rede de banco de dados, e a aplicação precisa de TCP 5432. Qual alteração limita melhor o caminho da carga de trabalho?",
      "choices": [
        {
          "label": "Permitir que o grupo de segurança da aplicação alcance o grupo de segurança do banco de dados por TCP 5432.",
          "verdict": "best",
          "outcome": "O fluxo necessário da aplicação continua disponível com uma regra restrita para a carga de trabalho.",
          "explain": "A regra especifica a origem, o destino e a porta pretendidos.",
          "next": "second"
        },
        {
          "label": "Permitir que todos os serviços da sub-rede usem todas as portas do banco de dados.",
          "verdict": "avoid",
          "outcome": "Cargas de trabalho sem relação com o banco de dados passam a ter acesso desnecessário.",
          "explain": "Somente a conexão da aplicação por TCP 5432 é necessária. Permitir todas as portas e origens excede essa necessidade."
        }
      ]
    },
    "second": {
      "prompt": "O Flow Logs mostra a conexão esperada, mas uma segunda sub-rede sem relação com a aplicação também consegue alcançar o banco de dados. O que a revisão deve fazer?",
      "choices": [
        {
          "label": "Encerrar a revisão porque a conexão esperada aparece nos registros.",
          "verdict": "avoid",
          "outcome": "A sub-rede sem relação com a aplicação continua com acesso ao banco de dados.",
          "explain": "O fluxo esperado confirma um caminho funcional. Isso não descarta outros caminhos permitidos pela configuração de rede."
        },
        {
          "label": "Inspecionar as rotas da sub-rede e o escopo da ACL de rede, remover o caminho desnecessário e verificar novamente os fluxos necessários.",
          "verdict": "best",
          "outcome": "O banco de dados continua acessível à aplicação, enquanto o caminho adicional é removido.",
          "explain": "O Flow Logs revela o tráfego observado, enquanto a revisão de rotas e ACLs pode identificar caminhos que continuam possíveis."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- Tratar uma sub-rede como firewall. Uma sub-rede define a localização e o intervalo de endereços. Inspecione separadamente as tabelas de rotas e os controles de filtragem.
- Usar uma origem que abrange toda a VPC para cada camada. Restrinja as regras à carga de trabalho que precisa da conexão, de preferência por meio de relações entre grupos de segurança quando houver suporte.
- Esquecer o tráfego de retorno da ACL. As ACLs são stateless. Modele as direções de solicitação e resposta, incluindo os intervalos de portas relevantes.
- Adicionar um firewall sem alterar as rotas. Confirme que o caminho pretendido passa pela inspeção nas duas direções, quando necessário.
- Presumir que a conectividade comprova o privilégio mínimo. Teste os fluxos necessários e proibidos e, em seguida, revise as regras que os permitiram.
:::

:::exam-lens Foco no exame
- Associe grupos de segurança, ACLs de rede e firewalls de rede ao escopo e comportamento de cada um.
- Separe as decisões de roteamento das decisões de filtragem de pacotes.
- Segmente as cargas de trabalho públicas, de aplicação e de dados com base em limites de confiança documentados.
- Rastreie as duas direções quando houver um controle stateless.
- Identifique se uma regra proposta permite somente a relação pretendida entre cargas de trabalho.
:::

## Resumo

- As sub-redes organizam o espaço de endereços e a localização; as tabelas de rotas determinam os caminhos.
- Os grupos de segurança são controles stateful de permissão no nível do recurso.
- As ACLs de rede são controles stateless no nível da sub-rede, avaliados em ordem crescente de número da regra.
- Os firewalls só inspecionam o tráfego que o roteamento direciona por eles.
- Projete com base nos fluxos necessários e valide também os caminhos proibidos.
