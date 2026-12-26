---
id: dbde-l-004
exam: databricks-data-engineer-associate
objective_ids:
- dbde-ing-2
lang: pt-br
title: Carregar arquivos de armazenamento de objetos de forma incremental com COPY INTO
summary: Use caminhos de origem estáveis e uma seleção explícita de arquivos para que novas tentativas não carreguem novamente arquivos já processados.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/ingestion/cloud-object-storage/copy-into
  title: Get started using COPY INTO to load data
  checked: '2026-12-13'
  expect:
  - retriable and idempotent
  - files in the source location that have already been loaded are skipped
- url: https://docs.databricks.com/aws/en/ingestion/cloud-object-storage/copy-into/examples
  title: Common data loading patterns using COPY INTO
  checked: '2026-12-13'
  expect:
  - If any data was already loaded from one of the files, the data isn't reloaded
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
---

:::brief Cenário
Uma equipe de análise de varejo recebe diariamente uma pasta de exportações JSON de ponto de venda em um volume do Unity Catalog. Uma tentativa anterior carregou os mesmos nomes de arquivo duas vezes por meio de um job de acréscimo desenvolvido internamente, inflando o total diário de vendas. O engenheiro de dados precisa tornar o carregamento agendado repetível, identificar como arquivos corrigidos são tratados e oferecer ao analista de plantão um caminho seguro de validação.
:::

## O que você precisa saber

### Rastreamento de arquivos e idempotência
`COPY INTO` carrega arquivos de um local para uma tabela Delta. O Databricks rastreia quais arquivos dessa origem já foram carregados, e execuções repetidas ignoram esses arquivos. Esse comportamento torna o comando adequado para um fluxo de entrada moderado, no qual arquivos chegam em lotes e um job pode ser repetido após um tempo limite. Isso não significa que todas as duplicatas no nível do negócio sejam removidas. Se um parceiro republicar os mesmos registros com um novo nome de arquivo, para o carregador o novo arquivo será uma nova entrada. A nomenclatura estável e um contrato de entrega com o sistema de origem continuam sendo importantes.

A operação permite novas tentativas e é idempotente para arquivos já rastreados como carregados. Ainda assim, os operadores devem inspecionar o resultado do comando e o histórico da tabela após uma execução incerta. Um tempo limite de rede pode ocorrer depois da confirmação da transação na tabela. Reexecutar a mesma operação de origem é mais seguro do que criar uma cópia com outro nome. Renomear um arquivo para forçar outro carregamento altera o limite de identidade do carregador e pode acrescentar os mesmos registros novamente. Se um fabricante corrigir uma entrega anterior, defina explicitamente um processo de correção, como um recarregamento controlado em uma tabela de preparo seguido de uma mesclagem baseada em chave. Não espere que um objeto alterado em um caminho já carregado seja lido novamente de forma automática.

### Origem, formato e destino
O comando precisa de uma tabela Delta de destino, um local de origem legível e um formato de arquivo declarado. Os padrões de origem compatíveis incluem armazenamento de objetos na nuvem e volumes do Unity Catalog. Um catálogo, esquema, volume e tabela oferecem nomes governados que são mais fáceis de auditar do que um caminho não gerenciado. Antes de executar a ingestão, um administrador deve configurar o acesso ao local na nuvem. A identidade que executa o job precisa dos privilégios relevantes tanto na origem quanto no destino. Uma instrução SQL bem-sucedida não prova que os dados pertencem ao ambiente pretendido, portanto confirme o catálogo, o esquema e o nome do destino no chamado.

A seleção de arquivos pode ser controlada com uma lista de arquivos ou um padrão. Isso é útil quando um produtor tem um prefixo compartilhado, mas somente um feed específico pertence ao destino. Filtros são controles operacionais, não substituem a validação do layout de diretórios do produtor. Teste um padrão com nomes representativos e examine a quantidade de arquivos informada antes de agendá-lo. Mantenha os arquivos de origem brutos durante um período de retenção definido pelo proprietário dos dados para que uma entrega malformada possa ser investigada.

### Comportamento do esquema e adequação operacional
`COPY INTO` pode inferir e evoluir o esquema de destino quando configurado para isso. A inferência é útil para um primeiro carregamento, mas o tipo inferido de um campo pode não corresponder ao contrato analítico. Para tabelas importantes, defina os tipos esperados e valide valores nulos, intervalos e chaves após a ingestão. O comando pode ser usado no Databricks SQL, em notebooks e no Lakeflow Jobs. O Databricks recomenda tabelas de transmissão para uma experiência de ingestão de arquivos mais escalável e robusta. Para cargas de trabalho que esperam milhões de arquivos ao longo do tempo, o Auto Loader reduz as operações de descoberta de arquivos e é a opção mais adequada. `COPY INTO` continua sendo útil para entregas em lote controladas, recarregamentos seletivos de arquivos e feeds cujo volume permanece gerenciável.

| Decisão | Adequação de `COPY INTO` | Motivo operacional |
|---|---|---|
| Alguns milhares de arquivos chegam ao longo do tempo | Alta | O SQL em lote repetido é simples de agendar e repetir |
| Milhões de arquivos se acumulam | Baixa | A sobrecarga da descoberta de arquivos favorece o Auto Loader |
| Um subconjunto de arquivos precisa ser reprocessado | Alta | A seleção explícita de arquivos pode isolar a correção |
| O esquema muda com frequência | Considere o Auto Loader | Seus controles de evolução de esquema foram projetados para descoberta contínua |

## Como funciona na prática

Uma equipe financeira recebe lotes JSON em um volume governado. A tabela já existe e tem um esquema de negócio conhecido. O engenheiro verifica o destino e executa um comando para a pasta entregue:

```sql
COPY INTO main.finance.pos_events
FROM '/Volumes/main/landing/pos/daily'
FILEFORMAT = JSON
FILES = ('store-2026-12-12.json', 'store-2026-12-13.json')
FORMAT_OPTIONS ('multiLine' = 'true');
```

Os nomes exatos dos arquivos facilitam a conciliação da primeira execução em produção com o manifesto de entrega. Se o feed usar um arquivo por entrega e os nomes forem estáveis, o job poderá ler uma pasta controlada sem manter uma longa lista literal. Use uma tabela com um esquema definido deliberadamente quando os relatórios subsequentes dependerem de tipos estáveis. Não habilite a mesclagem de esquemas apenas para evitar a análise de campos inesperados. Um campo novo pode representar um atributo opcional inofensivo, uma alteração no contrato do fabricante ou um erro de digitação no feed. Esses casos têm consequências diferentes.

O job registra o identificador da execução, o manifesto da origem, a tabela de destino, o resultado do comando e a contagem de linhas no log operacional habitual. Após um carregamento bem-sucedido, o engenheiro compara a quantidade informada de arquivos e linhas com o manifesto e verifica a entrada mais recente no histórico Delta. A tabela só fica apta a uma transformação subsequente depois que as verificações básicas de qualidade são aprovadas. Um alerta deve diferenciar uma falha de comando de um comando bem-sucedido que carregou zero arquivos novos. Zero pode ser normal em uma nova tentativa, mas também pode indicar que o produtor não entregou o lote esperado.

Se houver um tempo limite incerto, primeiro consulte o destino e inspecione o histórico da operação. Se a transação tiver sido confirmada, executar novamente os mesmos caminhos deverá ignorar os arquivos já carregados. Se os dados estiverem ausentes, tente novamente com os mesmos caminhos após confirmar a disponibilidade da origem. Nunca carregue um conteúdo idêntico com um sufixo como `-retry` apenas para fazer o carregamento pelo cliente parecer bem-sucedido. Isso cria um arquivo distinto e enfraquece a idempotência. Se uma correção precisar substituir dados, coloque a entrega afetada em quarentena, preserve as evidências e siga um procedimento de recarregamento aprovado que evite a contagem dupla.

Antes de habilitar o job, faça uma revisão operacional: a identidade de execução consegue ler somente o local de entrada necessário, o destino está no catálogo esperado e a política de novas tentativas da tarefa não modificará os nomes dos arquivos. Use uma tabela que não seja de produção para verificar a sintaxe e as permissões. Não inclua segredos no código-fonte do notebook nem no texto SQL. Armazene as credenciais por meio do mecanismo de acesso governado compatível. Isso reduz a possibilidade de que a investigação crie uma cópia não rastreada ou exponha uma credencial de armazenamento no histórico de um notebook.

### Leitura dos resultados
Trate a saída de `COPY INTO` como um registro do lote. Registre se os arquivos foram carregados, ignorados ou rejeitados na validação. Se houver preocupação com a qualidade dos dados, carregue em um destino de preparo e compare as contagens e as colunas obrigatórias antes da publicação. Uma pequena quantidade de linhas pode ser válida em um feriado ou durante o fechamento de uma loja; também pode indicar um upload incompleto. Defina limites com base no contrato de dados, em vez de copiar cegamente o valor esperado de ontem. Uma verificação que compara a quantidade de arquivos com o manifesto costuma ser mais útil do que uma asserção genérica de quantidade de linhas diferente de zero.

:::predict Uma segunda carga incremental não adiciona linhas. O fornecedor diz que enviou outro arquivo. O que o operador deve verificar antes de forçar uma recarga?
Compare o caminho exato da origem, a identidade do arquivo, o horário de chegada e o registro da carga anterior. Confirme se o novo objeto corresponde ao caminho e ao padrão de arquivos selecionados. Verifique no destino as chaves do fornecedor.
:::

```oca-lab
{
  "id": "dbde-004-review",
  "type": "branch",
  "title": "Reconcilie uma entrega do fornecedor",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "O fornecedor colocou um novo objeto fora do prefixo de entrada aprovado. O que deve acontecer?",
      "choices": [
        {
          "label": "Force uma nova leitura do prefixo original.",
          "verdict": "avoid",
          "outcome": "Os arquivos já processados serão lidos novamente.",
          "explain": "O objeto ausente continuará fora da seleção."
        },
        {
          "label": "Combine a entrega no prefixo acordado e confira a identidade do arquivo.",
          "verdict": "best",
          "outcome": "O objeto poderá seguir o fluxo normal de carga.",
          "explain": "A seleção ativa não incluía aquele local.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "O objeto agora é carregado. Alguns IDs de pedido também apareceram no arquivo de ontem. Que verificação é importante?",
      "choices": [
        {
          "label": "Pressuponha que cada arquivo novo contenha pedidos novos.",
          "verdict": "avoid",
          "outcome": "Registros de negócio duplicados podem permanecer.",
          "explain": "A identidade do arquivo é diferente da identidade do pedido."
        },
        {
          "label": "Reconcilie as chaves de negócio e as regras de revisão no destino.",
          "verdict": "best",
          "outcome": "A equipe pode distinguir correções de duplicatas.",
          "explain": "Arquivos diferentes podem conter o mesmo pedido."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Renomear um arquivo para tentar carregá-lo novamente.** Mantenha o mesmo caminho de origem para que o carregador reconheça um arquivo já processado.
- **Presumir que a idempotência remove registros duplicados.** Ela ignora arquivos carregados anteriormente, não linhas de negócio repetidas com novos nomes.
- **Apontar para um prefixo compartilhado amplo.** Restrinja a seleção ao feed e verifique os arquivos correspondentes.
- **Permitir que o esquema inferido defina um contrato.** Valide os campos e os tipos antes de usá-los em etapas subsequentes.
- **Usar esse padrão para um lago de arquivos sem limites definidos.** Reavalie em grande escala e use o Auto Loader ou tabelas de transmissão quando apropriado.
:::

:::exam-lens Foco no exame
- Explique como as execuções repetidas tratam arquivos já carregados.
- Selecione um caminho de origem, formato e destino para um lote incremental.
- Reconheça por que uma entrega duplicada renomeada pode criar linhas duplicadas.
- Escolha outra primitiva de ingestão quando a escala de descoberta de arquivos ou as mudanças frequentes no esquema alterarem a carga de trabalho.
:::

## Resumo

- `COPY INTO` carrega arquivos selecionados do armazenamento em nuvem ou de um volume para o Delta.
- Execuções repetidas ignoram arquivos já carregados, o que permite novas tentativas seguras com caminhos estáveis.
- Um novo nome de arquivo ainda pode conter registros de negócio duplicados.
- Defina o esquema e o comportamento de correção como parte do contrato de ingestão.
- Use o Auto Loader ou tabelas de transmissão quando a escala dos arquivos e a descoberta contínua justificarem.
