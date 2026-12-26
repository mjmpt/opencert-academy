---
id: ghactions-l-012
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-author-12
lang: pt-br
title: Relatar resultados do workflow e proteger ambientes de implantação
summary: Publique resumos úteis dos jobs e badges de status, depois coloque as credenciais de implantação atrás das regras de proteção do ambiente.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-commands
  title: Workflow commands for GitHub Actions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Adding a job summary
  - GITHUB_STEP_SUMMARY
- url: https://docs.github.com/en/actions/how-tos/monitor-workflows/add-a-status-badge
  title: Adding a workflow status badge (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - A status badge shows whether a workflow is currently failing or passing
- url: https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/manage-environments
  title: Managing environments for deployment (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - A job that references an environment must follow any protection rules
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
A equipe de aplicativos de uma varejista implanta em produção após uma compilação de release bem-sucedida. A equipe de operações quer um relatório de testes conciso visível na página da execução, um badge no repositório que reflita o workflow principal e uma aprovação humana obrigatória antes que as credenciais de produção fiquem disponíveis. Hoje, a execução contém logs longos, o badge do README acompanha a branch errada e o job de implantação usa um secret do repositório sem controle de ambiente.
:::

## O que você precisa saber

### Resumos de jobs ajudam as pessoas a interpretar uma execução

Um resumo de job é escrito em Markdown por uma etapa no arquivo `GITHUB_STEP_SUMMARY` fornecido pelo runner. O GitHub exibe o resumo resultante na página de execução do workflow. Um workflow pode usá-lo para apresentar uma contagem breve de testes, um link para um artefato de relatório, um destino de implantação ou uma declaração clara de que um job foi ignorado. Ele complementa os logs. Os logs contêm a saída detalhada da execução; um resumo deve fornecer ao leitor o resultado importante e a próxima etapa sem exigir uma busca por cada comando.

O arquivo de resumo tem escopo restrito ao job atual. Se várias etapas desse job acrescentarem Markdown, o GitHub combinará as contribuições do job. Um job separado tem um resumo separado. Não espere que um job grave diretamente no resumo de outro job. Se um relatório final precisar combinar resultados de jobs independentes, passe os valores pequenos necessários por meio de saídas de jobs ou arquivos por meio de artefatos e, em seguida, faça um job de relatório gravar seu próprio resumo.

O Markdown facilita a criação de títulos, tabelas, links e listas. Mantenha o conteúdo gerado confiável. Se os valores vierem de um nome de branch, título de issue ou outro texto não confiável, trate-os como dados e escape ou sanitize os caracteres especiais do Markdown. Um resumo é renderizado para as pessoas que visualizam a execução, portanto, conteúdo não confiável pode induzir leitores ao erro mesmo quando não pode ser executado como um comando de shell. Evite imprimir secrets ou metadados confidenciais da compilação em um resumo visível.

### Badges de status mostram o status do workflow

Um badge de status de workflow é um link de imagem que informa o status de um workflow. Ele costuma ser colocado no README de um repositório. Por padrão, o badge reflete a branch padrão. A URL do badge pode incluir um parâmetro `branch` para selecionar outra branch e um parâmetro `event` para filtrar pelo evento que disparou o workflow. Essa distinção importa quando um README deve comunicar o status da branch de produção protegida, em vez de uma branch de funcionalidade ou de uma execução de workflow disparada por outro evento.

Um badge informa o status do workflow. Ele não comprova que uma release foi implantada, que uma pessoa a revisou ou que um teste específico passou, a menos que o próprio workflow tenha esses controles. Um badge verde só é significativo na medida em que os jobs necessários para o sucesso desse workflow sejam relevantes. Se um job de implantação for excluído por uma condição ou não fizer parte do workflow relevante, o badge ainda poderá estar verde mesmo que a produção não tenha mudado.

Em um repositório privado, o badge não pode ser acessado externamente. Incorporá-lo em um site público não tornará público o status do workflow privado. Escolha o arquivo de workflow e a branch corretos na interface de Actions do repositório ou construa com cuidado a URL documentada do badge. Confirme os filtros de branch e evento em vez de confiar apenas no rótulo visual do badge.

### Ambientes aplicam regras de implantação

Um ambiente é um destino de implantação nomeado, como `staging` ou `production`. Um job faz referência a ele usando a chave `environment`. Administradores do repositório podem configurar regras de proteção, como revisores obrigatórios ou um temporizador de espera, quando houver suporte, e associar secrets e variáveis com escopo de ambiente. Um job que faz referência a um ambiente deve satisfazer as regras de proteção antes de ser executado ou acessar os secrets desse ambiente.

Essa relação torna importante a referência ao ambiente na operação. Apenas chamar um job de `deploy-production` não faz com que as regras de produção sejam aplicadas. O job precisa fazer referência ao ambiente configurado. Da mesma forma, um secret armazenado no escopo do repositório não é protegido automaticamente pela regra de revisores do ambiente de produção. Armazene as credenciais de implantação no ambiente quando elas só devem ficar disponíveis para um job depois que as regras desse ambiente forem satisfeitas. Conceda somente as permissões necessárias para a implantação.

As configurações de ambiente e a disponibilidade dos recursos dependem da visibilidade e do plano do repositório. Consulte a documentação atual do GitHub e as configurações do repositório ao escolher os controles. Um arquivo de workflow pode declarar que um job usa `production`, mas um administrador configura o ambiente e suas regras nas configurações do repositório. Se o ambiente não tiver sido configurado como pretendido, uma referência em YAML por si só não cria identidades de revisores nem uma política de aprovação.

### Inclua relatórios e controles no projeto do workflow

Um workflow de release útil separa a validação da implantação. Os jobs de teste produzem resultados. Uma etapa de relatório os resume. O job de implantação em produção depende da validação bem-sucedida e faz referência ao ambiente protegido. Em seguida, o revisor obrigatório avalia uma implantação pendente antes que o job prossiga e acesse os secrets do ambiente. Isso permite que a equipe distinga as evidências automatizadas da autorização para implantar.

| Necessidade | Recurso do GitHub Actions | O que comunica ou controla |
|---|---|---|
| Ler resultados sem pesquisar os logs brutos | Resumo do job | Visão geral em Markdown de um job na página da execução |
| Mostrar se um workflow foi aprovado | Badge de status | Estado do workflow, com filtro opcional por branch ou evento |
| Exigir verificações de implantação | Regras de proteção do ambiente | Se um job pode prosseguir e acessar os secrets do ambiente |
| Reutilizar um arquivo de release de um job de compilação | Artefato | O próprio arquivo, separado do texto do resumo ou da aprovação |

## Como funciona na prática

O job de teste pode acrescentar um relatório breve em Markdown. Em seguida, um job de implantação tem como destino um ambiente do repositório. Um administrador configura os revisores obrigatórios do ambiente nas configurações. Este trecho ilustra o lado do workflow nessa relação:

```yaml
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - name: Run tests
        run: ./scripts/test.sh
      - name: Summarize test result
        if: always()
        run: |
          {
            echo "## Validation"
            echo "Tests completed. Review the test step for detailed output."
          } >> "$GITHUB_STEP_SUMMARY"

  deploy:
    needs: test
    runs-on: ubuntu-latest
    environment: production
    steps:
      - name: Deploy approved release
        run: ./scripts/deploy.sh
```

A etapa de resumo usa `if: always()` para poder gravar um resumo mesmo quando o comando de teste falha. O texto do resumo não deve afirmar sucesso incondicionalmente; em um workflow real, inspecione o status do job ou capture um relatório de testes antes de escolher a mensagem. O job de implantação depende do job de teste e especifica o ambiente. As regras de proteção configuradas para o ambiente controlam quando a implantação pode prosseguir. A referência no workflow não define os revisores.

Um badge no README pode apontar para o arquivo do workflow e especificar a branch cujo estado importa:

```markdown
![Production workflow](https://github.com/OWNER/REPOSITORY/actions/workflows/release.yml/badge.svg?branch=main)
```

Substitua o proprietário, o repositório e o nome do arquivo de workflow pelos valores reais do repositório. Adicione um filtro de evento somente quando o README precisar informar sobre execuções de um evento específico. Teste a URL final do badge sem estar conectado, se o público pretendido for público. Em um repositório privado, leitores externos não conseguem buscar a imagem do badge.

Quando um resumo precisar de resultados de vários jobs, faça com que esses jobs exponham saídas concisas ou carreguem relatórios legíveis por máquina. Um job de relatório final pode depender deles, baixar os relatórios, calcular os totais e acrescentar uma única tabela consolidada em Markdown. Deixe claros os critérios de status do job de relatório: ele deve falhar se os relatórios obrigatórios estiverem ausentes, em vez de publicar um resumo aparentemente completo com dados parciais.


### Projete uma página de execução útil

Um relatório deve responder rapidamente a algumas perguntas operacionais: qual revisão foi verificada, quais verificações foram executadas, se cada verificação obrigatória foi aprovada e onde um operador pode inspecionar os detalhes. O resumo não deve duplicar cada linha do log. Inclua links estáveis para artefatos ou relatórios de testes quando os leitores puderem precisar das evidências brutas. Uma tabela funciona bem quando os jobs têm resultados nomeados, mas não deve sugerir que um job ignorado foi aprovado. Diferencie verificações ignoradas, com falha e bem-sucedidas na redação.

A condição `always()` é útil para limpeza e relatórios porque essas etapas podem ser executadas após a falha de uma etapa anterior. Isso não significa que o próprio comando da etapa de relatório não possa falhar. Mantenha simples o comando de relatório e evite ocultar o resultado dos testes com `continue-on-error`, a menos que o workflow registre e aplique o resultado separadamente. Se a etapa de teste falhar, o job normalmente permanece com falha mesmo que a etapa que grava o resumo tenha sucesso. Esse costuma ser o comportamento desejável: um resumo legível fica disponível enquanto a execução continua bloqueando os jobs de implantação dependentes.

Para agregar dados, defina uma interface entre os jobs. Cada job de teste pode emitir uma pequena saída de status e carregar seu relatório detalhado. Um job final pode exigir todos os jobs relevantes por meio de `needs`, baixar os artefatos e criar uma única tabela. Seja explícito sobre jobs condicionais: um job ignorado por uma condição pode não ter o mesmo significado que um job executado e aprovado. Configure a lógica de agregação para tratar os casos de ignorados previstos e falhar quando as evidências necessárias para uma release estiverem ausentes. Isso é especialmente importante quando matrizes criam vários relatórios com nomes de arquivo semelhantes.

Um badge de status também deve ter um público e uma interpretação definidos. Um mantenedor pode querer o status do workflow mais recente da branch padrão. Um colaborador pode querer o status de uma branch de release específica. O parâmetro de consulta `branch` torna essa seleção visível na URL. O parâmetro `event` pode distinguir execuções de push de execuções agendadas ou manuais. Use a interface de Actions para gerar a URL do badge quando possível e, em seguida, inspecione os parâmetros durante a revisão do README. Se o arquivo de workflow for renomeado, atualize a URL porque o caminho identifica o workflow.

### Revise a configuração do ambiente como uma combinação de configuração e ajustes

A proteção do ambiente é dividida entre a configuração do workflow e as definições do repositório. O workflow informa a qual ambiente um job se destina. Os administradores do repositório definem o ambiente, os revisores, as regras de branch de implantação, os temporizadores de espera e os secrets, quando esses recursos estão disponíveis. Revise os dois lados durante uma verificação de prontidão para release. Uma linha `environment: production` correta não compensa configurações ausentes ou permissivas demais.

O limite de aprovação só é útil se o job protegido for aquele que realiza a operação sensível. Um job anterior não deve receber credenciais de produção e realizar a implantação antes que um job posterior aguarde aprovação. Mantenha o comando de implantação e as referências aos secrets do ambiente dentro do job que tem como destino esse ambiente. Evite copiar um secret de produção para uma saída ou artefato, pois isso o tira do limite de acesso pretendido. Para aplicar o princípio do menor privilégio, conceda ao job somente as permissões de token e os secrets do ambiente necessários para essa implantação.

Depois que uma regra do ambiente for satisfeita, o job poderá continuar e acessar os secrets do ambiente. Isso permite que um revisor inspecione a execução proposta antes da ação sensível. Isso não substitui a revisão de código, as verificações de status obrigatórias nem o escopo adequado das credenciais. Esses controles tratam de decisões diferentes: se o código-fonte é aceitável, se a validação automatizada foi aprovada e se uma pessoa autorizada permite a implantação no destino.

:::predict Evidência: um ambiente chamado `production` aparece em um job do workflow, o resumo da execução mostra o job aguardando aprovação e um selo informa o status do workflow. Qual evidência confirma o gate de aprovação e o que o selo, por si só, demonstra?
Resposta: a configuração do job e o estado da execução demonstram que o gate de aprovação do ambiente está envolvido. O selo informa o status do workflow, mas sozinho não explica a política de aprovação nem comprova que uma implantação foi concluída.
:::

:::warning Armadilhas comuns
- **Gravar em um arquivo comum em vez de usar o caminho do resumo.** Um arquivo Markdown no espaço de trabalho não é renderizado automaticamente na página da execução. Acrescente conteúdo a `GITHUB_STEP_SUMMARY`.
- **Tratar resumos como armazenamento compartilhado por todo o workflow.** Cada job tem seu próprio resumo. Consolide os dados por meio de um job de relatório quando precisar de uma visão combinada.
- **Presumir que um badge verde comprova a implantação.** Um badge reflete o status do workflow selecionado. Verifique quais jobs e qual branch ele representa.
- **Deixar o badge na branch padrão sem querer.** Um README pode exibir a integridade da branch errada. Defina e verifique o filtro de branch.
- **Confiar no nome de um job para exigir aprovação.** A proteção é aplicada quando o job faz referência a um ambiente configurado com regras.
- **Armazenar credenciais de produção no escopo do repositório.** Secrets com escopo de ambiente estão sujeitos à proteção do ambiente antes de serem acessados pelo job que faz referência a eles.
:::

:::exam-lens Foco no exame
- Identifique o arquivo do runner usado para acrescentar um resumo de job e diferencie-o de logs e artefatos.
- Explique qual branch e evento um badge de status representa.
- Reconheça que as regras de proteção do ambiente controlam um job que faz referência a esse ambiente.
- Armazene os secrets de implantação em produção e configure as aprovações no limite correto do ambiente.
:::

## Resumo

- `GITHUB_STEP_SUMMARY` permite que as etapas adicionem Markdown ao resumo da execução do job atual.
- Um badge de status de workflow informa o status do workflow selecionado, usando a branch padrão por padrão, a menos que haja um filtro.
- Um badge é uma evidência sobre o status do workflow, não uma comprovação de release ou aprovação.
- Um job de implantação deve fazer referência a um ambiente configurado para usar as regras de proteção e os secrets desse ambiente.
- Combine evidências de teste, um resumo conciso, dependências explícitas e um ambiente de implantação protegido.
