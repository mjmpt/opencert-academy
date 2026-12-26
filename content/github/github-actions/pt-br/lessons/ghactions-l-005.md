---
id: ghactions-l-005
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-author-5
lang: pt-br
title: Contêineres de serviço como dependências de teste
summary: Configure contêineres de serviço, portas, verificações de prontidão e opções para fornecer a cada tarefa do fluxo de trabalho uma dependência
  confiável e descartável.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/using-containerized-services/about-service-containers
  title: About service containers (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - connect databases, web services, memory caches, and other tools to your workflow
  - Steps in a job can communicate with all service containers that are part of the same job
- url: https://docs.github.com/en/actions/using-containerized-services/creating-postgresql-service-containers
  title: Creating PostgreSQL service containers (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - port 5432
  - health-cmd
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
Uma equipe de faturamento transferiu os testes de integração do laptop de um desenvolvedor para o GitHub Actions. Os testes esperam o PostgreSQL com um banco de dados, nome de usuário e senha conhecidos. Em algumas execuções, o processo de teste começa antes que o PostgreSQL aceite conexões, então a primeira conexão falha e a suíte relata um defeito enganoso na aplicação. Atualmente, o fluxo de trabalho instala o PostgreSQL diretamente no executor, deixando dados antigos e diferenças de versão entre tarefas. A equipe quer um banco de dados novo para cada tarefa e uma maneira clara de expressar o comportamento de rede e inicialização. Esta lição estabelece esse limite da tarefa e mostra como diagnosticar falhas sem enfraquecer os testes da aplicação.
:::

## O que você precisa saber

### Um serviço pertence a uma tarefa

Um contêiner de serviço é um contêiner dependente que o GitHub Actions inicia para uma tarefa. Entre os usos comuns estão um banco de dados, cache ou serviço de mensagens para testes de integração. Seu ciclo de vida está vinculado à tarefa, portanto uma tarefa posterior não pode reutilizá-lo nem reutilizar seus dados. Declare serviços em `jobs.<job_id>.services` com uma chave YAML, como `postgres`. Quando a tarefa é executada diretamente no executor, as etapas usam essa chave como nome de host do serviço.

O endereço de rede depende de onde o processo da tarefa é executado. Para uma tarefa na máquina do executor, publique uma porta do serviço com um mapeamento `ports`. O executor se conecta por meio de `localhost` e da porta de host mapeada. Para uma tarefa em contêiner, os contêineres da tarefa e do serviço compartilham uma rede, e o rótulo do serviço é um nome de host DNS. A tarefa pode se conectar a `postgres:5432` sem publicar a porta no host do executor. Confundir a porta interna do serviço com a porta do host causa falhas de conexão.

### Portas e configuração

O campo `ports` mapeia uma porta do contêiner de serviço para uma porta de host disponível ou especificada. Um mapeamento simples, como `5432:5432`, disponibiliza a porta do PostgreSQL na mesma porta do executor. Um mapeamento escrito como `5432` solicita que a plataforma atribua uma porta de host, o que é útil quando portas de host fixas podem entrar em conflito. Em uma tarefa executada no executor, leia a porta atribuída pelo contexto `job.services.<service_id>.ports` e passe-a ao processo de teste. O contêiner de serviço continua escutando em sua porta interna; o mapeamento altera a maneira como o host chega até ele.

Os valores `env` do serviço configuram o processo do contêiner. Eles são separados das variáveis de ambiente das etapas. No PostgreSQL, o ponto de entrada da imagem usa variáveis de inicialização, como valores de banco de dados e usuário. Não trate essas configurações como um cofre de segredos: arquivos do fluxo de trabalho e logs podem expor valores literais, e credenciais temporárias de teste nunca devem ser credenciais de produção. Forneça aos testes de integração uma identidade de banco de dados descartável com apenas as permissões necessárias. Se o teste precisar de um segredo, use o mecanismo de segredos do repositório ou do ambiente e evite imprimi-lo.

### Prontidão e verificações de integridade

Iniciar um contêiner não significa necessariamente que o serviço esteja pronto para aceitar conexões da aplicação. Um banco de dados ainda pode estar inicializando seu diretório de dados ou aplicando a configuração de inicialização. O padrão documentado pelo GitHub para PostgreSQL usa opções de contêiner para uma verificação de integridade, incluindo um comando, intervalo, tempo limite e número de tentativas. O runtime do contêiner informa o estado de integridade, e a tarefa pode aguardar a prontidão antes de executar a etapa dependente. A verificação de integridade deve testar a condição que realmente importa. Uma verificação de existência do processo pode ser aprovada enquanto o banco de dados ainda rejeita conexões.

A prontidão deve ter um limite. Poucas tentativas causam falhas intermitentes em executores mais lentos; uma espera sem limite desperdiça tempo quando uma imagem está configurada incorretamente. Use a sondagem compatível com a imagem e permita o tempo de inicialização esperado; depois, falhe claramente se a prontidão não for atingida. As verificações de integridade não comprovam que migrações, permissões ou dados de teste estejam corretos, portanto mantenha essas verificações na configuração dos testes.

### Opções de contêiner e isolamento

O campo `options` fornece opções adicionais de criação do Docker para um serviço. O GitHub documenta seu uso para configurar verificações de integridade. Use opções com propósito definido e válidas para o runtime do contêiner. Uma opção de contêiner não substitui a imagem, o ambiente, o mapeamento de portas ou a declaração de volumes do serviço. Evite adicionar sinalizadores sensíveis ao host sem uma necessidade documentada, pois os ambientes de executores hospedados podem variar e alguns sinalizadores reduzem o isolamento.

Os serviços são dependências descartáveis da tarefa. Uma instância limpa facilita a reprodução e impede que uma execução herde as linhas de outra. Carregue dados de teste na configuração do fluxo de trabalho ou dos testes, em vez de depender de dados manuais do executor. As etapas de uma tarefa podem compartilhar o serviço; uma tarefa dependente tem seu próprio contexto de execução e deve definir seu próprio serviço.

### Compare os padrões de conexão

| Layout da tarefa | O processo de teste se conecta a | Mapeamento de portas | Útil quando |
|---|---|---|---|
| A tarefa é executada na máquina do executor | `localhost:<host-port>` | Publique a porta do serviço | As ferramentas de teste existentes são executadas diretamente no executor |
| A tarefa é executada em um contêiner | `<service-label>:<container-port>` | Geralmente desnecessário para o tráfego entre tarefa e serviço | A cadeia de ferramentas e as dependências de teste estão conteinerizadas juntas |
| Serviço sem sondagem de prontidão | O endereço pode ser resolvido antes de o serviço aceitar conexões | Depende do layout da tarefa | Apropriado apenas quando existe outro mecanismo confiável de prontidão |

## Como funciona na prática

A equipe executa os testes diretamente em um executor Ubuntu. O PostgreSQL escuta na porta 5432 dentro do contêiner de serviço, e o fluxo de trabalho mapeia essa porta para 5432 no executor. A verificação de integridade executa `pg_isready` no servidor local. Os valores abaixo são credenciais descartáveis de teste. A aplicação recebe as informações de conexão por meio de variáveis de ambiente da etapa, em vez de incorporá-las ao código-fonte dos testes.

```yaml
jobs:
  integration:
    runs-on: ubuntu-latest
    services:
      postgres:
        image: postgres:16
        env:
          POSTGRES_DB: app_test
          POSTGRES_USER: app_test
          POSTGRES_PASSWORD: local_test_only
        ports:
          - 5432:5432
        options: >-
          --health-cmd "pg_isready -U app_test -d app_test"
          --health-interval 10s
          --health-timeout 5s
          --health-retries 5
    steps:
      - uses: actions/checkout@v4
      - name: Run integration tests
        env:
          DB_HOST: localhost
          DB_PORT: ${{ job.services.postgres.ports[5432] }}
          DB_NAME: app_test
          DB_USER: app_test
          DB_PASSWORD: local_test_only
        run: ./scripts/integration-tests.sh
```

Primeiro, confirme que a tarefa é executada no executor. Assim, `localhost` é o host correto para o processo de teste. A expressão lê a porta de host atribuída à porta do contêiner do serviço, então o exemplo continua compatível com uma porta de host atribuída caso o mapeamento seja alterado. Segundo, inicie os testes somente depois que o serviço atingir o estado íntegro. Terceiro, deixe a aplicação executar suas verificações habituais de conexão e esquema. Se a inicialização falhar, inspecione os logs e o estado de integridade do contêiner de serviço antes de alterar a lógica de novas tentativas de conexão da aplicação. Recusas de conexão repetidas geralmente indicam um problema de prontidão ou seleção de endereço; uma rejeição de autenticação sugere valores de ambiente ou comportamento de inicialização; uma tabela ausente aponta para a configuração de dados de teste ou migrações.

Se a tarefa de teste usar `container: node:22`, atualize o host de conexão para `postgres` e a porta para `5432`. O rótulo do serviço é o nome de rede dentro da rede compartilhada da tarefa. Nesse caminho, não é necessário publicar uma porta de host. Não use `localhost` de dentro do contêiner da tarefa para alcançar o contêiner separado do PostgreSQL: localhost se refere ao próprio contêiner da tarefa.

Ao analisar uma falha, registre a etapa que falhou, o host e a porta da conexão, o estado de integridade e se a execução inicializou o esquema. Evite substituir uma sondagem de prontidão por uma espera fixa longa. Mantenha os dados de teste determinísticos e crie-os em cada tarefa. Se os testes forem executados em paralelo, use os dados de teste com segurança ou atribua esquemas distintos aos testes.

:::predict Evidência: o job de integração é executado diretamente em `ubuntu-latest`, o PostgreSQL escuta na porta de contêiner 5432 e a verificação de integridade ainda não passou quando o primeiro teste se conecta a `localhost`. O que deve ser verificado antes de alterar a lógica de repetição do aplicativo?
Resposta: verifique o estado de integridade do serviço e o mapeamento da porta do host, depois faça o job aguardar a prontidão; um job executado no runner usa `localhost` e a porta do host mapeada, enquanto um job em contêiner usaria o rótulo do serviço e a porta do contêiner.
:::

:::warning Armadilhas comuns
- **Usar `localhost` em uma tarefa de contêiner.** Use o rótulo do serviço e sua porta interna na rede compartilhada.
- **Presumir que o contêiner está pronto assim que inicia.** Adicione uma sondagem de integridade significativa e mantenha as verificações de conexão da aplicação.
- **Mapear o lado errado de um par de portas.** Diferencie a porta do contêiner de serviço da porta de host do executor.
- **Usar credenciais de produção nos testes.** Crie identidades descartáveis e mantenha os segredos fora dos logs e do código-fonte.
- **Depender do estado de uma tarefa anterior.** Inicialize os dados e o esquema para cada tarefa que declarar o serviço.
- **Tratar uma verificação de integridade como validação completa da aplicação.** Verifique autenticação, migrações e dados de teste no processo de teste.
:::

:::exam-lens Foco no exame
- Selecione um contêiner de serviço para um banco de dados ou outra dependência da tarefa.
- Determine quando a tarefa usa um rótulo de serviço ou `localhost`.
- Interprete as portas do contêiner e do host em um mapeamento de portas.
- Adicione uma verificação de integridade que aguarde uma condição significativa de prontidão.
- Separe a configuração de ambiente do serviço da configuração das etapas.
:::

## Resumo

- Um contêiner de serviço fornece uma dependência no escopo da tarefa, como o PostgreSQL.
- Tarefas executadas no executor acessam portas de serviço publicadas por meio de localhost; tarefas em contêiner usam o rótulo do serviço.
- Sondagens de prontidão tratam do tempo de inicialização, enquanto os testes continuam validando o comportamento da aplicação.
- Opções de contêiner, ambiente e portas atendem a necessidades distintas de configuração.
- Inicialize os dados de teste por tarefa e use credenciais destinadas exclusivamente a testes.
