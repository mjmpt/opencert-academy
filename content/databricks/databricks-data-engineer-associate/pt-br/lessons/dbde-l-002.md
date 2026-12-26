---
id: dbde-l-002
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-plat-2
lang: pt-br
title: Associe a computação do Databricks ao perfil do trabalho
summary: Escolha a computação de acordo com a carga de trabalho, os requisitos de controle, o padrão de inicialização e o comportamento dos custos.
origin: ai-draft
sources:
- url: https://docs.databricks.com/en/compute/index.html
  title: Compute
  checked: '2026-12-13'
  expect:
  - serverless compute for on-demand scaling
- url: https://docs.databricks.com/en/compute/serverless/index.html
  title: Connect to serverless compute
  checked: '2026-12-13'
  expect:
  - Connect notebooks, jobs, and Lakeflow pipelines to serverless compute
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
Uma empresa de mídia executa três cargas de trabalho em um único workspace. Analistas fazem consultas SQL curtas ao longo do dia, um job de produção processa um lote noturno fixo e, ocasionalmente, engenheiros precisam de uma biblioteca personalizada para investigar um problema de dependência. A equipe da plataforma percebe cobranças por computação ociosa e quer que cada carga de trabalho use o recurso adequado, sem enfraquecer os controles sobre os dados de produção.
:::

## O que você precisa saber

### Trate a computação como uma escolha para a carga de trabalho

A computação do Databricks inclui computação serverless, computação clássica e warehouses SQL. A escolha certa depende da interface, do perfil da carga de trabalho, da configuração necessária, da governança e das restrições operacionais. A computação não é um único tipo de cluster com outro nome. Um warehouse SQL foi projetado para análises SQL. A computação de notebooks e jobs dá suporte à engenharia de dados e ao desenvolvimento interativo. As opções serverless reduzem o trabalho de provisionar a infraestrutura, enquanto a computação clássica oferece mais opções de configuração.

Comece pela tarefa, não pela preferência da equipe. Pergunte qual código será executado, quanto tempo leva, quando começa, de quais bibliotecas ou configurações de runtime precisa, se é interativo e quais requisitos de política se aplicam. Em seguida, compare as opções de computação com essas necessidades. Uma consulta curta com demanda variável pode se adequar ao SQL serverless. Uma transformação agendada pode usar computação de job configurada para essa carga de trabalho. Uma investigação especializada que precise de configurações personalizadas compatíveis pode exigir computação clássica.

### Serverless transfere o gerenciamento da infraestrutura

A computação serverless permite que o Databricks gerencie mais da capacidade subjacente e oferece escalabilidade sob demanda para cargas de trabalho elegíveis. Isso pode reduzir o esforço de inicialização e gerenciamento de recursos ociosos. Isso não significa que não existam limites, requisitos de política ou custos. Disponibilidade, recursos compatíveis, comportamento da rede e opções de configuração dependem da carga de trabalho e do ambiente de nuvem. Confirme os requisitos atuais de serverless para o recurso específico antes de depender dele.

Serverless pode ser uma opção padrão útil para SQL interativo com demanda em picos e para cargas de trabalho de notebook ou job compatíveis. Uma carga de trabalho que dependa de um script de inicialização personalizado, de uma rota de rede específica ou de um recurso indisponível em serverless pode precisar de outra configuração. Trate a compatibilidade como uma lista de verificação, não como uma suposição. Se a carga de trabalho não for compatível com um recurso necessário, migrá-la para serverless pode causar uma implantação com falha, mesmo que pareça mais simples.

### A computação clássica oferece configuração explícita

A computação clássica é adequada quando os operadores precisam da configuração e dos controles de acesso que ela oferece. Ela pode permitir que uma equipe selecione tipos de nó, runtime, bibliotecas, configurações de escalabilidade e outras propriedades do cluster, sujeitos aos controles do workspace e das políticas. Mais controle também significa mais responsabilidade: as equipes precisam gerenciar o comportamento de inicialização, o dimensionamento, a conformidade com as políticas e o encerramento. Recursos interativos compartilhados podem ser econômicos quando vários usuários precisam deles, mas cargas de trabalho concorrentes e responsabilidade pouco definida podem dificultar a atribuição dos custos.

Para jobs de produção, prefira uma configuração isolada e reproduzível, com responsabilidade bem definida, em vez do cluster interativo de longa duração de um analista. A computação de job pode ser criada para uma execução e encerrada de acordo com o ciclo de vida do job. Isso reduz o reaproveitamento acidental de um ambiente alterado manualmente. Um job que exija uma biblioteca personalizada compatível pode especificá-la como parte da configuração do job e, em seguida, verificar o comportamento da instalação em um ambiente seguro antes da produção.

### Warehouses SQL atendem a cargas de trabalho SQL

Os warehouses SQL fornecem computação para instruções SQL, dashboards e interfaces de análise relacionadas. Os warehouses podem ser configurados para equilibrar disponibilidade, comportamento de escalabilidade e simultaneidade das cargas de trabalho. Eles não são intercambiáveis com todos os clusters de notebook. Um notebook Python de ETL com dependências especializadas pode não ser adequado para um warehouse SQL, enquanto uma consulta de dashboard geralmente é atendida de forma mais natural por ele.

O acesso a um warehouse e a permissão para ler as tabelas subjacentes são verificações distintas. Da mesma forma, um warehouse pronto para aceitar consultas ainda pode enfileirar trabalho ou enfrentar pressão sobre os recursos com alta simultaneidade. Avalie o histórico de consultas, a utilização, o tempo na fila e os padrões das cargas de trabalho. Evite escolher um warehouse superdimensionado apenas para mascarar uma consulta mal estruturada. Primeiro, determine se o atraso decorre do plano da consulta, da organização dos dados, da simultaneidade ou de recursos insuficientes.

| Opção de computação | Adequada principalmente para | Verifique antes de adotar |
|---|---|---|
| Warehouse SQL serverless | Análises SQL e dashboards com demanda variável | Disponibilidade de recursos, rede, políticas de acesso e padrão de uso |
| Warehouse SQL clássico | Cargas de trabalho SQL que precisam de configuração explícita compatível | Dimensionamento, escalabilidade, responsabilidade e expectativas de encerramento |
| Computação serverless de notebook ou job | Cargas de trabalho elegíveis que se beneficiam da redução do esforço de provisionamento | Bibliotecas necessárias, comportamento do runtime e limites dos recursos serverless |
| Computação clássica de job ou de uso geral | Cargas de trabalho que precisam de configuração personalizada compatível ou controle interativo | Política, isolamento, atraso na inicialização e encerramento por inatividade |

### O custo é uma propriedade do ciclo de vida

O custo da computação é influenciado pelo tamanho do recurso, tempo de execução, demanda, escalabilidade, tempo ocioso e modelo de preços do workspace. Um projeto que termina rapidamente, mas deixa recursos ociosos, pode custar mais do que o esperado. Um recurso menor pode ser mais barato, mas não cumprir o prazo de conclusão de um job. Analise o histórico real de execuções de jobs e o comportamento das consultas em vez de dimensionar com base em um único caso. Tags, orçamentos e relatórios de uso podem ajudar a atribuir responsabilidades quando forem compatíveis com a configuração da organização.

Uma análise de custos deve distinguir o tempo de execução do tempo decorrido. Um job pode passar algum tempo aguardando a inicialização da computação, esperando atrás de outra carga de trabalho ou repetindo tarefas com falha. Alterar o tamanho da computação só resolve algumas dessas causas. Compare a duração e o comportamento dos recursos em um conjunto representativo de execuções, depois altere um fator e meça novamente. Preserve a correção e os objetivos de serviço durante o ajuste.

## Como funciona na prática

O lote noturno lê várias centenas de gigabytes e precisa terminar antes do início dos relatórios subsequentes. Primeiro, os engenheiros verificam o grafo de tarefas do job, a duração das execuções recentes, o tempo de inicialização, as novas tentativas e a utilização do cluster. Eles verificam se são necessárias dependências personalizadas e configurações de rede. Em seguida, a equipe compara a computação serverless de job com a computação clássica de job usando essa lista de verificação e uma execução de teste com entradas representativas.

Para SQL interativo, a equipe verifica se a demanda dos analistas ocorre em picos, se a simultaneidade causa filas e se os recursos do warehouse serverless atendem ao modelo de segurança e conectividade. Ela usa o histórico de consultas para identificar instruções dispendiosas antes de aumentar a capacidade. Se uma atualização agendada de dashboard for a única carga constante, uma capacidade mínima menor ou outro agendamento pode ser preferível a manter capacidade excedente continuamente. As configurações exatas dependem das políticas do workspace e dos limites atuais da plataforma. Por isso, os operadores usam a interface de configuração do workspace ou uma API compatível e registram os valores selecionados no controle de alterações.

Um registro prático da decisão pode ser conciso:

```text
Carga de trabalho: resumo noturno por cliente
Interface: tarefas Python e SQL em um Lakeflow Job
Demanda: uma vez por dia, com prazo fixo de conclusão
Dependências: pacote Python aprovado e endpoint privado de origem
Opção: computação clássica de jobs se o modo sem servidor não aceitar as configurações necessárias
Validação: testar com volume representativo e comparar os tempos de inicialização e execução
Custo: conferir o consumo total da execução e o encerramento após a conclusão
```

Esse registro não afirma que a computação clássica é sempre melhor. Se as dependências e a rede funcionarem em serverless e o job atender ao objetivo de serviço, serverless poderá reduzir a administração da infraestrutura. Por outro lado, se não oferecer um recurso necessário, o risco operacional supera o menor esforço de configuração. Reavalie a decisão quando as dependências ou o suporte da plataforma mudarem.

:::predict Um resumo noturno leva doze minutos para ser calculado e espera vinte minutos por capacidade durante um pico interativo. O que o operador deve medir antes de redimensionar?
Separe os tempos de inicialização, fila e tarefas em execuções comparáveis. Verifique se uma execução de job dedicada ou outro agendamento elimina a espera sem atrasar o relatório.
:::

```oca-lab
{
  "id": "dbde-002-review",
  "type": "branch",
  "title": "Escolha um teste de computação",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "O job é executado uma vez por noite. Um recurso de teste sempre ativo fica ocioso a maior parte do dia. Que custo deve entrar na comparação?",
      "choices": [
        {
          "label": "Inclua o tempo de inicialização, o tempo ativo e o tempo ocioso por resumo concluído.",
          "verdict": "best",
          "outcome": "A estimativa inclui capacidade não utilizada.",
          "explain": "A carga noturna tem longos intervalos entre execuções.",
          "next": "second"
        },
        {
          "label": "Conte apenas a tarefa mais rápida.",
          "verdict": "avoid",
          "outcome": "A estimativa omite a maior parte do tempo de uso do recurso.",
          "explain": "Uma tarefa curta não representa o período de cobrança."
        }
      ]
    },
    "second": {
      "prompt": "Um teste mais barato termina depois do prazo da manhã. O que a equipe deve testar?",
      "choices": [
        {
          "label": "Aprove imediatamente a execução mais barata.",
          "verdict": "avoid",
          "outcome": "O resumo chega tarde demais.",
          "explain": "O custo, por si só, não qualifica um serviço agendado."
        },
        {
          "label": "Mova o início para dentro da janela de entrada aprovada e meça novamente.",
          "verdict": "best",
          "outcome": "O teste compara o custo com o horário de entrega.",
          "explain": "O agendamento precisa respeitar a disponibilidade dos dados de entrada."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Escolher por hábito da equipe.** Associe a computação à interface e ao padrão da carga de trabalho.
- **Presumir que serverless não tem restrições.** Verifique os recursos compatíveis, a rede e as políticas para a carga de trabalho específica.
- **Usar computação de uso geral para produção sem supervisão.** Quando apropriado, prefira um ciclo de vida controlado para o job.
- **Aumentar o tamanho antes de verificar o histórico de consultas.** Identifique se o tempo é gasto na execução, na fila, na inicialização ou em novas tentativas.
- **Tratar o acesso ao warehouse como acesso às tabelas.** Verifique separadamente os privilégios do Unity Catalog.
- **Ignorar o tempo ocioso.** Analise todo o ciclo de vida do recurso e o comportamento de encerramento.
:::

:::exam-lens Foco no exame
- Escolha entre computação serverless, clássica e de warehouse SQL com base nas características da carga de trabalho.
- Reconheça a flexibilidade de configuração e as compensações administrativas.
- Identifique inicialização, simultaneidade, utilização e tempo ocioso como sinais distintos de desempenho ou custo.
- Verifique a compatibilidade de recursos e políticas antes de migrar uma carga de trabalho.
:::

## Resumo

- As opções de computação atendem a diferentes interfaces e padrões de carga de trabalho.
- Serverless reduz o gerenciamento da infraestrutura para cargas de trabalho elegíveis, mas é preciso verificar as restrições de recursos.
- A computação clássica permite configuração explícita e exige maior responsabilidade operacional.
- Os warehouses SQL destinam-se a cargas de trabalho de análise SQL.
- Diagnostique separadamente filas, inicialização, execução, novas tentativas e tempo ocioso.
- Escolha com base em evidências e, em seguida, meça execuções representativas.
