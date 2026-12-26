---
id: dbx-l-6.5
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-6.5
lang: pt-br
title: Usar recursos do Databricks para controlar custos de LLM
summary: O controle de custo começa com atribuição por causa e identidade. Disciplina de contexto, histórico e profundidade reduz tokens de prompt
  com segurança. Tempestades de novas tentativas sinalizam defeitos de confiabilidade que multiplicam gasto. Limites de taxa contêm explosões
  por identidade sem punir usuários legítimos. Métricas de verificação provam que cada alavanca tratou sua causa atribuída.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/machine-learning/foundation-model-apis
  title: Databricks Foundation Model APIs (Databricks docs)
  checked: 2026-12-10
  expect:
  - Foundation Model APIs
- url: https://docs.databricks.com/aws/en/ai-gateway/configure-ai-gateway-endpoints
  title: Governance for model serving endpoints (Databricks docs)
  checked: 2026-12-10
  expect:
  - Enable inference tables
  - Rate limits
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
O gasto em tokens de um assistente de chat triplica em um mês. O tráfego cresceu modestamente, mas o suporte encontra contextos recuperados longos, tempestades de novas tentativas após falhas de formato e um trabalho de notebook martelando um endpoint caro. O financeiro exige controle. O engenheiro deve usar visibilidade de custo e recursos governantes do Databricks para atribuir gasto corretamente e aplicar a alavanca correspondente por causa.
:::

## O que você precisa saber

### Atribua gasto antes de aplicar alavancas

O controle de custo começa com atribuição: quais endpoints, cargas, usuários ou trabalhos e formatos de pedido consumiram os tokens? A visibilidade de uso por tabelas de endpoint e gateway, das lições de gateway do domínio seis, separa tráfego interativo de trabalhos em lote e novas tentativas de primeiras tentativas. O cenário contém três causas distintas com três alavancas distintas. Contextos longos apontam para profundidade de recuperação e disciplina de prompt. Tempestades de novas tentativas apontam para confiabilidade de formato. O trabalho de notebook aponta para permissão de endpoint e governança de trabalhos. Aplicar um corte orçamentário geral às três danificaria tráfego legítimo perdendo o trabalho com falha. Enunciados de exame plantam várias causas e esperam atribuição primeiro, alavanca depois.

### Alavancas de volume de tokens vivem no desenho da aplicação

O gasto em tokens de prompt responde a profundidade de recuperação, tamanho de fragmento, retornos de pais, gestão de histórico de conversa e instruções de comprimento de saída. Cada alavanca troca qualidade ou completude por custo, então a avaliação rotulada decide qual corte é seguro. Resumir histórico, limitar profundidade à necessidade medida e retornar pais somente quando filhos correspondem são controles de desenho de aplicação com efeitos mensuráveis de qualidade. A escolha de modelo do domínio três é a outra alavanca de aplicação, precificada por pedido concluído, e não por token isolado. Um enunciado que descreve contextos inchados com tráfego inalterado espera alavancas de profundidade e prompt, evidenciadas por avaliação, e não um memorando financeiro copiado a usuários.

### Limites de taxa e cotas limitam abuso e acidentes

Limitação de taxa em endpoint e gateway limita consultas ou tokens por minuto em nível de usuário, grupo ou endpoint, contendo tanto inundações maliciosas quanto trabalhos descontrolados. O episódio do notebook martelando termina com revisão de permissão mais limites delimitados à identidade ofensora, e não com restrições em todo o serviço punindo a equipe. A visibilidade de cota mostra tetos atuais e uso de pico para limites serem definidos por evidência, e não por palpites. Questões de desenho de exame esperam limites declarados por classe de identidade com o orçamento protegido nomeado. A limitação de taxa é um recurso de contenção com trocas operacionais, como tratamento de explosões legítimas, e o desenho diz como explosões são absorvidas ou rejeitadas.

### Novas tentativas e falhas são multiplicadores de custo

Falhas de formato que acionam novas tentativas da aplicação multiplicam gasto em tokens sinalizando um defeito de qualidade do domínio um. Corrigir confiabilidade de esquema costuma economizar mais do que qualquer corte de profundidade. Caminhos de erro que chamam modelos caros com entrada malformada desperdiçam gasto no limite, então validação no pré-processamento também é controle de custo. Monitorar custo ao lado de taxas de erro e novas tentativas por endpoint revela o multiplicador. O exame planta tempestades de novas tentativas como causas de custo precisamente para testar se candidatos corrigem confiabilidade em vez de apenas racionar tokens. Atribua, corrija o defeito de confiabilidade, depois ajuste alavancas de volume com evidência de avaliação e limite o restante com limites delimitados por identidade.

## Como funciona na prática

O exemplo agrupa gasto por classe de causa que uma equipe calcularia a partir de registros de uso. Cada classe mapeia para sua alavanca, substituindo o corte geral que o financeiro inicialmente pediu.

```python
SPEND_CAUSES = {
    'long retrieved contexts': 'trim depth and parent returns with evaluation',
    'format retry storms': 'fix schema reliability in pre and post processing',
    'uncontrolled notebook job': 'scope endpoint permission and rate limits',
}
```

Leia a tabela contra o incidente. O crescimento de tráfego foi modesto, então volume sozinho não pode explicar uma triplicação, e campanhas de atribuição revelam os três multiplicadores escondidos dentro de totais de aparência comum. Cada causa recebe sua alavanca e sua métrica de verificação: tokens de prompt por pedido após cortes, taxa de novas tentativas após correções de esquema e consultas por minuto da identidade delimitada após limites. O financeiro recebe uma previsão baseada em direcionadores, em vez de um corte percentual. Cenários de exame comprimem isso em cláusulas sobre contextos, novas tentativas e trabalhos descontrolados. Nomeie atribuição primeiro, depois a alavanca Databricks correspondente por causa, e o controle de custo vira engenharia em vez de teatro de austeridade.

A atribuição de custo precisa de higiene de identidade para permanecer significativa. Trabalhos de notebook compartilhados e contas de serviço genéricas borram a propriedade do gasto em um conjunto irrastreável onde cada alavanca encontra resistência. Exija identidades nomeadas de carga para trabalhos em lote e etiquetas de uso por equipe em endpoints onde a plataforma as apoia, e depois revise gasto não atribuído como defeito de governança mensalmente. Métricas de qualidade de atribuição, como a parcela de tokens vinculada a um dono nomeado, mostram se programas de controle estão melhorando ou decaindo. Cenários de exame plantam trabalhos descontrolados ao lado de crescimento legítimo precisamente porque separação de identidade decide se o financeiro recebe respostas ou discussões. Vincule gasto a donos primeiro, e cada alavanca de custo do Databricks se torna utilizável.

### Comparação

| Causa do gasto | Sinal de atribuição | Alavanca correspondente |
| --- | --- | --- |
| Contextos longos | Tokens de prompt por pedido subindo | Disciplina de profundidade, pais e histórico com avaliação |
| Tempestades de novas tentativas | Taxas de novas tentativas e falhas de formato subindo | Correções de confiabilidade de esquema em etapas de processamento |
| Trabalho descontrolado ou explosão | Consultas concentradas em uma identidade | Delimitação de permissão e limites de taxa por identidade |
| Escolha cara de modelo | Custo por pedido concluído acima de pares | Seleção de modelo revisitada com métricas de painel |

Atribuição precede alavancas. Cada causa de gasto tem um controle Databricks diferente e uma métrica de verificação diferente.

Uma fatura diária aumenta enquanto o volume de solicitações permanece estável. Compare as quantidades de tokens de entrada e saída por tarefa concluída, a frequência de novas tentativas e a seleção de modelos por versão da aplicação. Uma alteração de prompt que adiciona exemplos a cada solicitação pode aumentar o custo de entrada sem alterar o tráfego. Teste uma versão mais curta nos mesmos casos de avaliação e compare a economia com qualquer mudança de qualidade.

:::predict Os gastos com tokens triplicaram enquanto o tráfego cresceu modestamente; os rastros mostram contextos longos, novas tentativas após falhas de formato e um notebook chamando repetidamente um endpoint caro. O que as equipes financeira e de engenharia devem fazer primeiro?
Atribua os gastos por solicitação, identidade e causa antes de aplicar reduções. Depois, reduza o contexto com avaliação, corrija a confiabilidade do formato para diminuir novas tentativas e limite adequadamente a carga de trabalho do notebook. Verifique o uso de tokens, a taxa de novas tentativas e o volume de consultas para cada medida.
:::

```oca-lab
{
  "id": "dbx-genai-6-5-cost-attribution",
  "type": "branch",
  "title": "Atribua os gastos antes de aplicar medidas de redução de custos",
  "start": "causes",
  "nodes": {
    "causes": {
      "prompt": "Os gastos triplicaram com um aumento modesto do tráfego. A equipe observa contextos longos recuperados, novas tentativas após falhas de formato e um notebook chamando repetidamente um endpoint caro. O que as equipes financeira e de engenharia devem fazer primeiro?",
      "choices": [
        {
          "label": "Atribua tokens e solicitações por identidade e causa da carga de trabalho antes de escolher uma medida para cada fator de aumento.",
          "verdict": "best",
          "outcome": "As alterações de custo visam causas medidas, e não o sistema inteiro",
          "explain": "O tráfego, por si só, não explica o aumento. A atribuição distingue as contribuições do contexto, das novas tentativas e das cargas de trabalho sem controle.",
          "next": "verify"
        },
        {
          "label": "Aplique imediatamente um corte percentual uniforme em todo o endpoint para cada equipe.",
          "verdict": "avoid",
          "outcome": "O corte pode prejudicar cargas de trabalho úteis sem abordar as causas raiz",
          "explain": "Um limite generalizado não identifica quais solicitações ou falhas causaram os gastos e pode reduzir o serviço sem eliminar os fatores de aumento."
        }
      ]
    },
    "verify": {
      "prompt": "A atribuição confirma as três causas. Que verificação corresponde às correções direcionadas?",
      "choices": [
        {
          "label": "Acompanhe os tokens por solicitação após reduzir o contexto, a taxa de novas tentativas após corrigir o esquema e o volume de consultas para a identidade de notebook limitada.",
          "verdict": "best",
          "outcome": "Cada medida tem um resultado mensurável",
          "explain": "A métrica de verificação deve corresponder à causa: tamanho do contexto, novas tentativas de formato ou volume de solicitações. Isso mostra se a intervenção funcionou."
        },
        {
          "label": "Compare somente o total mensal de gastos depois de fazer todas as alterações de uma vez.",
          "verdict": "avoid",
          "outcome": "A equipe não consegue atribuir o resultado a uma correção específica",
          "explain": "Um total agregado oculta qual intervenção ajudou e pode esconder um fator persistente de novas tentativas ou de contexto."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Aplicar corte geral de uso antes de atribuir gasto por causa e identidade.
- Cortar contextos às cegas e quebrar qualidade fundamentada que a avaliação detectaria.
- Racionar tokens enquanto tempestades de novas tentativas por falhas de formato continuam multiplicando gasto.
- Delimitar limites de taxa para todos em vez da identidade que causa a explosão.
- Precificar modelos por token em vez de custo por pedido concluído da aplicação.
:::

:::exam-lens Foco do exame
- Atribua gasto em tokens por endpoint, carga, identidade e formato de pedido primeiro.
- Aplique alavancas de volume de prompt com evidência de avaliação para cortes seguros.
- Corrija defeitos de confiabilidade de formato que multiplicam gasto por novas tentativas.
- Limite abuso e acidentes com limites de taxa e permissões delimitados por identidade.
:::

## Resumo

- O controle de custo começa com atribuição por causa e identidade.
- Disciplina de contexto, histórico e profundidade reduz tokens de prompt com segurança.
- Tempestades de novas tentativas sinalizam defeitos de confiabilidade que multiplicam gasto.
- Limites de taxa contêm explosões por identidade sem punir usuários legítimos.
- Métricas de verificação provam que cada alavanca tratou sua causa atribuída.
