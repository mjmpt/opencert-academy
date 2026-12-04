---
id: aif-l-5.1b
exam: aif-c01
lang: pt-br
title: "Engenharia de dados segura, linhagem de dados e embasamento: proveniência, privacidade e controle de alucinações"
summary: "Como documentar de onde vêm os dados de IA (linhagem, catalogação, citação de fontes, model cards), as boas práticas de engenharia de dados segura (qualidade, tecnologias de melhoria da privacidade, controle de acesso, integridade) e como detectar alucinações e embasar as saídas com RAG, validação e pontuações de confiança."
---

## Cenário

O assistente de pesquisa interno de uma farmacêutica responde às perguntas dos cientistas a partir de relatórios de estudos e artigos publicados. Um auditor que se prepara para uma inspeção regulatória faz três perguntas que a equipe não consegue responder: "Com quais documentos a base de conhecimento deste modelo foi construída, e quem os aprovou? Como vocês sabem que ninguém alterou um relatório de estudo depois da aprovação? E quando o assistente dá uma dose, como vocês sabem que ela não foi inventada?" O líder da plataforma de dados tem um mês para colocar em funcionamento os controles de proveniência, proteção de dados e embasamento.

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

## Armadilhas comuns

- **Não ter linhagem da resposta até a fonte.** Sem ela, você não consegue provar de onde veio um fato nem corrigir todas as saídas afetadas.
- **Presumir que o RAG elimina alucinações.** Ele as reduz; acrescente verificações de embasamento e validação.
- **Definir limites de embasamento sem testar.** Limite baixo demais deixa passar erros; alto demais bloqueia boas respostas.
- **Copiar dados sensíveis para conjuntos de treinamento "temporariamente".** Aplique mascaramento e controle de acesso antes que os dados saiam do armazenamento governado.
- **Documentos de origem mutáveis.** Se documentos aprovados podem mudar em silêncio, toda resposta construída sobre eles fica em dúvida.

## Foco do exame

- Descreva linhagem de dados, catalogação de dados, citação de fontes e model cards para documentar as origens dos dados.
- Aplique práticas de engenharia de dados segura: verificações de qualidade, tecnologias de melhoria da privacidade, controle de acesso e integridade.
- Explique a detecção de alucinações e o embasamento: embasamento por RAG, verificações de embasamento contextual, validação de saída e pontuação de confiança.

## Resumo

- Linhagem e catálogos mostram de onde vieram os dados de IA e como foram transformados.
- Citações e model cards permitem que usuários e auditores rastreiem respostas e modelos até as fontes.
- A engenharia de dados segura cobre qualidade, tecnologias de melhoria da privacidade, acesso com privilégio mínimo e integridade.
- Embasamento por RAG, pontuações de embasamento, validação e revisão humana reduzem e detectam alucinações.
- Ajuste os limites de embasamento com exemplos reais e encaminhe respostas de baixa confiança a pessoas.
