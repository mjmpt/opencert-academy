---
id: ghc-l-5.2b
exam: github-copilot
lang: pt-br
title: Aprimoramentos de segurança e otimizações de desempenho
summary: Use o GitHub Copilot para detectar e corrigir vulnerabilidades comuns, otimizar pontos críticos algorítmicos e combinar sugestões de IA com CodeQL e benchmarking.
---

## Cenário

Durante uma auditoria pré-lançamento de um portal interno de análise, os revisores identificam dois problemas: um handler de pesquisa monta uma string SQL concatenando parâmetros de consulta e renderiza nomes de usuário usando `innerHTML`; um endpoint de relatórios em lote leva 14 segundos para processar 10.000 registros devido a loops aninhados e consultas repetidas ao banco de dados. Você precisa usar o GitHub Copilot para detectar e corrigir vulnerabilidades comuns de segurança e otimizar gargalos de desempenho, respaldando cada alteração com verificações de segurança determinísticas e benchmarks.

## O que você precisa saber

### Identificar e corrigir problemas de segurança com o Copilot

A maioria das falhas de aplicação introduzidas recentemente pertence a classes conhecidas: **cross-site scripting (XSS)**, **SQL injection**, **cross-site request forgery (CSRF)**, segredos codificados diretamente, desserialização insegura e verificações de autorização ausentes. O GitHub Copilot Chat e a revisão de código do Copilot ajudam os desenvolvedores a identificar esses padrões rapidamente e reescrever o código usando APIs seguras:

- **SQL injection**: Substitua concatenação de strings ou interpolação de templates em consultas por **consultas parametrizadas** (`$1`, `?` ou parâmetros de vinculação do ORM).
- **Cross-site scripting (XSS)**: Substitua pontos de inserção inseguros no DOM (`innerHTML`, `dangerouslySetInnerHTML`) pela atribuição segura de texto (`textContent`) ou por templates com escape no framework, e valide ou sanitize entradas não confiáveis.
- **Fortalecimento de segredos e configurações**: Mova chaves ou tokens codificados diretamente para variáveis de ambiente ou gerenciadores de segredos, imponha a verificação de TLS e aplique verificações de privilégio mínimo antes de acessar recursos do usuário.

Limite importante do GH-300: o GitHub observa explicitamente que, embora o Copilot Chat ajude a encontrar e corrigir vulnerabilidades comuns, **você não deve depender apenas do Copilot Chat para uma análise de segurança abrangente**. Sempre combine as correções do Copilot com **GitHub code scanning (CodeQL)**, **Dependabot** e **secret scanning** determinísticos.

### Sugerir otimizações de desempenho

O código existente pode passar em todos os testes funcionais e ainda falhar em escala de produção devido a:

- **Complexidade algorítmica ineficiente**: Loops aninhados que causam varreduras quadráticas `O(n^2)`, quando um **hashmap/dicionário** (consulta `O(1)`) ou um crivo matemático reduziria drasticamente o tempo de execução.
- **Computação redundante e consultas N+1**: Recalcular valores invariantes dentro de loops ou executar uma consulta SQL por iteração do loop em vez de agrupar consultas ou usar `JOIN`.
- **Alocação excessiva de memória**: Criar arrays grandes ou concatenar strings enormes na memória quando iteradores de streaming ou escritores com buffer são suficientes.

Ao pedir otimizações de desempenho ao Copilot, exija **medições antes e depois** (tempo de execução, saída do profiler ou planos de consulta `EXPLAIN ANALYZE`) e verifique se o comportamento nos casos extremos continua idêntico.

| Área de foco | Falha típica | Padrão de correção do Copilot | Verificação determinística obrigatória |
| --- | --- | --- | --- |
| XSS no frontend JS | `el.innerHTML = "Hi " + name` | Trocar por `el.textContent` ou construção segura do DOM | Análise CodeQL JS/TS e teste unitário de XSS |
| SQL injection | `"SELECT ... WHERE id = " + id` | Placeholders de consulta parametrizada + validação de entrada | Rastreamento de fluxo de dados do CodeQL e teste negativo de SQLi |
| Busca linear dentro de loop | Verificações aninhadas de pertencimento em arrays `O(n^2)` | Indexar em `Set` ou hashmap (`dict`) para consulta `O(1)` | Comparação de benchmark + testes de equivalência |
| Consultas N+1 ao banco de dados | Consultar registros filhos dentro de um loop `for` | Uma única consulta em lote `WHERE id IN (...)` ou uma consulta `JOIN` | `EXPLAIN ANALYZE` do banco de dados + teste de integração |
| Ponto crítico de números primos / computação | Divisão por tentativa ingênua para cada item | Pré-calcular usando o Crivo de Eratóstenes ou memoização | Harness de medição de tempo + verificação de paridade com a linha de base |

## Como funciona na prática

Trabalhe nos dois problemas do cenário: primeiro, o fortalecimento da segurança; depois, a refatoração mensurável do desempenho.

### Etapa 1: Corrigir XSS e SQL injection

Considere um renderizador inseguro do DOM em JavaScript e um handler SQL em Node:

```javascript
// Unsafe before
function displayUser(name) {
  const el = document.getElementById("user-banner");
  el.innerHTML = `Welcome, ${name}`;
}

async function getUserInvoices(db, userId) {
  return db.query(`SELECT id, total_cents FROM invoices WHERE user_id = '${userId}'`);
}
```

Peça ao Copilot Chat (anexando o arquivo com `#file`):

```text
Analyze #file:src/portal.js for security vulnerabilities (XSS, SQL injection, missing validation).
Explain each vulnerability briefly and provide a hardened version using safe DOM APIs and parameterized SQL queries without changing valid output.
```

O Copilot sugere substituir `innerHTML` por `textContent` (neutralizando a injeção de HTML/script) e converter a interpolação de template em parâmetros de vinculação da consulta:

```javascript
// Hardened after
function displayUser(name) {
  const el = document.getElementById("user-banner");
  el.textContent = `Welcome, ${name}`;
}

async function getUserInvoices(db, userId) {
  return db.query("SELECT id, total_cents FROM invoices WHERE user_id = $1", [userId]);
}
```

Confirme a correção executando sua verificação do CodeQL (ou o workflow de code scanning do GitHub Actions) e adicionando um teste de regressão que passe `<img src=x onerror=alert(1)>` como `name` e `' OR '1'='1` como `userId`.

### Etapa 2: Otimizar um ponto crítico de computação ou consulta

Suponha que um script de relatórios compare 50,000 registros de transações com 20,000 IDs de contas sinalizadas usando verificações aninhadas de pertencimento em listas (`if tx.account_id in flagged_list`), causando tempo de execução quadrático. Forneça ao Copilot contexto de profiling e restrições rigorosas de equivalência:

```text
Optimize #file:reports/match_flagged.py for time complexity while preserving exact output order and return schema.
Include a short timing harness using `time.perf_counter()` so I can verify speedup on 50,000 records.
```

O Copilot converte `flagged_list` em um `set` do Python (consulta via hashmap) ou em um dicionário, reduzindo a comparação de `O(n * m)` para `O(n + m)`. Execute o harness de benchmark antes e depois e compare a saída serializada em entradas de teste idênticas para comprovar que o código mais rápido produz resultados idênticos.

## Armadilhas comuns

- **Tratar a revisão de segurança do Copilot Chat como substituta do CodeQL**: O Chat pode não detectar fluxos de dados entre vários arquivos, passando por controllers, middleware e ORMs; sempre execute SAST dedicado e secret scanning.
- **Aceitar código “otimizado” sem benchmarking**: Micro-otimizações propostas por um LLM podem, às vezes, alocar *mais* memória ou prejudicar a legibilidade sem ajudar o gargalo real; meça antes e depois.
- **Alterar comportamentos sutis durante refatorações de desempenho**: Trocar uma lista por um `set` descarta duplicatas silenciosamente ou altera a ordem de iteração se você não pedir ao Copilot para preservar a ordem e a cardinalidade.
- **Esquecer que correções geradas por IA podem ser não determinísticas**: Executar o mesmo prompt de segurança duas vezes pode gerar bibliotecas de validação diferentes; padronize os sanitizers preferidos em `.github/copilot-instructions.md`.
- **Otimizar antes de fazer profiling**: Reescrever código de inicialização pouco usado enquanto ignora uma consulta SQL sem índice desperdiça esforço; inclua no prompt a saída do profiler ou de `EXPLAIN`.

## Foco do exame

- Identifique como o Copilot ajuda a detectar e corrigir vulnerabilidades comuns (**XSS**, **SQL injection**, **CSRF**, segredos codificados diretamente) usando consultas parametrizadas, APIs seguras do DOM e validação de entrada.
- Conheça o limite das verificações de segurança do Copilot Chat: ele auxilia na correção, mas o **GitHub code scanning (CodeQL)** é necessário para uma análise de segurança completa.
- Use o Copilot para **otimização de desempenho** (substituir loops aninhados por hashmaps/sets, eliminar computações redundantes, melhorar a eficiência algorítmica), com respaldo de benchmarks e testes de equivalência.

## Resumo

- O GitHub Copilot identifica falhas comuns como XSS e SQL injection e propõe correções concretas, como `textContent` e consultas parametrizadas.
- Uma garantia de segurança abrangente ainda exige code scanning determinístico (CodeQL), Dependabot e secret scanning junto com o Copilot.
- Para pontos críticos de desempenho, o Copilot recomenda estruturas de dados melhores (hashmaps, sets) e aprimoramentos algorítmicos quando recebe contexto de profiler ou medições de tempo.
- Sempre faça benchmarks antes e depois da otimização e verifique a paridade da saída com testes automatizados.
