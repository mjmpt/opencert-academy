---
id: awsscs-l-037
exam: aws-security-specialty
objective_ids:
- awsscs-governance-6.2
lang: pt-br
title: Implantação de linhas de base de contas com StackSets
summary: Use StackSets com reconhecimento da organização para implantar linhas de base de segurança aprovadas de forma consistente à medida que
  contas são adicionadas e mudam de unidades organizacionais.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/stacksets-orgs-associate-stackset-with-org.html
  title: Create CloudFormation StackSets with service-managed permissions
  checked: '2026-12-13'
  expect:
  - StackSet can target your entire organization
  - StackSet can target your entire organization
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/stacksets-concepts.html
  title: StackSets concepts
  checked: '2026-12-13'
  expect:
  - With service-managed permissions, you can deploy stack instances to accounts managed by AWS Organizations
  - automatic deployments to accounts that you add to your organization in the future
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain6.html
  title: SCS-C03 Domain 6
  checked: '2026-12-13'
  expect:
  - Implement a secure and consistent deployment strategy for cloud resources
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: SCS-C03, in use beginning 2025-12-02
---

:::brief Cenário
Uma empresa de software de saúde tem contas separadas de produção, desenvolvimento e segurança no AWS Organizations. Auditores descobrem que algumas contas não têm um gravador de configuração padrão nem um parâmetro de contato para incidentes. A equipe de plataforma precisa implantar uma linha de base aprovada nas contas-membro existentes e garantir que as contas recém-criadas também a recebam, sem depender de um engenheiro para se lembrar de uma lista de verificação.
:::

## O que você precisa saber

### O modelo do StackSet

O AWS CloudFormation StackSets estende stacks entre contas e regiões. Um StackSet contém um modelo e configurações de implantação. Cada instância de stack representa esse StackSet implantado em uma conta e região de destino. Esse modelo é útil quando a mesma linha de base precisa ser gerenciada centralmente, enquanto as equipes de aplicação mantêm o controle sobre seus próprios stacks.

Para contas no AWS Organizations, as permissões gerenciadas pelo serviço permitem que o CloudFormation crie e use as funções de serviço necessárias. É necessário habilitar o acesso confiável entre o CloudFormation StackSets e o Organizations. A organização deve ter todos os recursos habilitados; somente o faturamento consolidado não é suficiente. Um administrador da conta de gerenciamento ativa o acesso confiável. Depois de habilitado, a conta de gerenciamento e os administradores delegados registrados podem criar e gerenciar StackSets gerenciados pelo serviço.

O escopo das permissões gerenciadas pelo serviço está limitado à organização. Um StackSet pode ter como destino a organização ou unidades organizacionais (OUs) selecionadas, e um destino de OU pai inclui as OUs filhas. Filtros de conta podem refinar os destinos. A própria conta de gerenciamento não é um destino de implantação para StackSets gerenciados pelo serviço, mesmo que faça parte da organização. Contas fora da organização não podem ser selecionadas como destino. Esse limite ajuda a incorporar a estrutura da organização ao projeto da implantação.

### Escolher um destino de implantação

Use uma OU quando a associação representar um limite de política estável, como as contas de produção. Um destino que abrange toda a organização é adequado para uma linha de base realmente universal, mas também pode dificultar o gerenciamento de exceções. Se um recurso de segurança não deve aparecer em uma OU de sandbox, selecione as OUs apropriadas em vez de depender dos operadores para excluir contas após a implantação.

A implantação automática pode adicionar instâncias do StackSet quando contas ingressam na organização ou em uma OU selecionada como destino. Também pode lidar com contas movidas entre OUs, conforme as configurações de implantação automática do StackSet. Trate isso como automação do ciclo de vida, não como substituto para testar o modelo ou definir um comportamento seguro de remoção. Excluir uma instância de stack pode excluir recursos gerenciados pelo stack. Revise as políticas de retenção e exclusão e organize as mudanças nos destinos em etapas quando uma linha de base for proprietária de recursos persistentes.

A administração delegada separa as operações rotineiras do StackSet da conta de gerenciamento. Não é um privilégio restrito a uma OU específica: a AWS documenta que administradores delegados podem implantar em qualquer conta da organização, e a conta de gerenciamento não pode restringi-los a determinadas OUs ou operações do StackSet. Conceda a delegação somente a uma conta de plataforma rigorosamente controlada e governe seus operadores com permissões do IAM, revisões e monitoramento.

### Conteúdo e propriedade da linha de base

Uma linha de base deve conter recursos com propriedade central claramente definida. Entre os exemplos estão funções padrão do IAM para operações de segurança, coleta de configurações e destinos de registro em log para toda a organização. Evite incluir recursos específicos de aplicações no mesmo StackSet apenas por conveniência de implantação. A propriedade compartilhada do ciclo de vida dificulta a análise de falhas e remoções.

StackSets com permissões gerenciadas pelo serviço têm restrições documentadas para os modelos. Eles não oferecem suporte a stacks aninhados nem a modelos que contenham macros ou transformações. Verifique essas restrições antes de adotar um modelo existente. Se um modelo precisar de recursos sem suporte, simplifique-o ou divida-o, ou use outro modelo de implantação cujas compensações operacionais sejam compreendidas.

## Como funciona na prática

A empresa primeiro classifica as contas em OUs e aprova um modelo de linha de base no controle de versão. A equipe de segurança o testa em uma OU de não produção. Um administrador da conta de gerenciamento do Organizations ativa o acesso confiável por meio do CloudFormation StackSets. Em seguida, a equipe de plataforma cria um StackSet com permissões gerenciadas pelo serviço, seleciona somente as OUs de produção e desenvolvimento e escolhe as regiões nas quais a linha de base é necessária.

Por exemplo, o modelo pode criar uma função do IAM usada pela conta central de segurança. A política de confiança deve identificar a entidade principal central aprovada e restringir as permissões da função às tarefas previstas de leitura ou resposta. A revisão do modelo verifica tanto a configuração dos recursos quanto o destino da implantação. Uma política de confiança incorreta replicada em todas as contas representa uma exposição em toda a frota; por isso, o processo de mudança trata a revisão do modelo e a revisão da implantação como controles separados.

Antes de aprovar a primeira implantação, defina um limite de propriedade para cada recurso. O StackSets rastreia recursos por meio de instâncias de stack, então edições diretas em recursos de propriedade central podem ser sobrescritas ou gerar uma divergência que precisará ser resolvida na próxima atualização. Informe às equipes de contas quais recursos são gerenciados centralmente e ofereça um processo para solicitar mudanças. Em caso de edições emergenciais, registre o motivo e depois reconcilie o modelo e a instância de stack de forma deliberada. Esse acordo operacional reduz surpresas durante a resposta a incidentes e facilita auditorias futuras.

Uma implantação segura ocorre em etapas:

1. Valide a sintaxe do modelo e o projeto de segurança, incluindo o escopo das políticas do IAM e o comportamento de exclusão dos recursos.
2. Implante em uma OU de teste dedicada e inspecione o status das instâncias de stack em cada região de destino.
3. Confirme os recursos resultantes e o acesso central esperado usando uma sessão de função de teste.
4. Expanda para uma OU de produção limitada, monitore as falhas e adicione outras OUs após a equipe de operações aceitar o resultado.
5. Habilite a implantação automática somente depois de decidir o que acontecerá quando contas entrarem ou saírem da OU selecionada como destino.

Se uma instância falhar, não amplie as permissões imediatamente nem tente de novo para toda a organização. Identifique se a causa é um erro no modelo, uma escolha de região, uma restrição da conta ou um conflito no nível da conta. Resolva a causa no modelo ou no plano de implantação e depois tente novamente com um destino limitado. Mantenha o registro da operação do StackSet junto à solicitação de mudança para que a equipe de resposta possa identificar a versão exata do modelo e os pares de conta e região afetados.

| Abordagem de implantação | Configuração de permissões | Limite do destino | Ciclo de vida da conta |
|---|---|---|---|
| StackSet gerenciado pelo serviço | Acesso confiável e funções gerenciadas pela AWS | OUs da organização ou contas dentro da organização | Pode implantar automaticamente em novas contas elegíveis |
| StackSet autogerenciado | A equipe cria funções de administração e execução | Contas nas quais as funções e a relação de confiança estão configuradas | A equipe mantém a configuração das funções e a seleção dos destinos |
| Stack manual por conta | Credenciais e permissões locais | Conta selecionada individualmente | Novas contas exigem uma ação separada |

:::predict Várias contas membro existentes não têm o gravador de configuração aprovado nem o parâmetro de contato para incidentes. Qual abordagem de implantação atende às contas atuais e futuras?
Use um StackSet direcionado às unidades organizacionais aprovadas para as contas membro existentes e configure a implantação automática para novas contas. Depois, verifique o status das instâncias e a presença dos recursos.
:::

```oca-lab
{
  "id": "awsscs-037-stackset-branch",
  "type": "branch",
  "title": "Implante a configuração básica da conta",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "As contas de produção existentes não têm o gravador aprovado. Qual destino de StackSets a equipe de plataforma deve revisar antes da implantação?",
      "choices": [
        {
          "label": "Direcione às unidades organizacionais de produção aprovadas e valide a cobertura das contas.",
          "verdict": "best",
          "outcome": "A configuração básica está limitada às contas de carga de trabalho pretendidas.",
          "explain": "O direcionamento por unidade organizacional deixa explícito o conjunto de contas da implantação.",
          "next": "newaccounts"
        },
        {
          "label": "Direcione a todas as unidades organizacionais sem verificar as exclusões.",
          "verdict": "avoid",
          "outcome": "Recursos podem ser implantados em contas não pretendidas.",
          "explain": "Confirme o tratamento das contas de gerenciamento e especializadas antes de direcionar a implantação de forma ampla."
        }
      ]
    },
    "newaccounts": {
      "prompt": "As contas membro atuais mostram a configuração básica. Como a equipe deve abranger as contas futuras?",
      "choices": [
        {
          "label": "Habilite a implantação automática compatível e verifique as novas instâncias do StackSet.",
          "verdict": "best",
          "outcome": "As novas contas dentro do escopo recebem o fluxo de configuração básica aprovado.",
          "explain": "A implantação automática atende à criação de contas após a implantação inicial."
        },
        {
          "label": "Conte com os responsáveis pelas contas para lembrarem da lista de verificação manual.",
          "verdict": "avoid",
          "outcome": "A cobertura depende de uma etapa informal.",
          "explain": "Um processo de implantação repetível fornece evidências mais sólidas."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Selecionar toda a organização como destino por hábito.** Primeiro, identifique quais OUs devem ser proprietárias do recurso e se a conta de gerenciamento deve ser excluída intencionalmente.
- **Presumir que administradores delegados estão limitados a OUs.** A AWS concede a eles ampla capacidade de implantação na organização; proteja adequadamente a conta delegada.
- **Esquecer os pré-requisitos do acesso confiável.** Verifique se a organização está no modo com todos os recursos habilitados e ative o acesso usando uma conta de administrador autorizada da conta de gerenciamento.
- **Tratar a implantação automática como inofensiva.** Mudanças e remoções de contas podem alterar as instâncias de stack. Defina o comportamento de retenção e exclusão dos recursos antes de habilitá-la.
- **Reutilizar recursos de modelo sem suporte.** StackSets gerenciados pelo serviço não oferecem suporte a stacks aninhados, macros ou transformações. Teste o fluxo do modelo real desde o início.
- **Misturar a propriedade central e a das aplicações.** Mantenha os recursos da linha de base separados para que uma atualização do StackSet não passe a gerenciar acidentalmente workloads pertencentes a outra equipe.
:::

:::exam-lens Foco na prova
- Selecione permissões gerenciadas pelo serviço ao implantar centralmente em contas gerenciadas pelo AWS Organizations.
- Diferencie a seleção de destinos por organização e OU da implantação entre organizações.
- Reconheça o escopo do acesso confiável e dos administradores delegados.
- Considere a implantação automática quando contas forem adicionadas ou movidas dentro das OUs selecionadas como destino.
- Identifique as restrições de recursos dos modelos antes de escolher StackSets.
:::

## Resumo

- StackSets cria e gerencia instâncias de stack entre contas e regiões a partir de uma definição central.
- As permissões gerenciadas pelo serviço dependem do acesso confiável com o AWS Organizations.
- A seleção de destinos por OU pode expressar limites de segurança, enquanto administradores delegados mantêm amplo escopo de implantação na organização.
- A implantação automática oferece suporte a novas contas, mas exige planejamento deliberado do ciclo de vida e das exclusões.
- Teste os modelos e o escopo da implantação separadamente antes de expandir uma linha de base.
