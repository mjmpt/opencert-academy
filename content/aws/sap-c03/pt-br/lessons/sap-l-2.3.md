---
id: sap-l-2.3
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-2.3
lang: pt-br
title: Governança multi-conta com AWS Organizations e landing zones do Control Tower
summary: O AWS Organizations agrupa contas sob OUs governadas por SCPs. O Control Tower automatiza barreiras e linhas de base de landing zone.
  Controles preventivos negam, controles detectivos relatam deriva. A criação de contas deve aplicar logging, identidade e tags automaticamente.
  A conta de gerenciamento é a conta mais sensível da organização.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/organizations/latest/userguide/what-is-aws-organizations.html
  title: AWS Organizations (AWS)
  checked: 2026-12-10
  expect:
  - aws organizations
- url: https://docs.aws.amazon.com/controltower/latest/userguide/welcome.html
  title: AWS Control Tower (AWS)
  checked: 2026-12-10
  expect:
  - control tower
- url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_scps.html
  title: Service control policies (AWS Organizations)
  checked: 2026-12-10
  expect:
  - service control polic
- url: https://docs.aws.amazon.com/ram/latest/userguide/what-is.html
  title: AWS Resource Access Manager (AWS)
  checked: 2026-12-10
  expect:
  - resource access manager
  - ram
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html
  title: Policy evaluation logic (AWS IAM)
  checked: 2026-12-10
  expect:
  - policy evaluation logic
  - explicit deny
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
Um grupo expande de uma conta para 40 contas criadas por equipes diferentes ao longo de dois anos. Ninguém consegue dizer quais contas guardam dados de produção, o logging difere por conta, e três equipes inventaram cada uma as próprias regras de tags e nomenclatura. A liderança quer uma landing zone com barreiras centrais, administração delegada, e um jeito repetível de criar contas que já nasçam em conformidade. Você precisa de um projeto de organização construído em torno de unidades organizacionais e controles preventivos.
:::

## O que você precisa saber

### Estrutura da organização e unidades organizacionais

O AWS Organizations agrupa várias contas da AWS sob uma conta de gerenciamento, com unidades organizacionais, ou OUs, aninhadas abaixo da raiz da organização. Políticas de controle de serviço se anexam nos níveis de raiz, OU ou conta e afetam todo principal no escopo. Recursos compartilhados são concedidos entre contas com o AWS Resource Access Manager, como transit gateways, regras de resolvedor do Route 53 e configurações de licença. Administradores delegados permitem que uma conta membro administre um serviço específico para a organização, como o IAM Identity Center ou trilhas organizacionais do CloudTrail, sem entregar a conta de gerenciamento. A própria conta de gerenciamento não guarda cargas de trabalho, porque o usuário root dela contorna a maioria das restrições de SCP e o comprometimento dela é em toda a organização.

As OUs devem espelhar a intenção de governança em vez do organograma sozinho. Um formato comum separa contas de segurança e de arquivo de logs, uma conta de rede, serviços compartilhados, OUs de carga de produção por unidade de negócio, e uma OU sandbox com controles mais frouxos, mas ainda limitados. SCPs se anexam alto na árvore para negações em toda a organização e mais abaixo para restrições de ambiente, como limites de região no sandbox. A criação da conta por si só não concede nada útil até que conjuntos de permissões do Identity Center, logging e barreiras entrem nela, razão pela qual a provisão de contas deve ser um pipeline automatizado, com verificações de linha de base, em vez de um exercício manual no console repetido por cada equipe.

O projeto da organização também tem modos de falha que só aparecem em escala. Uma árvore de OUs construída em torno do organograma atual da equipe se torna uma camisa-de-força de políticas quando as equipes se reorganizam, porque as SCPs se anexam às OUs e uma reorganização exige então mover contas entre OUs com sequenciamento cuidadoso para evitar uma janela com controles errados. Projetar OUs em torno de classes de governança como produção, não produção, ferramentas de segurança e sandbox sobrevive a mudanças de equipe porque as classes persistem. Escolhas de administrador delegado precisam do mesmo cuidado: delegar um serviço a uma conta de carga que depois é descomissionada deixa a administração isolada até que a delegação seja movida, então as ferramentas de segurança pertencem a contas membro duráveis, com donos. Fechamento de contas e restrições de saída, políticas de tags e o ciclo de vida de conjuntos de permissões, todos se beneficiam de ser tratados como infraestrutura versionada no código da landing zone em vez de configurações de console. Por fim, a conta de gerenciamento exige disciplina de sucessão, porque o usuário root dela contorna a maioria das barreiras e as credenciais dela são o ponto único de comprometimento catastrófico para a organização, razão pela qual MFA de hardware, armazenamento em cofre e custódios nomeados são requisitos de landing zone, e não boas intenções.

### Barreiras da landing zone do Control Tower

O AWS Control Tower constrói e governa uma landing zone a partir de um projeto de organização. Ele provisiona as contas de gerenciamento e membro para arquivo de logs e auditoria, aplica barreiras preventivas como SCPs e barreiras detectivas como regras do AWS Config, e cria uma linha de base padrão de conta quando as contas são inscritas. As barreiras são classificadas por comportamento, como controles obrigatórios (must do) e recomendados (should do), e barreiras obrigatórias como exigir o CloudTrail, negar o uso do root e impor a criptografia acompanham toda conta inscrita. Inscrever uma conta existente a coloca sob esses controles e relata a deriva em relação à linha de base.

O Control Tower não substitui o julgamento de projeto. Quais estrutura de OU, quais restrições de região, quais regras detectivas além dos padrões e qual processo de exceção permanecem decisões de arquitetura. Personalizações pelas customizações do Control Tower e padrões de fábrica de contas entregam linhas de base específicas da organização, como AMIs aprovadas, políticas de tags e linhas de base de VPC. O exame espera que candidatos conectem a automação da landing zone às barreiras de SCP e aos controles detectivos do Config, e coloquem o logging central e as contas de segurança fora de substituições de SCP de OUs de carga. Uma landing zone desenhada apenas como contas, sem categorias de barreiras, está incompleta.

### Governança preventiva e detectiva juntas

Controles preventivos impedem ações indesejadas antes que aconteçam: SCPs negam Regions não aprovadas, uso do root e adulteração de logging, e limites de permissões limitam administradores delegados. Controles detectivos encontram a deriva depois do fato: regras do AWS Config avaliam a configuração dos recursos, o Security Hub agrega achados, e pacotes de conformidade expressam uma linha de base como um conjunto de regras do Config implantável por conta. A maturidade de governança significa que as duas camadas existem, porque controles preventivos não podem cobrir todo erro de configuração e controles detectivos sozinhos chegam depois da janela de configuração incorreta.

Tags e governança de políticas completam o quadro. Políticas de tags no Organizations restringem chaves e valores de tag permitidos, políticas de controle de serviço podem exigir tags por condições na criação de recursos, e a alocação de custos depende da disciplina de tags. Restrições de fechamento de contas e de saída, seleção de administradores delegados por serviço, e revisões periódicas de acesso pelo Identity Center mantêm a organização operável conforme ela cresce. A resposta profissional nomeia a conta dona de cada função, a OU que delimita cada SCP, a linha de base detectiva que prova a conformidade, e a automação que faz as contas novas nascerem conformes em vez de remediadas depois.

## Como funciona na prática

Construa o esqueleto da landing zone com OUs de segurança, rede e carga, depois inscreva as contas sob as barreiras do Control Tower. O bloco de comandos anexa uma negação no estilo SCP pelo formato de CLI do Organizations usado para uma política de OU sandbox.

```bash
aws organizations describe-organization
aws organizations list-organizational-units --parent-id r-ab12
```

Passo 1: proteja a conta de gerenciamento com MFA, sem cargas de trabalho e com principais mínimos. Crie contas membro de arquivo de logs e de auditoria e delegue a administração do CloudTrail, do Config e do Security Hub à conta de segurança.

Passo 2: projete OUs para segurança, rede, serviços compartilhados, produção por unidade de negócio e sandbox. Anexe SCPs em toda a organização na raiz para prevenção de saída e proteção de logging, depois delimite restrições de região e de serviço para baixo.

Passo 3: ative o Control Tower ou replique a linha de base dele, inscreva as contas existentes, e remedie a deriva de barreiras obrigatórias, como MFA ausente no root, CloudTrail desativado ou armazenamento sem criptografia.

Passo 4: implemente a provisão por fábrica de contas, com conjuntos de permissões do Identity Center, pacotes de conformidade de linha de base do Config e políticas de tags, para que uma conta nova chegue registrada, varrida e com tags de custo, sem etapas manuais.

### Comparação

| Elemento de governança | É dono de | Exemplo de controle |
| --- | --- | --- |
| Conta de gerenciamento | A existência da organização | Sem cargas, MFA do root, acesso mínimo |
| Contas de segurança e de arquivo de logs | Evidência detectiva central | Trilha organizacional do CloudTrail e agregação do Config |
| Unidades organizacionais | Escopo para SCPs | Separação de produção, sandbox e serviços compartilhados |
| Barreiras do Control Tower | Controles preventivos e detectivos de linha de base | Controles obrigatórios em toda conta inscrita |
| Fábrica de contas | Criação repetível e conforme de contas | Conjuntos de permissões, logging e tags aplicados na provisão |

:::predict Uma equipe de aplicativos relata tempos limite intermitentes após uma versão. O CloudWatch mostra um aumento acentuado no tempo de resposta dos destinos, enquanto a CPU permanece estável e as verificações de integridade dos destinos passam. O que o responsável pelo incidente deve inspecionar em seguida?
Inspecione os rastreamentos de solicitações e as métricas das dependências no período afetado. Depois, compare o tempo de resposta dos destinos no balanceador de carga com a latência do aplicativo e dos serviços subsequentes. Verificações aprovadas e CPU estável não descartam uma chamada lenta ao banco de dados, esgotamento do conjunto de conexões ou fila de uma dependência. Use logs e rastreamentos correlacionados para localizar a espera e revise o registro da alteração da versão antes de modificar a capacidade. Se as evidências apontarem para um gargalo em um serviço subsequente, amplie ou repare essa dependência e valide a latência de ponta a ponta. Registre o alarme, a amostra de rastreamento e o tempo de recuperação no histórico do incidente para que a próxima decisão de capacidade se baseie no comportamento observado, e não apenas na CPU.
:::

:::warning Armadilhas comuns
- Rodar cargas de produção na conta de gerenciamento porque o root dela contorna a maioria das barreiras.
- Projetar OUs para espelhar nomes de equipes enquanto as necessidades de SCP seguem risco e ambiente.
- Tratar a inscrição no Control Tower como conformidade automática, sem customizações nem remediação de deriva.
- Criar contas manualmente com logging e tags diferentes a cada vez.
- Implantar regras detectivas do Config sem nenhuma barreira preventiva de SCP.
:::

:::exam-lens Foco do exame
- Estruture as contas em OUs por escopo de governança e mantenha a conta de gerenciamento vazia.
- Delegue a administração por serviço a contas membro, como a conta de segurança.
- Use as barreiras do Control Tower e a provisão por fábrica de contas para contas que nascem conformes.
- Combine SCPs preventivas com linhas de base detectivas do Config e do Security Hub.
- Compartilhe recursos centralmente com o RAM em vez de duplicá-los por conta.
:::

## Resumo

- O AWS Organizations agrupa contas sob OUs governadas por SCPs.
- O Control Tower automatiza barreiras e linhas de base de landing zone.
- Controles preventivos negam, controles detectivos relatam deriva.
- A criação de contas deve aplicar logging, identidade e tags automaticamente.
- A conta de gerenciamento é a conta mais sensível da organização.
