---
id: ghactions-l-010
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-author-10
lang: pt-br
title: Escolha de caches e artefatos para dados do fluxo de trabalho
summary: Escolha o cache para entradas reutilizáveis, artefatos para saídas e configurações de retenção para o histórico de execuções.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/concepts/workflows-and-actions/dependency-caching
  title: Dependency caching
  expect:
  - Artifacts versus dependency caching
  - files you frequently use
  checked: '2026-12-13'
- url: https://docs.github.com/en/actions/concepts/workflows-and-actions/workflow-artifacts
  title: Workflow artifacts
  expect:
  - persist data after a job has completed
  - workflow artifacts
  checked: '2026-12-13'
- url: https://docs.github.com/en/actions/how-tos/manage-workflow-runs/remove-workflow-artifacts
  title: Removing workflow artifacts
  expect:
  - custom retention period
  - By default, GitHub stores build logs and artifacts for 90 days
  checked: '2026-12-13'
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
Uma equipe de plataforma de dados gasta vários minutos baixando as mesmas dependências de pacotes em cada solicitação de pull. A compilação também precisa passar um pacote de testes compilado de um trabalho para um trabalho de integração separado, e os auditores precisam que o pacote final esteja disponível após a execução. A pessoa responsável pelo fluxo de trabalho precisa escolher quais arquivos pertencem a um cache e quais devem ser preservados como artefatos, e então definir um período de retenção que corresponda à política de registros.
:::

## O que você precisa saber

### Armazene em cache entradas reutilizáveis que podem ser recriadas

Um cache de dependências acelera execuções posteriores do fluxo de trabalho ao reter arquivos cujo download ou reconstrução é demorado e que não mudam com frequência. Os downloads do gerenciador de pacotes são uma opção comum. O fluxo de trabalho ainda deve ser concluído com êxito quando o cache estiver ausente: o trabalho precisa conseguir baixar ou gerar novamente os arquivos. Um acerto de cache é uma otimização, não uma entrada obrigatória para a compilação.

Uma chave de cache identifica o conteúdo e o contexto esperados por um fluxo de trabalho. Inclua os dados do arquivo de bloqueio de dependências para que um conjunto de dependências alterado use uma chave diferente. Uma chave de restauração pode permitir o uso de um cache relacionado quando a chave exata estiver ausente, mas a compilação deve validar ou atualizar o conteúdo restaurado. Não armazene credenciais, tokens, chaves privadas ou outros valores confidenciais em cache. Trate o conteúdo de cache restaurado como uma entrada que pode estar desatualizada ou não ser confiável, especialmente quando os fluxos de trabalho aceitam contribuições de fora do branch confiável.

### Preserve saídas com artefatos

Um artefato é uma saída produzida por uma execução do fluxo de trabalho. Os artefatos podem permanecer disponíveis após o término do trabalho que os produziu e podem ser compartilhados com outro trabalho. Usos comuns incluem binários compilados, relatórios de teste, capturas de tela, registros e resultados de cobertura. Use um artefato quando um trabalho posterior precisar exatamente da saída produzida anteriormente ou quando alguém precisar baixar um resultado após o término do fluxo de trabalho.

Os artefatos têm um ciclo de vida. As configurações do repositório, da organização ou da empresa controlam os limites de retenção, e um envio individual pode solicitar um período de retenção mais curto, quando houver suporte pela ação. O período efetivo não pode exceder os limites aplicáveis. Quando um artefato expira ou é excluído, ele não serve como alternativa de cache. Se um requisito legal ou de auditoria exigir armazenamento duradouro, providencie um destino de arquivamento aprovado em vez de depender de um artefato de fluxo de trabalho com vida útil curta.

### Compare por finalidade e ciclo de vida

| Necessidade | Cache | Artefato |
|---|---|---|
| Reutilizar downloads de pacotes em execuções posteriores | Adequado | Não é a finalidade prevista |
| Transferir uma saída de compilação entre trabalhos | Não é confiável como contrato de transferência | Adequado |
| Baixar um relatório após a execução | Não se destina a saídas da execução | Adequado |
| Recuperar quando o armazenamento estiver vazio | Recriar a partir do código-fonte ou do gerenciador de pacotes | Produzir novamente ao executar o fluxo de trabalho outra vez |
| Definir um período de retenção por saída | A política de cache controla o ciclo de vida do cache | A ação de envio pode definir a retenção do artefato |

Caches e artefatos armazenam arquivos, mas têm semânticas diferentes. O cache é uma aceleração descartável. O artefato é um resultado nomeado de uma execução. Um fluxo de trabalho que precisa de um resultado de compilação deve enviar e baixar um artefato em vez de esperar que um trabalho posterior encontre uma entrada de cache com a chave certa.

### A retenção é uma escolha de política

A retenção de artefatos e registros pode ser configurada nos níveis de repositório, organização e empresa. O GitHub documenta um período de retenção padrão e limites configuráveis que variam conforme a visibilidade do repositório e a política aplicável. Um fluxo de trabalho pode definir uma solicitação de retenção específica para um artefato, mas o limite máximo do repositório ou da organização continua valendo. Selecione um período longo o suficiente para o processo de revisão ou lançamento e que não ultrapasse o permitido pela política de tratamento de dados.

A retenção de cache é separada da retenção de artefatos. Os caches são gerenciados como entradas reutilizáveis e podem ser removidos sob pressão de armazenamento. Não prometa que um cache continuará disponível durante uma janela específica de investigação. Se uma pessoa operadora precisar preservar evidências, armazene-as como artefato do fluxo de trabalho com uma configuração de retenção deliberada ou transfira-as para um sistema de registros aprovado.

Escolha uma chave de cache com base nas entradas que determinam o material armazenado em cache. Um cache de dependências costuma incluir o sistema operacional e um hash do arquivo de bloqueio, para que um conjunto de dependências alterado não reutilize silenciosamente um diretório incompatível. Adicione uma chave de restauração somente quando um cache próximo for seguro como ponto de partida e o gerenciador de pacotes puder conciliá-lo. Uma falha de cache deve continuar sendo um caminho normal: o trabalho deve instalar ou compilar o que for necessário e ser concluído corretamente. Os artefatos têm um ciclo de vida diferente. Dê nomes a eles para que uma pessoa revisora consiga relacionar o arquivo enviado ao trabalho e à execução que o produziram, e defina a retenção de acordo com a necessidade de auditoria ou transferência. Evite usar um artefato como substituto do armazenamento em cache de dependências entre execuções sem relação entre si, ou usar um cache como única cópia de uma saída de lançamento. Em um fluxo de vários trabalhos, documente qual trabalho produz um artefato e qual trabalho posterior o baixa. Isso facilita localizar falhas e justificar decisões de limpeza.

## Como funciona na prática

A equipe armazena em cache o diretório do gerenciador de pacotes usando o sistema operacional e o hash do arquivo de bloqueio na chave. Em seguida, envia o pacote de testes compilado como artefato, baixa esse artefato no trabalho de integração e envia um relatório de teste para revisão. Os arquivos de dependências podem ser gerados novamente; o pacote é uma saída específica da execução que deve corresponder à revisão do código-fonte testada.

```yaml
- name: Cache npm downloads
  uses: actions/cache@v4
  with:
    path: ~/.npm
    key: npm-${{ runner.os }}-${{ hashFiles('package-lock.json') }}
    restore-keys: |
      npm-${{ runner.os }}-

- name: Upload compiled bundle
  uses: actions/upload-artifact@v4
  with:
    name: tested-bundle
    path: dist/
    retention-days: 14
```

No trabalho posterior, `actions/download-artifact` recupera o artefato nomeado da execução do fluxo de trabalho. A etapa de integração usa esse diretório e registra a saída dos testes como um artefato separado. A pessoa responsável pelo lançamento confirma que o limite máximo configurado do repositório permite o período solicitado de quatorze dias. Se o artefato da execução for necessário por mais tempo, a equipe o transfere para o sistema designado de lançamentos ou registros.

A chave de cache inclui o hash do arquivo de bloqueio porque uma atualização de dependências altera o que deve ser reutilizado. A chave alternativa só é útil se o gerenciador de pacotes puder conciliar com segurança um cache de downloads mais antigo. Uma falha de cache é normal e não deve impedir a compilação. Nunca faça a correção da implantação depender de uma entrada que pode ter sido removida.

Em uma solicitação de pull que executa alterações não confiáveis, revise o que o trabalho restaura e grava. Um fluxo de trabalho com baixo nível de confiança não deve salvar conteúdo de cache controlado por um invasor que um trabalho de lançamento com mais privilégios confiará posteriormente. Mantenha saídas confidenciais fora dos caches, evite compartilhar caches como meio de transporte de segredos e use artefatos para transferências explícitas entre execuções. Dê nomes claros aos artefatos para que quem os consome possa relacioná-los ao trabalho que os produziu e ao conteúdo pretendido.

:::predict Evidência: a chave do cache de dependências inclui o sistema operacional e o hash do arquivo de lock, enquanto o pacote `dist/` testado é enviado com `retention-days: 14`. Um job de integração posterior precisa exatamente do pacote testado. Qual item armazenado faz a transferência e o que limita sua disponibilidade?
Resposta: o artefato `dist/` faz a transferência porque é uma saída específica da execução. A retenção solicitada de quatorze dias está sujeita aos limites de retenção do repositório ou da organização; o cache de dependências serve apenas para acelerar execuções posteriores.
:::

:::warning Erros comuns
- **Usar um cache para passar um binário obrigatório.** Envie e baixe um artefato para que a transferência fique vinculada à execução.
- **Presumir que sempre existe um cache.** Mantenha um caminho normal de download de dependências para falhas de cache.
- **Armazenar segredos ou credenciais em cache.** Armazene segredos nos recursos de segredos do GitHub e nunca em caminhos de cache.
- **Definir retenção sem verificar os limites da política.** Confirme primeiro os limites do repositório e da organização.
- **Usar artefatos como arquivo de longo prazo.** Transfira registros duradouros para o arquivo aprovado antes que expirem.
- **Confiar em conteúdo restaurado de um fluxo de trabalho não confiável.** Limite as gravações no cache e examine o limite de confiança.
:::

:::exam-lens Foco no exame
- Escolha um cache para dependências reutilizáveis e um artefato para saídas de trabalhos ou resultados baixáveis.
- Explique por que um fluxo de trabalho correto deve lidar com falhas de cache.
- Identifique como um envio pode solicitar retenção de artefato e como a política do repositório a limita.
- Mantenha informações confidenciais fora dos caches e selecione mecanismos de transferência de acordo com o ciclo de vida.
:::

## Resumo

- Os caches aceleram o trabalho repetido e podem ser recriados quando estiverem ausentes.
- Os artefatos preservam saídas de uma execução e podem transferir dados entre trabalhos.
- O ciclo de vida do cache e a retenção de artefatos são controles separados.
- As solicitações de retenção continuam sujeitas à política do repositório e da organização.
- Use um arquivo aprovado quando os registros precisarem durar além do período de retenção de artefatos do fluxo de trabalho.
