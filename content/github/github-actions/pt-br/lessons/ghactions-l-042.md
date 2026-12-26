---
id: ghactions-l-042
exam: github-actions
objective_ids:
- gha-secure-10
lang: pt-br
title: Escale fluxos de trabalho sem multiplicar desperdício ou risco
summary: Aumente a capacidade de processamento do fluxo de trabalho medindo gargalos, escolhendo paralelismo seguro e preservando resultados úteis
  para ações futuras.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/using-workflows/workflow-syntax-for-github-actions
  title: Workflow syntax for GitHub Actions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - max-parallel
  - fail-fast
- url: https://docs.github.com/en/actions/concepts/workflows-and-actions/dependency-caching
  title: Dependency caching (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Caching these files can speed up your workflow runs
  - a job should always be able to re-download or regenerate these files
- url: https://docs.github.com/en/actions/how-tos/write-workflows/choose-when-workflows-run/control-workflow-concurrency
  title: Control the concurrency of workflows and jobs (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - 'cancel-in-progress: True'
  - same concurrency group
- url: https://docs.github.com/en/actions/concepts/workflows-and-actions/workflow-artifacts
  title: Workflow artifacts (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - pass files between jobs in a workflow
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
---

:::brief Cenário
Uma empresa de dispositivos testa cada versão em três sistemas operacionais e quatro versões de runtime. Agora, as solicitações de pull aguardam tanto que os desenvolvedores executam os jobs novamente, enquanto o conjunto de runners auto-hospedados fica saturado durante o horário comercial. A equipe precisa reduzir o tempo de feedback sem sobrecarregar os runners, ocultar falhas ou descartar as evidências necessárias para diagnosticar uma combinação com problemas.
:::

## O que você precisa saber

### Encontre o gargalo antes de alterar o grafo

A duração total de um fluxo de trabalho não corresponde à soma das durações de todos os jobs quando eles são executados simultaneamente. Ela é determinada pelo caminho crítico, que inclui o tempo na fila, a configuração, a execução, a transferência de artefatos e as dependências entre os jobs. Comece pelo histórico de execução e pelo tempo dos jobs. Se a maior parte do tempo for gasta aguardando um runner, adicionar combinações à matriz pode piorar a fila. Se a configuração baixar repetidamente as mesmas dependências, um cache pode reduzir o tempo de configuração. Se um conjunto de testes dominar a execução, divida os testes independentes somente se a divisão preservar relatórios de falha úteis.

Use uma matriz quando a mesma definição de job precisar testar várias combinações independentes. Por exemplo, um sistema operacional e uma versão de runtime podem formar jobs separados. O paralelismo da matriz aumenta a demanda sobre a capacidade disponível dos runners. Defina `max-parallel` quando o serviço ou a frota auto-hospedada não puder absorver todas as combinações de uma só vez. Um limite menor pode aumentar o tempo total de conclusão, mas pode proteger a capacidade compartilhada e reduzir a disputa na fila para jobs críticos de implantação.

### Preserve um comportamento de falha significativo

A opção `fail-fast` da matriz controla se o GitHub cancela os jobs da matriz em andamento e na fila depois que um job da matriz falha. Manter a interrupção rápida ativada pode economizar tempo quando uma falha torna os demais jobs da matriz desnecessários. Desativá-la permite que todas as combinações sejam concluídas, o que pode ser valioso quando a qualificação de uma versão precisa de um panorama completo de compatibilidade. Escolha com base nas informações que a execução precisa produzir. Não a desative apenas para fazer uma execução parecer mais completa se os jobs restantes forem caros e redundantes.

A opção `concurrency` do fluxo de trabalho pode impedir que execuções obsoletas consumam recursos. Um grupo de concorrência pode cancelar uma execução anterior quando uma nova execução para o mesmo branch ou solicitação de pull chegar. Isso é útil para validações substituídas, como um push que é substituído por outro commit. É arriscado em fluxos de trabalho de implantação nos quais uma operação em andamento precisa ser concluída ou nos quais o cancelamento pode deixar sistemas externos parcialmente atualizados. Defina o escopo da concorrência deliberadamente e mantenha explícita a sequência de implantação.

### Otimize a configuração e a movimentação de dados

Caches de dependências podem reduzir downloads repetidos, mas os jobs precisam continuar funcionando quando não há dados no cache. Caches de compilação devem usar chaves que reflitam as dependências e as diferenças relevantes entre plataformas. Um cache que abrange sistemas operacionais ou versões de compilador incompatíveis pode produzir resultados pouco confiáveis. Mantenha artefatos para resultados que precisem ser consumidos por outro job ou inspecionados após a execução. Envie somente os arquivos necessários para as etapas seguintes. Caminhos de artefatos amplos e grandes aumentam o tempo de transferência e o armazenamento sem melhorar o diagnóstico.

Reutilize o trabalho dentro de um job quando as etapas compartilham o mesmo checkout e a instalação das ferramentas. Entre jobs, os runners hospedados são ambientes separados, portanto os arquivos gerados precisam de um mecanismo explícito de transferência, como um artefato. Uma dependência de job (`needs`) estabelece a ordem; ela não transfere o sistema de arquivos automaticamente. Evite recompilar o mesmo resultado caro em vários jobs subsequentes se um artefato validado puder ser compartilhado com segurança.

### Runners e limites

Runners hospedados pelo GitHub e auto-hospedados têm características diferentes de capacidade e manutenção. Um runner auto-hospedado pode fornecer software especializado ou acesso à rede, mas seu conjunto é finito e precisa ser monitorado e atualizado com patches. Matrizes com mais paralelismo podem saturá-lo. A capacidade hospedada e os limites de jobs também restringem o processamento. Otimize a quantidade e a duração dos jobs com base nos dados reais da fila e do tempo de execução, não com o objetivo de obter o paralelismo máximo.

Reduza o trabalho redundante por meio de filtros de caminhos, fluxos de trabalho reutilizáveis e seleção direcionada de testes, quando esses controles forem adequados à alteração. Um filtro de caminhos que omita acidentalmente a lógica de compilação compartilhada cria uma falsa sensação de segurança. Mantenha pelo menos um caminho amplo de integração para dependências cujo impacto atravesse diretórios. Use o cancelamento somente quando o trabalho anterior estiver realmente obsoleto. Mantenha as verificações de segurança no caminho crítico, mesmo quando tarefas opcionais de documentação ou geração de relatórios forem executadas separadamente.

## Como funciona na prática

A equipe de dispositivos acompanha uma matriz de três por quatro. Cada combinação é independente, mas o conjunto de runners auto-hospedados consegue executar apenas quatro jobs confortavelmente. A equipe define um limite de concorrência de quatro e mantém a interrupção rápida ativada para solicitações de pull normais. Para candidatos a lançamento, a equipe usa um gatilho de validação separado com a interrupção rápida desativada, para que os responsáveis pela manutenção recebam resultados de todas as combinações compatíveis. Essa distinção reflete o propósito das execuções: feedback inicial rápido versus evidências completas para o lançamento.

```yaml
jobs:
  test:
    strategy:
      fail-fast: true
      max-parallel: 4
      matrix:
        os: [ubuntu-latest, windows-latest, macos-latest]
        runtime: ['20', '22', '24']
    runs-on: ${{ matrix.os }}
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with:
          node-version: ${{ matrix.runtime }}
          cache: npm
      - run: npm ci
      - run: npm test
```

Essa matriz cria nove combinações e permite que no máximo quatro sejam executadas simultaneamente. Uma equipe com uma frota auto-hospedada limitada pode definir `runs-on` para seus rótulos de runner e ajustar o limite à capacidade medida. O exemplo usa rótulos hospedados atuais e a sintaxe de actions como contexto documental. A política de fixação de versões de um repositório pode exigir SHAs de commit completos em vez de tags.

Em seguida, a equipe separa intencionalmente os resultados de compilação e teste. Um job de empacotamento produz o candidato a lançamento uma vez, faz o upload dele e os jobs de validação específicos por plataforma fazem o download. Se cada plataforma exigir um pacote distinto, a matriz de compilação poderá criar esses resultados e atribuir nomes claros a eles. A etapa de lançamento aguarda todos os jobs necessários e consome os artefatos exatos. Isso evita um padrão acidental em que cada job de validação recompila um candidato ligeiramente diferente e o lançamento combina resultados sem relação entre si.

Antes de aumentar o limite de paralelismo, compare a duração na fila, a duração da execução e a saturação dos hosts ao longo de várias execuções. Se o tempo na fila aumentar enquanto o tempo de execução permanecer estável, adicionar combinações não melhorará o tempo de conclusão. Se o download de dependências dominar a configuração, verifique se um cache seguro ajuda. Se a transferência de artefatos dominar, reduza os caminhos de upload ou crie resultados menores. Se o teste mais demorado for sequencial e limitado pela CPU, mais jobs na matriz poderão disputar os mesmos recursos sem reduzir a duração desse teste.

Para solicitações de pull, um grupo de concorrência baseado no fluxo de trabalho e no branch pode cancelar uma execução substituída. Para a implantação de versões, use um ambiente estável ou um grupo específico da versão e evite cancelar trabalhos que já tenham alterado a produção. Documente a política de cancelamento junto ao projeto do fluxo de trabalho e verifique o comportamento com dois commits de teste controlados antes de depender dela. Os logs da execução devem mostrar que somente a validação obsoleta foi cancelada.

### Tabela comparativa

| Otimização | Ajuda quando | Principal contrapartida |
|---|---|---|
| Paralelismo da matriz | As combinações são independentes e há capacidade de runner disponível | Mais jobs simultâneos consomem mais capacidade |
| Limite de `max-parallel` | Um conjunto ou serviço precisa ser protegido | Menor concorrência pode prolongar o tempo total |
| Cache de dependências | Downloads repetidos ou geração repetida dominam a configuração | Falhas de cache e entradas obsoletas ainda exigem tratamento seguro |
| Reutilização de artefatos | Jobs subsequentes precisam dos mesmos arquivos produzidos | Upload e download acrescentam tempo e armazenamento |
| Cancelamento por concorrência | Novas validações tornam obsoletas as execuções anteriores do branch | O cancelamento não é seguro em algumas implantações |
| Seleção direcionada de testes | O impacto da alteração pode ser mapeado com precisão | Filtros incorretos podem omitir verificações necessárias |

### Diagnóstico guiado: otimizar o caminho crítico medido

A matriz de dispositivos tem três sistemas operacionais e quatro versões de runtime, portanto cria doze combinações antes de regras include ou exclude. Antes de aumentar o paralelismo, compare o tempo na fila, o tempo de configuração, a duração dos testes e a transferência de artefatos. Se o pool self-hosted estiver saturado e a fila for o gargalo, adicionar combinações concorrentes pode atrasar o feedback. Um limite de quatro corresponde à capacidade confortável declarada, embora possa ampliar o tempo total.

Escolha fail-fast conforme a finalidade da execução. Em pull requests comuns, interromper trabalho redundante da matriz após uma falha decisiva pode economizar capacidade. Para qualificação de release, concluir todas as combinações pode valer o custo porque as pessoas mantenedoras precisam do quadro completo de compatibilidade. Mantenha as verificações de segurança obrigatórias no caminho crítico. Cancele execuções por concorrência somente quando a validação antiga tiver sido substituída, não quando uma implantação talvez já tenha alterado um sistema externo.

:::predict Evidência: uma matriz de teste de doze combinações passa a maior parte do tempo na fila de um pool self-hosted que executa quatro jobs confortavelmente; o tempo de execução permanece estável. Aumentar max-parallel para doze resolveria o gargalo?
Não. O gargalo medido é a saturação da fila; elevar o limite aumentaria a demanda em vez de reduzir a espera. Mantenha um limite alinhado à capacidade medida e investigue configuração, cache, transferência de artefatos ou duração dos testes como fatores separados do caminho crítico.
:::

:::warning Erros comuns
- **Maximizar os jobs paralelos sem verificar a capacidade.** O tempo na fila pode aumentar quando há excesso de demanda para um conjunto fixo de runners.
- **Presumir que `needs` compartilha arquivos.** Ele ordena os jobs. Faça upload e download de um artefato para transferir os resultados.
- **Cancelar todo fluxo de trabalho mais antigo.** Uma implantação pode já ter efeitos que precisam ser concluídos de forma ordenada.
- **Desativar a interrupção rápida em todas as execuções.** Matrizes completas consomem recursos. Reserve esse comportamento para execuções que precisem de cobertura diagnóstica completa.
- **Armazenar resultados em cache sem uma chave confiável.** Inclua entradas de dependências e de plataforma e mantenha um caminho limpo quando não houver dados no cache.
- **Filtrar verificações de forma excessivamente agressiva.** Alterações nas ferramentas compartilhadas podem afetar caminhos que parecem não relacionados. Preserve uma cobertura ampla de integração.
:::

:::exam-lens Foco no exame
- Relacione o tempo do caminho crítico, o tempo na fila e a capacidade dos runners à duração do fluxo de trabalho.
- Use o paralelismo da matriz para combinações independentes e limite-o com `max-parallel` quando necessário.
- Explique como `fail-fast` altera o trabalho restante da matriz após uma falha.
- Selecione caches para entradas reutilizáveis e recuperáveis e artefatos para dados produzidos.
- Aplique o cancelamento por concorrência somente quando as execuções anteriores estiverem realmente obsoletas.
:::

## Resumo

- Meça o tempo na fila, de configuração, de execução e de transferência antes de otimizar.
- O paralelismo reduz a duração do trabalho independente somente quando há capacidade de runner disponível.
- `max-parallel` protege conjuntos com capacidade limitada, mas pode aumentar o tempo total de execução.
- `fail-fast` e a concorrência determinam qual trabalho continua após alterações ou falhas.
- Armazene dependências em cache com segurança e transfira os resultados necessários com artefatos.
- Mantenha as evidências e as verificações de segurança exigidas pelo propósito do fluxo de trabalho.
