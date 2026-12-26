---
id: dbde-l-030
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-gov-1
lang: pt-br
title: Escolha tabelas gerenciadas ou externas de forma deliberada
summary: Escolha tabelas gerenciadas ou externas de forma deliberada.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/managed-versus-external
  title: Managed versus external assets in Unity Catalog
  checked: '2026-12-13'
  expect:
  - Unity Catalog determines where within your account
  - underlying data files remain in place
  - drop behavior
- url: https://docs.databricks.com/aws/en/tables/tables-concepts
  title: Databricks tables concepts
  checked: '2026-12-13'
  expect:
  - catalog.schema.table
  - Use external tables when
  - managed tables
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
Um grupo de análise de dados de saúde está migrando um conjunto de dados compartilhado de eventos para o Unity Catalog. Uma fonte já está armazenada em um bucket na nuvem e é lida por uma plataforma de conformidade separada. Um segundo conjunto de dados é criado e mantido inteiramente por pipelines do Databricks. Durante uma limpeza proposta, um operador percebe que remover a primeira tabela pode deixar arquivos para trás, enquanto remover a segunda pode eventualmente excluí-los. O engenheiro de dados deve explicar a diferença e escolher tipos de tabela que preservem as expectativas de propriedade e ciclo de vida.
:::

## O que você precisa saber

### A governança se aplica aos dois tipos

O Unity Catalog registra e governa tabelas gerenciadas e externas. Ele mantém metadados usados para controle de acesso, auditoria e linhagem. A palavra “externa” não significa que a tabela não seja governada dentro do Databricks, e “gerenciada” não significa que o Databricks seja proprietário dos dados na nuvem do cliente. A distinção diz respeito a quem escolhe o local de armazenamento subjacente e quem gerencia o ciclo de vida e a organização dos arquivos.

Uma tabela gerenciada do Unity Catalog usa um local de armazenamento gerenciado selecionado pela configuração do catálogo, do esquema ou do metastore. Os dados permanecem na conta de nuvem da organização. O Unity Catalog gerencia o ciclo de vida de armazenamento da tabela e pode aplicar otimizações de tabelas gerenciadas. Tabelas gerenciadas usam os formatos Delta Lake ou Apache Iceberg. Para a maioria dos novos dados tabulares gerenciados no Databricks, o Databricks recomenda tabelas gerenciadas porque a plataforma pode coordenar a governança e a manutenção do armazenamento.

Uma tabela externa aponta para um caminho no armazenamento de objetos na nuvem que a organização especifica por meio de um local externo do Unity Catalog. O Unity Catalog governa os metadados da tabela registrada, mas a organização ou outro sistema controla o ciclo de vida e a organização dos arquivos de dados. Tabelas externas podem abranger formatos além de Delta e Iceberg, incluindo Parquet, JSON, CSV, Avro e ORC. Elas são úteis quando arquivos existentes precisam ser registrados sem serem movidos, quando um processo que não seja do Databricks precisa gerenciar o ciclo de vida dos arquivos ou quando um formato necessário não é compatível com tabelas gerenciadas.

### Comportamento ao remover e responsabilidades

Remover o registro do Unity Catalog de uma tabela externa remove os metadados. Os arquivos de dados subjacentes permanecem no armazenamento. Isso protege os arquivos contra exclusão por essa operação de metadados, mas não limpa automaticamente arquivos obsoletos. Alguém precisa ser responsável pela retenção, compactação, coordenação de esquema e limpeza. Se vários sistemas gravarem no mesmo caminho, defina qual sistema é responsável pelas alterações e como o catálogo será atualizado.

Quando uma tabela gerenciada é removida, o Unity Catalog exclui os arquivos subjacentes após o período de recuperação. A documentação atual descreve um período de recuperação padrão de sete dias, após o qual uma limpeza assíncrona exclui os arquivos. Essa é uma diferença relevante no ciclo de vida. Antes de excluir uma tabela gerenciada, confirme que ela não é a cópia oficial e que os requisitos de recuperação e retenção estão compreendidos. Não equipare a remoção de uma tabela à exclusão imediata de cada byte naquele momento e não dependa de uma janela de recuperação como estratégia de backup.

Tabelas gerenciadas e externas também diferem em recursos e restrições operacionais. Tabelas gerenciadas oferecem otimização e comportamento de ciclo de vida gerenciados pela plataforma. Tabelas externas deixam a organização dos arquivos e o ciclo de vida a cargo do proprietário dos dados. Tabelas externas não são automaticamente mais seguras só porque os arquivos permanecem após a remoção: o acesso direto à nuvem pode contornar os controles, a auditoria e a linhagem do Unity Catalog. Limite o acesso direto e defina um único caminho de gravação sempre que possível.

| Decisão | Tabela gerenciada | Tabela externa |
|---|---|---|
| Local de armazenamento | Selecionado pela configuração de armazenamento gerenciado do Unity Catalog | Especificado pelo proprietário da tabela dentro de um local externo registrado |
| Organização e ciclo de vida dos arquivos | Gerenciados pelo Unity Catalog e pelos recursos do Databricks | Gerenciados pela organização ou por um sistema externo |
| Remoção do registro | Arquivos excluídos após o período de recuperação | Metadados removidos; arquivos permanecem |
| Adequação típica de formato | Delta Lake ou Apache Iceberg | Delta, CSV, JSON, Avro, Parquet, ORC e outros formatos compatíveis |
| Motivo típico para escolher | Novos dados gerenciados no Databricks | Caminho existente, responsável externo pelo ciclo de vida ou formato não compatível com tabelas gerenciadas |

### Privilégios e operações seguras

O tipo de tabela não substitui os privilégios do Unity Catalog. Um usuário ainda precisa dos privilégios apropriados de uso do catálogo e do esquema, além dos direitos específicos para cada operação. Criar uma tabela requer `USE CATALOG`, `USE SCHEMA` e `CREATE TABLE` no esquema. Consultar requer `SELECT`, e gravações precisam dos privilégios necessários para modificar a tabela. Para tabelas externas, também importam a identidade na nuvem e as permissões do local externo. Um `CREATE TABLE` bem-sucedido não comprova que todos os leitores posteriores tenham acesso direto ao caminho na nuvem.

Use um nome de três partes, como `catalog.schema.table`, para acesso governado. Evite ensinar os consumidores a ler os arquivos de tabelas gerenciadas por caminho bruto. O Databricks alerta que o acesso a tabelas gerenciadas por caminho não é compatível, pois pode contornar os controles e interferir nos recursos de tabelas gerenciadas. Quando outro mecanismo precisar de acesso, avalie APIs abertas ou mecanismos de compartilhamento compatíveis, em vez de conceder amplo acesso ao bucket por hábito.

## Como funciona na prática

Para os dados de eventos pertencentes ao pipeline, a equipe cria uma tabela gerenciada no catálogo e esquema pretendidos. A plataforma seleciona o local de armazenamento gerenciado. Os analistas recebem privilégios na tabela por meio de grupos do Unity Catalog, enquanto a identidade do pipeline recebe os privilégios de gravação necessários. O nome da tabela, o proprietário, a política de retenção e o processo de recuperação são documentados antes de os dados de produção serem carregados.

Para o conjunto de dados de conformidade existente, o proprietário do armazenamento confirma o caminho exato e cria ou usa um local externo do Unity Catalog respaldado por uma credencial de armazenamento. A tabela é registrada nesse local governado:

```sql
CREATE TABLE compliance.audit.device_events
USING DELTA
LOCATION 's3://org-compliance-prod/device-events';
```

O caminho precisa estar coberto por um local externo e quem cria a tabela precisa do acesso aplicável do Unity Catalog. A equipe verifica se as gravações do sistema externo são compatíveis com o formato da tabela e o comportamento do log de transações. Ela registra quem é responsável pelas alterações de esquema, retenção de arquivos, compactação e restauração após incidentes. Um processo separado não pode excluir nem regravar arquivos sem coordenação com os leitores do Databricks.

Antes da limpeza, o administrador verifica o tipo e o local da tabela, em vez de deduzir o comportamento pelo nome. Uma inspeção controlada de metadados pode ser usada para consultar as propriedades da tabela, enquanto o registro do catálogo e a configuração do local externo estabelecem o caminho governado. O operador confirma os backups, as dependências posteriores e a aprovação do proprietário antes de executar `DROP TABLE`. Para uma tabela gerenciada, o proprietário explica o período de recuperação e a eventual limpeza dos arquivos. Para uma tabela externa, o proprietário explica que remover o registro não limpará o armazenamento e abre uma tarefa separada de ciclo de vida do armazenamento caso a limpeza seja desejada.

Um breve registro de alterações documenta a decisão:

```text
object: compliance.audit.device_events
kind: external Delta table
path_owner: Compliance Storage Operations
catalog_owner: Data Governance
write_owner: Compliance ingestion service
retention: managed by source storage policy
cleanup_on_drop: no, metadata removal only
```

O registro evita que um administrador futuro trate o objeto do Unity Catalog como o único proprietário dos dados. A mesma disciplina se aplica ao converter tabelas: verifique a compatibilidade do formato, o caminho de armazenamento, os leitores, a coordenação entre quem grava e o plano de reversão antes da migração. A conversão altera a responsabilidade pelo ciclo de vida, não apenas um rótulo no catálogo. Se a plataforma externa precisar continuar acessando diretamente o caminho, avalie se a abordagem de tabela gerenciada ainda atende a esse requisito por meio de uma integração compatível.

:::predict Uma entrada do catálogo é uma tabela Delta externa em um caminho pertencente à equipe de operações de armazenamento de conformidade. O responsável pelos dados solicita `DROP TABLE` e supõe que os arquivos serão removidos. O que o administrador precisa confirmar e comunicar antes de agir?
Confirme o tipo da tabela, o caminho governado, o acesso ao local externo, o responsável pelo armazenamento, os consumidores seguintes e o plano aprovado de retenção ou limpeza. Excluir o registro da tabela externa remove sua inscrição no catálogo, não os arquivos gerenciados externamente. Explique que a exclusão do armazenamento exige uma ação de ciclo de vida autorizada separadamente e registre as responsabilidades por propriedade e recuperação antes de executar o comando.
:::

:::warning Erros comuns
- **Presumir que externa significa fora da governança.** O Unity Catalog governa os metadados registrados e o acesso de ambos os tipos.
- **Presumir que gerenciada significa que o Databricks é proprietário dos dados.** Os arquivos permanecem na conta de nuvem do cliente.
- **Esperar que a remoção de uma tabela externa exclua os arquivos.** Trate a limpeza dos metadados e a limpeza do armazenamento como operações separadas.
- **Tratar a janela de recuperação de uma tabela gerenciada como backup.** Mantenha um projeto de recuperação separado para os dados necessários.
- **Permitir gravações diretas e sem controle na nuvem.** Coordene os gravadores externos, pois eles podem prejudicar a visibilidade da governança e a consistência da tabela.
:::

:::exam-lens Foco no exame
- Identifique quem escolhe o local de armazenamento e controla o ciclo de vida dos arquivos para cada tipo de tabela.
- Preveja o que acontece com os arquivos quando um registro gerenciado ou externo é removido.
- Selecione tabelas externas para caminhos existentes, ciclos de vida gerenciados externamente ou formatos compatíveis não gerenciados.
- Selecione tabelas gerenciadas quando o Databricks deve coordenar o ciclo de vida e a otimização do armazenamento.
- Diferencie a governança do Unity Catalog do significado de “gerenciada” relacionado ao armazenamento de tabelas gerenciadas.
:::

## Resumo

- O Unity Catalog governa tabelas gerenciadas e externas.
- Tabelas gerenciadas atribuem ao Unity Catalog as responsabilidades pelo local e pelo ciclo de vida, enquanto os dados permanecem na conta de nuvem do cliente.
- Tabelas externas registram um caminho especificado e deixam o ciclo de vida dos arquivos a cargo do proprietário ou do sistema externo.
- Remover metadados externos deixa os arquivos; remover uma tabela gerenciada leva à exclusão dos arquivos após o período de recuperação.
- Verifique os caminhos de acesso, a responsabilidade por gravações, a retenção e os formatos compatíveis antes de criar ou remover uma tabela.
