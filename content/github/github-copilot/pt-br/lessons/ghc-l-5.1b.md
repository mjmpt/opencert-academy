---
id: ghc-l-5.1b
exam: github-copilot
lang: pt-br
title: Gerando dados de exemplo e modernizando código legado
summary: Gere conjuntos de dados sintéticos com segurança e modernize ou traduza bases de código legadas de forma incremental com GitHub Copilot e proteções de testes.
---

## Cenário

Uma equipe de plataforma de varejo mantém dois artefatos que geram muito atrito: um utilitário CLI em Perl de 15 anos que valida arquivos de texto de inventário e um monólito legado em Python 2/Flask que precisa migrar gradualmente para TypeScript sem interromper os lançamentos semanais de funcionalidades. Ao mesmo tempo, a equipe de QA precisa de conjuntos de dados realistas de seed em JSON e SQL, que cubram endereços internacionais, datas de casos extremos e totais de pedidos nos limites, sem nunca tocar em dados de clientes de produção. Você precisa de um fluxo de trabalho seguro para gerar dados de exemplo e modernizar sistemas legados com GitHub Copilot.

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

## Armadilhas comuns

- **Colar linhas reais de produção e pedir “mais dados de exemplo como estes”**: Copiar PII de produção ou registros financeiros para o chat cria exposição a riscos de privacidade e conformidade; use prompts baseados em schemas e restrições sintéticas.
- **Tentar uma reescrita big bang em um único prompt ou pull request**: Reescritas enormes misturam mudanças de arquitetura com erros de tradução e se tornam impossíveis de revisar com segurança.
- **Misturar o redesenho com a tradução**: Alterar a lógica de negócio ou os formatos das APIs enquanto traduz linguagens quebra os testes de paridade e oculta regressões.
- **Esquecer verificações de segurança de casos extremos durante a tradução de código legado**: Scripts legados frequentemente contêm verificações específicas contra path traversal ou arquivos binários; confirme que cada proteção permanece na tradução.
- **Modernizar sem testes end-to-end implementados**: Sem testes de integração automatizados bloqueando merges, desvios sutis de comportamento chegam à produção sem serem percebidos.

## Foco do exame

- Saiba como criar prompts para o Copilot gerar **dados de exemplo sintéticos** com schemas e restrições para casos-limite, sem expor PII real.
- Entenda as práticas recomendadas para **tradução de código** (preservar funcionalidades exatas, semântica de erros e verificações de segurança; verificar com testes de paridade).
- Lembre-se dos princípios do GitHub para **modernização de sistemas legados** incremental: `REWRITE_PLAN.md`, **“traduzir primeiro, redesenhar depois”**, pull requests pequenos e graduais com wrappers finos, testes de CI automatizados e regras de branch.

## Resumo

- Gere fixtures de teste, mocks JSON e seeds SQL diretamente dos schemas e das regras para casos extremos, usando somente valores sintéticos.
- Traduza scripts legados independentes especificando paridade rigorosa de comportamento, convenções da linguagem de destino e verificação automatizada lado a lado.
- Modernize grandes bases de código legadas de forma incremental: traduza primeiro, mantenha o comportamento idêntico por trás de wrappers finos e exija testes automatizados e revisão humana em cada pull request.
