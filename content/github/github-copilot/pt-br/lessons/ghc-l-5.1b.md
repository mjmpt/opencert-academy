---
id: ghc-l-5.1b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-5.1
lang: pt-br
title: Gerando dados de exemplo e modernizando código legado
summary: Gere conjuntos de dados sintéticos com segurança e modernize ou traduza bases de código legadas de forma incremental com GitHub Copilot
  e proteções de testes.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/tutorials/automate-workflows/modernize-legacy-code
  title: Rewrite a large app in a new language with AI (GitHub Docs)
  checked: 2026-12-18
  expect:
  - rewrite_plan.md
  - translate first, redesign later
  - github actions tests
- url: https://docs.github.com/en/copilot/tutorials/copilot-cookbook/refactor-code/translate-code
  title: Translating code to a different programming language (GitHub Docs)
  checked: 2026-12-18
  expect:
  - translate code
  - perl
  - typescript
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
Uma equipe de plataforma de varejo mantém dois artefatos que geram muito atrito: um utilitário CLI em Perl de 15 anos que valida arquivos de texto de inventário e um monólito legado em Python 2/Flask que precisa migrar gradualmente para TypeScript sem interromper os lançamentos semanais de funcionalidades. Ao mesmo tempo, a equipe de QA precisa de conjuntos de dados realistas de seed em JSON e SQL, que cubram endereços internacionais, datas de casos extremos e totais de pedidos nos limites, sem nunca tocar em dados de clientes de produção. Você precisa de um fluxo de trabalho seguro para gerar dados de exemplo e modernizar sistemas legados com GitHub Copilot.
:::

## O que você precisa saber

### Gerar dados de exemplo realistas com segurança

Desenvolvedores e testadores frequentemente perdem horas criando manualmente payloads JSON, fixtures CSV ou scripts de seed para bancos de dados. GitHub Copilot é excelente para gerar dados sintéticos estruturados quando recebe um prompt com um schema claro e requisitos para casos extremos:

- **Geração sintética com foco em privacidade**: Nunca cole PII de clientes reais, dumps de produção ou registros financeiros confidenciais em prompts para criar fixtures de teste. Em vez disso, forneça apenas o **schema** (interface TypeScript, instrução SQL `CREATE TABLE`, JSON Schema ou definição OpenAPI) e peça ao Copilot para sintetizar registros fictícios.
- **Cobertura de casos-limite nas fixtures**: Peça explicitamente formas complexas: campos opcionais vazios, caracteres UTF-8 multibyte, timestamps de dias bissextos, limites numéricos zero ou máximos e linhas malformadas para testes negativos.
- **Consistência entre formatos**: Em uma única etapa, o Copilot pode gerar seeds SQL `INSERT` correspondentes, respostas JSON simuladas e arquivos de teste CSV a partir da mesma definição de entidade.

### Traduzir código legado independente

Para utilitários autocontidos (por exemplo, migrar um script legado em Perl ou Bash para Python ou TypeScript porque poucos engenheiros mantêm a linguagem antiga), o Copilot traduz sintaxe e semântica rapidamente quando recebe requisitos claros de paridade:

1. **Preservar o comportamento exato e a semântica dos erros**: Instrua explicitamente o Copilot a manter idênticos os dados de entrada, os códigos de saída, as mensagens de erro e o tratamento de casos extremos, como detecção de arquivos binários ou validação de caminhos.
2. **Adotar as convenções e os tipos da linguagem de destino**: Peça tipos estritos (interfaces TypeScript, dicas de tipo em Python) e equivalentes da biblioteca padrão, em vez de uma tradução literal linha por linha que ignore a segurança da linguagem de destino.
3. **Verificar a paridade com testes lado a lado**: Execute tanto o script legado quanto o script traduzido com as mesmas fixtures válidas e inválidas e compare stdout, stderr e os códigos de saída.

### Modernizar aplicações legadas grandes de forma incremental

Reescrever uma base de código de produção grande de uma só vez (“reescrita big bang”) quase sempre paralisa o trabalho ou interrompe o lançamento de funcionalidades. O fluxo de trabalho de modernização documentado pelo GitHub usa uma **abordagem incremental com testes como requisito**:

- **Traduzir primeiro, redesenhar depois**: Mantenha APIs externas, comportamento e algoritmos idênticos durante a migração para não misturar o redesenho do comportamento com a tradução da linguagem.
- **Usar um arquivo de plano estruturado (`REWRITE_PLAN.md`)**: Acompanhe os módulos a converter, as convenções de destino e regras explícitas (“reescreva somente a parte designada; substitua a implementação antiga por um wrapper fino que chame o código novo”).
- **Exigir CI automatizada e regras de branch**: Testes end-to-end e de integração existentes no GitHub Actions são executados em cada pull request, e regras de proteção de branch bloqueiam merges até que os testes passem e um engenheiro revise o diff.
- **Lidar com frameworks e versões obsoletos**: Ao atualizar versões de frameworks (por exemplo, de Java 8 para Java 21 ou de .NET Framework para .NET moderno), combine fluxos de trabalho de IDE/agente com restrições explícitas sobre a versão de destino em `.github/copilot-instructions.md`.

| Tarefa | Escopo | Estratégia principal para Copilot | Proteção essencial |
| --- | --- | --- | --- |
| Geração de dados de exemplo | Fixtures, seeds SQL, APIs simuladas | Forneça schema + critérios para casos-limite (`null`, UTF-8, valores máximos) | Nunca forneça PII de produção; valide em relação ao schema |
| Tradução de código em arquivo único | Scripts legados em Perl, Bash ou Python 2 | Exija paridade exata de comportamento + tipos idiomáticos da linguagem de destino | Comparação lado a lado com teste de referência (stdout/código de saída) |
| Modernização de aplicação grande | Migração de monólito com vários módulos | Partes incrementais via `REWRITE_PLAN.md` + wrappers finos | Suíte de testes end-to-end de CI + regras de branch + revisão humana |

## Como funciona na prática

Primeiro, gere dados de exemplo sintéticos com segurança a partir de um schema, sem expor registros reais de clientes:

```text
Using the schema in #file:db/schema/orders.sql, generate 8 SQL INSERT statements and matching JSON API test fixtures.
Include:
- 2 normal multi-line-item orders in USD and EUR.
- 2 orders with null optional discount codes and UTF-8 customer names (no real names; use fictional placeholders).
- 2 boundary orders: one with total_cents = 0 and one at maximum integer price.
- 2 malformed JSON payloads (negative quantity, invalid ISO currency) for negative validation tests.
```

Em seguida, traduza um script legado mantendo rigorosas as verificações de paridade:

```text
Convert #file:scripts/legacy_count.pl from Perl to TypeScript (Node.js 22 with strict types).
Requirements:
- Preserve exact path-validation checks, binary-file rejection, and stdout/error messages.
- Use Node `fs/promises` and `path` modules instead of external npm packages.
- Write a verification shell script that runs both the Perl script and compiled TypeScript version on 4 test files (missing, binary, empty, multi-line) and compares outputs.
```

Por fim, para uma reescrita legada com vários módulos, faça commit de um `REWRITE_PLAN.md` na raiz do repositório para que agentes do Copilot ou desenvolvedores convertam um pequeno módulo por pull request:

```markdown
# Rewrite plan: Python to TypeScript

## Rules
- Translate first, redesign later: preserve API payloads, status codes, and edge-case rounding.
- Rewrite one module per PR; keep a thin compatibility wrapper until callers migrate.
- Do not mix unrelated bug fixes or schema changes into translation PRs.
- Every PR must pass `npm test` and existing end-to-end integration checks before human review.
```

Ao isolar cada parte migrada atrás de um wrapper fino e executar os testes de integração existentes em cada pull request, a equipe continua lançando novas funcionalidades enquanto reduz com segurança o código legado.

### Diagnóstico guiado: manter os dados de teste gerados dentro do esquema

Dados de exemplo gerados só são úteis quando testam a interface pretendida. A solicitação do exemplo define uma estrutura, expectativas de moeda, categorias de pedidos e casos inválidos. Separe registros válidos dos deliberadamente malformados para que um teste não use acidentalmente uma quantidade negativa como pedido normal. Dê uma função clara a cada fixture, como um pedido válido em USD, outro válido em EUR, um campo opcional ausente ou uma string de moeda inválida. Depois, verifique quais registros devem ser aceitos e quais devem gerar um erro de validação.

Para traduzir código legado, crie um pequeno conjunto sintético de referência antes de pedir uma reescrita. Inclua entrada comum e vazia, um caminho inexistente e um caso de arquivo binário se o utilitário atual processar arquivos. Compare o status de saída, a saída padrão, a saída de erro padrão e os dados resultantes, não apenas se o programa novo compila. Preserve as verificações de caminho e a ordem quando os consumidores dependerem delas. Se o formato de saída ou o comportamento de erro precisar mudar, documente a alteração e atualize deliberadamente os fixtures esperados.

A modernização fica mais fácil em etapas pequenas. Primeiro, peça uma tradução que preserve o comportamento atual e execute o conjunto de referência. Só depois de confirmar a paridade a equipe deve considerar uma limpeza separada. Isso facilita atribuir regressões. Mantenha os fixtures sintéticos e evite copiar nomes de clientes, identificadores de contas ou registros de produção para os prompts.

:::predict Evidência: um fixture gerado e marcado como válido contém quantity -2, mas a solicitação reserva quantidades negativas para cobertura de entradas malformadas. O teste passa porque só verifica se o JSON é analisável. O que a pessoa revisora deve fazer?
Não confunda análise sintática com validação do esquema. Mova a quantidade negativa para um fixture explicitamente inválido, verifique o resultado de validação esperado e adicione um registro realmente válido com quantidade positiva. Confira todo o esquema obrigatório e os resultados esperados antes de usar o fixture para avaliar uma tradução ou implementação.
:::

```oca-lab
{
  "id": "ghc-5-1b-legacy-parity",
  "type": "branch",
  "title": "Preservar o comportamento legado durante a tradução",
  "prompt": "Evidência sintética de migração: um utilitário legado retorna linhas na ordem de entrada, informa um arquivo ausente em stderr com um status de saída diferente de zero e ignora a entrada binária. A tradução compila, mas o teste verifica apenas um arquivo de texto comum. Escolha a próxima etapa de revisão e, em seguida, as evidências de paridade.",
  "trademark": "Exercício ilustrativo de fluxo de trabalho do GitHub Copilot com evidências sintéticas da equipe.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A tradução compila, mas tem apenas um teste com arquivo comum. O que deve acontecer antes da modernização?",
      "choices": [
        {
          "label": "Aprovar porque compilar prova que o comportamento é equivalente.",
          "verdict": "avoid",
          "outcome": "A compilação não compara os resultados observáveis nem os casos de falha.",
          "explain": "Use evidências de paridade, não apenas a compilação."
        },
        {
          "label": "Reescrever a interface e as mensagens de erro antes de registrar o comportamento antigo.",
          "verdict": "avoid",
          "outcome": "Alterar o contrato primeiro dificulta determinar se a tradução preservou a paridade.",
          "explain": "Separe a tradução das alterações intencionais."
        },
        {
          "label": "Criar um conjunto sintético de referência para casos comuns, vazios, de caminho inexistente e binários.",
          "verdict": "best",
          "outcome": "O conjunto exercita os comportamentos indicados antes de começar a limpeza.",
          "explain": "Defina primeiro o comportamento esperado de cada caso.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "O conjunto de referência está pronto. Qual comparação fornece evidências relevantes de paridade?",
      "choices": [
        {
          "label": "Comparar apenas a saída bem-sucedida para o arquivo comum.",
          "verdict": "avoid",
          "outcome": "Isso deixa de fora a ordem da saída, os erros e os casos ausente e binário.",
          "explain": "Um caminho feliz não comprova paridade."
        },
        {
          "label": "Comparar o tamanho do código-fonte e os nomes das variáveis.",
          "verdict": "avoid",
          "outcome": "A semelhança textual não comprova comportamento equivalente.",
          "explain": "Compare os resultados, não a aparência do código."
        },
        {
          "label": "Comparar o status de saída, stdout, stderr e os dados resultantes de cada caso.",
          "verdict": "best",
          "outcome": "A comparação cobre o comportamento observável indicado nas evidências sintéticas.",
          "explain": "Use fixtures idênticos nas duas versões."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Colar linhas reais de produção e pedir “mais dados de exemplo como estes”**: Copiar PII de produção ou registros financeiros para o chat cria exposição a riscos de privacidade e conformidade; use prompts baseados em schemas e restrições sintéticas.
- **Tentar uma reescrita big bang em um único prompt ou pull request**: Reescritas enormes misturam mudanças de arquitetura com erros de tradução e se tornam impossíveis de revisar com segurança.
- **Misturar o redesenho com a tradução**: Alterar a lógica de negócio ou os formatos das APIs enquanto traduz linguagens quebra os testes de paridade e oculta regressões.
- **Esquecer verificações de segurança de casos extremos durante a tradução de código legado**: Scripts legados frequentemente contêm verificações específicas contra path traversal ou arquivos binários; confirme que cada proteção permanece na tradução.
- **Modernizar sem testes end-to-end implementados**: Sem testes de integração automatizados bloqueando merges, desvios sutis de comportamento chegam à produção sem serem percebidos.
:::

:::exam-lens Foco do exame
- Saiba como criar prompts para o Copilot gerar **dados de exemplo sintéticos** com schemas e restrições para casos-limite, sem expor PII real.
- Entenda as práticas recomendadas para **tradução de código** (preservar funcionalidades exatas, semântica de erros e verificações de segurança; verificar com testes de paridade).
- Lembre-se dos princípios do GitHub para **modernização de sistemas legados** incremental: `REWRITE_PLAN.md`, **“traduzir primeiro, redesenhar depois”**, pull requests pequenos e graduais com wrappers finos, testes de CI automatizados e regras de branch.
:::

## Resumo

- Gere fixtures de teste, mocks JSON e seeds SQL diretamente dos schemas e das regras para casos extremos, usando somente valores sintéticos.
- Traduza scripts legados independentes especificando paridade rigorosa de comportamento, convenções da linguagem de destino e verificação automatizada lado a lado.
- Modernize grandes bases de código legadas de forma incremental: traduza primeiro, mantenha o comportamento idêntico por trás de wrappers finos e exija testes automatizados e revisão humana em cada pull request.
