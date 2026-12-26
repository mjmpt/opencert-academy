---
id: ghactions-l-033
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-secure-1
lang: pt-br
title: Controlar implantações em produção com ambientes
summary: Use regras de ambiente para exigir uma revisão independente e restringir quais trabalhos de fluxo de trabalho podem acessar a produção.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/deployments-and-environments
  title: Deployments and environments (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - require specific conditions to pass
  - users who initiate a deployment cannot approve
- url: https://docs.github.com/en/actions/concepts/workflows-and-actions/deployment-environments
  title: Deployment environments (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - require approval for a job to proceed
  - limit access to secrets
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
Uma empresa de software implanta seu portal de clientes usando o GitHub Actions. Um engenheiro de lançamento mesclou uma alteração e o fluxo de trabalho está pronto para publicá-la, mas o responsável pelo serviço precisa inspecionar as notas da versão e confirmar primeiro a janela de manutenção. A equipe também quer que as credenciais de produção não estejam disponíveis para trabalhos de compilação e teste.
:::

## O que você precisa saber

### Ambiente como limite de implantação

Um ambiente do GitHub Actions representa um destino, como `production`, `staging` ou `development`. Um trabalho opta por esse destino com a propriedade `environment`. O ambiente é útil porque suas regras de proteção e suas variáveis ou segredos com escopo de ambiente se aplicam aos trabalhos que o especificam. Um trabalho que não faz referência a `production` não fica sujeito a aprovação apenas porque outro trabalho no mesmo fluxo de trabalho usa esse ambiente.

Considere o limite do trabalho como parte do projeto de segurança. Mantenha os trabalhos de compilação e teste separados do trabalho de implantação. Conceda ao trabalho de compilação apenas as permissões necessárias e, em seguida, coloque a referência ao ambiente no trabalho que realiza a implantação. Isso deixa uma implantação pendente clara para os revisores e evita que trabalhos não relacionados precisem de credenciais de produção.

### Aprovação e momento de disponibilização dos segredos

Um ambiente pode exigir um ou mais revisores designados. O GitHub permite até seis revisores, entre usuários ou equipes, e basta uma aprovação para o trabalho prosseguir. Se a opção de impedir a autoaprovação estiver ativada no ambiente, a pessoa que iniciou a implantação não poderá aprovar essa execução, mesmo que esteja na lista de revisores. Essa opção é importante quando a pessoa que inicia um lançamento também não deve fornecer sua autorização independente.

Os segredos do ambiente ficam disponíveis para um trabalho somente depois que suas regras de proteção são aprovadas e o trabalho é enviado a um executor. Essa sequência reduz a exposição a trabalhos que ainda não foram aprovados. Isso não torna inofensivo um trabalho de implantação aprovado: depois de liberadas, suas etapas podem usar os segredos e o acesso ao executor disponíveis para elas. Revise o código do fluxo de trabalho e as dependências das ações antes de aprovar.

### Outras regras de proteção

Os ambientes podem usar um temporizador de espera, políticas para branches ou tags de implantação e regras de proteção personalizadas baseadas em aplicativos do GitHub. As políticas de branch podem limitar as referências elegíveis, enquanto os revisores tomam uma decisão humana. Um temporizador de espera atrasa um trabalho pelo intervalo configurado. Esses controles resolvem problemas diferentes e podem ser combinados. Um temporizador não inspeciona um lançamento, e uma lista de permissões de branches não comprova que o artefato proposto é seguro.

A proteção do ambiente é avaliada para os trabalhos que fazem referência a esse ambiente. Portanto, os fluxos de trabalho devem evitar usar um ambiente de produção apenas para obter acesso aos seus segredos em trabalhos não relacionados. Torne explícito o trabalho de produção, restrinja suas permissões e transfira apenas o artefato necessário dos trabalhos anteriores.

### Conheça os limites do plano

A disponibilidade dos recursos depende da visibilidade do repositório e do plano do GitHub. O GitHub documenta o suporte a ambientes para repositórios públicos em todos os planos atuais. Alguns controles de proteção e recursos de ambiente para repositórios privados exigem planos pagos específicos. Verifique o plano do repositório antes de depender de uma regra de aprovação. Não presuma que uma declaração no YAML do fluxo de trabalho, por si só, cria uma política de revisão. O ambiente precisa existir e suas regras devem ser configuradas nas definições do repositório ou pela API compatível.

Um ambiente é útil quando a aprovação da implantação e as credenciais de implantação precisam estar vinculadas. Um trabalho declara o ambiente que pretende usar, e o ambiente pode conter regras de proteção e segredos com escopo de ambiente. O trabalho não deve realizar alterações de produção em um trabalho anterior sem a mesma proteção. Separe as responsabilidades de compilação e implantação: os artefatos compilados podem ser encaminhados, enquanto o trabalho de implantação aguarda a aprovação necessária e, então, obtém apenas as credenciais de implantação necessárias. Revise quem pode aprovar, quais branches ou tags podem ser implantadas e se um período de espera é adequado ao processo de alteração. Esses controles só são eficazes quando o modelo de permissões do fluxo de trabalho e a visibilidade do repositório os suportam. Teste o fluxo completo com um ambiente que não seja de produção antes de depender dele durante um incidente. Documente também o comportamento esperado quando uma aprovação for rejeitada ou expirar, para que os operadores saibam se devem cancelar, revisar ou reenviar a execução.

## Como funciona na prática

O fluxo de trabalho de lançamento pode primeiro compilar e testar e, em seguida, implantar o pacote testado em um trabalho separado. O trabalho de implantação especifica o ambiente. A lista efetiva de revisores, a configuração de autoaprovação e a política de branch são configuradas no ambiente `production`, nas definições do repositório.

```yaml
name: Release
on:
  push:
    tags: ['v*']
permissions:
  contents: read
jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v6
      - run: ./build.sh
      - uses: actions/upload-artifact@v4
        with:
          name: release-package
          path: dist/package.tar.gz
  deploy:
    needs: build
    runs-on: ubuntu-latest
    environment: production
    permissions:
      contents: read
      deployments: write
    steps:
      - uses: actions/download-artifact@v4
        with:
          name: release-package
      - run: ./deploy.sh dist/package.tar.gz
```

Este exemplo ilustra onde colocar o limite, não um fluxo de produção completo. O ambiente é configurado fora deste YAML. Um administrador cria `production`, adiciona os revisores obrigatórios, ativa a opção de impedir a autoaprovação se for necessária uma aprovação independente e limita as referências de implantação a tags de lançamento aprovadas ou branches protegidas. Antes de aprovar, o revisor deve inspecionar a execução, o commit, a identidade do artefato e o registro da alteração.

Depois que o trabalho de compilação termina, o trabalho de implantação permanece aguardando até que as regras do ambiente sejam aprovadas. O revisor pode aprová-lo ou rejeitá-lo na execução do fluxo de trabalho. A rejeição faz o trabalho em espera falhar. Após a aprovação, o trabalho é encaminhado a um executor e pode acessar os segredos do ambiente. Registre a referência aprovada e confirme que o artefato baixado veio da execução de compilação esperada. Evite recompilar um artefato diferente após a aprovação, pois isso enfraqueceria a relação entre o que foi revisado e os bytes implantados.

Um projeto operacional útil atribui responsabilidades distintas. Os trabalhos de compilação produzem artefatos imutáveis e publicam resultados de testes. Um trabalho de implantação consome esse artefato e executa apenas tarefas de implantação. O revisor verifica se a tag aponta para o commit pretendido, se as verificações foram aprovadas e se a alteração está dentro da janela aprovada. O engenheiro de lançamento monitora a implantação e valida a integridade do serviço. Essas etapas tornam a aprovação significativa, em vez de um clique rotineiro.

### Comparação dos controles de proteção

| Controle | O que verifica ou atrasa | Uso típico | Limitação |
|---|---|---|---|
| Revisor obrigatório | Uma pessoa ou equipe aprova um trabalho em espera | Autorização independente do lançamento | A aprovação é uma decisão humana, não uma verificação automatizada do artefato |
| Impedir autoaprovação | Bloqueia o usuário que iniciou a execução de aprová-la | Separação entre quem inicia o lançamento e quem o aprova | Não impede que outro usuário autorizado aprove uma alteração incorreta |
| Política de branch ou tag | Compara a referência do fluxo de trabalho com os padrões permitidos | Restringir as fontes de implantação em produção | Não revisa o conteúdo do código nem a qualidade dos testes |
| Temporizador de espera | Mantém o trabalho suspenso pelo intervalo configurado | Janelas de alteração ou períodos de observação | Por si só, não valida a prontidão |
| Segredo de ambiente | Disponibiliza credenciais para os trabalhos que fazem referência ao ambiente após a aprovação das regras | Restringir as credenciais de implantação às tarefas de implantação | Um trabalho autorizado ainda pode usar indevidamente essas credenciais |

:::predict Evidência: o job de build passou, mas o job de deploy aguarda em `production`; as configurações mostram uma pessoa revisora obrigatória e a tag é permitida. Que evidências devem ser inspecionadas antes da aprovação?
Resposta: inspecione o commit da execução, os checks, a identidade do artefato e o registro da alteração; depois aprove ou rejeite conforme o processo configurado. Uma tag correspondente, por si só, não prova que o artefato seja a release pretendida.
:::

:::warning Erros comuns
- **Colocar o ambiente em todos os trabalhos.** Isso gera implantações pendentes desnecessárias e pode ampliar o acesso a segredos. Coloque-o no trabalho que realmente faz a implantação.
- **Presumir que o YAML cria uma política de aprovação.** Ele apenas faz referência a um ambiente. Configure os revisores e as políticas nas definições do ambiente e confirme se o plano do repositório oferece suporte a eles.
- **Permitir que quem iniciou a execução aprove por hábito.** Ative a opção de impedir a autoaprovação quando for necessária uma aprovação independente e teste a configuração com uma execução representativa.
- **Tratar uma política de branch como revisão de código.** Ela restringe referências, mas não avalia o commit. Mantenha as verificações de status e os requisitos de revisão nos controles de branch do repositório.
- **Recompilar após a aprovação.** Aprove e implante o mesmo artefato que passou nas verificações. Preserve a identidade do artefato e a execução do fluxo de trabalho no registro do lançamento.
- **Fornecer segredos de produção aos trabalhos de compilação.** Mantenha as credenciais de implantação no ambiente e torne pequeno e explícito o trabalho que usa essas credenciais.
:::

:::exam-lens Foco do exame
- Identifique qual trabalho fica sujeito à aprovação por fazer referência a um ambiente.
- Explique quando os segredos do ambiente ficam disponíveis para esse trabalho.
- Diferencie revisores humanos, restrições de branch e temporizadores de espera.
- Reconheça por que impedir a autoaprovação favorece uma aprovação independente.
- Verifique o plano e a visibilidade do repositório antes de depender de um recurso de proteção.
:::

## Resumo

- Um ambiente oferece um limite de implantação identificado por nome, com regras e configuração de escopo definido.
- Um trabalho precisa fazer referência ao ambiente para ficar sujeito às suas proteções.
- Revisores obrigatórios podem manter um trabalho de implantação em espera até que uma pessoa autorizada o aprove.
- Impedir a autoaprovação pode evitar que quem iniciou a execução aprove a própria implantação.
- Os segredos do ambiente ficam disponíveis somente depois que as regras obrigatórias são aprovadas e o trabalho chega a um executor.
- Use políticas de branch, revisores e temporizadores para suas finalidades distintas e verifique a disponibilidade dos recursos para o plano do repositório.
