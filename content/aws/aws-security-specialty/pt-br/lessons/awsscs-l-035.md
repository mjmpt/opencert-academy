---
id: awsscs-l-035
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-governance-6.1
lang: pt-br
title: Crie limites entre contas com base nas responsabilidades de segurança
summary: Organize as contas e os serviços delegados da AWS para que as equipes possam operar de forma independente sob governança centralizada.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_getting-started_concepts.html
  title: Terminology and concepts for AWS Organizations (AWS)
  checked: '2026-12-13'
  expect:
  - collection of AWS accounts
  - management account
  - organizational units
- url: https://docs.aws.amazon.com/controltower/latest/userguide/what-is-control-tower.html
  title: What Is AWS Control Tower? (AWS)
  checked: '2026-12-13'
  expect:
  - multi-account environment
  - Account Factory
  - centralized governance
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
Um provedor regional de saúde cresceu de uma conta da AWS para doze. As equipes de aplicação compartilham recursos de produção com experimentos, o departamento financeiro não consegue atribuir os custos com clareza e a equipe de segurança não tem um local isolado para executar ferramentas em toda a organização. O líder de nuvem precisa definir limites entre contas que permitam às equipes fazer implantações, enquanto a equipe central mantém o acesso de governança e auditoria.
:::

## O que você precisa saber

### Por que as contas são limites de segurança

Uma conta da AWS é um contêiner para recursos da AWS e um limite administrativo e de faturamento. Separar cargas de trabalho em contas limita o alcance de muitos erros de configuração e torna mais claros a alocação de custos e a propriedade. Uma conta não é uma identidade do IAM. Uma conta membro pode conter vários usuários e funções, enquanto uma organização gerencia centralmente como as contas são agrupadas e governadas.

O AWS Organizations coloca as contas em uma hierarquia. A organização tem uma conta de gerenciamento e pode ter contas membro e unidades organizacionais (OUs). As OUs agrupam contas para aplicação de políticas. Uma OU de segurança pode conter contas que executam ferramentas de segurança centralizadas. As OUs de cargas de trabalho podem representar produção, desenvolvimento ou unidades de negócio. OUs aninhadas herdam as políticas aplicáveis de suas OUs ancestrais, portanto uma alteração em uma OU pai pode afetar todas as contas descendentes.

Use a conta de gerenciamento para administrar a organização, faturamento e tarefas que exigem a propriedade da organização. Mantenha as cargas de trabalho de aplicações fora dela. Ela tem controle definitivo sobre a organização, e as ferramentas que abrangem toda a organização geralmente devem ter uma conta de segurança separada ou um administrador delegado. A delegação permite que um serviço compatível opere a partir de uma conta membro sem torná-la a conta de gerenciamento.

### Escolha de um modelo de governança

O AWS Organizations fornece a hierarquia básica, o gerenciamento consolidado e os pontos de anexação de políticas. O modo com todos os recursos oferece suporte a políticas da organização e à integração com outros serviços da AWS. Somente o faturamento consolidado não fornece esses recursos administrativos. Confirme se a organização tem o conjunto de recursos necessário antes de projetar controles com base em políticas de controle de serviço ou integrações de serviços confiáveis.

O AWS Control Tower adiciona uma camada de orquestração da landing zone. Ele coordena serviços como Organizations, Service Catalog e IAM Identity Center para estabelecer um ambiente governado com várias contas. O Account Factory oferece um modelo de conta configurável para provisionamento consistente de contas. Os controles podem ser preventivos, detectivos ou proativos, e o painel ajuda os administradores centrais a revisar contas e recursos em desconformidade. O Control Tower não substitui a hierarquia de contas subjacente. Ele fornece fluxos de trabalho e controles sobre ela.

Um administrador delegado é uma conta membro autorizada a gerenciar um serviço específico compatível em nome da organização. Escolha uma conta de segurança dedicada para serviços de segurança quando o serviço oferecer suporte a esse padrão. Mantenha o escopo da delegação restrito, documente qual equipe é responsável pela integração e preserve o acesso para resposta a incidentes. A delegação reduz a dependência rotineira da conta de gerenciamento, mas não elimina a necessidade de protegê-la.

### Camadas de políticas e seus limites

As políticas de controle de serviço (SCPs) definem as permissões máximas disponíveis para usuários e funções do IAM em contas membro. Elas não concedem permissões. Um usuário ainda precisa de uma política baseada em identidade ou em recurso que permita a ação solicitada. O resultado efetivo é restringido tanto pelas permissões concedidas à conta quanto pelas proteções aplicáveis da organização.

As SCPs se aplicam às contas membro, incluindo seus usuários raiz, mas não afetam as identidades da conta de gerenciamento. Essa exceção é um motivo para proteger cuidadosamente a conta de gerenciamento, não para colocar cargas de trabalho nela. Uma SCP anexada à raiz da organização se aplica às contas membro em toda a hierarquia. Políticas mais específicas podem ser anexadas a OUs ou contas. Teste restrições amplas antes de aplicá-las à produção.

A hierarquia de contas deve seguir limites estáveis de segurança e operação. Evite criar uma nova OU para cada projeto temporário se um número menor de perfis de política for suficiente. Por outro lado, não coloque contas com controles substancialmente diferentes na mesma OU apenas para simplificar a árvore. Associe cada OU a uma finalidade de política clara, como cargas de trabalho de produção, cargas de trabalho de sandbox ou ferramentas de segurança.

### Comparação de padrões de contas

| Padrão | Uso apropriado | Consideração de governança |
|---|---|---|
| Conta de gerenciamento | Propriedade e administração da organização | Mantenha cargas de trabalho e usuários comuns fora dela; proteja as credenciais de alto impacto |
| Conta membro de segurança | Serviços centrais de segurança e investigações | Delegue a administração apenas dos serviços compatíveis; preserve os registros de auditoria |
| OU de produção | Contas com controles de produção compartilhados | Teste os controles herdados em relação aos fluxos de implantação e recuperação |
| OU de sandbox | Experimentação de menor risco | Mantenha limites explícitos; não presuma que os dados de sandbox sejam inofensivos |
| Conta de carga de trabalho separada | Limite forte de custo, acesso ou raio de impacto | Defina o registro em log e o acesso de referência antes de integrar cargas de trabalho |

## Como funciona na prática

O provedor cria uma conta de segurança para sua equipe central de detecção, contas de produção separadas para os serviços de atendimento a pacientes e uma OU de sandbox para experimentos. Antes de mover contas, a equipe faz o inventário dos serviços necessários, das funções vinculadas a serviços, da propriedade do faturamento, dos destinos dos logs e do acesso entre contas. A equipe escolhe nomes de OUs que expressem a finalidade dos controles, e não apenas a estrutura de relatórios.

Um mapa de contas que pode ser revisado poderia ser assim:

```text
Raiz da organização
├── OU de segurança
│   └── Conta de ferramentas de segurança
├── OU de produção
│   ├── Conta do portal do paciente
│   └── Conta de sinistros
└── OU não produtiva
    ├── Conta de desenvolvimento
    └── Conta de sandbox
```

Primeiro, crie ou confirme a organização com todos os recursos habilitados. Em seguida, estabeleça as OUs de segurança e de cargas de trabalho. Em um ambiente do Control Tower, provisione novas contas por meio do Account Factory para que recebam a linha de base de conta configurada e sejam incluídas na governança. A AWS recomenda que organizações gerenciadas pelo Control Tower usem o Account Factory ou suas APIs para novas contas. Uma conta criada diretamente pelo Organizations pode não ser incluída automaticamente.

Antes de aplicar uma SCP a uma OU, reúna as ações de API usadas por implantações e operações. Use uma conta de teste ou uma OU piloto pequena para verificar se a política bloqueia fluxos de trabalho necessários. Mantenha as permissões distintas: a SCP limita as ações, enquanto as políticas do IAM concedem as permissões específicas necessárias para o trabalho de cada função. Uma função de implantação pode receber permissões para atualizar uma aplicação, enquanto a política da OU impede a desativação de um serviço exigido pela organização. Verifique os dois lados dessa decisão.

Um serviço de segurança centralizado pode precisar de visibilidade em toda a organização. Habilite o acesso confiável usando o procedimento de configuração documentado pelo próprio serviço, quando disponível. Esse fluxo pode inicializar os recursos e as funções necessários. Em seguida, designe a conta de segurança como administrador delegado, se o serviço oferecer suporte. Registre o principal de serviço, a equipe responsável, a trilha de auditoria e o procedimento de remoção. Evite desabilitar o acesso confiável usando apenas o Organizations quando o serviço integrado fornecer seu próprio fluxo de limpeza.

Para uma conta membro existente, defina a OU de destino e inspecione as políticas que ela herdará antes de movê-la. Em seguida, mova primeiro uma conta de baixo risco, verifique os caminhos de entrada, registro em log, implantação e resposta a incidentes, e prossiga em pequenos grupos. Mantenha um inventário de contas com responsável, finalidade, classificação dos dados, ambiente, OU, serviços delegados e contato para recuperação. Esse inventário torna mais seguras as reestruturações futuras e dá suporte às investigações.

Ao concluir, faça testes na própria conta. Confirme que a equipe central pode assumir as funções aprovadas, que os responsáveis pelas cargas de trabalho podem concluir as tarefas esperadas e que os logs chegam ao destino central. Verifique os eventos do CloudTrail para criação de contas e alterações organizacionais. Uma movimentação de conta bem-sucedida comprova que a hierarquia mudou, mas não comprova que todas as integrações ou procedimentos operacionais continuam funcionando.

:::predict O provedor precisa de ferramentas de segurança isoladas e de atribuição de custos em doze contas. Onde o líder de nuvem deve colocar as operações de segurança compartilhadas?
Use uma conta membro dedicada à segurança para as ferramentas compartilhadas compatíveis. Gerencie a governança da organização e o acesso de auditoria por meio de funções explícitas.
:::

:::warning Armadilhas comuns
- Colocar ferramentas de segurança compartilhadas na conta de gerenciamento aumenta o impacto de erros rotineiros. Use uma conta membro dedicada quando houver suporte.
- Tratar uma SCP como uma política de permissão leva à falta de permissões. Anexe também as concessões necessárias do IAM.
- É incorreto presumir que as SCPs restringem usuários da conta de gerenciamento. Proteja essa conta com controles de identidade e operacionais separados.
- Criar contas diretamente no Organizations sob o Control Tower pode deixá-las fora da inclusão no Control Tower. Use o Account Factory ou sua API para provisionamento governado.
- Aplicar uma negação no nível da raiz sem um piloto pode interromper serviços necessários em toda a organização. Teste em uma OU piloto e inspecione primeiro o uso dos serviços.
- Criar OUs apenas com base nos departamentos pode misturar controles de produção e desenvolvimento. Organize-as conforme as necessidades de política e operação, e use tags para detalhes de relatórios.
:::

:::exam-lens Foco no exame
- Selecione uma estrutura com várias contas que separe gerenciamento, ferramentas de segurança e cargas de trabalho.
- Diferencie a hierarquia de contas do Organizations da orquestração da landing zone do Control Tower.
- Reconheça a diferença entre o teto de permissões de uma SCP e uma concessão de permissões do IAM.
- Considere a herança das OUs ao planejar onde uma política será aplicada.
- Provisione contas pelo fluxo de governança usado pela organização.
:::

## Resumo

- As contas criam limites úteis de administração, faturamento e isolamento.
- As OUs agrupam contas para que políticas compartilhadas sigam uma hierarquia previsível.
- A conta de gerenciamento é proprietária da organização e exige proteção reforçada.
- Uma conta membro de segurança pode hospedar a administração delegada de serviços.
- O Control Tower adiciona fluxos de trabalho de landing zone, provisionamento de contas, controles e supervisão.
- As SCPs restringem as permissões de contas membro, mas nunca concedem acesso por conta própria.
- Faça um piloto das alterações na organização e verifique os serviços de segurança e as operações das cargas de trabalho.
