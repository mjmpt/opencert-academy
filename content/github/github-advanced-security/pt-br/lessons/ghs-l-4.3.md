---
id: ghs-l-4.3
exam: github-advanced-security
lang: pt-br
title: "Analisando resultados de verificação de código, caminhos de fluxo de dados, ciclos de vida de alertas e Autofix"
summary: "Interprete caminhos de fluxo de dados e classificações de severidade do CodeQL, gerencie estados de ciclo de vida e descartes de alertas em pull requests e aplique Copilot Autofix com segurança."
---

:::brief Triagem de pull request durante um congelamento de release
Uma equipe de SaaS abre um pull request refatorando um endpoint de download de arquivos em Node.js duas horas antes do corte de um release. A verificação **Code scanning results / CodeQL** falha com um alerta Path Injection de severidade High (`js/path-injection`), além de um alerta ReDoS de severidade Medium (`js/polynomial-redos`). O desenvolvedor acha que o caminho do arquivo é seguro porque um auxiliar interno valida a extensão do arquivo, e quer descartar o alerta para desbloquear o merge. A revisão do rastreamento completo de fluxo de dados e da sugestão do Autofix revela por que a verificação detectou um contorno real.
:::

## Interpretando metadados, severidade e categorias de alertas

Cada alerta de verificação de código na guia **Security > Code scanning** (ou inline em um pull request) reúne metadados de regra, contexto de localização e classificações de severidade para que os revisores avaliem o impacto sem abrir uma IDE.

Cada alerta exibe:

- **Nome e ID da regra**: Por exemplo, `Uncontrolled data used in path expression` (`js/path-injection`), vinculado a tags CWE como `CWE-22` ou `CWE-73`.
- **Severidade do alerta e pontuação `security-severity`**: Consultas de segurança CodeQL carregam uma pontuação numérica `security-severity` derivada do CVSS (`0.1` a `10.0`) que mapeia para **Critical** (`9.0` a `10.0`), **High** (`7.0` a `8.9`), **Medium** (`4.0` a `6.9`) e **Low** (`0.1` a `3.9`). Consultas de qualidade de código não relacionadas à segurança (de `security-and-quality`) mapeiam para níveis de problema de workflow (**Error**, **Warning**, **Note**) em vez de severidades de segurança CVSS.
- **Categoria e ferramenta**: Identifica qual analisador e qual `category` de workflow (por exemplo, `CodeQL /language:javascript-typescript` ou `Trivy`) relatou a descoberta, junto ao branch em que o alerta está ativo.

Quando **conjuntos de regras de proteção de verificação de código (code scanning protection rulesets)** ou configurações de branch do repositório estão ativos, alertas que atingem o limite configurado (como **Security alerts: High or higher** ou **All alerts**) fazem com que a verificação `Code scanning results` do pull request falhe e bloqueie o merge até serem corrigidos ou descartados formalmente.

## Rastreando percepções da análise de fluxo de dados

A visão diagnóstica de maior valor do CodeQL é **Show paths** em alertas de rastreamento de contaminação (taint tracking). Em vez de mostrar apenas a linha onde uma função perigosa é executada, o CodeQL renderiza um **grafo de fluxo de dados** passo a passo entre arquivos e funções auxiliares:

1. **Origem (Source)**: Onde uma entrada não confiável entra na aplicação, como `req.query.reportId` em um manipulador de rota Express.
2. **Etapas intermediárias (propagadores)**: Atribuições de variáveis, encapsulamentos de propriedades de objetos, interpolações de strings ou valores de retorno de funções auxiliares que transportam a contaminação entre módulos sem neutralizá-la.
3. **Destino (Sink)**: A API sensível onde os dados contaminados disparam uma exploração, como `res.sendFile(fullPath)` ou `fs.readFileSync(target)`.

```javascript
// Source: req.query.file (line 14 in routes/export.js)
function buildExportPath(fileName) {
  if (!fileName.endsWith(".csv")) {
    throw new Error("Invalid format");
  }
  // Propagator: path.join resolves "../" segments without confining to baseDir
  return path.join("/srv/exports", fileName);
}

// Sink: res.sendFile receives "../../etc/passwd?.csv" or "../../secrets.csv"
app.get("/download", (req, res) => {
  const safeName = buildExportPath(req.query.file);
  res.sendFile(safeName);
});
```

No cenário de congelamento de release, clicar em **Show paths** mostra imediatamente por que a verificação `.endsWith(".csv")` não impediu o alerta: um invasor enviando `../../config/keys.csv` passa na validação de extensão, e `path.join("/srv/exports", "../../config/keys.csv")` sai de `/srv/exports` para `/config/keys.csv`. Como o CodeQL modela `path.resolve` + `startsWith(baseDir + path.sep)` (ou verificações de contenção com `fs.realpathSync`) como **sanitizadores** reconhecidos, apenas adicionar uma verificação de prefixo canônico interrompe o caminho de contaminação e resolve o alerta.

:::exam-lens Lendo caminhos de fluxo de dados na triagem
Quando um cenário do exame pergunta como um desenvolvedor pode confirmar se um alerta de injeção ou travessia do CodeQL é um positivo verdadeiro ou um falso positivo entre múltiplas funções auxiliares, a capacidade chave é inspecionar **Show paths** (o rastreamento de fluxo de dados da origem ao destino). Verificar apenas a linha do sink oculta validações a montante ou ausência de sanitização.
:::

## Ciclo de vida, estados e descarte responsável de alertas

O GitHub acompanha cada alerta de verificação de código através de três estados de ciclo de vida:

| Estado | Como o alerta entra neste estado | Efeito nas verificações de PR e reaparecimento |
|---|---|---|
| **`open`** | Detectado em um branch ou pull request analisado | Bloqueia o merge do PR se a severidade corresponder ao limite do conjunto de regras |
| **`fixed`** | Varredura subsequente no mesmo branch/categoria não detecta mais o alerta (ou o código é removido) | Fechado automaticamente pelo GitHub; libera a verificação bloqueante |
| **`dismissed`** | Fechado manualmente por usuário autorizado com motivo documentado (ou aprovado sob descarte delegado) | Libera a verificação do PR para aquela impressão digital do alerta; permanece oculto no filtro padrão `open` salvo se reaberto |

O GitHub exige selecionar um de três motivos de descarte (dismissal reasons) sempre que um alerta é descartado:

1. **`False positive`**: O alerta não representa uma vulnerabilidade real (por exemplo, uma função sanitizadora personalizada neutraliza a entrada antes do sink e o CodeQL ainda não modela esse sanitizador personalizado).
2. **`Won't fix` (ou risco aceitável / não usado em contexto de produção)**: O comportamento é intencional ou mitigado por controles compensatórios, e a equipe aceita formalmente o risco.
3. **`Used in tests`**: O padrão sinalizado existe estritamente em fixtures de teste, servidores simulados (mock) ou estruturas de benchmark que nunca vão para produção.

Descartar um alerta em um pull request o suprime na visualização de alertas daquele branch e, se o **descarte delegado de alertas (delegated alert dismissal)** estiver habilitado no repositório ou na organização, um desenvolvedor com acesso de escrita só pode enviar uma *solicitação de descarte* que um Security Manager ou revisor designado deve aprovar antes que a verificação do PR fique verde. Se alguém posteriormente excluir acidentalmente a correção do alerta ou reintroduzir exatamente a mesma descoberta após ela ter sido marcada como `fixed`, o GitHub **reabre** o alerta (ou cria um novo alerta se a impressão digital mudou) na varredura seguinte.

:::warning Descartando alertas sem verificação da causa raiz
Marcar um positivo verdadeiro como `False positive` apenas para limpar uma verificação vermelha de pull request deixa a vulnerabilidade subjacente em produção e a remove dos painéis padrão `open` do Security Overview. Sempre verifique o rastreamento de fluxo de dados, corrija positivos verdadeiros no código e registre um comentário explícito de justificativa em `dismissed_comment` sempre que descartar um alerta como `Used in tests` ou `Won't fix`.
:::

## Acelerando a remediação com Copilot Autofix e Agentic Autofix

Quando o CodeQL gera um alerta em uma linguagem suportada, o **Copilot Autofix** usa o contexto de fluxo de dados do CodeQL combinado com raciocínio de modelo de linguagem grande para gerar uma remediação concreta diretamente dentro da conversa do pull request ou da visualização do alerta.

Cada sugestão do Autofix inclui:

- **Uma explicação em linguagem clara** descrevendo por que a vulnerabilidade é explorável e como a edição de código proposta bloqueia o caminho de ataque.
- **Uma pré-visualização de diff multi-arquivo** mostrando edições exatas de linha (por exemplo, trocar concatenação de strings por consultas SQL parametrizadas ou adicionar verificações canônicas de contenção `path.resolve`) na origem, em auxiliares intermediários ou em importações de dependências (`package.json`, `pom.xml`) caso uma biblioteca auxiliar seja necessária.
- **Controles de um clique `Commit suggestion` ou `Edit`** para que o desenvolvedor revise o patch, ajuste nomenclatura de variáveis ou tratamento de erros se necessário, faça commit no branch do PR e deixe a próxima execução do CodeQL confirmar que o alerta transiciona para `fixed`.

Para remediação de backlog fora de pull requests ativos, o **Agentic Autofix** estende esse fluxo: um engenheiro ou Security Manager pode atribuir um ou mais alertas CodeQL abertos (frequentemente agrupados dentro de uma **campanha de segurança (security campaign)**) ao Copilot, que analisa o contexto do repositório, valida testes/builds quando disponíveis e abre um pull request em rascunho (draft) com a remediação proposta para revisão humana.

:::predict Preveja antes de verificar: o Copilot Autofix propõe um commit no PR #88 que adiciona validação de contenção `path.resolve`. Você clica em **Commit suggestion**. O alerta CodeQL transiciona imediatamente para `fixed` no instante em que o commit entra?
**Não.** Fazer commit de um patch do Autofix atualiza o branch e aciona uma nova execução do workflow de pull request. O alerta transiciona para `fixed` (e libera a verificação do pull request) apenas depois que o **CodeQL conclui a nova varredura** do commit atualizado e confirma que o caminho da vulnerabilidade desapareceu. Além disso, o Copilot Autofix pode ocasionalmente introduzir regressões lógicas sutis ou perder casos de borda de regras de negócio, portanto os desenvolvedores devem sempre revisar o diff e executar testes unitários antes do merge.
:::

Retornando ao pull request do congelamento de release, o engenheiro inspeciona **Show paths**, vê que `path.join` ainda permite travessia `../` além da verificação `.csv`, rejeita o descarte prematuro, aplica e revisa a verificação de contenção `path.resolve` do Copilot Autofix e acompanha a varredura CodeQL subsequente marcar `js/path-injection` como resolvido para que o release seja publicado com segurança.
