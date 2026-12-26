---
id: dbde-l-009
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-ing-7
lang: pt-br
title: Armazene dados JSON em evolução e arquivos opacos em Delta com governança
summary: Escolha entre análise sintática com tipos, VARIANT ou armazenamento binário para entradas semiestruturadas e não estruturadas.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/semi-structured
  title: Model semi-structured data (Databricks)
  checked: '2026-12-13'
  expect:
  - semi-structured data
- url: https://docs.databricks.com/aws/en/ingestion/variant
  title: Ingest data as semi-structured variant type (Databricks)
  checked: '2026-12-13'
  expect:
  - you can use the VARIANT type to ingest semi-structured data
- url: https://docs.databricks.com/aws/en/ldp/from-json-schema-evolution
  title: Infer and evolve the schema using from_json in pipelines (Databricks)
  checked: '2026-12-13'
  expect:
  - You want to enforce your data schema
  - VARIANT is particularly well-suited to holding data that does not need to be schematized
- url: https://docs.databricks.com/aws/en/query/formats/binary
  title: Read binary files (Databricks)
  checked: '2026-12-13'
  expect:
  - reads binary files and converts each file into a single record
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
Uma plataforma de logística recebe eventos JSON de centenas de parceiros. A maioria envia os mesmos campos de remessa, mas alguns acrescentam atributos aninhados sem aviso. A equipe de governança de dados quer manter o payload original para investigação, enquanto os analistas precisam de colunas confiáveis para o status da remessa e o horário de chegada. Um fluxo de trabalho separado recebe documentos de entrega digitalizados que não podem ser tratados como registros JSON. A equipe de engenharia precisa selecionar uma representação de armazenamento para ambos os fluxos.
:::

## O que você precisa saber

### Dados semiestruturados ainda têm uma forma

JSON, XML e formatos semelhantes têm valores aninhados e podem variar de um registro para outro. Um analisador pode converter esses valores em estruturas tipadas, mas a equipe precisa decidir com que rigor aplicar a forma esperada. Um `STRUCT` tipado fornece aos consumidores posteriores campos nomeados e tipos. Isso melhora a validação e pode permitir a exclusão de dados com base em campos individuais, mas valores malformados ou alterações inesperadas podem interromper o processamento ou exigir um caminho explícito para recuperação. O armazenamento flexível preserva variações, mas os consumidores precisam inspecionar e converter valores durante as consultas.

O Databricks oferece suporte a vários padrões, incluindo estruturas tipadas, strings JSON, mapas e arrays, e o tipo `VARIANT`. Suas orientações recomendam armazenar dados em tabelas Delta para consultas posteriores. `VARIANT` está disponível para JSON no Databricks Runtime 15.3 e versões posteriores. O suporte a XML e CSV com VARIANT começa em versões posteriores do runtime; portanto, verifique os requisitos de versão específicos de cada formato antes de depender deles. VARIANT representa objetos, arrays e valores escalares semiestruturados e permite extração baseada em caminhos. Não é um contêiner binário universal para documentos, imagens ou bytes arbitrários de arquivos.

### Preserve as evidências de origem e exponha campos úteis

Uma tabela de armazenamento bronze geralmente mantém o contexto de origem, como o horário de ingestão, o sistema de origem, o caminho do arquivo e o payload. O payload pode ser um valor VARIANT quando a forma do JSON muda com frequência e é necessário acesso flexível. Uma tabela silver separada pode projetar campos de negócio estáveis em colunas tipadas, validar valores e encaminhar registros malformados para revisão. Isso separa a preservação da interpretação. Se um parceiro adicionar `delivery_window`, a linha bronze poderá mantê-lo enquanto a transformação silver é atualizada por meio de uma alteração revisada.

Uma string JSON bruta também preserva o texto de origem e não exige pré-processamento, mas cada consulta pode precisar analisar a string completa. VARIANT usa uma codificação otimizada e geralmente é uma representação flexível melhor nos runtimes compatíveis. Structs tipados podem ser preferíveis quando a forma é bem compreendida e a validação e o desempenho de leitura são importantes. Mapas e arrays são adequados para certas coleções com muitos campos, embora as características de estatísticas e otimização sejam diferentes. Faça a escolha com base na estabilidade dos campos, nos padrões de consulta e nas necessidades de validação, em vez de presumir que um tipo seja sempre superior para todos os payloads.

### A evolução do esquema tem vários responsáveis

O esquema de ingestão, o esquema do analisador, o comportamento do mecanismo de streaming e o esquema da tabela de destino são componentes separados. Um fluxo do Auto Loader pode detectar um campo novo, enquanto o destino Delta ainda rejeita a nova coluna, a menos que a evolução do esquema esteja habilitada ou atualizada. Um analisador pode preservar ou recuperar valores de forma diferente do destino. Uma implantação que altera apenas um componente ainda pode falhar no próximo limite.

No processamento estruturado com `from_json`, a inferência e a evolução de esquema podem ajudar a manter atualizado um contrato conhecido em um pipeline gerenciado. Isso atende equipes que desejam revisar alterações de esquema e aplicar tipos. Para um payload que muda rapidamente e cujos campos ainda não foram modelados, analisá-lo em VARIANT pode evitar edições frequentes de esquema. Essa flexibilidade, por si só, não torna os dados posteriores confiáveis. Valide os campos obrigatórios, os tipos e as restrições de negócio antes de publicar tabelas refinadas. Mantenha valores inválidos ou inesperados observáveis e não converta silenciosamente timestamps inválidos em null sem uma métrica de qualidade.

### Arquivos não estruturados precisam de um padrão de armazenamento separado

Um PDF, uma imagem digitalizada ou um documento de escritório não é um registro aninhado só porque tem metadados. Armazene o arquivo ou seus bytes por meio de um caminho de ingestão de arquivos adequado, geralmente com uma coluna de conteúdo binário ou um fluxo de trabalho governado baseado em volume, e mantenha metadados como caminho, tipo de mídia, origem e horário de ingestão. O texto extraído ou os campos derivados pertencem a uma camada de processamento posterior. Isso mantém as evidências originais disponíveis quando a lógica de OCR ou análise sintática muda.

O local do arquivo e a tabela têm finalidades diferentes. Uma tabela pode acompanhar os metadados do arquivo e o estado do processamento, enquanto um volume pode armazenar arquivos que precisam continuar no formato de arquivo. As permissões do Unity Catalog devem governar tanto o local do arquivo quanto as tabelas resultantes. Evite colocar conteúdo confidencial de documentos em logs de tarefas ou locais temporários com ampla permissão de leitura. Se o caso de uso posterior envolver recuperação ou pesquisa, mantenha uma referência estável dos fragmentos derivados ao arquivo de origem e defina regras de retenção para ambos.

| Representação | Adequada quando | Aspecto a gerenciar |
|---|---|---|
| Campos `STRUCT` tipados | O esquema é conhecido e colunas validadas são essenciais | Exige pré-processamento e alterações deliberadas de esquema |
| `VARIANT` | Os campos JSON mudam ou permanecem parcialmente desconhecidos | Consultas flexíveis exigem extração por caminho e validação |
| String JSON | A prioridade é preservar exatamente o texto bruto | A análise durante a leitura pode custar mais e não há informações de tipo |
| Mapa ou array | Os dados têm naturalmente o formato de pares chave-valor ou de coleção | As regras de tipo e o comportamento da otimização diferem dos das colunas |
| Conteúdo de arquivo binário ou armazenamento governado de arquivos | A entrada é um PDF, uma imagem ou outro arquivo opaco | Exige um fluxo de trabalho separado de extração e retenção |

## Como funciona na prática

Para os eventos dos parceiros, crie uma tabela Delta bronze com metadados de origem e um payload VARIANT. Use um método de ingestão adequado ao padrão de chegada, como o Auto Loader para um conjunto grande e crescente de arquivos em armazenamento de objetos. Analise cada evento JSON válido em VARIANT, preserve sua origem e grave os registros incrementalmente. Uma transformação silver extrai o identificador estável da remessa, o horário do evento e o status em campos tipados. Ela valida se o identificador existe e se o horário pode ser interpretado. Os registros que falharem nessas verificações são gravados em uma tabela de quarentena com acesso restrito e um código de motivo.

Uma ilustração SQL simplificada mostra a separação entre o armazenamento flexível e a projeção tipada:

```sql
CREATE TABLE logistics.bronze.partner_events (
  received_at TIMESTAMP,
  source_file STRING,
  payload VARIANT
);

CREATE TABLE logistics.silver.shipment_events AS
SELECT
  payload:shipment_id::STRING AS shipment_id,
  payload:event_time::TIMESTAMP AS event_time,
  payload:status::STRING AS status,
  received_at,
  source_file
FROM logistics.bronze.partner_events
WHERE payload:shipment_id IS NOT NULL;
```

Isso ilustra o acesso a campos, não um pipeline de produção completo. A equipe deve verificar o comportamento de conversão e a sintaxe SQL para seu runtime, definir como detectar conversões inválidas e registrar as linhas rejeitadas, em vez de depender apenas de um filtro que as descarta. Se os eventos tiverem um contrato estável e as entradas malformadas precisarem falhar cedo, um esquema tipado `from_json` pode ser preferível. Se os esquemas dos parceiros evoluírem com frequência e os analistas precisarem do objeto completo em evolução, VARIANT pode ser uma representação bronze melhor, enquanto as tabelas refinadas permanecem tipadas.

Para documentos de entrega, ingira o arquivo como binário ou mantenha-o em um volume Unity Catalog aprovado e, em seguida, grave uma linha de metadados contendo o caminho relativo, o parceiro de origem, o checksum, se disponível, e o estado do processamento. Uma tarefa de extração de documentos lê esse objeto governado, produz texto ou metadados estruturados e grava o resultado derivado em uma tabela separada. Se a extração for repetida, o pipeline poderá identificar se o mesmo arquivo de origem já foi processado sem sobrescrever o original. Aplique controles de acesso com base em quem pode ler o conteúdo dos documentos, não apenas em quem pode consultar o texto derivado.

### Valide a evolução antes de alterar os consumidores

Quando um parceiro introduzir um novo campo aninhado, primeiro inspecione payloads representativos e compare o tipo e o significado do novo campo. Determine se ele é opcional, se contém informações confidenciais e se já existe um tipo conflitante em alguns registros. Atualize o modelo silver somente depois de estabelecer sua semântica. Se estiver usando um analisador tipado, evolua seu esquema e o esquema da tabela de destino por meio de uma alteração controlada. Se estiver usando VARIANT, o armazenamento bronze poderá continuar enquanto os consumidores permanecem inalterados, mas os testes e as verificações de qualidade ainda deverão sinalizar alterações inesperadas que afetem métricas publicadas.

Uma alteração de esquema também pode ser uma renomeação ou mudança de tipo. Trate um campo renomeado como um campo novo até que a equipe confirme a equivalência e as necessidades de migração. Converter uma string de timestamp em um tipo timestamp exige definir as premissas de fuso horário e o comportamento para valores inválidos. Uma origem pode enviar um inteiro em uma região e uma string em outra. A ingestão flexível pode preservar esses casos, mas a conversão posterior deve tornar explícita a resolução. Mantenha uma amostra de registros problemáticos sob controles de acesso apropriados para que as correções possam ser verificadas sem exigir a reprodução de toda a origem.

Para fluxos de alto valor, acompanhe as contagens por resultado da análise: válido, campo obrigatório ausente, tipo inválido e esquema desconhecido. Gere alertas quando essas proporções mudarem. Um pipeline que permanece em estado saudável enquanto envia metade de suas linhas para a quarentena não está saudável. Inclua as permissões das tabelas na revisão para que os analistas possam consultar dados refinados sem obter acesso amplo a payloads brutos ou documentos de origem. Assim, o armazenamento governado pode coexistir com formatos de entrada flexíveis.

:::predict Um campo JSON muda de número para objeto aninhado. A origem também fornece arquivos de imagem. A equipe deve forçar as duas entradas pelo analisador numérico antigo?
Preserve os payloads originais e registre a incompatibilidade de esquema para revisão. Mantenha o conteúdo binário separado da análise de JSON e vincule-o ao registro por identificadores de arquivo estáveis.
:::

:::warning Erros comuns
- **Presumir que VARIANT significa validação de esquema.** Adicione verificações explícitas às transformações refinadas.
- **Usar VARIANT para PDFs ou imagens.** Use um padrão de armazenamento de arquivos ou binário para conteúdo opaco.
- **Evoluir o analisador sem evoluir o destino Delta.** Configure ou altere deliberadamente cada limite de esquema.
- **Manter somente as colunas extraídas.** Preserve o contexto de origem quando as necessidades de auditoria e reprocessamento exigirem.
- **Descartar linhas malformadas com um filtro sem registrá-las.** Encaminhe as falhas para uma quarentena controlada e monitore-as.
- **Expor payloads brutos a todos os consumidores.** Conceda acesso às tabelas refinadas e ao armazenamento bruto separadamente.
:::

:::exam-lens Foco no exame
- Selecione VARIANT para JSON semiestruturado flexível e campos tipados para esquemas estáveis e validados.
- Reconheça os requisitos de formato e suporte do runtime para VARIANT.
- Explique por que os esquemas do analisador, da ingestão e do destino Delta evoluem de forma independente.
- Diferencie registros semiestruturados de arquivos opacos não estruturados.
:::

## Resumo

- Armazene entradas semiestruturadas e não estruturadas em padrões governados com suporte do Delta, adequados à sua forma.
- VARIANT oferece suporte a valores semiestruturados flexíveis nos runtimes compatíveis; estruturas tipadas impõem um contrato conhecido.
- Preserve o contexto de origem e, em seguida, publique campos tipados e validados para uso posterior.
- A evolução do esquema deve ser configurada em cada componente e verificada nos limites de gravação.
- Mantenha as permissões para payloads brutos e arquivos mais restritas do que o acesso às saídas refinadas.
