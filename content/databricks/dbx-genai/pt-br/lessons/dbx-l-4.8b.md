---
id: dbx-l-4.8b
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-4.8
lang: pt-br
title: Tipos de índice AI Search e sincronização em profundidade
summary: Delta Sync computado pela plataforma serve a texto governado que muda ao longo do tempo. Vetores autogerenciados deslocam propriedade
  de embedding para o pipeline da equipe. Acesso direto torna o chamador responsável pela manutenção do índice. Alinhamento de espaço vetorial
  entre consultas e vetores guardados é obrigatório. Falhas de atualidade decorrem de deveres não donos de sincronização e exclusão.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/ai-search/ai-search
  title: Databricks AI Search (Databricks docs)
  checked: 2026-12-10
  expect:
  - Databricks AI Search
  - Delta Sync Index
- url: https://docs.databricks.com/aws/en/ai-search/create-ai-search
  title: Create AI Search endpoints and indexes (Databricks docs)
  checked: 2026-12-10
  expect:
  - Create AI Search endpoints and indexes
  - Delta Sync Index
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
Três índices servem três corpora. Manuais internos mudam diariamente e devem permanecer frescos automaticamente. Um catálogo parceiro chega como vetores pré-computados todas as noites. Um protótipo de laboratório precisa de upserts manuais enquanto experimentos executam. A equipe deve escolher padrões de índice e sincronização por corpus, em vez de forçar um padrão em toda parte, e declarar o dever de atualização que cada padrão cria.
:::

## O que você precisa saber

### Delta Sync com embeddings da plataforma serve a tabelas governadas de texto

Neste padrão, a tabela de origem guarda texto, a criação do índice nomeia um endpoint de modelo de embedding e a plataforma computa vetores enquanto um pipeline de sincronização mantém o índice alinhado a mudanças na origem. A equipe é dona de qualidade da origem, chaves e escolha do endpoint de embedding. Atualidade segue atualizações de origem sob o comportamento acionado do pipeline. Este é o modelo mental padrão para as tabelas de fragmentos construídas no domínio dois. Enunciados de exame que descrevem tabelas de texto que devem permanecer pesquisáveis conforme documentos mudam apontam para este padrão. Deveres operacionais são governança de origem, disciplina de chaves e reconstruções quando escolhas de embedding mudam.

### Delta Sync com vetores autogerenciados serve a pipelines pré-computados

Aqui a tabela de origem já carrega colunas vetoriais computadas pelo próprio pipeline da equipe, talvez com um modelo especializado de embedding que o endpoint da plataforma não oferece. O índice sincroniza esses vetores e metadados de texto para a estrutura pesquisável. Propriedade muda: a equipe agora é dona de computação de embedding, versionamento de modelo e qualidade da coluna vetorial, enquanto a plataforma é dona de serviço e mecânica de sincronização. O descompasso perigoso é vetores do lado de consulta computados com um modelo diferente dos vetores guardados. Esse descompasso deve ser evitado por disciplina de configuração e testado com consultas rotuladas. Enunciados que declaram vetores chegando pré-computados descrevem precisamente esta divisão de propriedade.

### Acesso direto a vetores coloca deveres de atualização no chamador

Padrões de acesso direto exigem que a aplicação mantenha conteúdos do índice deliberadamente, inserindo, atualizando e excluindo vetores pelo cliente conforme estado externo muda. Alinhamento automático com uma tabela de origem está ausente, então atualidade é tão boa quanto código de atualização e agenda do chamador. O padrão serve a protótipos e armazenamentos vetoriais de propriedade externa onde sincronização automática não tem a que anexar. Ele também concentra modos de falha no código do chamador: exclusões perdidas ressuscitam evidência morta e upserts duplicados corrompem classificação. Enunciados de exame que descrevem deveres manuais de manutenção e fluxos de dados de protótipo apontam para este padrão e esperam que seus riscos sejam nomeados junto com sua flexibilidade.

### Índices full text e híbridos mudam o contrato de consulta

Alguns índices servem busca full text estilo palavras-chave sobre colunas sincronizadas de texto, em vez de similaridade vetorial, e chamadas de consulta podem pedir comportamento híbrido que combina sinais vetorial e de palavras-chave. Parâmetros de criação como subtipo de índice e colunas a sincronizar definem esse contrato, e parâmetros de consulta como tipo de consulta o selecionam em tempo de execução. Um desenho que precisa de correspondência exata de termos para códigos e identificadores deve declarar onde correspondência lexical acontece, em vez de presumir que vetores a tratam. Orientação de qualidade de recuperação cobre escolhas híbridas e filtragem por metadados como alavancas de ajuste. Combinar subtipo de índice com necessidades de consulta faz parte da configuração, coberta ao lado na lição seguinte.

## Como funciona na prática

O exemplo lista os três padrões de propriedade como dados que uma revisão de desenho pode verificar por corpus. Cada linha atribui quem computa vetores e quem deve lembrar atualizações.

```python
PATTERNS = {
    'delta sync platform embeddings': 'platform computes vectors, sync follows source',
    'delta sync self managed vectors': 'team computes vectors, index syncs stored vectors',
    'direct vector access': 'caller maintains index contents explicitly',
}
```

Atribua cada corpus do cenário a uma linha. Manuais são texto governado mudando diariamente, então Delta Sync computado pela plataforma serve e deveres de sincronização ficam com o pipeline da plataforma. O catálogo parceiro chega pré-computado, então vetores autogerenciados servem e a equipe é dona da proveniência de embedding. O protótipo de laboratório vive fora de tabelas governadas, então acesso direto serve honestamente a seus deveres exploratórios, risco de exclusão perdida incluído. Forçar um padrão nos três corpora atribuiria propriedade erroneamente em algum lugar. Questões de exame apresentam exatamente corpora mistos assim e recompensam raciocínio de propriedade por corpus. Declare quem computa vetores, quem sincroniza e quem exclui, para cada índice separadamente.

Exercícios de exclusão merecem prática agendada para cada padrão de sincronização. Remova um documento de teste da origem, execute os deveres do padrão para aquela classe de índice e consulte até o conteúdo estar provadamente ausente, registrando quanto cada padrão levou para convergir. Padrões automáticos de sincronização devem convergir por seus pipelines, enquanto padrões de acesso direto convergem apenas quando o código de exclusão do chamador executa corretamente. O exercício expõe erros de exclusão perdida e surpresas de réplica obsoleta enquanto o documento é sintético. Prontidão para takedown legal do domínio cinco depende de este exercício ser tedioso. Enunciados de exame sobre conteúdo retirado ainda recuperado perguntam se deveres de exclusão foram alguma vez ensaiados para o padrão escolhido.

### Comparação

| Padrão | Dono do vetor | Dono do dever de atualização |
| --- | --- | --- |
| Delta Sync, embeddings da plataforma | Plataforma, a partir do endpoint nomeado de embedding | Pipeline de sincronização segue a tabela de origem |
| Delta Sync, vetores autogerenciados | Pipeline da equipe escreve colunas vetoriais | Equipe recomputa vetores, sincronização segue a origem |
| Acesso direto a vetores | Aplicação chamadora ou código de protótipo | Chamador faz upserts e exclusões explicitamente |

Garantias de atualidade seguem propriedade. Padrões automáticos de sincronização e padrões manuais falham de modos diferentes.

Uma correção na fonte altera a data de uma política de maio para junho. Registre a hora do commit da fonte e verifique qual processo de atualização deve tornar a mudança pesquisável. Em um índice sincronizado, inspecione a última sincronização bem-sucedida e sua cobertura. Em um índice gerenciado diretamente, inspecione o resultado da gravação desse documento pela aplicação. Consulte a chave corrigida e um trecho distinto que não mudou. O primeiro teste verifica a propagação; o segundo confirma que a atualização não afetou um registro vizinho.

:::predict Os manuais mudam diariamente, um catálogo de parceiro chega com vetores pré-calculados toda noite e um laboratório precisa de upserts manuais. Os três índices devem usar o mesmo padrão de sincronização?
Não. Combine o tipo de índice e a sincronização com a origem e as necessidades de atualização: Delta Sync controlado para manuais baseados em tabela, o padrão de acesso direto compatível para vetores pré-calculados e upserts deliberados para experimentos. Verifique a prontidão e as atualizações.
:::

:::warning Armadilhas comuns
- Forçar um padrão de índice em corpora com realidades diferentes de propriedade vetorial.
- Computar vetores de consulta com um modelo diferente dos vetores autogerenciados guardados.
- Presumir que índices de acesso direto permanecem frescos sem exclusões mantidas pelo chamador.
- Escolher embeddings da plataforma para um corpus cujos vetores especializados já existem.
- Ignorar contratos híbridos e full text quando identificadores exatos devem corresponder lexicalmente.
:::

:::exam-lens Foco do exame
- Atribua a cada corpus um padrão de sincronização por propriedade vetorial e dever de atualização.
- Mantenha embedding do lado de consulta alinhado à proveniência de vetores guardados.
- Nomeie riscos de exclusão perdida e upsert duplicado para padrões de acesso direto.
- Combine contratos full text, vetorial ou híbrido com as necessidades de consulta declaradas.
:::

## Resumo

- Delta Sync computado pela plataforma serve a texto governado que muda ao longo do tempo.
- Vetores autogerenciados deslocam propriedade de embedding para o pipeline da equipe.
- Acesso direto torna o chamador responsável pela manutenção do índice.
- Alinhamento de espaço vetorial entre consultas e vetores guardados é obrigatório.
- Falhas de atualidade decorrem de deveres não donos de sincronização e exclusão.
