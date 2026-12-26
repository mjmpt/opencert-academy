---
id: dbx-l-4.10b
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-4.10
lang: pt-br
title: Medir trocas de configuração Vector Search em uma sessão de trabalho
summary: Debates de configuração terminam com sessões controladas de medição. Uma variável de cada vez mantém efeitos atribuíveis. Qualidade,
  latência e payload são relatados juntos por configuração. Classes de carga recebem orçamentos e números de percentil separados. Decisões carregam
  métricas e gatilhos de revisão para fatos em mudança.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/ai-search/retrieval-quality
  title: AI Search retrieval quality guide (Databricks docs)
  checked: 2026-12-10
  expect:
  - AI Search retrieval quality guide
  - metadata filtering
- url: https://docs.databricks.com/aws/en/ai-search/ai-search
  title: Databricks AI Search (Databricks docs)
  checked: 2026-12-10
  expect:
  - Databricks AI Search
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
Opiniões de configuração se multiplicam em revisão. Um engenheiro quer profundidade mais ampla de resultados por segurança, outro quer profundidade estreita por latência e um terceiro quer mais colunas sincronizadas para prompts mais ricos. O responsável encerra o debate agendando uma sessão de medição. O engenheiro deve executar experimentos controlados de configuração e retornar números de qualidade, latência e custo de payload por configuração.
:::

## O que você precisa saber

### Experimentos controlados mudam uma variável de configuração

Sessões de medição comparam configurações sob condições fixas: as mesmas perguntas rotuladas, o mesmo corpus de índice, o mesmo texto de consulta e uma variável mudada de cada vez. Experimentos de profundidade mantêm filtros e colunas constantes. Experimentos de filtro mantêm profundidade constante. Experimentos de colunas medem separadamente tamanho de payload e utilidade de prompt. Mudar três variáveis produz um resultado que ninguém atribui, que é o debate da reunião reproduzido como experimento. O plano da sessão lista variáveis, condições fixas e a métrica que cada variável deve mover. Enunciados de exame que descrevem opiniões de oficina resolvidas por medição esperam esta disciplina de isolamento.

### Métricas de qualidade andam ao lado de medidas de latência e payload

Cada configuração produz pelo menos três números: qualidade de recuperação no conjunto rotulado, latência de resposta para a chamada de consulta e tamanho de payload retornado ou tokens a jusante de prompt. Profundidade mais ampla pode elevar recall taxando latência e orçamento de prompt. Colunas extras podem enriquecer citações inchando cada resposta. Filtros podem elevar precisão e cortar latência arriscando recall em metadados mal rotulados. Tabelas de decisão que mostram as três colunas permitem a revisores trocar conscientemente. Opções que relatam apenas qualidade projetada, com latência descoberta depois por usuários, repetem o debate original em forma de produção.

### Classes de carga recebem orçamentos separados nos resultados

Perguntas interativas e consultas de avaliação em lote experimentam a mesma configuração de modos diferentes. Relate percentis de latência para chamadas em formato interativo e vazão para chamadas em formato de lote, em vez de uma única média misturada que não satisfaz nenhum orçamento. Configurações de capacidade de endpoint mapeiam então para a classe que precisa de proteção, com agendamento para a outra. Sensibilidade a crescimento de corpus pertence ao registro da sessão como gatilho de recontagem. Cenários de exame que misturam executivos ao vivo com trabalhos de avaliação esperam esta separação. Um único número médio de latência em uma opção é pista de que classes de carga foram misturadas.

### A sessão termina em uma decisão registrada de configuração

Entregáveis são profundidade escolhida, política de filtros, conjunto de colunas, postura de capacidade de endpoint e regra de agendamento, cada um ligado à tabela de medição que o justificou. Registre também gatilhos de revisão: dobrar corpus, mudar modelo de embedding ou mudar orçamento de latência. Configuração sem gatilhos de revisão decai silenciosamente conforme fatos mudam. Mantenha consultas e harness do experimento para a decisão poder ser reverificada após o próximo evento de corpus. Isso fecha o ciclo aberto na lição base de configuração. O exame recompensa decisões que carregam sua evidência e condições de expiração e pune configurações defendidas por senioridade ou padrões de tutorial.

## Como funciona na prática

O exemplo executa um formato de consulta repetidamente e registra temporização ao lado de contagens de resultados. Uma sessão real envolve as mesmas chamadas com o conjunto rotulado e tabela de configuração descritos no texto.

```python
import time

def timed_query(index, text, depth):
    start = time.time()
    results = index.similarity_search(query_text=text, num_results=depth)
    elapsed = time.time() - start
    return {'results': len(results), 'seconds': round(elapsed, 3), 'depth': depth}
```

O formato interrompido importa mais do que a precisão de temporização. Cada execução nomeia sua profundidade, retorna uma contagem de resultados e registra segundos decorridos ao lado. Estenda o harness para recall rotulado por profundidade, caracteres de payload por conjunto de colunas e latência percentílica interativa, e o debate de revisão termina com uma tabela que todas as partes podem ler. Note a disciplina no que é fixo: mesmo texto de consulta, mesmo índice, mesmos filtros, a menos que filtros sejam a variável. No exame, o engenheiro que propõe esta sessão, com variáveis isoladas e classes de carga separadas, está respondendo ao objetivo. Opiniões sobre profundidade são baratas. Medições com gatilhos de revisão são configuração.

Sessões de medição também precisam de uma execução de controle que nunca deve ser pulada: a configuração atual de produção medida no mesmo harness. Sem essa linha de base, configurações experimentais vencem contra um status quo lembrado, em vez de contra realidade medida. Percentis de linha de base de latência e tamanhos de payload frequentemente surpreendem equipes cuja imagem mental vem do dia do lançamento. Registre o controle com consultas e janelas idênticas e depois compare desafiantes contra ele. Opções de exame às vezes propõem experimentos com configurações boutique e sem linha de base. Desenho correto de medição ancora cada alegação nos números atuais, para melhoras serem deltas provados, e não opiniões sobre números. Registre versão do harness e identificadores do conjunto congelado de consultas no registro da sessão, porque uma reexecução posterior com perguntas editadas quebra silenciosamente a comparabilidade. Congele as perguntas rotuladas por toda a sessão, ou cada configuração vence em um teste diferente e a reunião reconvoca com o mesmo desacordo com que começou, agora vestindo gráficos como decoração.

### Comparação

| Variável do experimento | Fixo mantido | Números registrados |
| --- | --- | --- |
| Profundidade de resultados | Conjunto de consultas, filtros, colunas | Recall, latência, tokens de prompt |
| Filtros de metadados | Profundidade e colunas | Risco de precisão, recall e mudança de latência |
| Colunas sincronizadas e retornadas | Profundidade e filtros | Tamanho de payload e utilidade de citações |
| Classe de carga | Configuração sob teste | Percentis interativos e vazão em lote |

Uma variável de cada vez, qualidade ao lado de latência e payload, classes de carga relatadas separadamente.

Durante uma comparação, a primeira configuração atende 100 consultas em sequência. A segunda atende às mesmas consultas de dez clientes simultâneos. Não é possível atribuir a mudança no tempo de resposta apenas à configuração do índice. Repita cada execução com a mesma simultaneidade, os mesmos filtros, a mesma quantidade de resultados principais e o mesmo instantâneo da fonte. Relate as primeiras solicitações separadamente do tráfego estável. Em seguida, introduza uma alteração conhecida na descrição de um produto e meça quanto tempo leva para que ela possa ser pesquisada. Mantenha essa medida de atualização separada da latência de consulta para que o operador consiga saber se aumentar a capacidade de serviço resolveria o atraso observado.

:::predict Três engenheiros querem aumentar a profundidade dos resultados, sincronizar mais colunas ou atualizar a cada hora, mas ninguém mediu um conjunto comum de consultas. O que a sessão de Vector Search deve comparar?
Meça a qualidade da recuperação, a atualização, a latência e o custo com consultas fixas, alterando uma configuração por vez. Registre a capacidade do endpoint, a profundidade, os filtros e o comportamento de sincronização para mostrar as compensações.
:::

:::warning Armadilhas comuns
- Debater configuração a partir de opiniões sem sessão controlada de medição.
- Mudar profundidade, filtros e colunas juntos para efeitos não poderem ser atribuídos.
- Relatar qualidade sozinha e descobrir custo de latência ou payload em produção.
- Misturar tráfego interativo e em lote em uma única média sem sentido de latência.
- Terminar a sessão sem gatilhos de revisão para mudanças de corpus ou modelo.
:::

:::exam-lens Foco do exame
- Isole uma variável de configuração por experimento sob condições fixas.
- Registre qualidade de recuperação, latência e custo de payload para cada configuração.
- Relate classes de carga interativa e em lote separadamente.
- Feche com uma decisão registrada e gatilhos explícitos de revisão.
:::

## Resumo

- Debates de configuração terminam com sessões controladas de medição.
- Uma variável de cada vez mantém efeitos atribuíveis.
- Qualidade, latência e payload são relatados juntos por configuração.
- Classes de carga recebem orçamentos e números de percentil separados.
- Decisões carregam métricas e gatilhos de revisão para fatos em mudança.
