---
id: dbx-l-4.14
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-4.14
lang: pt-br
title: Aplicar controle de versão de prompts e gerenciar o ciclo de vida de prompts
summary: Prompts se tornam artefatos versionados em um registro governado. Aliases de ambiente apontam para versões avaliadas para implantação.
  Avaliação bloqueia promoção exatamente como bloqueia lançamentos de modelo. Linhagem liga versões de prompt a comportamento da aplicação e incidentes.
  Versões substituídas aposentam para auditoria, em vez de desaparecer.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/mlflow3/genai/prompt-version-mgmt/prompt-registry
  title: MLflow Prompt Registry (Databricks docs)
  checked: 2026-12-10
  expect:
  - Prompt Registry
  - Unity Catalog
- url: https://docs.databricks.com/aws/en/mlflow3/genai/eval-monitor/
  title: Evaluate and improve agents with MLflow (Databricks docs)
  checked: 2026-12-10
  expect:
  - scorers
  - Evaluation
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
Redação de prompt agora vive em quatro notebooks e um deck de slides. Comportamento de produção muda após edições que ninguém reconstrói, e resultados de avaliação não podem ser ligados ao prompt exato que os produziu. A equipe deve mover prompts para controle de versão com um ciclo de vida: registrar, avaliar, promover, monitorar e aposentar, usando aliases que a aplicação implantada carrega.
:::

## O que você precisa saber

### Prompts são artefatos versionados, e não texto de notebook

O MLflow Prompt Registry guarda prompts como artefatos versionados em esquemas governados do Unity Catalog, com texto de modelo, mensagens de commit e etiquetas registrando intenção e contexto. Registro cria versões imutáveis que avaliação e implantação podem referenciar exatamente. Essa é a mesma disciplina de artefato aplicada a modelos no domínio quatro, agora para o texto que os orienta. Enunciados de exame que descrevem mudanças de prompt que ninguém reproduz apontam para texto não registrado em notebook como a falha. O hábito corretivo é registrar cada candidato de prompt de produção como uma versão, com suas variáveis de modelo declaradas, antes de a avaliação começar.

### Aliases permitem que implantações acompanhem intenção, versões preservam evidência

Aplicações implantadas carregam prompts por alias, como um alias de produção, para promoção mover o alias a uma versão avaliada sem mudanças de código nem reimplantações. Versões específicas permanecem endereçáveis para reprodução, rollback e comparação de avaliação. Codificar um número de versão no código da aplicação acopla implantação a um número que ninguém pode mover durante um incidente. Codificar o próprio texto do prompt é pior, recriando o problema do notebook dentro do artefato. O desenho do ciclo de vida declara qual alias cada ambiente carrega e para qual versão cada alias apontava durante cada avaliação e incidente. Alias por intenção, versão por evidência, é a regra operacional.

### O ciclo de vida bloqueia promoção em evidência de avaliação

Um prompt candidato ganha promoção passando no conjunto rotulado de avaliação com vínculos registrados de modelo, índice e código. Etiquetas podem carregar compatibilidade de modelo, dono, caso de uso e notas de teste para revisores lerem contexto com a versão. Fluxos de otimização podem propor modelos melhores, mas propostas ainda entram por registro e avaliação. Monitoramento de traces de produção após promoção alimenta falhas de volta como novos candidatos. Enunciados que descrevem uma edição de prompt empurrada ao vivo porque leu bem em uma demonstração perdem cada portão deste ciclo de vida. Registre, avalie, promova por alias, monitore e aposente com a mesma disciplina que modelos.

### Linhagem liga versões de prompt a versões da aplicação

Acompanhar versões de prompt ao lado de versões da aplicação liga um comportamento implantado ao prompt, modelo e avaliação exatos que o produziram. Revisão de incidentes começa então de registros, em vez de arqueologia. Aposentadoria completa o ciclo de vida: versões substituídas permanecem legíveis para auditoria enquanto aliases apontam adiante. Contratos de variáveis de modelo pertencem também à linhagem, porque uma versão que espera uma variável de região quebra chamadores que pararam de enviá-la. Opções de exame que celebram agilidade de prompt sem registro, alias, portão de avaliação nem linhagem descrevem o caos de notebook do cenário em linguagem mais amigável. A disciplina de registro é a resposta avaliada.

## Como funciona na prática

O exemplo registra um modelo de prompt com etiquetas e carrega um alias de implantação. Nomes de esquema e prompt são valores de implantação para o registro governado em uso.

```python
import mlflow

mlflow.set_registry_uri('databricks-uc')
prompt = mlflow.genai.register_prompt(
    name='main.support.answer_prompt',
    template='Answer from the evidence for region {{region}}: {{question}}',
    commit_message='initial grounded template',
    tags={'owner': 'support-platform', 'use_case': 'manuals_qa'},
)
loaded = mlflow.genai.load_prompt('prompts:/main.support.answer_prompt@production')
```

A chamada de registro cria uma versão imutável com variáveis declaradas e etiquetas de propriedade. A chamada de carregamento mira o alias de produção, para promoção e rollback se tornarem operações de alias após avaliação. Nada sobre o código da aplicação embute o texto do modelo. Revisores podem rastrear qualquer resposta de produção a uma versão de prompt e à avaliação que a promoveu. No exame, procure esta cadeia completa sempre que caos de prompt for descrito: registro com versões, aliases por ambiente, portões de avaliação antes do movimento de alias, linhagem a versões da aplicação e aposentadoria de versões substituídas. Elos ausentes nessa cadeia são as falhas que enunciados plantam, por mais elegante que a redação concorrente de prompt soe.

Aposentadoria de prompts merece um ritual de encerramento que equipes frequentemente pulam. Quando um alias deixa uma versão para trás, confirme que nada ainda a carrega diretamente por número de versão, arquive seu registro de avaliação com o lançamento da aplicação que ela serviu e mantenha a versão legível para auditoria. Referências codificadas a versões espalhadas por clientes são o motivo usual de aposentadoria empacar para sempre. Disciplina de alias desde o início torna aposentadoria um não evento, porque clientes nunca nomearam versões em primeiro lugar. Enunciados de exame sobre prompts que não podem ser excluídos frequentemente codificam carregamentos ocultos codificados. A resposta do ciclo de vida inclui caçar esses carregamentos para versões substituídas poderem descansar sem virar dependências mortas-vivas de produção.

### Comparação

| Etapa do ciclo de vida | Artefato ou ação | Evidência mantida |
| --- | --- | --- |
| Registrar | Versão imutável de prompt com modelo e etiquetas | Número de versão, variáveis, dono, intenção |
| Avaliar | Execução em conjunto rotulado contra a candidata | Pontuações ligadas a vínculos de modelo e índice |
| Promover | Alias se move para a versão avaliada | Histórico de alias por ambiente |
| Monitorar e aposentar | Revisão de traces de produção, alias avança | Linhagem a versões da aplicação e incidentes |

Aliases carregam intenção de implantação. Versões imutáveis carregam evidência reproduzível.

Uma equipe altera o alias do prompt de produção na sexta-feira. Na segunda-feira, um revisor tenta reproduzir uma resposta incorreta carregando o mesmo alias, que já foi alterado novamente. O alias agora aponta para instruções diferentes. Registre a versão concreta do prompt usada quando a solicitação original foi executada e compare-a com a versão da correção proposta. Reproduza a entrada sanitizada com as mesmas evidências de recuperação, configuração do modelo e analisador de saída. Mantenha os dois resultados e o registro de aprovação. Durante um ensaio de reversão, verifique a versão resolvida por uma nova solicitação da aplicação após a alteração do alias. Isso detecta um processo que ainda mantém um prompt antigo em memória, embora o registro mostre a atribuição esperada.

:::predict As alterações de prompt estão divididas entre quatro notebooks e uma apresentação; o comportamento de produção mudou e as pontuações anteriores não podem ser associadas a uma revisão do prompt. Que controle de ciclo de vida está faltando?
Armazene os prompts no controle de versão, com revisão e versões nomeadas. Vincule a avaliação ao prompt, ao modelo e ao índice exatos e, em seguida, promova um alias aprovado. Mantenha explícitas a responsabilidade e a reversão.
:::

:::warning Armadilhas comuns
- Manter prompts de produção como texto de notebook ou cópias de deck de slides que ninguém pode versionar.
- Codificar texto de prompt ou números de versão dentro do código da aplicação.
- Promover edições de prompt por impressões de demonstração sem avaliação rotulada.
- Mover aliases sem linhagem às versões da aplicação que serviram.
- Excluir versões substituídas, em vez de aposentá-las para auditoria.
:::

:::exam-lens Foco do exame
- Registre prompts como versões imutáveis em um registro governado de prompts.
- Carregue prompts de produção por alias de ambiente, nunca por texto embutido.
- Bloqueie promoção de alias em avaliação com vínculos de modelo e índice registrados.
- Preserve linhagem e aposente versões substituídas para auditoria.
:::

## Resumo

- Prompts se tornam artefatos versionados em um registro governado.
- Aliases de ambiente apontam para versões avaliadas para implantação.
- Avaliação bloqueia promoção exatamente como bloqueia lançamentos de modelo.
- Linhagem liga versões de prompt a comportamento da aplicação e incidentes.
- Versões substituídas aposentam para auditoria, em vez de desaparecer.
