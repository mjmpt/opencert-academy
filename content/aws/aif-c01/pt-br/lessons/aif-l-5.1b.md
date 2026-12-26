---
id: aif-l-5.1b
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-5.1
lang: pt-br
title: 'Engenharia de dados segura, linhagem de dados e embasamento: proveniência, privacidade e controle de alucinações'
summary: Como documentar de onde vêm os dados de IA (linhagem, catalogação, citação de fontes, model cards), as boas práticas de engenharia de
  dados segura (qualidade, tecnologias de melhoria da privacidade, controle de acesso, integridade) e como detectar alucinações e embasar as saídas
  com RAG, validação e pontuações de confiança.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/glue/latest/dg/catalog-and-crawler.html
  title: AWS Glue Data Catalog
  checked: 2026-11-24
  expect:
  - data catalog
- url: https://docs.aws.amazon.com/lake-formation/latest/dg/what-is-lake-formation.html
  title: What is AWS Lake Formation?
  checked: 2026-11-24
  expect:
  - lake formation
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/model-cards.html
  title: Amazon SageMaker Model Cards
  checked: 2026-11-24
  expect:
  - model cards
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-contextual-grounding-check.html
  title: Contextual grounding check (Amazon Bedrock Guardrails)
  checked: 2026-11-24
  expect:
  - contextual grounding
  - grounding score
- url: https://docs.aws.amazon.com/comprehend/latest/dg/how-pii.html
  title: Detecting PII entities (Amazon Comprehend)
  checked: 2026-11-24
  expect:
  - pii
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain5.html
  title: AIF-C01 exam guide, Domain 5 (AWS)
  checked: 2026-11-24
  expect:
  - data lineage
  - confidence scoring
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
O assistente de pesquisa interno de uma farmacêutica responde às perguntas dos cientistas a partir de relatórios de estudos e artigos publicados. Um auditor que se prepara para uma inspeção regulatória faz três perguntas que a equipe não consegue responder: "Com quais documentos a base de conhecimento deste modelo foi construída, e quem os aprovou? Como vocês sabem que ninguém alterou um relatório de estudo depois da aprovação? E quando o assistente dá uma dose, como vocês sabem que ela não foi inventada?" O líder da plataforma de dados tem um mês para colocar em funcionamento os controles de proveniência, proteção de dados e embasamento.
:::

## O que você precisa saber

### Citação de fontes e documentação da origem dos dados

- **Linhagem de dados** registra de onde os dados vieram, cada transformação aplicada e para onde foram: relatório de estudo bruto -> texto analisado -> fragmentos -> embeddings -> base de conhecimento. A linhagem permite rastrear uma resposta até a fonte e encontrar tudo o que foi afetado caso uma fonte se revele errada.
- **Catalogação de dados** mantém um inventário dos conjuntos de dados com o esquema, o dono, a classificação e a localização. O **AWS Glue Data Catalog** armazena metadados sobre dados no Amazon S3 e em outros armazenamentos; o **AWS Lake Formation** acrescenta permissões centralizadas e granulares por cima.
- **Citação de fontes** em respostas de RAG mostra quais documentos e trechos sustentam cada afirmação, para que os usuários possam conferir. O Amazon Bedrock Knowledge Bases devolve citações junto com as respostas geradas.
- **Os Amazon SageMaker Model Cards** documentam as fontes de dados de treinamento, o uso pretendido e a avaliação de um modelo, o que liga o modelo à sua linhagem de dados.

### Boas práticas de engenharia de dados segura

- **Avaliar a qualidade dos dados**: verifique completude, precisão, duplicatas e atualidade antes que os dados sejam usados em treinamento ou recuperação. Dados ruins produzem saídas ruins e, às vezes, perigosas.
- **Tecnologias de melhoria da privacidade**: reduzem a exposição de dados pessoais mantendo os dados úteis. Exemplos incluem mascarar ou redigir PII (o Amazon Comprehend detecta entidades de PII; o Amazon Macie encontra dados sensíveis no S3), tokenização ou pseudonimização, agregação e privacidade diferencial.
- **Controle de acesso aos dados**: privilégio mínimo em buckets, catálogos e bancos vetoriais; funções separadas para ingestão, treinamento e consulta; permissões granulares com o Lake Formation.
- **Integridade dos dados**: garanta que os dados não sejam alterados sem detecção. Use versionamento, somas de verificação ou hashes registrados na aprovação, armazenamento de gravação única quando necessário (como o S3 Object Lock), e logs de auditoria das alterações.

### Detecção de alucinações e embasamento

Uma **alucinação** é uma saída fluente que não é sustentada por fatos ou fontes. Técnicas para reduzi-las e detectá-las:

| Técnica | Como funciona |
|---|---|
| Embasamento por RAG | Recuperar trechos confiáveis e instruir o modelo a responder somente com base neles, com citações |
| Verificação de embasamento contextual (Bedrock Guardrails) | Pontua cada resposta quanto ao embasamento (apoiada pela fonte) e à relevância (responde à pergunta); respostas abaixo dos seus limites são bloqueadas ou sinalizadas |
| Verificações de Raciocínio Automatizado (Bedrock Guardrails) | Valida as respostas contra um conjunto de regras lógicas e destaca afirmações sem suporte |
| Validação da saída | Código confere a resposta: os números batem com a fonte, os campos obrigatórios existem, o formato é válido |
| Pontuação de confiança | Usa as pontuações (de embasamento, de similaridade da recuperação) para decidir se responde, se acrescenta um aviso ou se encaminha a um humano |
| Revisão humana | Especialistas verificam respostas de alto risco antes do uso |

Os limites de embasamento contextual variam de 0 a 0,99. Um limite mais alto bloqueia mais conteúdo sem base, mas também pode bloquear algumas respostas aceitáveis; então ajuste-o com exemplos reais.

### Quem é dono de cada controle

Os controles de proveniência e de embasamento falham quando ninguém é dono deles. Nomeie um responsável por cada um: a equipe de QA é dona da aprovação dos documentos e do registro de aprovação; a equipe de plataforma de dados é dona do catálogo, das configurações do Object Lock e das verificações de hash; a equipe de segurança é dona dos achados do Macie e das revisões de acesso; e a equipe da aplicação é dona dos limites dos guardrails e do validador de saída. Cada dono relata exceções em uma agenda fixa, por exemplo um resumo semanal dos arquivos em quarentena, das divergências de hash e das respostas bloqueadas. As respostas bloqueadas merecem leitura: um pico pode indicar um documento ausente, uma configuração ruim de fragmentação ou um tipo novo de pergunta que o corpus não cobre.

## Como funciona na prática

O líder da plataforma de dados implanta os controles.

```text
Assistente de pesquisa: controles de proveniência e embasamento (AUD-512)

Linhagem e catálogo
  s3://rd-approved-docs/ : somente documentos com aprovação de QA
  Cada documento: arquivo de metadados (doc_id, study_id, version, approver, approved_date, sha256)
  Tabela "approved_docs" do Glue Data Catalog lista todos os arquivos com dono e classificação
  Lake Formation: cientistas leem o catálogo; somente a função de QA pode gravar no prefixo aprovado
  Model card do assistente lista a base de conhecimento, as fontes de dados e a agenda de sincronização

Integridade
  S3 Versioning + Object Lock (modo de conformidade) no prefixo aprovado
  Job noturno recalcula o sha256 e compara com o registro de aprovação -> alerta em caso de divergência

Privacidade
  Dados em nível de paciente excluídos do corpus; varredura do Macie em cada novo upload
  Detecção de PII do Comprehend no texto analisado; qualquer ocorrência -> quarentena para revisão

Embasamento
  Bedrock Knowledge Base com citações (doc_id, version, page)
  Guardrail de embasamento contextual: limite de embasamento 0,85, relevância 0,7
  Validador de saída: todo número na resposta deve aparecer em um fragmento citado
  Se o embasamento falhar ou não houver fonte -> "Nenhuma fonte aprovada responde a esta pergunta."
```

### O que o auditor vê em uma resposta

```text
Pergunta: dose diária máxima testada no estudo RX-221 fase II?
Resposta: A maior dose diária testada foi o valor da tabela 4 do relatório RX-221
          fase II (versão 3), página 37. [doc RX221-P2-CSR v3, p.37]
Pontuação de embasamento 0,94, relevância 0,91 -> aprovada
Validador: número encontrado no fragmento citado -> aprovado
Linhagem: RX221-P2-CSR v3, aprovado pela QA em 02/05/2026, sha256 coincide com o registro de aprovação
```

As três perguntas do auditor agora têm evidências: o catálogo e o model card mostram quais documentos foram usados e quem os aprovou; o Object Lock e as verificações de hash mostram que os documentos não foram alterados; as citações, as pontuações de embasamento e o validador mostram que o número veio da fonte aprovada.

### Análise guiada da procedência de uma resposta sobre dosagem

Um registro útil da resposta liga a pergunta do usuário à fonte aprovada exata, e não apenas ao nome de uma base de conhecimento. Um cientista deve conseguir ver qual relatório e versão fundamentam uma afirmação, enquanto a equipe da plataforma consegue rastrear o relatório pelas etapas de análise, divisão em trechos, geração de embeddings, indexação e recuperação. Mantenha um identificador estável do documento e sua versão nos metadados para que uma citação continue distinguível após um novo envio. Registre junto à fonte o responsável pela aprovação, a data, a classificação e a referência de integridade. Se uma fonte for substituída, o fluxo de trabalho deve mostrar quando a nova versão entrou no índice e quando a versão anterior deixou de poder ser recuperada.

Os controles de engenharia de dados protegem tanto a ciência quanto a privacidade. Valide o tipo de documento, os campos obrigatórios, as duplicatas e a atualidade antes da ingestão. Separe o arquivo bruto aprovado do texto derivado e dos embeddings para que um revisor possa reproduzir o caminho de processamento. Restrinja o acesso de gravação ao prefixo aprovado e conceda às funções de consulta somente as permissões de leitura necessárias. Se os relatórios contiverem dados em nível de paciente fora do corpus previsto para o assistente, coloque-os em quarentena ou exclua-os antes da indexação. Uma entrada no catálogo de dados deve indicar o responsável, a classificação, o local e o uso permitido. Hashes e armazenamento imutável podem ajudar a detectar uma edição não aprovada, mas um hash correspondente comprova igualdade com o arquivo registrado, não que a fonte esteja cientificamente correta.

A fundamentação depende de uma cadeia de verificações. A recuperação deve retornar trechos confiáveis com referências às fontes. Uma verificação contextual de fundamentação pode comparar a resposta com esses trechos, enquanto um validador de saída pode conferir o formato obrigatório e se uma afirmação numérica aparece em um trecho citado. Essas verificações cobrem modos de falha diferentes. Uma pontuação alta de similaridade não comprova que a versão correta do documento foi recuperada, e a presença de um número em um trecho não comprova que ele sustenta a frase ao redor. Um revisor humano continua sendo importante para respostas de alto risco, sobretudo quando a fonte é ambígua ou um valor pode ser confundido com uma recomendação.

Os limites devem ser ajustados com exemplos reais sob responsabilidade da equipe do aplicativo. Para cada pergunta representativa, registre a fonte esperada, a resposta aceitável, a citação, a pontuação de fundamentação, a pontuação de relevância, o resultado do validador e se uma pessoa precisa revisar. Inclua casos sem fonte, versões obsoletas, documentos conflitantes, valores malformados e textos que parecem uma resposta, mas não têm respaldo. Um limite baixo pode deixar passar uma saída com fundamentação fraca; um limite muito alto pode bloquear respostas aceitáveis. O sistema deve informar claramente quando não houver evidências aprovadas, em vez de preencher a lacuna com a memória do modelo.

Trate respostas bloqueadas como evidências operacionais. Um aumento na taxa de bloqueio pode indicar fontes ausentes, trechos malformados, permissões que filtram o material correto ou usuários fazendo um novo tipo de pergunta. Atribua responsáveis para investigar esses padrões e publique um resumo das exceções em uma periodicidade definida. Guarde a pergunta e os metadados de diagnóstico necessários, mas minimize nos logs o conteúdo sensível dos prompts. As equipes de plataforma de dados, segurança, QA e aplicativos devem saber qual controle cada uma mantém e como uma verificação malsucedida é escalada.

Um cartão do modelo complementa a linhagem das fontes, mas não a substitui. O cartão do modelo pode informar a base de conhecimento, os tipos de fontes de dados, o uso previsto, os resultados da avaliação e as limitações conhecidas. O catálogo e os registros dos documentos identificam os arquivos e responsáveis reais. Vincule esses registros por identificadores estáveis e deixe visível a periodicidade de sincronização. Quando um relatório for retirado ou corrigido, o responsável deve conseguir identificar quais trechos indexados e respostas anteriores podem ter sido afetados. Um log de alterações e um processo reproduzível de reindexação permitem que a equipe determine o escopo e verifique se somente o material corrigido pode ser recuperado.

:::predict Um cientista pede um valor de dosagem. A pontuação de fundamentação da resposta é 0.89, acima do limite configurado de 0.85, mas a verificação de integridade do relatório de estudo citado não corresponde ao registro de aprovação. O assistente deve exibir a resposta?
Não. Uma pontuação de fundamentação aprovada não comprova que a fonte citada seja o relatório aprovado e inalterado. Coloque em quarentena ou remova da recuperação a fonte divergente, preserve as evidências da divergência e peça ao responsável pelo documento que verifique a versão aprovada antes de uma nova ingestão. O assistente deve reter o valor até conseguir citar uma fonte elegível e passar nas verificações de integridade e saída. Registre a decisão e teste novamente a resposta com a versão corrigida.
:::

```oca-lab
{
  "id": "aif-c01-provenance-grounding-review",
  "type": "branch",
  "title": "Verificar a integridade da fonte e o respaldo da afirmação",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "O assistente cita o relatório de estudo v2 para uma resposta sobre dosagem, mas o catálogo marca v2 como retirada e v3 como aprovada. O que o responsável pelos dados deve fazer?",
      "choices": [
        {
          "label": "Reter a resposta, preservar as evidências da divergência entre versões e permitir a recuperação somente do relatório aprovado após uma sincronização verificada.",
          "verdict": "best",
          "outcome": "O assistente deixa de se basear em uma fonte retirada enquanto o responsável corrige e verifica a versão indexada.",
          "explain": "Uma citação a um relatório retirado não é um caminho de evidência aprovado. Confirme o registro do documento, remova ou coloque em quarentena a versão obsoleta, sincronize a fonte aprovada e teste novamente antes de fornecer a afirmação.",
          "next": "second"
        },
        {
          "label": "Manter a resposta porque há uma citação e a pontuação de fundamentação foi aprovada.",
          "verdict": "avoid",
          "outcome": "A resposta continua se baseando em uma fonte que já não está aprovada.",
          "explain": "Uma pontuação e uma citação não anulam o status no catálogo nem a verificação de integridade da fonte. Confirme a versão elegível antes de permitir a recuperação."
        }
      ]
    },
    "second": {
      "prompt": "Depois que a versão aprovada é indexada, um número aparece no trecho citado, mas o texto ao redor descreve uma condição de estudo diferente. Qual verificação deve determinar se a resposta pode ser liberada?",
      "choices": [
        {
          "label": "Liberá-la porque o validador de saída encontrou o número no trecho.",
          "verdict": "avoid",
          "outcome": "Um número correspondente ainda pode estar associado à condição ou afirmação errada.",
          "explain": "A presença de um valor é uma verificação de formato ou de evidência, não uma prova de que o trecho sustenta a frase. Revise o contexto ao redor e a fonte clínica pertinente."
        },
        {
          "label": "Verifique se o contexto citado sustenta a afirmação exata e encaminhe a resposta de alto risco para revisão humana qualificada se ainda houver ambiguidade.",
          "verdict": "best",
          "outcome": "A resposta é avaliada quanto ao significado e ao contexto antes de poder afetar o trabalho científico.",
          "explain": "A fundamentação e a validação de saída cobrem modos de falha diferentes. Um revisor qualificado deve resolver a ambiguidade, em vez de tratar um número correspondente como respaldo suficiente."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Não ter linhagem da resposta até a fonte.** Sem ela, você não consegue provar de onde veio um fato nem corrigir todas as saídas afetadas.
- **Presumir que o RAG elimina alucinações.** Ele as reduz; acrescente verificações de embasamento e validação.
- **Definir limites de embasamento sem testar.** Limite baixo demais deixa passar erros; alto demais bloqueia boas respostas.
- **Copiar dados sensíveis para conjuntos de treinamento "temporariamente".** Aplique mascaramento e controle de acesso antes que os dados saiam do armazenamento governado.
- **Documentos de origem mutáveis.** Se documentos aprovados podem mudar em silêncio, toda resposta construída sobre eles fica em dúvida.
:::

:::exam-lens Foco do exame
- Descreva linhagem de dados, catalogação de dados, citação de fontes e model cards para documentar as origens dos dados.
- Aplique práticas de engenharia de dados segura: verificações de qualidade, tecnologias de melhoria da privacidade, controle de acesso e integridade.
- Explique a detecção de alucinações e o embasamento: embasamento por RAG, verificações de embasamento contextual, validação de saída e pontuação de confiança.
:::

## Resumo

- Linhagem e catálogos mostram de onde vieram os dados de IA e como foram transformados.
- Citações e model cards permitem que usuários e auditores rastreiem respostas e modelos até as fontes.
- A engenharia de dados segura cobre qualidade, tecnologias de melhoria da privacidade, acesso com privilégio mínimo e integridade.
- Embasamento por RAG, pontuações de embasamento, validação e revisão humana reduzem e detectam alucinações.
- Ajuste os limites de embasamento com exemplos reais e encaminhe respostas de baixa confiança a pessoas.
