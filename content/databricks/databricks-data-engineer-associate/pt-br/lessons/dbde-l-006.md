---
id: dbde-l-006
exam: databricks-data-engineer-associate
objective_ids:
- dbde-ing-4
lang: pt-br
title: Configurar o Lakeflow Connect para ingestão corporativa
summary: Use conexões governadas e pipelines de ingestão, verificando os requisitos da origem e o modelo operacional de cada conector.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/ingestion/lakeflow-connect
  title: Lakeflow Connect connector concepts
  checked: '2026-12-13'
  expect:
  - Managed connectors produce ingestion pipelines that are governed by Unity Catalog
- url: https://docs.databricks.com/aws/en/connect/managed-ingestion
  title: Connect to managed ingestion sources
  expect:
  - USE CONNECTION privilege
  - An admin user must create the connection
  checked: '2026-12-13'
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
Um provedor de serviços de saúde precisa trazer um subconjunto dos casos de suporte de seu SaaS e das alterações em bancos de dados operacionais para um catálogo de análise governado. A segurança exige que as credenciais da origem não fiquem em notebooks, enquanto a equipe da plataforma quer atualizações incrementais e responsabilidades claras pelas falhas dos pipelines. O engenheiro precisa decidir o que o Lakeflow Connect gerencia e quais configurações continuam sob responsabilidade do administrador.
:::

## O que você precisa saber

### Conexões separam credenciais da autoria de pipelines
O Lakeflow Connect fornece conectores de ingestão gerenciados para aplicativos corporativos e bancos de dados compatíveis. Uma conexão do Unity Catalog armazena as informações de autenticação de uma origem. Um pipeline usa essa conexão para extrair dados e gravar tabelas de destino. Essa separação permite que um administrador da plataforma provisione credenciais e conceda aos autores de pipelines `USE CONNECTION`, em vez de expor o segredo da origem. Esse privilégio não significa que o usuário possa administrar a conta da origem nem ler credenciais arbitrárias. O acesso deve seguir o princípio do menor privilégio necessário para criar e operar pipelines.

Uma conexão é um objeto protegível governado, portanto, o nome e a propriedade são importantes. Use um nome de conexão que identifique o sistema de origem e o ambiente, sem incluir credenciais ou dados confidenciais de clientes. Os ambientes de desenvolvimento e produção não devem compartilhar acidentalmente uma conexão se os endpoints da origem ou os limites de acesso forem diferentes. Um administrador talvez precise criar a conexão antes que um usuário não administrador possa criar um pipeline por meio de interfaces programáticas. Em alguns fluxos da interface, um administrador pode criar a conexão e o pipeline juntos. Verifique o fluxo compatível com o conector e o workspace escolhidos.

### Pipelines gerenciam a movimentação incremental
Um pipeline de conector gerenciado lê da origem e grava em tabelas de destino no Unity Catalog. Muitos conectores gerenciados fazem ingestão incremental, evitando cópias completas repetidas a cada atualização. O tipo de conector determina seus componentes e comportamento. Conectores SaaS, de arquivos, baseados em consultas e de streaming não usam todos a mesma arquitetura. Conectores padrão de CDC de banco de dados podem incluir um gateway de ingestão em computação clássica, enquanto o processamento de pipelines gerenciados costuma usar computação serverless por padrão. Não generalize os requisitos de rede ou computação de um conector para todos os outros.

Ingestão incremental não significa que toda alteração na origem estará disponível imediatamente. Limites de API, permissões, retenção, acesso à rede e suporte do conector afetam a atualização dos dados. O proprietário do pipeline precisa definir uma expectativa de serviço para a frequência das atualizações, um alerta de falha e um processo de reconciliação. Quando uma origem fica indisponível, o trabalho pode atrasar mesmo que sua configuração não tenha mudado. Consulte a documentação específica da origem para o conector a fim de verificar os objetos compatíveis, as permissões necessárias e a semântica de atualização antes de prometer uma meta de latência.

### Governança e escolha do conector
O Unity Catalog governa a conexão e as tabelas de destino. O esquema de destino deve refletir a classificação e a propriedade dos dados. Restrinja separadamente o acesso à conexão da origem, ao pipeline e aos dados ingeridos. Alguém autorizado a criar um pipeline não deve receber automaticamente amplo acesso de leitura a todas as tabelas resultantes. Da mesma forma, quem lê um destino curado não precisa de credenciais da origem. Essa separação facilita auditorias e reduz a exposição acidental por meio de código em notebooks.

O Lakeflow Connect é adequado quando um conector gerenciado compatível atende às necessidades da origem, da ingestão incremental e da governança. Uma integração personalizada com API pode ser necessária quando não há um conector disponível ou quando o comportamento da origem é incomum. Lakehouse Federation é uma opção diferente: permite consultar sistemas externos sem mover todos os dados para tabelas de destino. Com um conector de ingestão gerenciado, os dados são movidos para o lakehouse. Compare a atualização dos dados, as necessidades de transformação, a carga na origem e a governança antes de escolher.

| Padrão | Move dados para tabelas de destino | Ponto de controle típico |
|---|---|---|
| Ingestão gerenciada do Lakeflow Connect | Sim, de forma incremental para origens compatíveis | Conexão e pipeline do Unity Catalog |
| Lakehouse Federation | Não é necessário fazer ingestão completa para consultar | Conexão ou catálogo externo e acesso a consultas |
| Ingestão personalizada com API ou Spark | Geralmente sim, com lógica gerenciada pelo usuário | Código, tratamento de segredos, novas tentativas e pontos de verificação |

## Como funciona na prática

Para uma origem SaaS compatível, o administrador primeiro cria uma conexão do Unity Catalog com as credenciais armazenadas no objeto de conexão. O administrador concede ao grupo de ingestão designado permissão para usá-la e os privilégios de catálogo necessários para as operações do pipeline e do destino. A equipe cria um pipeline, seleciona apenas os objetos de origem aprovados, mapeia-os para um catálogo e esquema de destino e revisa a configuração gerada antes da primeira execução. O responsável pelos dados confirma que os campos selecionados são permitidos para a classificação de destino.

A definição do pipeline deve ser fácil de revisar. Os campos exatos do conector variam, portanto, a lista a seguir é um checklist conceitual, não um bloco de configuração universal:

```text
Sistema de origem: locatário de produção aprovado
Conexão: uc_conn_support_prod
Responsável pelo pipeline: grupo data-ingestion
Destino: main.bronze.support_cases
Objetos selecionados: cases, case_comments
Atualização: modo incremental compatível com o conector
Monitoramento: alerta de falha e verificação da atualidade dos dados
```

O nome da conexão mostrado aqui é ilustrativo. Não o trate como um comando CLI válido nem suponha que todos os conectores exponham as mesmas configurações. Na prática, use a interface, a API ou a interface do Declarative Automation Bundle compatível com o conector. Alguns conectores são compatíveis com a criação de pipelines por APIs e bundles; os pontos de entrada disponíveis variam conforme o conector. Se um bundle fizer referência a uma conexão inexistente, organize uma etapa anterior à implantação ou peça a um administrador que a provisione primeiro. Mantenha a própria credencial fora do arquivo do bundle.

Para uma origem de banco de dados que use captura de dados de alteração, a equipe confirma que a configuração da origem, a retenção de logs e o caminho de rede atendem aos requisitos do conector. O gateway de ingestão extrai snapshots e informações de alterações para os conectores de banco de dados compatíveis; as tabelas de destino são mantidas pelo pipeline. O operador da plataforma monitora a integridade do gateway, quando aplicável, e o status do pipeline. Um snapshot inicial bem-sucedido não comprova que a captura contínua de alterações esteja íntegra. Compare os registros de data e hora das atualizações na origem com a atualização dos dados no destino e configure alertas quando o atraso observado exceder o limite acordado para o produto de dados.

Durante a implementação, comece com um conjunto reduzido de objetos não confidenciais em um ambiente de desenvolvimento. Valide as contagens de linhas, o comportamento das atualizações, as exclusões e o mapeamento de campos em relação ao sistema de origem. Em seguida, solicite uma revisão de alterações para a conexão e o pipeline de produção. Evite copiar credenciais de produção para um workspace de desenvolvimento por conveniência. Promova a configuração separadamente das credenciais para que uma definição de pipeline testada possa ser implantada com a conexão apropriada para cada ambiente, fornecida pelos administradores.

Quando um conector falhar, identifique a camada com falha antes de alterar as configurações. Erros de autenticação apontam para as credenciais da conexão ou para as concessões na origem. Erros de permissão podem surgir do acesso à origem ou dos privilégios de destino no Unity Catalog. Uma falha na atualização do pipeline pode resultar de uma configuração do conector sem suporte. Uma lacuna na atualização dos dados pode refletir limitação de solicitações na origem ou um processo incremental interrompido. Preserve os logs de execução e os detalhes do erro do conector e, em seguida, consulte as orientações específicas de solução de problemas da origem. Evite recriar pipelines repetidamente, pois isso pode ocultar a linhagem e deixar a propriedade pouco clara.

Por fim, documente os limites operacionais. Registre o proprietário da origem, o proprietário da conexão, o proprietário do pipeline, o responsável pela tabela, a frequência de atualização esperada e o canal de escalonamento. Especifique o que acontece quando um objeto da origem é renomeado ou removido. Uma alteração no esquema da origem pode exigir tratamento específico do conector; não suponha que os mesmos modos de evolução do Auto Loader se apliquem a todos os conectores gerenciados. O contrato deve indicar se novas colunas são aceitas, colocadas em quarentena ou precisam de aprovação. Essa clareza permite que as equipes downstream diferenciem um resultado legitimamente vazio de um fluxo interrompido.

:::predict O teste da conexão funciona, mas o conector não consegue ler uma tabela de origem necessária. A conta de ingestão foi aprovada nos testes de aceitação?
Verifique se a identidade configurada consegue ler cada objeto aprovado e se o pipeline consegue entregar uma amostra ao destino previsto. O teste de conexão cobre apenas uma parte desse caminho.
:::

```oca-lab
{
  "id": "dbde-006-review",
  "type": "branch",
  "title": "Aprove uma conexão de ingestão",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Duas tabelas são carregadas. A terceira retorna um erro de permissão no objeto. Por onde o responsável deve começar?",
      "choices": [
        {
          "label": "Revise a concessão de acesso à tabela identificada e à identidade do conector.",
          "verdict": "best",
          "outcome": "A investigação se concentra na operação negada.",
          "explain": "As leituras bem-sucedidas nas outras tabelas ajudam a restringir a falha.",
          "next": "second"
        },
        {
          "label": "Substitua o warehouse de destino.",
          "verdict": "avoid",
          "outcome": "A negação na origem continua sem solução.",
          "explain": "A operação falhou antes da entrega."
        }
      ]
    },
    "second": {
      "prompt": "O instantâneo inicial termina. Uma atualização posterior na origem não aparece após o intervalo esperado. O que deve ser testado?",
      "choices": [
        {
          "label": "Rastreie essa atualização pelo histórico de sincronização e pela chave de destino.",
          "verdict": "best",
          "outcome": "O teste cobre a ingestão contínua.",
          "explain": "A carga inicial e as alterações posteriores exercitam etapas diferentes."
        },
        {
          "label": "Aceite a contagem inicial de linhas.",
          "verdict": "avoid",
          "outcome": "A atualização continua sem verificação.",
          "explain": "Uma atualização pode manter a contagem de linhas inalterada."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Colocar credenciais da origem no texto de um notebook ou bundle.** Use uma conexão governada do Unity Catalog.
- **Conceder amplo acesso à origem a todos os autores de pipelines.** Conceda o uso da conexão e os privilégios de destino a funções nomeadas.
- **Supor que todos os conectores têm o mesmo comportamento de computação e atualização.** Verifique os requisitos específicos do conector.
- **Confundir ingestão com federação.** Decida se a carga de trabalho precisa de tabelas de destino persistidas ou de consultas remotas.
- **Prometer atualização dos dados sem validar os limites da origem.** Meça o atraso e documente uma expectativa de serviço realista.
:::

:::exam-lens Foco no exame
- Explique as funções de uma conexão do Unity Catalog, de um pipeline de ingestão e de uma tabela de destino.
- Determine como os privilégios da conexão permitem que autores de pipelines trabalhem sem ver credenciais.
- Diferencie ingestão gerenciada de Lakehouse Federation e de código personalizado.
- Identifique a disponibilidade e as permissões específicas da origem, além das responsabilidades operacionais.
:::

## Resumo

- Conexões armazenam a autenticação da origem como objetos governados do Unity Catalog.
- Pipelines usam conexões para mover dados de origens compatíveis para tabelas de destino.
- Os tipos de conector diferem em componentes, computação, interfaces e comportamento incremental.
- Separe o uso da conexão, a operação do pipeline e o acesso aos dados de destino.
- Verifique os requisitos específicos da origem para o conector e a atualização dos dados antes da implementação em produção.
