---
id: ghactions-l-025
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-actions-6
lang: pt-br
title: Publicar uma ação com um contrato de versão estável
summary: Escolha tags de lançamento que comuniquem compatibilidade e mantenha referências que os usuários possam adotar com segurança.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/create-and-publish-actions/using-immutable-releases-and-tags-to-manage-your-actions-releases
  title: Using immutable releases and tags to manage your action's releases
  checked: '2026-12-13'
  expect:
  - If your release contains breaking changes for existing workflows
  - If your release contains new backwards-compatible functionality
- url: https://docs.github.com/en/actions/how-tos/create-and-publish-actions/release-and-maintain-actions
  title: Releasing and maintaining actions
  checked: '2026-12-13'
  expect:
  - We recommend creating releases using semantically versioned tags
  - Tagged releases can be published directly to GitHub Marketplace and consumed by workflows across GitHub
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
Uma equipe de plataforma de folha de pagamento mantém uma ação que carrega arquivos de compilação assinados. Vários repositórios a chamam por meio de `uses: acme/build-upload@v2`. Uma mudança proposta renomeia uma entrada e altera a disposição dos artefatos, enquanto outra mudança apenas corrige uma condição de nova tentativa. A pessoa responsável pelo lançamento precisa de referências que permitam aos consumidores escolher um comportamento de atualização deliberado e tornem visíveis as mudanças incompatíveis.
:::

## O que você precisa saber

### Uma tag é uma interface para o consumidor

Uma referência de ação geralmente especifica um repositório e uma referência Git. Por exemplo, `acme/build-upload@v2` pede ao GitHub que use a referência chamada `v2`. Essa referência faz parte da interface pública da ação. Os consumidores podem copiá-la para muitos arquivos de fluxo de trabalho, então movê-la altera o código recebido por esses fluxos de trabalho sem alterar seu código-fonte. Uma estratégia de lançamento deve levar em conta tanto as mudanças no código quanto o comportamento das referências.

Os rótulos de versão semântica descrevem a intenção de compatibilidade. Uma versão principal indica que os chamadores existentes talvez precisem de alterações. Uma versão secundária indica a adição de comportamento que deve continuar compatível. Uma versão de correção indica um ajuste compatível. O rótulo, por si só, não prova que o código é seguro nem que a tag não pode ser movida. Escolha a classe da versão com base no efeito sobre os fluxos de trabalho existentes.

### Tags específicas de lançamento e aliases móveis

O GitHub documenta dois padrões quando os lançamentos imutáveis estão habilitados. Uma tag específica de lançamento, como `v1.4.2`, identifica o commit do lançamento e deve permanecer fixa. Um alias principal, como `v1`, pode ser movido para um lançamento compatível mais recente, permitindo que os consumidores recebam melhorias compatíveis e mantenham a mesma referência no fluxo de trabalho. Um alias secundário, como `v1.4`, pode ser movido para versões de correção compatíveis dentro daquela linha secundária. A política exata depende de o repositório habilitar lançamentos imutáveis e de como seus responsáveis mantêm as tags.

Essas referências atendem a necessidades diferentes. Um SHA de commit completo fornece ao fluxo de trabalho uma identidade fixa de código, útil quando um repositório revisa cada atualização de dependência. Uma tag de versão específica de lançamento é mais fácil de reconhecer. Uma tag principal móvel reduz o trabalho rotineiro de atualização, mas uma execução futura pode executar código mais recente sem alterar o texto do fluxo de trabalho. Uma organização pode exigir uma fixação mais rigorosa do que os aliases do mantenedor da ação.

O autor da ação não deve dar a entender que um alias mutável é imutável. As notas de lançamento devem identificar o lançamento, a classe de compatibilidade, as entradas ou saídas alteradas e as etapas de migração. Os consumidores devem saber se a referência escolhida pode ser movida. Com a fixação pelo SHA completo, os chamadores usam um commit de lançamento, enquanto os mantenedores publicam de forma independente.

### Compatibilidade com versões anteriores diz respeito aos chamadores

Avalie a compatibilidade da perspectiva de quem cria o fluxo de trabalho. Adicionar uma entrada opcional com um padrão seguro pode preservar os chamadores. Remover uma entrada, mudar seu significado, alterar uma saída obrigatória ou exigir uma nova permissão pode causar incompatibilidade. Uma mudança na implementação interna da ação também pode afetar os consumidores se alterar arquivos de saída, comportamento de encerramento, acesso à rede ou o software exigido no executor.

Não trate toda mudança de código como uma versão de correção. Uma edição de uma linha que altera o destino de implantação padrão pode ter um grande efeito operacional. Em contrapartida, uma refatoração interna substancial pode ser compatível se o contrato documentado e o comportamento observável permanecerem estáveis. Teste os exemplos existentes e fluxos de trabalho representativos dos chamadores. Documente as restrições de plataforma conhecidas e como um consumidor pode migrar.

### Comportamento dos lançamentos imutáveis

Quando os lançamentos imutáveis estão habilitados, o fluxo de trabalho documentado pelo GitHub distingue uma tag específica de lançamento das tags que podem ser atualizadas posteriormente. Um mantenedor pode criar o lançamento imutável para um instantâneo deliberado e, depois, gerenciar os aliases principais e secundários à medida que a linha compatível evolui. Se um lançamento imutável não for usado, o processo de atualização da tag Git será diferente. Confirme as configurações do repositório antes de seguir um procedimento que force atualizações de aliases. Nunca presuma que excluir e recriar uma tag seja uma maneira inofensiva de corrigir um lançamento.

Se um alias apontar para o commit compatível mais recente, mantenha-o alinhado com o lançamento. Um alias principal deve apontar para a versão secundária ou de correção relacionada mais recente. Um alias secundário deve apontar para a versão de correção mais recente da sua linha. Automatize isso somente depois dos testes e da revisão. Restrinja quem pode mover tags e mantenha o registro do lançamento. Isso ajuda as equipes de resposta a incidentes a identificar o código executado por um fluxo de trabalho.

### Compare estratégias comuns de referência

| Referência | O que o chamador obtém | Compromisso operacional |
|---|---|---|
| SHA de commit completo | Uma identidade fixa de commit | As atualizações exigem uma alteração explícita feita pelo chamador |
| Tag de lançamento, como `v2.3.1` | Um identificador de lançamento legível | É segura somente quando as tags de lançamento são mantidas como instantâneos fixos |
| Alias principal, como `v2` | O lançamento compatível mais recente daquela linha principal | Atualizações convenientes, mas o código pode mudar sem edições no fluxo de trabalho |
| Branch, como `main` | O commit indicado atualmente pela branch | Iteração rápida, com pouca previsibilidade de lançamento para chamadores em produção |

A organização pode exigir um formato de referência por meio de políticas. Quem publica deve fornecer informações suficientes para que os consumidores cumpram esse requisito. Um repositório que fixa ações por SHA pode usar um processo revisado de atualização de dependências. Um projeto pequeno pode escolher um alias principal e acompanhar as notas de lançamento. A decisão de risco depende do contexto operacional do consumidor, não apenas da cadeia de caracteres da versão.

## Como funciona na prática

A equipe de folha de pagamento separa a renomeação incompatível de uma entrada da correção do erro na nova tentativa. Ela testa as duas mudanças com um fluxo de trabalho de referência e um chamador de homologação. A renomeação se torna um novo lançamento principal porque os fluxos de trabalho existentes passam o nome antigo da entrada. A correção da nova tentativa se torna uma versão de correção na linha compatível. As notas de lançamento explicam os nomes antigo e novo da entrada e mostram a migração.

O repositório da ação usa uma branch de lançamento para validação. Um fluxo de trabalho executa testes para o commit proposto; em seguida, a pessoa responsável pelo lançamento analisa os resultados e cria uma tag específica de lançamento. Após a publicação, essa pessoa avança o alias principal mantido para o novo lançamento compatível. Os comandos exatos dependem das configurações de lançamento do repositório, então a pessoa responsável verifica a configuração de lançamentos imutáveis antes de mover qualquer tag.

```yaml
steps:
  - name: Upload payroll artifacts
    uses: acme/build-upload@v2
    with:
      destination: payroll-staging
```

Essa referência é legível, mas o chamador aceitou a política de atualizações compatíveis do mantenedor para `v2`. Se a empresa exigir entradas imutáveis, uma revisão de atualização de dependência registra o commit selecionado. Esse fluxo de trabalho pode ser assim:

```yaml
steps:
  - name: Upload payroll artifacts
    uses: acme/build-upload@0123456789abcdef0123456789abcdef01234567
    with:
      destination: payroll-staging
```

O SHA de exemplo é ilustrativo e deve ser substituído por um commit de lançamento verificado. A equipe registra o URL do lançamento e o commit na revisão da dependência. Ela não copia um SHA não verificado de um comentário em uma discussão. Para um lançamento principal, o trabalho de migração atualiza a entrada renomeada e executa os testes do repositório chamador antes da mesclagem.

A lista de verificação do lançamento cobre a revisão do contrato, os testes nos ambientes de executor compatíveis, as notas de lançamento, a criação de um lançamento imutável quando habilitada e as atualizações de aliases. A pessoa responsável verifica se a tag aponta para o commit pretendido após a publicação. Se o alias for movido cedo demais, os chamadores poderão executar código antes de o lançamento documentado estar pronto. Se ele não for movido, os consumidores que usam o alias não receberão o lançamento compatível conforme pretendido.

Para uma correção de segurança, documente o intervalo de lançamentos afetado e o lançamento corrigido. Os consumidores que fixaram um SHA precisam de uma atualização explícita. Os consumidores que usam um alias móvel podem receber a correção em uma execução posterior, mas ainda devem consultar as notas de lançamento e confirmar se o novo comportamento é apropriado. Uma tag mutável não substitui a comunicação sobre incidentes.

:::predict Evidência: consumidores referenciam `@v2` e uma release proposta altera uma entrada obrigatória de forma incompatível com chamadores existentes. Qual ação de release preserva o contrato de versão?
Resposta: mantenha a referência `v2` em uma release compatível com versões anteriores, publique o contrato incompatível sob uma nova referência principal após revisão e comunique a alteração; consumidores que precisam de uma revisão exata podem usar um SHA completo de commit revisado.
:::

```oca-lab
{
  "id": "ghactions-l-025-release-contract",
  "type": "branch",
  "title": "Mantenha uma release incompatível da action sob um novo contrato",
  "prompt": "Use as evidências sintéticas do consumidor e da tag de release para preservar a compatibilidade.",
  "start": "breaking",
  "nodes": {
    "breaking": {
      "prompt": "Vários repositórios usam `@v2`. A release proposta da action muda uma entrada obrigatória e quebra esses chamadores. Como o publicador deve lidar com a alteração?",
      "choices": [
        {
          "label": "Mantenha o alias `v2` em uma release compatível e publique o contrato incompatível sob uma nova referência principal após a revisão.",
          "verdict": "best",
          "outcome": "Os chamadores existentes mantêm o contrato esperado, enquanto novos adotantes podem escolher a interface alterada.",
          "explain": "Uma tag faz parte da interface do consumidor; uma alteração incompatível de entrada requer um limite de versão deliberado.",
          "next": "pin"
        },
        {
          "label": "Mover `v2` para a implementação incompatível sem atualizar chamadores nem notas da release.",
          "verdict": "avoid",
          "outcome": "Workflows existentes podem falhar sem uma alteração do chamador ou um caminho de migração claro.",
          "explain": "Um alias móvel não deve alterar o contrato silenciosamente."
        }
      ]
    },
    "pin": {
      "prompt": "Um consumidor regulado exige que a revisão exata da action permaneça estável até uma atualização aprovada. Que referência o workflow deve usar?",
      "choices": [
        {
          "label": "Usar `@main` porque sempre fornece a implementação mais recente.",
          "verdict": "avoid",
          "outcome": "O código-fonte da action pode mudar sem uma edição no workflow chamador.",
          "explain": "Uma referência de branch não identifica uma revisão fixa."
        },
        {
          "label": "Use um SHA completo de commit revisado do repositório pretendido da action e atualize-o pelo processo normal de revisão de dependências.",
          "verdict": "best",
          "outcome": "O workflow solicita uma revisão exata do código-fonte e futuras alterações continuam deliberadas.",
          "explain": "Verifique a origem do SHA e mantenha as atualizações revisadas."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Chamar uma mudança incompatível de versão de correção.** Os fluxos de trabalho existentes podem falhar quando o contrato de uma entrada ou saída muda. Classifique a mudança da perspectiva do chamador e forneça um caminho de migração.
- **Presumir que uma tag com aparência de versão não pode ser movida.** Um rótulo semântico, por si só, não impõe imutabilidade. Verifique as configurações de lançamento e os controles de tags do repositório.
- **Avançar um alias antes da validação do lançamento.** Os chamadores podem executar código não revisado. Condicione a movimentação da tag à validação bem-sucedida e à aprovação do lançamento.
- **Usar `main` em produção sem um motivo.** A branch pode mudar entre execuções. Prefira uma referência de lançamento revisada ou um commit fixado que esteja de acordo com a política local.
- **Publicar notas de lançamento sem as mudanças exatas no contrato.** Os consumidores não conseguem avaliar o impacto da atualização. Liste as entradas, saídas e permissões alteradas, além das ações de migração.
- **Tratar um SHA como prova de confiabilidade.** Um SHA identifica o código, mas não comprova que ele seja seguro. Analise a procedência e o código-fonte antes de adotá-lo.
:::

:::exam-lens Foco no exame
- Classifique uma mudança como principal, secundária ou de correção com base na compatibilidade para os chamadores de fluxos de trabalho existentes.
- Explique as diferenças entre tags específicas de lançamento e aliases principais e secundários mantidos.
- Selecione uma referência de commit fixo quando a reprodutibilidade ou a política exigir isso.
- Descreva os controles de lançamento que evitam a movimentação acidental de tags.
:::

## Resumo

- O versionamento de ações comunica expectativas de compatibilidade aos consumidores de fluxos de trabalho.
- Uma tag específica de lançamento pode identificar um instantâneo fixo, enquanto um alias pode ser movido intencionalmente.
- As escolhas entre versões principais, secundárias e de correção dependem do efeito sobre os chamadores.
- Teste e revise antes de publicar ou mover uma tag mantida.
- Os consumidores escolhem entre aliases legíveis e referências de commit fixas conforme a política e o risco.
